// Package render compila o PDF do currículo no servidor, só quando um agente
// pede para ver (decisão 2026-12-26-agente-ve-o-pdf). O PDF não é guardado.
// Usa três programas do sistema: typst, pdftotext e pdftoppm (poppler).
package render

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const (
	maxFit    = 3 // passos de compactação do template, como em web/src/pdf.ts
	maxImages = 3 // um currículo cabe em uma página; mais que isto é só peso
	dpi       = 110
	timeout   = 30 * time.Second
)

// ErrUnavailable diz que faltam no servidor os programas que geram o PDF.
var ErrUnavailable = errors.New("este servidor ainda não tem os programas que geram o PDF (typst e poppler); " +
	"o usuário precisa rodar o install.sh da versão atual no servidor. Enquanto isso, o PDF só aparece na tela do hub")

// ErrBusy diz que outro PDF ocupou a vez por tempo demais.
var ErrBusy = errors.New("o servidor está gerando outro PDF; tente de novo em alguns segundos")

// PDF é o currículo compilado, já lido.
type PDF struct {
	Pages  int
	Fit    int      // passo de compactação usado, de 0 a maxFit
	Text   string   // o que um programa de triagem extrai, na ordem do arquivo
	Images [][]byte // PNG das primeiras páginas
}

// Renderer gera um PDF por vez, para caber na memória de uma máquina pequena.
type Renderer struct {
	typst string
	slot  chan struct{}
}

// New recebe o caminho ou o nome do compilador Typst.
func New(typst string) *Renderer { return &Renderer{typst: typst, slot: make(chan struct{}, 1)} }

// Render compila source com data. Como o navegador, aumenta a compactação até
// caber em uma página ou chegar ao piso.
func (r *Renderer) Render(ctx context.Context, source string, data []byte) (out PDF, err error) {
	for _, bin := range []string{r.typst, "pdftotext", "pdftoppm"} {
		if _, err := exec.LookPath(bin); err != nil {
			return out, ErrUnavailable
		}
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	select {
	case r.slot <- struct{}{}:
		defer func() { <-r.slot }()
	case <-ctx.Done():
		return out, ErrBusy
	}

	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return out, fmt.Errorf("render: dados do currículo: %w", err)
	}
	dir, err := os.MkdirTemp("", "hub-cv-")
	if err != nil {
		return out, err
	}
	defer os.RemoveAll(dir)
	if err := os.WriteFile(filepath.Join(dir, "cv.typ"), []byte(source), 0o600); err != nil {
		return out, err
	}

	for fit := 0; fit <= maxFit; fit++ {
		fields["_fit"] = json.RawMessage(strconv.Itoa(fit))
		b, err := json.Marshal(fields)
		if err != nil {
			return out, err
		}
		if err := os.WriteFile(filepath.Join(dir, "data.json"), b, 0o600); err != nil {
			return out, err
		}
		if _, err := run(ctx, dir, r.typst, "compile", "--root", ".", "--ignore-system-fonts", "--jobs", "1", "cv.typ", "cv.pdf"); err != nil {
			return out, err
		}
		// -raw segue a ordem do arquivo; cada página termina com um form feed
		text, err := run(ctx, dir, "pdftotext", "-raw", "-enc", "UTF-8", "cv.pdf", "-")
		if err != nil {
			return out, err
		}
		out.Fit, out.Pages, out.Text = fit, strings.Count(string(text), "\f"), strings.ReplaceAll(string(text), "\f", "\n")
		if out.Pages <= 1 {
			break
		}
	}
	for p := 1; p <= min(out.Pages, maxImages); p++ {
		n := strconv.Itoa(p)
		img, err := run(ctx, dir, "pdftoppm", "-png", "-r", strconv.Itoa(dpi), "-f", n, "-l", n, "cv.pdf")
		if err != nil {
			return out, err
		}
		out.Images = append(out.Images, img)
	}
	return out, nil
}

// run executa sem repassar o ambiente do hub, que tem segredos. A mensagem de
// erro não leva a saída do programa, que pode citar dados do currículo.
func run(ctx context.Context, dir, bin string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Dir = dir
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "HOME=" + dir, "LC_ALL=C.UTF-8"}
	cmd.WaitDelay = time.Second
	var stdout bytes.Buffer
	cmd.Stdout = &stdout
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("render: %s: %w", filepath.Base(bin), err)
	}
	return stdout.Bytes(), nil
}
