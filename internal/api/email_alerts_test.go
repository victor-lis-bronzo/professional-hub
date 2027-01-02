package api

import (
	"encoding/json"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/victor-lis-bronzo/professional-hub/internal/auth"
	"github.com/victor-lis-bronzo/professional-hub/internal/db"
	"github.com/victor-lis-bronzo/professional-hub/internal/emailalerts"
	"github.com/victor-lis-bronzo/professional-hub/internal/httpserver"
	"github.com/victor-lis-bronzo/professional-hub/internal/store"
)

func TestRotasDosAlertasPorEmail(t *testing.T) {
	ts, st := srv(t, "dono")
	repo := st.ForOwner("dono")
	code, out := do(t, ts, "GET", "/api/email-alerts", "")
	if b, _ := json.Marshal(out); code != 200 || string(b) != `{"alerts":[],"code":{"adds":[],"installed":0,"installed_at":"","last_run_at":"","latest":0,"stopped":false},"key":{"days_left":0,"expires_at":"","next":null,"status":"none"}}` {
		t.Fatalf("vazio: %d %s", code, b)
	}
	if code, out = do(t, ts, "GET", "/api/email-alerts/code", ""); code != 404 || !strings.Contains(out["error"].(string), "ainda não há código; confira um alerta primeiro") {
		t.Errorf("sem código: %d %v", code, out)
	}
	id, err := repo.SaveEmailAlert(t.Context(), store.EmailAlertInput{Name: "LinkedIn", Senders: []string{"vagas@example.com"},
		Code: "function ler(email) { return null }", Sample: []byte(`{"emails":1,"jobs":[]}`)})
	if err != nil {
		t.Fatal(err)
	}
	path := "/api/email-alerts/" + id
	code, out = do(t, ts, "GET", path, "")
	hash, _ := out["code_hash"].(string)
	if code != 200 || out["state"] != "conferir" || hash == "" || out["last_message"] != nil || out["last_good"] != nil || num(out["sample"], "emails") != 1 {
		t.Fatalf("abrir: %d %v", code, out)
	}
	t.Run("alertas-por-email/T16 conferir outra leitura responde 409", func(t *testing.T) {
		if code, out := do(t, ts, "POST", path+"/approve", `{"code_hash":"velho"}`); code != 409 || !strings.Contains(out["error"].(string), "o Claude mudou a leitura") {
			t.Errorf("%d %v", code, out)
		}
	})
	if code, out = do(t, ts, "POST", path+"/approve", `{"code_hash":"`+hash+`"}`); code != 200 || out["state"] != "aguardando" || out["approved_version"] != 1.0 {
		t.Fatalf("conferir: %d %v", code, out)
	}
	if code, out = do(t, ts, "GET", "/api/email-alerts/code", ""); code != 200 || out["version"] != 1.0 || !strings.Contains(out["source"].(string), "https://hub.example.com") || !strings.Contains(out["manifest"].(string), "gmail.modify") {
		t.Errorf("código: %d", code)
	}
	if code, out = do(t, ts, "PATCH", path, `{"paused":true,"archive":false,"name":"Vagas do LinkedIn"}`); code != 200 || out["state"] != "pausado" || out["archive"] != false || out["name"] != "Vagas do LinkedIn" {
		t.Errorf("mudar: %d %v", code, out)
	}
	if code, _ = do(t, ts, "PATCH", path, `{"name":" "}`); code != 422 {
		t.Errorf("nome vazio: %d", code)
	}
	if code, out = do(t, ts, "GET", "/api/email-alerts", ""); num(out["code"], "latest") != 1 || len(out["alerts"].([]any)) != 1 {
		t.Errorf("lista: %d %v", code, out)
	}
	if code, _ = do(t, ts, "DELETE", path, ""); code != 204 {
		t.Errorf("apagar: %d", code)
	}
	for _, c := range [][2]string{{"GET", path}, {"PATCH", path}, {"DELETE", path}, {"POST", path + "/approve"}} {
		if code, _ = do(t, ts, c[0], c[1], `{}`); code != 404 {
			t.Errorf("%s depois de apagado: %d", c[0], code)
		}
	}
}

// num lê um número dentro de um objeto da resposta.
func num(v any, key string) float64 {
	m, _ := v.(map[string]any)
	n, _ := m[key].(float64)
	return n
}

