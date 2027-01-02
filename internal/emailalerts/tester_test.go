package emailalerts

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
	"time"
)

// O processo separado, nos testes, é o próprio programa de teste.
func TestMain(m *testing.M) {
	if len(os.Args) > 1 && os.Args[1] == "reader-test" {
		if len(os.Environ()) != 0 {
			os.Exit(3) // o teste não pode receber nada do ambiente do hub
		}
		if err := RunTest(os.Stdin, os.Stdout); err != nil {
			os.Exit(1)
		}
		os.Exit(0)
	}
	os.Exit(m.Run())
}

const card = `<div class="job-card"><a href="https://example.com/jobs/view/1?trk=x&amp;y=1"><b class="job-title">Dev &amp; QA</b></a><span class="company">Empresa Aurora</span><i class="location">São Paulo</i></div>`

func newTester(t *testing.T) *Tester {
	t.Helper()
	tt, err := NewTester()
	if err != nil {
		t.Fatal(err)
	}
	return tt
}

func TestTestarLeitor(t *testing.T) {
	t.Run("codigo-do-apps-script/T1 leitor bom devolve as vagas", func(t *testing.T) {
		clean, out, err := newTester(t).Test(t.Context(), "// oi\n"+goodReader, []Email{{HTML: card}, {HTML: "<p>convite</p>"}, {HTML: "job-card"}})
		if err != nil || clean != goodReader || len(out) != 3 {
			t.Fatalf("%v %+v", err, out)
		}
		want := Job{Title: "Dev & QA", Company: "Empresa Aurora", URL: "https://example.com/jobs/view/1", Location: "São Paulo"}
		if out[0].Outcome != "com_vagas" || len(out[0].Jobs) != 1 || out[0].Jobs[0] != want {
			t.Errorf("%+v", out[0])
		}
		if out[1].Outcome != "sem_vagas" || out[2].Outcome != "nao_leu" || out[2].Error != "nenhuma vaga encontrada" {
			t.Errorf("%+v", out[1:])
		}
	})
	for name, c := range map[string]struct{ body, want string }{
		"erro do leitor":             {"return email.html.nada.nada", "undefined"},
		"vaga sem empresa":           {"return [{ titulo: 'Dev', link: 'https://example.com/1' }]", "a vaga 1 veio sem empresa"},
		"link que não é da internet": {"return [{ titulo: 'Dev', empresa: 'A', link: 'javascript:alert(1)' }]", "o link da vaga 1 não é um endereço da internet"},
		"51 vagas":                   {"return Array.from({ length: 51 }, () => ({ titulo: 'Dev', empresa: 'A', link: 'https://example.com/1' }))", "resultado grande demais"},
		"texto longo":                {"return [{ titulo: 'a'.repeat(301), empresa: 'A', link: 'https://example.com/1' }]", "mais de 300 caracteres"},
	} {
		t.Run(name, func(t *testing.T) {
			_, out, err := newTester(t).Test(t.Context(), "function ler(email) { "+c.body+" }", []Email{{HTML: card}})
			if err != nil || out[0].Outcome != "nao_leu" || len(out[0].Jobs) != 0 || !strings.Contains(out[0].Error, c.want) {
				t.Errorf("%v %+v", err, out)
			}
		})
	}
}

func TestLeitorQueNaoAcaba(t *testing.T) {
	for name, body := range map[string]string{
		"laço sem fim":      "while (true) {}",
		"expressão regular": "return /^(a+)+$/.test('" + strings.Repeat("a", 40) + "!')",
	} {
		t.Run("codigo-do-apps-script/T3 "+name, func(t *testing.T) {
			t.Parallel()
			start := time.Now()
			_, _, err := newTester(t).Test(t.Context(), "function ler(email) { "+body+" }", []Email{{}})
			if !errors.Is(err, ErrSlowReader) || time.Since(start) > 6*time.Second {
				t.Errorf("%v em %v", err, time.Since(start))
			}
		})
	}
}

func TestLeitorQueDerrubaOProcesso(t *testing.T) {
	for name, body := range map[string]string{
		"gasta memória":    "const a = []; while (true) a.push('ab'.repeat(1000000) + a.length)",
		"chama a si mesmo": "return ler(email)",
	} {
		if _, _, err := newTester(t).Test(t.Context(), "function ler(email) { "+body+" }", []Email{{}}); !errors.Is(err, ErrReader) || !strings.Contains(err.Error(), "parou no meio") {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestLimitesDoTeste(t *testing.T) {
	tt := newTester(t)
	for name, emails := range map[string][]Email{"nenhum": nil, "seis": make([]Email, 6), "grande demais": {{HTML: strings.Repeat("a", MaxTestBytes+1)}}} {
		if _, _, err := tt.Test(t.Context(), goodReader, emails); !errors.Is(err, ErrReader) {
			t.Errorf("%s: %v", name, err)
		}
	}
	// um teste por vez: quem desiste de esperar não roda
	tt.turn <- struct{}{}
	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()
	if _, _, err := tt.Test(ctx, goodReader, []Email{{}}); !errors.Is(err, context.DeadlineExceeded) {
		t.Error(err)
	}
}
