package store_test

import (
	"errors"
	"slices"
	"sync"
	"testing"

	"github.com/victor-lis-bronzo/professional-hub/internal/store"
)

// cortes lê uma página com n vagas cortadas pelo nível e m pela área (dia 30, uma quarta).
func cortes(t *testing.T, level, area int) *searchHub {
	t.Helper()
	h := newSearchHub(t)
	h.page("aurora")
	h.b.jobs["aurora"] = append(postings(0, level, "Desenvolvedor Sênior", fits), postings(100, area, "Analista de Suporte", fits)...)
	h.read(at(30, 6, 0))
	return h
}

func (h *searchHub) current() *store.CutCheck {
	h.t.Helper()
	c, err := h.CurrentCutCheck(h.t.Context())
	if err != nil {
		h.t.Fatal(err)
	}
	return c
}

func (h *searchHub) answer(c *store.CutCheck, right bool) *store.CutCheck {
	h.t.Helper()
	out, err := h.AnswerCutCheck(h.t.Context(), c.ID, c.Job.ID, right)
	if err != nil {
		h.t.Fatal(err)
	}
	return &out
}

// drawn são as vagas sorteadas, na ordem em que são perguntadas.
func (h *searchHub) drawn() (out []string) {
	h.t.Helper()
	rows, err := h.db.Query(`SELECT found_id FROM cut_check_jobs ORDER BY check_id, position`)
	if err != nil {
		h.t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			h.t.Fatal(err)
		}
		out = append(out, id)
	}
	return out
}

