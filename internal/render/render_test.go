package render

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/victor-lis-bronzo/professional-hub/internal/cv"
	cvtemplate "github.com/victor-lis-bronzo/professional-hub/templates/cv"
)

func fixture(t *testing.T, name string) []byte {
	t.Helper()
	for _, bin := range []string{"typst", "pdftotext", "pdftoppm"} {
		if _, err := exec.LookPath(bin); err != nil {
			t.Skipf("%s não instalado", bin)
		}
	}
	b, err := os.ReadFile(filepath.Join("..", "..", "templates", "cv", "v1", "fixtures", name+".json"))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestGeraImagemTextoEPassaNosCriterios(t *testing.T) {
	for _, name := range []string{"completo", "ingles", "minimo", "denso"} {
		data := fixture(t, name)
		out, err := New("typst").Render(context.Background(), cvtemplate.Current, data)
		if err != nil {
			t.Fatal(err)
		}
		if out.Pages != 1 || len(out.Images) != 1 || !bytes.HasPrefix(out.Images[0], []byte("\x89PNG")) {
			t.Errorf("%s: %d páginas, %d imagens", name, out.Pages, len(out.Images))
		}
		if (name == "denso") != (out.Fit > 0) {
			t.Errorf("%s: passo de compactação %d", name, out.Fit)
		}
		// nota: com o modelo do hub só o tamanho da letra e o que falta nos dados tiram pontos
		s := cv.ScoreFile(cv.ScoreInput{Text: out.Text, Pages: out.Pages, Fit: out.Fit, Data: data, Dates: cv.Check{OK: true}})
		for _, p := range s.Parts {
			if (p.Key == "texto" || p.Key == "secoes") && p.Points != p.Max {
				t.Errorf("%s: %+v", name, p)
			}
		}
		text, page, contact := cv.CheckFile(out.Text, out.Pages, data)
		if !text.OK || !page.OK || !contact.OK {
			t.Errorf("%s: %+v %+v %+v", name, text, page, contact)
		}
	}
}

func TestAvisaQuandoPassaDeUmaPagina(t *testing.T) {
	data := fixture(t, "patologico")
	out, err := New("typst").Render(context.Background(), cvtemplate.Current, data)
	if err != nil {
		t.Fatal(err)
	}
	if out.Pages < 2 || out.Fit != maxFit || len(out.Images) != min(out.Pages, maxImages) {
		t.Errorf("páginas %d, passo %d, imagens %d", out.Pages, out.Fit, len(out.Images))
	}
	if _, page, _ := cv.CheckFile(out.Text, out.Pages, data); page.OK {
		t.Error("currículo de duas páginas passou")
	}
}

func TestSemCompiladorDizOQueFazer(t *testing.T) {
	_, err := New("typst-que-nao-existe").Render(context.Background(), "", []byte("{}"))
	if !errors.Is(err, ErrUnavailable) || !strings.Contains(err.Error(), "install.sh") {
		t.Errorf("erro = %v", err)
	}
}

func TestUmPDFPorVez(t *testing.T) {
	fixture(t, "minimo")
	r := New("typst")
	r.slot <- struct{}{}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := r.Render(ctx, cvtemplate.Current, []byte("{}")); !errors.Is(err, ErrBusy) {
		t.Errorf("erro = %v", err)
	}
}

// Os programas não recebem o ambiente do hub, que tem segredos.
func TestNaoRepassaSegredos(t *testing.T) {
	t.Setenv("HUB_COGNITO_CLIENT_SECRET", "segredo-de-teste")
	out, err := run(context.Background(), t.TempDir(), "env")
	if err != nil || strings.Contains(string(out), "HUB_") {
		t.Errorf("ambiente repassado: %v", err)
	}
}

// Um currículo absurdo falha sem levar a máquina junto.
func TestLimitaAMemoria(t *testing.T) {
	fixture(t, "minimo")
	if _, err := exec.LookPath("prlimit"); err != nil {
		t.Skip("prlimit não instalado")
	}
	data := []byte(`{"name":"Maria Exemplo","skills":["` + strings.Repeat(`a","`, 60000) + `b"],"experience":[{"role":"Dev","bullets":["` + strings.Repeat(`a","`, 60000) + `b"]}]}`)
	if _, err := New("typst").Render(context.Background(), cvtemplate.Current, data); !errors.Is(err, ErrFailed) {
		t.Errorf("erro = %v", err)
	}
}
