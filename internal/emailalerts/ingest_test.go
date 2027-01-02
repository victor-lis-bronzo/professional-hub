package emailalerts

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/victor-lis-bronzo/professional-hub/internal/db"
	"github.com/victor-lis-bronzo/professional-hub/internal/httpserver"
	"github.com/victor-lis-bronzo/professional-hub/internal/store"
)

type hub struct {
	t   *testing.T
	d   *sql.DB
	st  *store.Store
	h   http.Handler
	now time.Time
}

// newHub abre um hub vazio com as versões 3 e 4 do código e o alerta al_1 conferido e ligado.
func newHub(t *testing.T) *hub {
	t.Helper()
	d, err := db.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	x := &hub{t: t, d: d, st: store.New(d), now: time.Date(2027, 1, 2, 15, 0, 0, 0, time.UTC)}
	x.st.SetClock(func() time.Time { x.now = x.now.Add(time.Millisecond); return x.now })
	x.h = httpserver.New(httpserver.Options{APIToken: "t", OwnerID: "dono", Ingest: NewIngest(x.st), Static: fstest.MapFS{}})
	t.Cleanup(func() { d.Close() })
	for v := 3; v <= 4; v++ {
		x.exec(`INSERT INTO email_code_versions (owner_id, version, source, created_at) VALUES ('dono', ?, '', '2026-12-20T12:00:00.000Z')`, v)
	}
	x.exec(`INSERT INTO email_alerts (id, owner_id, name, senders, code, sample, approved_senders, approved_code, approved_version, first_approved_at, approved_at, created_at, updated_at)
		VALUES ('al_1', 'dono', 'LinkedIn', '["jobs@example.com"]', 'c', '{}', '["jobs@example.com"]', 'c', 3, '2026-12-20T12:00:00.000Z', '2026-12-20T12:00:00.000Z', 't', 't')`)
	return x
}

func (x *hub) exec(q string, a ...any) {
	x.t.Helper()
	if _, err := x.d.Exec(q, a...); err != nil {
		x.t.Fatal(err)
	}
}

// post faz um pedido do código do Google e devolve o status e a resposta.
func (x *hub) post(path, body string) (int, map[string]any) {
	x.t.Helper()
	r := httptest.NewRequest("POST", "/ingest/email/"+path, strings.NewReader(body))
	r.Header.Set("Authorization", "Bearer t")
	w := httptest.NewRecorder()
	x.h.ServeHTTP(w, r)
	var out map[string]any
	json.Unmarshal(w.Body.Bytes(), &out)
	return w.Code, out
}

func job(title, company, url string) string {
	return fmt.Sprintf(`{"title":%q,"company":%q,"url":%q,"location":"São Paulo"}`, title, company, url)
}

// msg entrega um e-mail com vagas.
func (x *hub) msg(version int, id string, jobs ...string) (int, map[string]any) {
	return x.post("messages", fmt.Sprintf(`{"version":%d,"alert_id":"al_1","message_id":%q,"received_at":"2027-01-02T11:12:00Z","outcome":"com_vagas","jobs":[%s]}`, version, id, strings.Join(jobs, ",")))
}

// one lê um valor do banco.
func (x *hub) one(q string, a ...any) (out string) {
	x.t.Helper()
	if err := x.d.QueryRow(q, a...).Scan(&out); err != nil {
		x.t.Fatal(err)
	}
	return
}

// is compara uma resposta inteira com o JSON esperado.
func (x *hub) is(code int, got map[string]any, wantCode int, want string) {
	x.t.Helper()
	if b, _ := json.Marshal(got); code != wantCode || want != "" && string(b) != want {
		x.t.Errorf("%d %s; quer %d %s", code, b, wantCode, want)
	}
}

var (
	junior = job("Desenvolvedora Júnior Node.js", "Empresa Aurora", "https://example.com/vagas/1")
	golang = job("Desenvolvedora Go", "Casa Brisa", "https://example.com/vagas/2")
	senior = job("Desenvolvedor Sênior", "Empresa Aurora", "https://example.com/vagas/3")
)