func TestConferirCortes(t *testing.T) {
	t.Run("tela-conferir-cortes/T1 de 40 cortes na semana saem 10, sorteados, que não mudam ao voltar", func(t *testing.T) {
		h := cortes(t, 40, 0)
		first := h.current()
		if first == nil || first.Total != 10 || first.Answered != 0 || first.Job == nil || first.Job.State != store.FoundFiltered || first.Result != nil {
			t.Fatalf("%+v", first)
		}
		drawn := h.drawn()
		if len(drawn) != 10 || len(slices.Compact(slices.Sorted(slices.Values(drawn)))) != 10 {
			t.Fatalf("sorteadas: %v", drawn)
		}
		var oldest []string
		for _, j := range h.cut(h.latest().ID, "nivel")[:10] {
			oldest = append(oldest, j.ID)
		}
		if slices.Equal(drawn, oldest) {
			t.Error("não houve sorteio: são as 10 primeiras, em ordem")
		}
		h.now = at(31, 15, 0) // saiu e voltou no dia seguinte
		again := h.current()
		if again.ID != first.ID || again.Job.ID != first.Job.ID || again.Job.ID != drawn[0] || !slices.Equal(h.drawn(), drawn) {
			t.Errorf("mudou: %+v, %v", again, h.drawn())
		}
	})

	t.Run("dois pedidos ao mesmo tempo fazem um sorteio só", func(t *testing.T) {
		h := cortes(t, 12, 0)
		ids := make([]string, 8)
		var wg sync.WaitGroup
		for i := range ids {
			wg.Add(1)
			go func() {
				defer wg.Done()
				c, err := h.CurrentCutCheck(t.Context())
				if err != nil || c == nil {
					t.Error(c, err)
					return
				}
				ids[i] = c.ID
			}()
		}
		wg.Wait()
		if len(slices.Compact(ids)) != 1 || len(h.drawn()) != 10 {
			t.Errorf("%v, %d sorteadas", ids, len(h.drawn()))
		}
	})

	t.Run("com menos de 10 mostra os que houver, e com zero não há convite", func(t *testing.T) {
		h := cortes(t, 3, 0)
		if c := h.current(); c == nil || c.Total != 3 {
			t.Fatalf("%+v", c)
		}
		h = newSearchHub(t)
		if c := h.current(); c != nil {
			t.Fatalf("sem cortes: %+v", c)
		}
		// o vazio não gasta a semana: o corte que chega depois é sorteado
		h.page("aurora")
		h.b.jobs["aurora"] = postings(0, 1, "Desenvolvedor Sênior", fits)
		h.read(at(30, 6, 0))
		if c := h.current(); c == nil || c.Total != 1 {
			t.Errorf("%+v", c)
		}
	})

	t.Run("só entram os cortes dos últimos 7 dias", func(t *testing.T) {
		h := cortes(t, 2, 0)
		h.now = at(37, 6, 1)
		if c := h.current(); c != nil {
			t.Errorf("cortadas há mais de 7 dias: %+v", c)
		}
	})

	t.Run("tela-conferir-cortes/T2 quem parou na 3ª continua na 4ª", func(t *testing.T) {
		h := cortes(t, 12, 0)
		c := h.current()
		for range 3 {
			c = h.answer(c, true)
		}
		h.now = at(31, 9, 0)
		got := h.current()
		if got.Answered != 3 || got.Total != 10 || got.Job.ID != h.drawn()[3] || c.Job.ID != got.Job.ID {
			t.Errorf("%+v %v", got, h.drawn())
		}
	})

	t.Run("tela-conferir-cortes/T3 Foi errado põe a vaga boa em Novas e conta no resultado", func(t *testing.T) {
		h := cortes(t, 2, 0)
		c := h.current()
		wrong := c.Job.ID
		c = h.answer(c, false)
		got, err := h.GetCollected(t.Context(), wrong)
		if err != nil || got.State != store.FoundNew || got.Reason != "" || got.CutKind != "nivel" {
			t.Fatalf("%+v %v", got, err)
		}
		var back bool
		if err := h.db.QueryRow(`SELECT brought_back_at <> '' FROM found_jobs WHERE id = ?`, wrong).Scan(&back); err != nil || !back {
			t.Errorf("sem a marca de corte errado: %v %v", back, err)
		}
		if s := h.latest(); s.BroughtBack["nivel"] != 1 || s.Cuts["nivel"] != 2 {
			t.Errorf("busca: %+v", s)
		}
		c = h.answer(c, true)
		if c.Job != nil || c.Result == nil || *c.Result != (store.CutCheckResult{Right: 1, Wrong: 1}) || c.Answered != 2 || c.Total != 2 {
			t.Errorf("fim: %+v %+v", c, c.Result)
		}
	})

	t.Run("resposta repetida ou atrasada não pula vaga, não conta em dobro e não troca a escolha", func(t *testing.T) {
		h := cortes(t, 3, 0)
		c := h.current()
		first := *c.Job
		next := h.answer(c, true)
		for _, right := range []bool{true, false} {
			got, err := h.AnswerCutCheck(t.Context(), c.ID, first.ID, right)
			if err != nil || got.Answered != 1 || got.Job.ID != next.Job.ID {
				t.Errorf("repetida: %+v %v", got, err)
			}
		}
		if got, _ := h.GetCollected(t.Context(), first.ID); got.State != store.FoundFiltered {
			t.Errorf("a repetida trouxe de volta: %s", got.State)
		}
		if _, err := h.AnswerCutCheck(t.Context(), c.ID, "outra", true); !errors.Is(err, store.ErrNotFound) {
			t.Errorf("fora do sorteio: %v", err)
		}
	})

	t.Run("a vaga que mudou no meio não trava, não conta duas vezes e não desfaz a escolha", func(t *testing.T) {
		for name, change := range map[string]func(h *searchHub, id string) error{
			"trazida de volta": func(h *searchHub, id string) error {
				_, err := h.RecoverCollected(t.Context(), id)
				return err
			},
			"dispensada": func(h *searchHub, id string) error {
				if _, err := h.RecoverCollected(t.Context(), id); err != nil {
					return err
				}
				_, err := h.DismissCollectedMine(t.Context(), id)
				return err
			},
			"virou vaga e foi apagada": func(h *searchHub, id string) error {
				_, err := h.db.Exec(`UPDATE found_jobs SET state = 'virou_vaga', job_id = NULL WHERE id = ?`, id)
				return err
			},
		} {
			h := cortes(t, 3, 0)
			c := h.current()
			gone := c.Job.ID
			if err := change(h, gone); err != nil {
				t.Fatal(name, err)
			}
			before, err := h.GetCollected(t.Context(), gone)
			if err != nil {
				t.Fatal(name, err)
			}
			// quem volta não é perguntado sobre ela
			if got := h.current(); got.Total != 2 || got.Answered != 0 || got.Job.ID != h.drawn()[1] {
				t.Errorf("%s: ao voltar: %+v", name, got)
			}
			// a tela que ainda a mostra responde, sem erro, e a escolha de antes fica
			got, err := h.AnswerCutCheck(t.Context(), c.ID, gone, false)
			if err != nil || got.Answered != 1 || got.Total != 3 || got.Job.ID != h.drawn()[1] {
				t.Errorf("%s: resposta: %+v %v", name, got, err)
			}
			after, _ := h.GetCollected(t.Context(), gone)
			if after.State != before.State {
				t.Errorf("%s: estado %s virou %s", name, before.State, after.State)
			}
		}
	})

	t.Run("todas mudaram no meio: o convite some", func(t *testing.T) {
		h := cortes(t, 1, 0)
		if _, err := h.RecoverCollected(t.Context(), h.current().Job.ID); err != nil {
			t.Fatal(err)
		}
		if c := h.current(); c != nil {
			t.Errorf("%+v", c)
		}
	})

	t.Run("tela-conferir-cortes/T4 com 2 erros no corte de área, oferece mudar o que é cortado", func(t *testing.T) {
		for _, tc := range []struct {
			wrong map[string]int
			want  bool
		}{{map[string]int{"area": 2}, true}, {map[string]int{"area": 1, "nivel": 1}, false}, {map[string]int{"nivel": 2}, true}, {nil, false}} {
			h := cortes(t, 3, 3)
			c := h.current()
			left := map[string]int{}
			for k, v := range tc.wrong {
				left[k] = v
			}
			for c.Job != nil {
				wrong := left[c.Job.CutKind] > 0
				if wrong {
					left[c.Job.CutKind]--
				}
				c = h.answer(c, !wrong)
			}
			if c.Result.ChangeCuts != tc.want {
				t.Errorf("%v: %+v", tc.wrong, c.Result)
			}
		}
	})

	t.Run("tela-conferir-cortes/T5 terminada, o convite só volta na segunda seguinte", func(t *testing.T) {
		h := cortes(t, 2, 0)
		c := h.current()
		c = h.answer(c, true)
		c = h.answer(c, false)
		if c.Job != nil || h.current() != nil {
			t.Fatalf("terminada: %+v", h.current())
		}
		// desfazer depois a volta não reabre a conferência terminada
		if _, err := h.UndoRecoverCollected(t.Context(), h.drawn()[1]); err != nil {
			t.Fatal(err)
		}
		h.now = at(34, 23, 59) // domingo à noite em São Paulo, já segunda em UTC
		if got := h.current(); got != nil {
			t.Fatalf("no domingo: %+v", got)
		}
		h.now = at(35, 0, 0) // segunda
		got := h.current()
		if got == nil || got.ID == c.ID || got.Answered != 0 || got.Total != 2 {
			t.Errorf("na segunda: %+v", got)
		}
	})

	t.Run("a conferência da semana que acabou não aceita resposta", func(t *testing.T) {
		h := cortes(t, 2, 0)
		c := h.current()
		h.now = at(35, 0, 0)
		if _, err := h.AnswerCutCheck(t.Context(), c.ID, c.Job.ID, false); !errors.Is(err, store.ErrTransition) {
			t.Errorf("%v", err)
		}
		if got, _ := h.GetCollected(t.Context(), c.Job.ID); got.State != store.FoundFiltered {
			t.Errorf("trouxe de volta: %s", got.State)
		}
	})

	t.Run("um corte de 6 dias e 23 horas ainda entra no sorteio", func(t *testing.T) {
		h := cortes(t, 2, 0)
		h.now = at(37, 5, 0) // cortadas no dia 30 às 6h
		if c := h.current(); c == nil || c.Total != 2 {
			t.Errorf("%+v", c)
		}
	})

	t.Run("a vaga lida há mais de 7 dias e cortada nesta semana entra", func(t *testing.T) {
		h := newSearchHub(t)
		h.page("aurora")
		h.b.jobs["aurora"] = postings(0, 1, "Desenvolvedor Júnior", fits)
		h.read(at(20, 6, 0))
		h.now = at(30, 6, 0)
		h.apply(wanted("pleno")) // o corte é de agora, a leitura é de 10 dias antes
		if c := h.current(); c == nil || c.Total != 1 || c.Job.CutKind != "nivel" {
			t.Errorf("%+v", c)
		}
	})

	t.Run("desfazer a volta de uma não perguntada não reabre a conferência terminada", func(t *testing.T) {
		h := cortes(t, 3, 0)
		c := h.current()
		back := h.drawn()[2]
		if _, err := h.RecoverCollected(t.Context(), back); err != nil {
			t.Fatal(err)
		}
		c = h.answer(c, true)
		if c = h.answer(c, true); c.Job != nil || c.Result == nil {
			t.Fatalf("fim: %+v", c)
		}
		if _, err := h.UndoRecoverCollected(t.Context(), back); err != nil {
			t.Fatal(err)
		}
		if got := h.current(); got != nil {
			t.Errorf("reabriu: %+v", got)
		}
	})

	t.Run("o erro conta no corte que a tela mostra, mesmo que ele tenha mudado depois do sorteio", func(t *testing.T) {
		h := newSearchHub(t)
		h.page("aurora")
		h.b.jobs["aurora"] = append(postings(0, 1, "Desenvolvedor Sênior", pj), postings(100, 1, "Desenvolvedor Júnior", pj)...)
		h.read(at(30, 6, 0))
		c := h.current() // uma sorteada cortada pelo nível, outra pelo contrato
		h.apply(wanted("junior", "senior"))
		c = h.current()
		for c.Job != nil {
			if c.Job.CutKind != "contrato" {
				t.Fatalf("a tela mostra %q", c.Job.CutKind)
			}
			c = h.answer(c, false)
		}
		if !c.Result.ChangeCuts {
			t.Errorf("2 erros de contrato: %+v", c.Result)
		}
	})

	t.Run("um dono não vê nem responde a conferência do outro", func(t *testing.T) {
		h := cortes(t, 2, 0)
		c := h.current()
		other := h.st.ForOwner("outro")
		if got, err := other.CurrentCutCheck(t.Context()); err != nil || got != nil {
			t.Errorf("%+v %v", got, err)
		}
		if _, err := other.AnswerCutCheck(t.Context(), c.ID, c.Job.ID, false); !errors.Is(err, store.ErrNotFound) {
			t.Errorf("%v", err)
		}
		if got, _ := h.GetCollected(t.Context(), c.Job.ID); got.State != store.FoundFiltered || h.current().Answered != 0 {
			t.Errorf("o outro dono mudou: %s", got.State)
		}
		if _, err := h.st.ForOwner("").CurrentCutCheck(t.Context()); err == nil {
			t.Error("sem dono")
		}
	})
}
