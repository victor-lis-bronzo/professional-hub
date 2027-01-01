package collector

import (
	"encoding/json"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/victor-lis-bronzo/professional-hub/internal/store"
)

func decodeSummary(t *testing.T, raw json.RawMessage) (s Summary) {
	t.Helper()
	if err := json.Unmarshal(raw, &s); err != nil {
		t.Fatalf("resumo = %q: %v", raw, err)
	}
	return s
}

// collect lê as vagas de uma vez, no dia e hora do relógio do hub.
func collect(t *testing.T, h *hub, source string, postings ...Posting) {
	t.Helper()
	h.b.jobs["aurora"] = append(h.b.jobs["aurora"], postings...)
	if _, err := h.run.Check(t.Context(), h.Repo, source); err != nil {
		t.Fatal(err)
	}
}

func ordered(t *testing.T, h *hub) []store.FoundJob {
	t.Helper()
	out, err := h.ListCollectedStates(t.Context(), Arrange)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func titles(found []store.FoundJob) (out []string) {
	for _, j := range found {
		out = append(out, j.Title)
	}
	return
}

func plain1(n int, title, text string) Posting {
	p := post(n, title)
	p.Text = text
	return p
}

func TestArrange(t *testing.T) {
	t.Run("resumo-e-ordem-das-novas/regra 1 as com interesse ficam antes de todas", func(t *testing.T) {
		h := newHub(t)
		s := h.source("aurora", "https://jobs.lever.co/aurora")
		start := h.now
		collect(t, h, s.ID, plain1(1, "Dev sem pontos", "Somos a Empresa Aurora."))
		h.now = start.AddDate(0, 0, 1)
		var fresh []Posting
		for i := range 5 {
			fresh = append(fresh, plain1(i+2, fmt.Sprintf("Dev Júnior %d", i+1), "Trabalho remoto."))
		}
		collect(t, h, s.ID, fresh...)
		for _, j := range ordered(t, h) {
			if j.Title == "Dev sem pontos" {
				if _, err := h.MarkCollectedInterest(t.Context(), j.ID); err != nil {
					t.Fatal(err)
				}
			}
		}
		got := ordered(t, h)
		if got[0].Title != "Dev sem pontos" || got[0].Order.Position != 1 {
			t.Fatalf("primeira = %+v", got[0])
		}
		// as outras seguem a ordem delas, numeradas depois
		for i, j := range got {
			if j.Order.Position != i+1 || i > 0 && j.Interest {
				t.Errorf("posição %d: %+v", i+1, j)
			}
		}
	})

	t.Run("resumo-e-ordem-das-novas/T5 posições 5, 10, 15 e 20 são de quem espera há mais tempo", func(t *testing.T) {
		h := newHub(t)
		s := h.source("aurora", "https://jobs.lever.co/aurora")
		start := h.now
		// as 4 mais antigas não pontuam; cada uma chega em um dia
		for i := range 4 {
			h.now = start.AddDate(0, 0, i)
			collect(t, h, s.ID, plain1(i+1, fmt.Sprintf("Dev antiga %d", i+1), "Somos a Empresa Aurora."))
		}
		h.now = start.AddDate(0, 0, 10)
		var fresh []Posting
		for i := range 16 {
			fresh = append(fresh, plain1(i+5, fmt.Sprintf("Dev Júnior %d", i+1), "Trabalho remoto."))
		}
		collect(t, h, s.ID, fresh...)

		got := ordered(t, h)
		if len(got) != 20 {
			t.Fatalf("vagas = %d", len(got))
		}
		for i, j := range got {
			if j.Order == nil || j.Order.Position != i+1 {
				t.Fatalf("posição %d: %+v", i+1, j.Order)
			}
		}
		for i, want := range []struct{ title, reason string }{
			{"Dev antiga 1", "Esperando há 10 dias"}, {"Dev antiga 2", "Esperando há 9 dias"},
			{"Dev antiga 3", "Esperando há 8 dias"}, {"Dev antiga 4", "Esperando há 7 dias"},
		} {
			j := got[5*i+4]
			if j.Title != want.title || j.Order.Reason != want.reason {
				t.Errorf("posição %d = %q, %q; quer %q, %q", 5*i+5, j.Title, j.Order.Reason, want.title, want.reason)
			}
		}
		if got[0].Order.Reason != "Júnior e remoto" {
			t.Errorf("motivo = %q", got[0].Order.Reason)
		}
	})

	t.Run("resumo-e-ordem-das-novas/T6 com os mesmos pontos, a mais recente vem antes", func(t *testing.T) {
		h := newHub(t)
		s := h.source("aurora", "https://jobs.lever.co/aurora")
		collect(t, h, s.ID, plain1(1, "Dev de ontem", "Trabalho remoto."))
		h.now = h.now.Add(24 * time.Hour)
		collect(t, h, s.ID, plain1(2, "Dev de hoje", "Trabalho remoto."))
		got := ordered(t, h)
		if !slices.Equal(titles(got), []string{"Dev de hoje", "Dev de ontem"}) {
			t.Errorf("ordem = %q", titles(got))
		}
	})

	t.Run("tecnologias do Perfil, nunca o de outro dono", func(t *testing.T) {
		h := newHub(t)
		s := h.source("aurora", "https://jobs.lever.co/aurora")
		collect(t, h, s.ID, plain1(1, "Dev A", "Usamos Docker, Kotlin e SQL."))
		h.now = h.now.Add(time.Hour)
		collect(t, h, s.ID, plain1(2, "Dev B", "Somos a Empresa Aurora."))
		if got := ordered(t, h); got[0].Title != "Dev B" {
			t.Fatalf("sem perfil, a mais recente vem antes: %q", titles(got))
		}

		add := func(repo *store.Repo, category, title string) {
			t.Helper()
			if _, err := repo.CreateProfileItem(t.Context(), store.ProfileItemEdit{CategoryID: &category, Title: &title}); err != nil {
				t.Fatal(err)
			}
		}
		add(h.st.ForOwner("outro"), "habilidades", "Docker")
		add(h.Repo, store.ProfileRules, "Nunca citar Docker")
		if got := ordered(t, h); got[0].Title != "Dev B" {
			t.Errorf("perfil de outro dono ou regra pontuou: %q", titles(got))
		}
		add(h.Repo, "habilidades", "Kotlin")
		got := ordered(t, h)
		if got[0].Title != "Dev A" || got[0].Order.Reason != "Usa Kotlin" {
			t.Errorf("ordem = %q, motivo = %q", titles(got), got[0].Order.Reason)
		}
		if other, err := h.st.ForOwner("outro").ListCollectedStates(t.Context(), Arrange); err != nil || len(other) != 0 {
			t.Errorf("outro dono vê %d vagas, %v", len(other), err)
		}
	})

	t.Run("só as novas têm posição, e a lida antes do resumo ganha um", func(t *testing.T) {
		found := []store.FoundJob{
			{ID: "1", State: store.FoundDismissed, Facts: []byte(`{}`), CreatedAt: "2026-12-30T10:00:00Z"},
			{ID: "2", State: store.FoundNew, Facts: []byte(`{}`), Description: "Requisitos\nGo", CreatedAt: "2026-12-30T10:00:00Z"},
		}
		Arrange(found, store.Preferences{}, "", time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC))
		if found[0].ID != "2" || found[0].Order == nil || found[1].Order != nil {
			t.Fatalf("ordem = %+v", found)
		}
		if s := decodeSummary(t, found[0].Summary); !slices.Equal(s.Asks, []string{"Go"}) {
			t.Errorf("resumo = %+v", s)
		}
	})

	t.Run("pontos e motivo", func(t *testing.T) {
		all := store.Preferences{Levels: []string{"junior", "pleno"}, Contracts: []string{"clt"}, Modes: []string{"remoto", "hibrido"}, Cities: []string{"São Paulo"}}
		for _, c := range []struct {
			title, text, profile string
			points               int
			reason               string
		}{
			{"Dev Júnior", "Trabalho remoto.\nContrato CLT.", "", 6, "Júnior e remoto"},
			{"Dev Pleno/Sênior", "", "", 3, "Pleno"},
			{"Dev Sênior", "Trabalho remoto.", "", 2, "Remoto"},
			{"Dev", "Modelo híbrido.\nLocal: São Paulo", "", 1, "Híbrido"},
			{"Dev", "Modelo híbrido.\nLocal: Recife", "", 0, ""},
			{"Dev", "Contrato CLT.", "", 1, "CLT"},
			{"Dev", "Go, SQL, Docker, Kotlin", "Go, SQL, Docker, Kotlin", 3, "Usa Go, SQL e Docker"},
		} {
			p := Posting{Title: c.title, Text: c.text}
			facts, err := json.Marshal(ExtractFacts(p))
			if err != nil {
				t.Fatal(err)
			}
			points, reason := score(store.FoundJob{Title: c.title, Facts: facts}, all, knownIn(c.profile))
			if points != c.points || reason != c.reason {
				t.Errorf("%q %q = %d %q; quer %d %q", c.title, c.text, points, reason, c.points, c.reason)
			}
		}
	})
}