// Sem endereço público, não há o que colar no Google.
func TestCodigoSemEndereco(t *testing.T) {
	d, _ := db.Open(":memory:")
	t.Cleanup(func() { d.Close() })
	ts := httptest.NewServer(httpserver.New(httpserver.Options{APIToken: "t", OwnerID: "dono",
		API: New(store.New(d), nil, nil, emailalerts.NewScript("")), Static: fstest.MapFS{"index.html": {Data: []byte("x")}}}))
	t.Cleanup(ts.Close)
	if code, out := do(t, ts, "GET", "/api/email-alerts/code", ""); code != 409 || out["error"] != "O hub ainda não tem um endereço na internet." {
		t.Errorf("%d %v", code, out)
	}
}

// alertaLido deixa um alerta conferido, com a versão 1 do código.
func alertaLido(t *testing.T, st *store.Store, owner, name, sender string) string {
	t.Helper()
	repo := st.ForOwner(owner)
	id, err := repo.SaveEmailAlert(t.Context(), store.EmailAlertInput{Name: name, Senders: []string{sender},
		Code: "function ler(email) { return null }", Sample: []byte(`{"emails":1,"jobs":[]}`)})
	if err != nil {
		t.Fatal(err)
	}
	a, err := repo.GetEmailAlert(t.Context(), id, store.AlertKeyNone)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repo.ApproveEmailAlert(t.Context(), id, a.CodeHash(), emailalerts.NewScript("https://hub.example.com").Build); err != nil {
		t.Fatal(err)
	}
	return id
}