func TestReceberVagas(t *testing.T) {
	run := func(name string, fn func(t *testing.T, x *hub)) {
		t.Run(name, func(t *testing.T) { fn(t, newHub(t)) })
	}
	counts := `SELECT (SELECT COUNT(*) FROM found_jobs) || ' ' || (SELECT COUNT(*) FROM search_jobs) || ' ' || (SELECT COUNT(*) FROM email_message_jobs) || ' ' || (SELECT SUM(read_count) FROM search_pages)`

	run("alertas-por-email/T2 o mesmo e-mail duas vezes não conta de novo", func(t *testing.T, x *hub) {
		c, out := x.msg(4, "m1", junior, golang)
		x.is(c, out, 200, `{"archive":true,"new":2,"read":2,"status":"received"}`)
		before := x.one(counts)
		c, out = x.msg(4, "m1", junior, golang)
		x.is(c, out, 200, `{"archive":true,"new":0,"read":0,"status":"already_received"}`)
		if after := x.one(counts); after != before || before != "2 2 2 2" {
			t.Errorf("antes %s, depois %s", before, after)
		}
	})
	run("alertas-por-email/T3 nova, vista e cortada, e as contas fecham", func(t *testing.T, x *hub) {
		x.msg(4, "m1", junior)
		c, out := x.msg(4, "m2", junior, golang, senior)
		x.is(c, out, 200, `{"archive":true,"new":1,"read":3,"status":"received"}`)
		if got := x.one(`SELECT group_concat(outcome, ' ') FROM (SELECT outcome FROM email_message_jobs WHERE message_id = 'm2' ORDER BY position)`); got != "vista nova cortada" {
			t.Error(got)
		}
		s, err := x.st.ForOwner("dono").GetSearch(t.Context(), x.one(`SELECT id FROM searches`))
		if err != nil {
			t.Fatal(err)
		}
		cut := 0
		for _, n := range s.Cuts {
			cut += n
		}
		if s.Kind != store.SearchEmail || s.Read != 4 || s.Seen != 1 || cut != 1 || s.Kept != 2 || s.Email == nil || s.Email.Messages != 2 {
			t.Errorf("%+v %+v", s, s.Email)
		}
	})
	run("alertas-por-email/T4 uma vaga ruim derruba o e-mail inteiro", func(t *testing.T, x *hub) {
		c, out := x.msg(4, "m1", junior, job("Analista", "", "https://example.com/vagas/9"), golang)
		x.is(c, out, 200, `{"archive":false,"new":0,"read":0,"status":"received"}`)
		if got := x.one(`SELECT outcome || ': ' || error_text FROM email_messages`); got != "nao_leu: a vaga 2 veio sem empresa" {
			t.Error(got)
		}
		if n := x.one(`SELECT COUNT(*) FROM found_jobs`); n != "0" {
			t.Errorf("%s vagas entraram", n)
		}
	})
	run("alertas-por-email/T5 dois e-mails no mesmo dia somam", func(t *testing.T, x *hub) {
		x.msg(4, "m1", junior, golang)
		x.msg(4, "m2", junior, golang)
		if got := x.one(`SELECT COUNT(*) || ' ' || SUM(read_count) FROM search_pages`); got != "1 4" {
			t.Error(got)
		}
	})
	check := func(x *hub, version int) string {
		_, out := x.post("check", fmt.Sprintf(`{"version":%d,"alert_id":"al_1","message_ids":["m1","m2"]}`, version))
		b, _ := json.Marshal(out)
		return string(b)
	}
	run("alertas-por-email/T6 arquivamento desligado vale para o e-mail para sempre", func(t *testing.T, x *hub) {
		x.exec(`UPDATE email_alerts SET archive = 0`)
		c, out := x.msg(4, "m1", junior)
		x.is(c, out, 200, `{"archive":false,"new":1,"read":1,"status":"received"}`)
		x.exec(`UPDATE email_alerts SET archive = 1`)
		if got := check(x, 4); got != `{"archive":[],"read":["m2"]}` {
			t.Error(got)
		}
	})
	run("alertas-por-email/T7 e-mail recebido e não arquivado volta para arquivar", func(t *testing.T, x *hub) {
		x.msg(4, "m1", junior)
		if got := check(x, 4); got != `{"archive":["m1"],"read":["m2"]}` {
			t.Error(got)
		}
		c, out := x.post("archived", `{"message_ids":["m1","desconhecida"]}`)
		x.is(c, out, 200, `{"ok":true}`)
		if got := check(x, 4); got != `{"archive":[],"read":["m2"]}` {
			t.Error(got)
		}
	})
	run("alertas-por-email/T8 e-mail não lido só volta com código mais novo", func(t *testing.T, x *hub) {
		x.msg(3, "m1", job("", "Empresa Aurora", "https://example.com/vagas/9"))
		if got := check(x, 3); got != `{"archive":[],"read":["m2"]}` {
			t.Error(got)
		}
		if got := check(x, 4); got != `{"archive":[],"read":["m1","m2"]}` {
			t.Error(got)
		}
		yesterday := x.one(`SELECT id FROM searches`)
		x.now = x.now.Add(24 * time.Hour)
		x.msg(4, "m1", junior)
		if got := x.one(`SELECT COUNT(*) || ' ' || MAX(id <> ?) FROM searches`, yesterday); got != "1 1" {
			t.Errorf("a busca do dia da falha devia sumir: %s", got)
		}
	})
	run("alertas-por-email/T12 empresa só de e-mail fica fora da lista", func(t *testing.T, x *hub) {
		repo := x.st.ForOwner("dono")
		listed := func() int {
			cs, err := repo.ListCompanies(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			return len(cs)
		}
		x.msg(4, "m1", junior)
		if n := listed(); n != 0 {
			t.Errorf("%d empresas", n)
		}
		if _, _, _, err := repo.CreateCompany(t.Context(), "Empresa Aurora", ""); err != nil {
			t.Fatal(err)
		}
		if n := listed(); n != 1 {
			t.Errorf("%d empresas depois de cadastrar", n)
		}
	})
	run("alertas-por-email/T13 alerta pausado não recebe", func(t *testing.T, x *hub) {
		x.exec(`UPDATE email_alerts SET paused_at = '2027-01-02T12:00:00.000Z'`)
		c, out := x.post("run", `{"version":4}`)
		x.is(c, out, 200, `{"alerts":[]}`)
		c, out = x.msg(4, "m1", junior)
		x.is(c, out, 409, `{"error":"este alerta não está recebendo vagas"}`)
	})
	run("alertas-por-email/T14 começa na primeira conferência, até 30 dias", func(t *testing.T, x *hub) {
		c, out := x.post("run", `{"version":4}`)
		x.is(c, out, 200, `{"alerts":[{"archive":true,"id":"al_1","since":"2026-12-20T12:00:00.000Z"}]}`)
		x.exec(`UPDATE email_alerts SET first_approved_at = '2026-10-01T12:00:00.000Z'`)
		if _, out = x.post("run", `{"version":4}`); !strings.Contains(fmt.Sprint(out), "since:2026-12-03T15:00:00") {
			t.Error(out)
		}
	})
	run("alertas-por-email/T15 só há problema quando nenhum e-mail foi lido", func(t *testing.T, x *hub) {
		for i := range 7 {
			var jobs []string
			for n := range 20 {
				jobs = append(jobs, job("Desenvolvedora Go", "Casa Brisa", fmt.Sprintf("https://example.com/vagas/%d-%d", i, n)))
			}
			x.msg(4, fmt.Sprint("dia", i), jobs...)
			x.now = x.now.Add(24 * time.Hour)
		}
		x.msg(4, "hoje", junior)
		problem := func() *string {
			list, _, err := x.st.ForOwner("dono").ListSearches(t.Context(), "")
			if err != nil {
				t.Fatal(err)
			}
			return list[0].Problem
		}
		if p := problem(); p != nil {
			t.Errorf("poucas vagas não é problema: %s", *p)
		}
		x.now = x.now.Add(24 * time.Hour)
		x.msg(4, "ruim", job("", "", ""))
		if p := problem(); p == nil || *p != store.ProblemFailed {
			t.Error("nenhum e-mail lido devia ser falha")
		}
	})
	run("página da empresa troca o endereço do site de vagas", func(t *testing.T, x *hub) {
		x.msg(4, "m1", job("Analista de Dados", "Vila Norte", "https://www.linkedin.com/jobs/view/7"))
		c, out := x.msg(4, "m2", job("Analista de Dados", "Vila Norte", "https://vilanorte.example/vagas/7"))
		x.is(c, out, 200, `{"archive":true,"new":0,"read":1,"status":"received"}`)
		if u := x.one(`SELECT url FROM found_jobs`); u != "https://vilanorte.example/vagas/7" {
			t.Error(u)
		}
		if n := x.one(`SELECT COUNT(*) FROM pragma_foreign_key_check`); n != "0" {
			t.Errorf("%s chaves quebradas", n)
		}
	})
	run("a varrida do Claude não entra na busca por e-mail", func(t *testing.T, x *hub) {
		x.msg(4, "m1", junior)
		repo := x.st.ForOwner("dono")
		c, _, _, err := repo.CreateCompany(t.Context(), "Vila Norte", "")
		if err != nil {
			t.Fatal(err)
		}
		src, err := repo.AddCompanySource(t.Context(), c.ID, "https://vilanorte.example/vagas", store.ActorUser)
		if err != nil {
			t.Fatal(err)
		}
		if _, _, err := repo.RecordSweep(t.Context(), src.ID, 0, nil); err != nil {
			t.Fatal(err)
		}
		if got := x.one(`SELECT group_concat(channel || '.', '') FROM (SELECT channel FROM searches ORDER BY channel)`); got != ".email." {
			t.Error(got)
		}
	})
	run("limites do pedido", func(t *testing.T, x *hub) {
		c, out := x.post("run", `{"version":9}`)
		x.is(c, out, 422, `{"error":"dados inválidos: o hub nunca montou a versão 9 do código"}`)
		c, out = x.post("messages", `{"jobs":"`+strings.Repeat("a", 300<<10)+`"}`)
		x.is(c, out, 413, `{"error":"o pedido é grande demais"}`)
		c, out = x.post("archived", `{"message_ids":[`+strings.Repeat(`"m",`, 200)+`"m"]}`)
		x.is(c, out, 400, `{"error":"envie de 1 a 200 mensagens por vez"}`)
		c, out = x.post("run", `isto não é JSON`)
		x.is(c, out, 400, `{"error":"corpo da requisição não é um JSON válido"}`)
		x.exec(`UPDATE email_alerts SET owner_id = 'outro'`)
		c, out = x.msg(4, "m1", junior)
		x.is(c, out, 409, "")
	})
}
