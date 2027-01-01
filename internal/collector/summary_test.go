package collector

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/victor-lis-bronzo/professional-hub/internal/store"
)

func summarize(p Posting) Summary { return Summarize(p, ExtractFacts(p)) }

func runes(s Summary) (n int) {
	f := s.Facts
	for _, fact := range append([]Fact{f.WorkMode, f.Contract, f.Level, f.WeeklyHours, f.Salary, f.Location, f.PublishedAt}, f.Technologies...) {
		n += utf8.RuneCountInString(fact.Value)
	}
	for _, item := range slices.Concat(s.Asks, s.Offers) {
		n += utf8.RuneCountInString(item)
	}
	return n
}

func TestSummarize(t *testing.T) {
	t.Run("resumo-e-ordem-das-novas/T1 cada parte traz as frases do anúncio", func(t *testing.T) {
		text := "A Empresa Aurora procura gente nova.\nRequisitos:\n- Experiência com Go.\n• Saber SQL; e gostar de testes\nResponsabilidades\nCuidar da API.\nBenefícios\nPlano de saúde\nVale-refeição de R$ 30 por dia\nSobre a empresa\nFazemos mapas."
		s := summarize(Posting{Title: "Dev", Text: text})
		if !slices.Equal(s.Asks, []string{"Experiência com Go.", "Saber SQL; e gostar de testes"}) ||
			!slices.Equal(s.Offers, []string{"Plano de saúde", "Vale-refeição de R$ 30 por dia"}) {
			t.Fatalf("asks = %q, offers = %q", s.Asks, s.Offers)
		}
		if !s.Split || s.Shortened {
			t.Errorf("split = %v, shortened = %v", s.Split, s.Shortened)
		}
	})

	t.Run("títulos em inglês, na mesma linha e título desconhecido", func(t *testing.T) {
		s := summarize(Posting{Text: "What you'll need\n3 years of Go\nHow we hire:\nTwo talks\nWhat we offer: paid time off"})
		if !slices.Equal(s.Asks, []string{"3 years of Go"}) || !slices.Equal(s.Offers, []string{"paid time off"}) {
			t.Errorf("asks = %q, offers = %q", s.Asks, s.Offers)
		}
	})

	t.Run("linha com dois-pontos que é item ou introduz requisito não encerra a parte", func(t *testing.T) {
		for _, c := range []struct {
			name, text string
			asks       []string
		}{
			{"sem marcador", "Requisitos\nInglês\nExperiência com:\nGo\nSQL\nTestes", []string{"Inglês", "Experiência com:", "Go", "SQL", "Testes"}},
			{"com marcador", "Requisitos\n- Inglês\n- Experiência com:\n- Go\n- SQL", []string{"Inglês", "Experiência com:", "Go", "SQL"}},
			{"item com marcador sem palavra de requisito", "Requisitos\n- Inglês\n- Saber usar:\n- Git", []string{"Inglês", "Saber usar:", "Git"}},
			{"primeiro da parte", "Requisitos\nDomínio de:\nGo", []string{"Domínio de:", "Go"}},
			{"em inglês", "Requirements\nStrong knowledge of:\nGo", []string{"Strong knowledge of:", "Go"}},
			{"o desejável continua de fora", "Requisitos\nGo\nConhecimentos desejáveis:\nRust", []string{"Go"}},
			{"título markdown encerra", "Requisitos\nGo\n## Como contratamos:\nDuas conversas", []string{"Go"}},
		} {
			s := summarize(Posting{Text: c.text})
			if !slices.Equal(s.Asks, c.asks) || !s.Split || s.Shortened {
				t.Errorf("%s: asks = %q, split = %v, shortened = %v", c.name, s.Asks, s.Split, s.Shortened)
			}
		}
	})

	t.Run("no máximo 8 itens por parte", func(t *testing.T) {
		var lines []string
		for i := range 10 {
			lines = append(lines, fmt.Sprintf("Item %d", i))
		}
		s := summarize(Posting{Text: "Requisitos\n" + strings.Join(lines, "\n")})
		if !slices.Equal(s.Asks, lines[:8]) || !s.Shortened {
			t.Errorf("asks = %q, shortened = %v", s.Asks, s.Shortened)
		}
	})

	t.Run("resumo-e-ordem-das-novas/T3 salário que o anúncio não diz aparece em não informa", func(t *testing.T) {
		s := summarize(Posting{Title: "Dev Júnior", Text: "Trabalho remoto.\nContratação CLT."})
		if !slices.Contains(s.Missing, "salario") || s.Facts.Salary != (Fact{}) {
			t.Errorf("missing = %q, salary = %+v", s.Missing, s.Facts.Salary)
		}
		if slices.Contains(s.Missing, "contrato") || slices.Contains(s.Missing, "modalidade") || slices.Contains(s.Missing, "nivel") {
			t.Errorf("missing = %q: o anúncio diz contrato, modalidade e nível", s.Missing)
		}
	})

	t.Run("resumo-e-ordem-das-novas/T4 anúncio de 9.000 caracteres é encurtado a 2.000", func(t *testing.T) {
		var b strings.Builder
		for _, title := range []string{"Requisitos", "Benefícios"} {
			b.WriteString(title + "\n")
			for i := range 8 {
				b.WriteString(fmt.Sprintf("%s %d: %s\n", title, i, strings.Repeat("ção ", 70)))
			}
		}
		text := b.String() + strings.Repeat("a", 9000)
		text = string([]rune(text)[:9000])
		s := summarize(Posting{Title: "Dev", Text: text, Locations: []string{strings.Repeat("Vila Exemplo; ", 100)}})
		if n := runes(s); n > 2000 || !s.Shortened {
			t.Errorf("tamanho = %d, shortened = %v", n, s.Shortened)
		}
		if len(s.Asks) == 0 || len(s.Offers) == 0 {
			t.Errorf("asks = %d, offers = %d: as duas partes têm de caber", len(s.Asks), len(s.Offers))
		}
		for _, item := range slices.Concat(s.Asks, s.Offers) {
			if !strings.Contains(text, item) {
				t.Errorf("item reescrito: %q", item)
			}
		}
	})
}

// O anúncio em um parágrafo só: o resumo diz que não separou e o texto inteiro fica na vaga.
func TestSummaryUnsplit(t *testing.T) {
	t.Run("resumo-e-ordem-das-novas/T2 um parágrafo só traz o texto inteiro", func(t *testing.T) {
		h := newHub(t)
		s := h.source("aurora", "https://jobs.lever.co/aurora")
		p := post(1, "Dev")
		p.Text = "Procuramos alguém que goste de mapas, saiba Go e queira trabalhar com a gente. " + strings.Repeat("Temos muito o que fazer. ", 100)
		h.b.jobs["aurora"] = []Posting{p}
		if _, err := h.run.Check(t.Context(), h.Repo, s.ID); err != nil {
			t.Fatal(err)
		}
		j, err := h.GetCollected(t.Context(), h.found(store.FoundNew)[0].ID)
		if err != nil {
			t.Fatal(err)
		}
		got := decodeSummary(t, j.Summary)
		if got.Split || len(got.Asks) != 0 || len(got.Offers) != 0 || got.Shortened {
			t.Errorf("resumo = %+v", got)
		}
		if j.Description != p.Text {
			t.Errorf("texto inteiro não veio: %d de %d", len(j.Description), len(p.Text))
		}
	})
}