// entregar faz o que o código do Google faz, pela rota de verdade.
func entregar(t *testing.T, st *store.Store, body string) {
	t.Helper()
	r := httptest.NewRequest("POST", "/messages", strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	emailalerts.NewIngest(st).ServeHTTP(w, r.WithContext(auth.WithPrincipal(r.Context(), auth.Principal{Owner: "dono"})))
	if w.Code != 200 {
		t.Fatalf("entregar: %d %s", w.Code, w.Body)
	}
}

// keys são os nomes dos campos de um objeto da resposta.
func keys(v any) string {
	m, _ := v.(map[string]any)
	return strings.Join(slices.Sorted(maps.Keys(m)), ",")
}

func TestUltimosEmailsDoAlerta(t *testing.T) {
	ts, st := srv(t, "dono")
	id := alertaLido(t, st, "dono", "LinkedIn", "vagas@example.com")
	path := "/api/email-alerts/" + id
	msg := func(mid, hour, outcome, rest string) {
		entregar(t, st, `{"version":1,"alert_id":"`+id+`","message_id":"`+mid+`","received_at":"2027-01-02T`+hour+`:00:00Z","outcome":"`+outcome+`"`+rest+`}`)
	}
	msg("m1", "08", "nao_leu", `,"error":"texto do leitor"`)
	code, out := do(t, ts, "GET", path, "")
	if code != 200 || out["last_good"] != nil || keys(out["last_message"]) != "archived,jobs,outcome,received_at,search_id" {
		t.Fatalf("sem nenhum com vagas: %d %v", code, out)
	}
	msg("m2", "09", "com_vagas", `,"jobs":[{"title":"Desenvolvedora Júnior","company":"Empresa Aurora","url":"https://example.com/vagas/101","location":"São Paulo","work_mode":"remoto"}]`)
	_, out = do(t, ts, "GET", path, "")
	jobs, _ := out["last_message"].(map[string]any)["jobs"].([]any)
	if out["last_good"] != nil || len(jobs) != 1 || keys(jobs[0]) != "company,location,outcome,reason,title,url,work_mode" || jobs[0].(map[string]any)["work_mode"] != "remoto" {
		t.Fatalf("com vagas: %v", out)
	}
	msg("m3", "10", "nao_leu", `,"error":"texto do leitor"`)
	_, out = do(t, ts, "GET", path, "")
	if b, _ := json.Marshal(out); strings.Contains(string(b), "texto do leitor") {
		t.Errorf("o erro do leitor foi para a tela: %s", b)
	}
	good, _ := out["last_good"].(map[string]any)
	if good["outcome"] != "com_vagas" || out["last_message"].(map[string]any)["outcome"] != "nao_leu" {
		t.Errorf("última boa: %v", out)
	}
	if want := "approved_at,approved_version,archive,code,code_hash,created_at,failed,id,last_good,last_jobs_at,last_message,last_message_at,last_read,name,new_7d,paused_at,read_7d,sample,senders,since,state"; keys(out) != want {
		t.Errorf("campos: %s", keys(out))
	}

	// a vaga leva o nome do alerta nas duas rotas de Novas
	code, out = do(t, ts, "GET", "/api/collected", "")
	list, _ := out["items"].([]any)
	if code != 200 || len(list) != 1 || list[0].(map[string]any)["alert_name"] != "LinkedIn" {
		t.Fatalf("novas: %d %v", code, out)
	}
	if code, out = do(t, ts, "GET", "/api/collected/"+list[0].(map[string]any)["id"].(string), ""); code != 200 || out["alert_name"] != "LinkedIn" {
		t.Errorf("uma vaga: %d %v", code, out)
	}
}

func TestCodigoInstalado(t *testing.T) {
	ts, st := srv(t, "dono")
	alertaLido(t, st, "dono", "Aurora", "a@example.com")
	alertaLido(t, st, "dono", "Vila Norte", "b@example.com")
	if _, err := st.ForOwner("dono").StartEmailRun(t.Context(), 1); err != nil {
		t.Fatal(err)
	}
	_, out := do(t, ts, "GET", "/api/email-alerts", "")
	c, _ := out["code"].(map[string]any)
	adds, _ := json.Marshal(c["adds"])
	if c["latest"] != 2.0 || c["installed"] != 1.0 || c["installed_at"] == "" || c["last_run_at"] == "" || string(adds) != `["Vila Norte"]` {
		t.Errorf("%v", c)
	}
}

func TestAlertasDeOutroDono(t *testing.T) {
	ts, st := srv(t, "dono")
	id := alertaLido(t, st, "outro", "Alheio", "vagas@example.com")
	path := "/api/email-alerts/" + id
	for _, c := range [][2]string{{"GET", path}, {"PATCH", path}, {"DELETE", path}, {"POST", path + "/approve"}, {"GET", "/api/email-alerts/code"}} {
		if code, _ := do(t, ts, c[0], c[1], `{}`); code != 404 {
			t.Errorf("%s %s: %d", c[0], c[1], code)
		}
	}
	_, out := do(t, ts, "GET", "/api/email-alerts", "")
	if len(out["alerts"].([]any)) != 0 || num(out["code"], "latest") != 0 {
		t.Errorf("%v", out)
	}
}

// Só a sessão da interface chega nestas rotas, e criar a chave pede MFA recente.
func TestChaveDosAlertasPeloNavegador(t *testing.T) {
	e := authSetup(t)
	e.st.SetClock(func() time.Time { return time.Now().Add(-11 * time.Minute) })
	old := e.login(t)
	e.st.SetClock(time.Now)
	if code, out := e.req(t, old, "POST", "/api/email-alerts/key", ""); code != 403 || out["code"] != "mfa_recente" {
		t.Fatalf("sem MFA recente: %d %v", code, out)
	}
	ses := e.login(t)
	req, _ := http.NewRequest("POST", e.ts.URL+"/api/email-alerts/key", nil)
	req.Header.Set("Authorization", "Bearer "+ses)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var out map[string]any
	json.NewDecoder(resp.Body).Decode(&out)
	secret, _ := out["secret"].(string)
	if resp.StatusCode != 201 || resp.Header.Get("Cache-Control") != "no-store" || keys(out) != "expires_at,secret" || !strings.HasPrefix(secret, "hub_") {
		t.Fatalf("criar: %d %s", resp.StatusCode, keys(out))
	}
	_, all, err := e.st.ForOwner("dono").CreateAPIToken(t.Context(), "claude", auth.AllScopes, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	for _, tok := range []string{secret, all} {
		for _, c := range [][2]string{{"GET", ""}, {"GET", "/code"}, {"GET", "/x"}, {"POST", "/key"}, {"POST", "/x/approve"}, {"PATCH", "/x"}, {"DELETE", "/x"}} {
			if code, _ := e.req(t, tok, c[0], "/api/email-alerts"+c[1], `{}`); code != 401 {
				t.Errorf("%s %s com token: %d", c[0], c[1], code)
			}
		}
	}
}
