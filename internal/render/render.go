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
	maxMemory = 384 << 20 // por programa: um currículo usa perto de 30 MB
)

// ErrUnavailable diz que faltam no servidor os programas que geram o PDF.
var ErrUnavailable = errors.New("este servidor ainda não tem os programas que geram o PDF (typst e poppler); " +
	"o usuário precisa rodar o install.sh da versão atual no servidor. Enquanto isso, o PDF só aparece na tela do hub")

// ErrBusy diz que outro PDF ocupou a vez por tempo demais.
var ErrBusy = errors.New("o servidor está gerando outro PDF; tente de novo em alguns segundos")

// ErrFailed diz que o PDF não saiu: tempo, memória ou erro de compilação.
var ErrFailed = errors.New("o servidor não conseguiu gerar este PDF (demorou demais, usou memória demais ou o compilador falhou); " +
	"nada foi alterado. Confira se o currículo não está grande demais")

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
	wait, stop := context.WithTimeout(ctx, timeout)
	defer stop()
	select {
	case r.slot <- struct{}{}:
		defer func() { <-r.slot }()
	case <-wait.Done():
		return out, ErrBusy
	}
	// o tempo na fila não conta no tempo de gerar
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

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
		if out.Pages > 4 {
			fit = max(fit, maxFit-1) // nem o piso junta tanta página em uma: vai direto a ele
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
	// sem o prlimit (util-linux) roda sem o teto de memória
	name := filepath.Base(bin)
	if limit, err := exec.LookPath("prlimit"); err == nil {
		// --core=1: estourar o teto faz o Typst abortar. Com 1 o kernel não chama o coletor
		// de crash: nada de core (com dados do currículo) nem aviso de programa quebrado
		args = append([]string{"--as=" + strconv.Itoa(maxMemory), "--core=1", bin}, args...)
		bin = limit
	}
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Dir = dir
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "HOME=" + dir, "LC_ALL=C.UTF-8"}
	cmd.WaitDelay = time.Second
	var stdout bytes.Buffer
	cmd.Stdout = &stdout
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("%w: %s: %v", ErrFailed, name, err)
	}
	return stdout.Bytes(), nil
}
