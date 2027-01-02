package emailalerts

import (
	"bytes"
	"context"
	"fmt"
	"log"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/victor-lis-bronzo/professional-hub/internal/auth"
	"github.com/victor-lis-bronzo/professional-hub/internal/httpserver"
	"github.com/victor-lis-bronzo/professional-hub/internal/store"
)

// A chave nova só troca a antiga num pedido que a rota aceitou.
func TestChaveNovaSoTrocaEmPedidoAceito(t *testing.T) {
	x := newHub(t)
	repo := x.st.ForOwner("dono")
	h := httpserver.New(httpserver.Options{Resolve: x.st.ResolveToken, Ingest: NewIngest(x.st), Static: fstest.MapFS{},
		AlertsKeyCheck: func(ctx context.Context, p auth.Principal) error {
			return x.st.ForOwner(p.Owner).CheckAlertsKey(ctx, p.TokenID)
		},
		AlertsKeyUsed: func(ctx context.Context, p auth.Principal) error {
			return x.st.ForOwner(p.Owner).UseAlertsKey(ctx, p.TokenID)
		},
	})
	key := func() string {
		t.Helper()
		_, secret, err := repo.CreateAlertsKey(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		return secret
	}
	call := func(secret, path, body string, want int) {
		t.Helper()
		r := httptest.NewRequest("POST", "/ingest/email/"+path, strings.NewReader(body))
		r.Header.Set("Authorization", "Bearer "+secret)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != want {
			t.Errorf("%s: %d %s; quer %d", path, w.Code, w.Body, want)
		}
	}
	old := key()
	call(old, "run", `{"version":4}`, 200)
	fresh := key()
	call(fresh, "nada", `{}`, 404)
	call(fresh, "check", `{"version":4,"alert_id":"outro","message_ids":["m1"]}`, 409)
	call(fresh, "run", `{"version":9}`, 422)
	call(fresh, "run", `não é JSON`, 400)
	call(old, "run", `{"version":4}`, 200)
	call(fresh, "run", `{"version":4}`, 200)
	call(old, "run", `{"version":4}`, 401)
}

func TestReceberVagasNaRevisao(t *testing.T) {
	run := func(name string, fn func(t *testing.T, x *hub)) {
		t.Run(name, func(t *testing.T) { fn(t, newHub(t)) })
	}
	run("vaga sem o que o hub precisa vira não lido, nunca erro", func(t *testing.T, x *hub) {
		for i, bad := range []struct{ job, why string }{
			{job("   ", "Casa Brisa", "https://example.com/vagas/9"), "a vaga 2 veio sem título"},
			{job("Analista", "-", "https://example.com/vagas/9"), "a vaga 2 veio sem empresa"},
			{job("Analista", "N/A", "https://example.com/vagas/9"), "a vaga 2 veio sem empresa"},
			{job("Analista", "Casa Brisa", "http://localhost/vagas/9"), "o link da vaga 2 não é um endereço da internet"},
		} {
			id := fmt.Sprint("m", i)
			c, out := x.msg(4, id, junior, bad.job)
			x.is(c, out, 200, `{"archive":false,"new":0,"read":0,"status":"received"}`)
			if got := x.one(`SELECT error_text FROM email_messages WHERE message_id = ?`, id); got != bad.why {
				t.Errorf("%q; quer %q", got, bad.why)
			}
		}
		if n := x.one(`SELECT COUNT(*) FROM found_jobs`); n != "0" {
			t.Errorf("%s vagas entraram", n)
		}
	})
	run("empresa só de e-mail some da tela e volta ao ser adicionada por ela", func(t *testing.T, x *hub) {
		repo := x.st.ForOwner("dono")
		listed := func() int {
			t.Helper()
			cs, err := repo.ListCompanySummaries(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			return len(cs)
		}
		x.msg(4, "m1", junior, golang)
		if n := listed(); n != 0 {
			t.Errorf("%d empresas", n)
		}
		if c, err := repo.FindCompanyByName(t.Context(), "Empresa Aurora"); err != nil || c != nil {
			t.Errorf("a tela diria que já existe uma empresa que não mostra: %+v %v", c, err)
		}
		_, entered, _, _, err := repo.AddCompanyByUser(t.Context(), "Empresa Aurora", "")
		if err != nil || !entered || listed() != 1 {
			t.Errorf("entrou: %v, %v", entered, err)
		}
		if _, entered, _, _, _ = repo.AddCompanyByUser(t.Context(), "Empresa Aurora", ""); entered {
			t.Error("a segunda vez não entra de novo")
		}
		if _, _, err := repo.AddCitedCompany(t.Context(), "Casa Brisa", ""); err != nil {
			t.Fatal(err)
		}
		if got := x.one(`SELECT SUM(from_email) FROM companies`); got != "0" {
			t.Errorf("from_email: %s", got)
		}
	})
	run("empresa só de e-mail aparece quando tem vaga registrada", func(t *testing.T, x *hub) {
		x.msg(4, "m1", junior)
		if _, err := x.st.ForOwner("dono").CreateJob(t.Context(), store.JobInput{FoundID: x.one(`SELECT id FROM found_jobs`)}); err != nil {
			t.Fatal(err)
		}
		cs, err := x.st.ForOwner("dono").ListCompanySummaries(t.Context())
		if err != nil || len(cs) != 1 {
			t.Errorf("%d %v", len(cs), err)
		}
	})
	run("unir uma empresa de e-mail com uma adicionada deixa a que fica na lista", func(t *testing.T, x *hub) {
		repo := x.st.ForOwner("dono")
		x.msg(4, "m1", junior)
		added, _, _, err := repo.CreateCompany(t.Context(), "Vila Norte", "")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := repo.MergeCompanies(t.Context(), x.one(`SELECT id FROM companies WHERE from_email = 1`), added.ID); err != nil {
			t.Fatal(err)
		}
		if got := x.one(`SELECT COUNT(*) || ' ' || SUM(from_email) FROM companies`); got != "1 0" {
			t.Error(got)
		}
	})
	run("o link da empresa que veio no e-mail deixa de ser da página antiga", func(t *testing.T, x *hub) {
		repo := x.st.ForOwner("dono")
		c, _, _, err := repo.CreateCompany(t.Context(), "Vila Norte", "")
		if err != nil {
			t.Fatal(err)
		}
		src, err := repo.AddCompanySource(t.Context(), c.ID, "https://vilanorte.example/vagas", store.ActorUser)
		if err != nil {
			t.Fatal(err)
		}
		if err := repo.RecordCollection(t.Context(), src.ID, 1, []store.CollectedJob{{Title: "Analista de Dados", URL: "https://www.linkedin.com/jobs/view/7", Location: "São Paulo"}}); err != nil {
			t.Fatal(err)
		}
		x.msg(4, "m1", job("Analista de Dados", "Vila Norte", "https://vilanorte.example/vagas/7"))
		if got := x.one(`SELECT url || ' ' || (source_id IS NULL) FROM found_jobs`); got != "https://vilanorte.example/vagas/7 1" {
			t.Error(got)
		}
	})
	run("mensagem relida por outro alerta sai da linha do antigo", func(t *testing.T, x *hub) {
		x.msg(3, "m1", job("", "", ""))
		x.exec(`INSERT INTO email_alerts (id, owner_id, name, senders, code, sample, approved_senders, approved_code, approved_version, first_approved_at, approved_at, created_at, updated_at)
			SELECT 'al_2', owner_id, 'Outro', senders, code, sample, approved_senders, approved_code, approved_version, first_approved_at, approved_at, created_at, updated_at FROM email_alerts`)
		c, out := x.post("messages", `{"version":4,"alert_id":"al_2","message_id":"m1","received_at":"2027-01-02T11:12:00Z","outcome":"com_vagas","jobs":[`+junior+`]}`)
		x.is(c, out, 200, `{"archive":true,"new":1,"read":1,"status":"received"}`)
		if got := x.one(`SELECT group_concat(source_id || ' ' || read_count, ',') FROM search_pages`); got != "email:al_2 1" {
			t.Error(got)
		}
	})
	run("falha no meio não deixa nada pela metade nem título ou link no log", func(t *testing.T, x *hub) {
		var out bytes.Buffer
		log.SetOutput(&out)
		defer log.SetOutput(os.Stderr)
		x.exec(`CREATE TRIGGER quebra BEFORE INSERT ON email_message_jobs WHEN new.position = 2 BEGIN SELECT RAISE(ABORT, 'quebrou'); END`)
		c, res := x.msg(4, "id-secreto", junior, golang)
		x.is(c, res, 500, "")
		if got := x.one(`SELECT (SELECT COUNT(*) FROM email_messages) + (SELECT COUNT(*) FROM found_jobs) + (SELECT COUNT(*) FROM searches) + (SELECT COUNT(*) FROM companies)`); got != "0" {
			t.Errorf("ficaram %s linhas", got)
		}
		for _, secret := range []string{"id-secreto", "Desenvolvedora", "example.com", "Aurora"} {
			if strings.Contains(out.String(), secret) {
				t.Errorf("o log traz %q: %s", secret, out.String())
			}
		}
	})
	run("o mesmo id em outro dono é outra mensagem", func(t *testing.T, x *hub) {
		x.msg(4, "m1", junior)
		other := x.st.ForOwner("outro")
		read, archive, err := other.CheckEmails(t.Context(), 4, "al_1", []string{"m1"})
		if err == nil {
			t.Errorf("outro dono viu o alerta: %v %v", read, archive)
		}
		if err := other.MarkEmailsArchived(t.Context(), []string{"m1"}); err != nil {
			t.Fatal(err)
		}
		if got := x.one(`SELECT archived_at FROM email_messages`); got != "" {
			t.Error("outro dono arquivou")
		}
		var s []store.SearchItem
		if s, _, err = other.ListSearches(t.Context(), ""); err != nil || len(s) != 0 {
			t.Errorf("%v %v", s, err)
		}
	})
	run("alertas-por-email/T14 since é a hora da conferência, e conferir de novo não muda", func(t *testing.T, x *hub) {
		x.exec(`UPDATE email_alerts SET approved_code = '', approved_senders = '', approved_version = 0, first_approved_at = '', approved_at = ''`)
		repo := x.st.ForOwner("dono")
		approve := func() {
			t.Helper()
			a, err := repo.GetEmailAlert(t.Context(), "al_1", store.AlertKeyOK)
			if err != nil {
				t.Fatal(err)
			}
			build := func(int, []store.ScriptAlert) (string, error) { return "", nil }
			if _, err := repo.ApproveEmailAlert(t.Context(), "al_1", a.CodeHash(), build); err != nil {
				t.Fatal(err)
			}
		}
		approve()
		first := x.one(`SELECT first_approved_at FROM email_alerts`)
		x.now = x.now.Add(24 * time.Hour)
		x.exec(`UPDATE email_alerts SET code = 'c2'`)
		approve()
		if _, out := x.post("run", `{"version":4}`); !strings.Contains(fmt.Sprint(out), "since:"+first) {
			t.Errorf("%v; quer since %s", out, first)
		}
	})
	run("empresa de e-mail sugerida e recusada não aparece nas listas", func(t *testing.T, x *hub) {
		repo := x.st.ForOwner("dono")
		listed := func() string {
			t.Helper()
			cs, err := repo.ListCompanySummaries(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			w, err := repo.GetWatchlist(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			return fmt.Sprint(len(cs), len(w.Companies))
		}
		x.msg(4, "m1", junior)
		note := store.Rating{Note: "sem dado"}
		c, _, err := repo.SuggestCompany(t.Context(), store.SuggestionInput{Name: "Empresa Aurora", Reason: "contrata júnior",
			Page: "https://aurora.example.com/vagas", Ratings: map[string]store.Rating{
				store.RatingHours: note, store.RatingBenefits: note, store.RatingQuality: note}})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := repo.RefuseSuggestion(t.Context(), c.ID); err != nil {
			t.Fatal(err)
		}
		if got := listed(); got != "0 0" {
			t.Errorf("a recusada apareceu: %s", got)
		}
		if _, entered, _, _, err := repo.AddCompanyByUser(t.Context(), "Empresa Aurora", ""); err != nil || !entered {
			t.Errorf("entrou: %v, %v", entered, err)
		}
		if got := listed(); got != "1 1" {
			t.Errorf("depois de adicionar: %s", got)
		}
	})
	run("corpo com sobra depois do JSON é recusado", func(t *testing.T, x *hub) {
		c, out := x.post("run", `{"version":4}`+strings.Repeat(" ", 300<<10))
		x.is(c, out, 413, `{"error":"o pedido é grande demais"}`)
		c, out = x.post("run", `{"version":4} x`)
		x.is(c, out, 400, `{"error":"corpo da requisição não é um JSON válido"}`)
		c, out = x.post("run", "{\"version\":4}\n")
		x.is(c, out, 200, "")
	})
}
