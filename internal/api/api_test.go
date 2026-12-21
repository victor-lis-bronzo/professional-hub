package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/victor-lis-bronzo/professional-hub/internal/db"
	"github.com/victor-lis-bronzo/professional-hub/internal/httpserver"
	"github.com/victor-lis-bronzo/professional-hub/internal/store"
)

func srv(t *testing.T, owner string) (*httptest.Server, *store.Store) {
	t.Helper()
	d, _ := db.Open(":memory:")
	t.Cleanup(func() { d.Close() })
	st := store.New(d)
	ts := httptest.NewServer(httpserver.New(httpserver.Options{APIToken: "t", OwnerID: owner, API: New(st),
		Static: fstest.MapFS{"index.html": {Data: []byte("x")}}}))
	t.Cleanup(ts.Close)
	return ts, st
}

func do(t *testing.T, ts *httptest.Server, method, path, body string) (int, map[string]any) {
	t.Helper()
	req, _ := http.NewRequest(method, ts.URL+path, strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer t")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var out map[string]any
	json.NewDecoder(resp.Body).Decode(&out)
	return resp.StatusCode, out
}

func TestCriterioCadastroEdicaoAtivacaoEHistorico(t *testing.T) {
	ts, st := srv(t, "dono")
	code, c1 := do(t, ts, "POST", "/api/criteria", `{"name":"Fase 1","description":"CLT, remoto, júnior","params":{"contrato":"CLT","remoto":true,"nivel":"junior","stack":["Go"]},"activate":true}`)
	if code != 201 || c1["active"] != true {
		t.Fatalf("criar: %d %v", code, c1)
	}
	id := c1["id"].(string)
	// REQ-003: mudar o critério ativo vale para a próxima leitura (a mesma que o MCP faz)
	if code, _ = do(t, ts, "PUT", "/api/criteria/"+id, `{"name":"Fase 1","description":"CLT, remoto, pleno","params":{"nivel":"pleno"}}`); code != 200 {
		t.Fatalf("editar: %d", code)
	}
	act, err := st.ForOwner("dono").ActiveCriteria(t.Context())
	if err != nil || !strings.Contains(act.Description, "pleno") {
		t.Errorf("critério ativo = %+v %v", act, err)
	}
	// segundo critério ativado desativa o primeiro
	_, c2 := do(t, ts, "POST", "/api/criteria", `{"name":"Fase 2","description":"PJ"}`)
	if code, _ = do(t, ts, "POST", "/api/criteria/"+c2["id"].(string)+"/activate", ``); code != 200 {
		t.Fatalf("ativar: %d", code)
	}
	_, list := do(t, ts, "GET", "/api/criteria", "")
	active := 0
	for _, c := range list["criteria"].([]any) {
		if c.(map[string]any)["active"] == true {
			active++
		}
	}
	if active != 1 {
		t.Errorf("ativos = %d", active)
	}
	_, h := do(t, ts, "GET", "/api/criteria/"+id+"/history", "")
	var actions []string
	for _, e := range h["history"].([]any) {
		actions = append(actions, e.(map[string]any)["action"].(string))
	}
	if strings.Join(actions, ",") != "editado,ativado,criado" && strings.Join(actions, ",") != "editado,criado,ativado" {
		t.Errorf("histórico = %v", actions)
	}
}

func TestErrosEIsolamento(t *testing.T) {
	ts, st := srv(t, "alice")
	if code, out := do(t, ts, "POST", "/api/criteria", `{"name":"x","description":" "}`); code != 422 || out["error"] == nil {
		t.Errorf("inválido: %d %v", code, out)
	}
	if code, _ := do(t, ts, "POST", "/api/criteria", `não é json`); code != 400 {
		t.Errorf("json ruim: %d", code)
	}
	if code, _ := do(t, ts, "POST", "/api/criteria/nao-existe/activate", ``); code != 404 {
		t.Errorf("inexistente: %d", code)
	}
	// critério de outro dono é invisível
	other, _ := st.ForOwner("bob").SaveCriteria(t.Context(), store.CriteriaInput{Name: "b", Description: "b"})
	if code, _ := do(t, ts, "PUT", "/api/criteria/"+other.ID, `{"name":"x","description":"y"}`); code != 404 {
		t.Errorf("alheio: %d", code)
	}
	if code, _ := do(t, ts, "GET", "/api/criteria/"+other.ID+"/history", ""); code != 404 {
		t.Errorf("histórico alheio: %d", code)
	}
	_, list := do(t, ts, "GET", "/api/criteria", "")
	if len(list["criteria"].([]any)) != 0 {
		t.Error("alice vê critério do bob")
	}
	// sem token
	resp, _ := http.Get(ts.URL + "/api/criteria")
	if resp.StatusCode != 401 {
		t.Errorf("sem token: %d", resp.StatusCode)
	}
}

func TestRevisaoDeVagas(t *testing.T) {
	ts, st := srv(t, "dono")
	r := st.ForOwner("dono")
	a, _ := r.CreateJob(t.Context(), store.JobInput{Title: "Dev", URL: "https://careers.exemplo.com/v/1", CompanyName: "Exemplo",
		ResearchLinks: []store.LinkInput{{Label: "Glassdoor", URL: "https://glassdoor.com.br/exemplo"}}})
	b, _ := r.CreateJob(t.Context(), store.JobInput{Title: "Dev", URL: "https://careers.exemplo.com/v/1", CompanyName: "Exemplo"})
	id := a.Job.ID

	_, list := do(t, ts, "GET", "/api/jobs?status=para_revisar", "")
	if len(list["jobs"].([]any)) != 2 {
		t.Fatalf("lista: %v", list)
	}
	_, det := do(t, ts, "GET", "/api/jobs/"+id, "")
	if len(det["duplicates"].([]any)) != 1 || det["duplicates"].([]any)[0].(map[string]any)["id"] != b.Job.ID {
		t.Errorf("duplicata não sinalizada: %v", det["duplicates"])
	}
	if len(det["company"].(map[string]any)["links"].([]any)) != 1 {
		t.Error("detalhe sem a pesquisa da empresa")
	}

	// fila de descartes sugeridos pelo agente: confirmar e recusar
	r.SuggestDiscard(t.Context(), id, "exige presença no escritório")
	r.SuggestDiscard(t.Context(), b.Job.ID, "salário baixo")
	_, q := do(t, ts, "GET", "/api/jobs?suggested_discard=1", "")
	if len(q["jobs"].([]any)) != 2 {
		t.Fatalf("fila: %v", q)
	}
	if code, j := do(t, ts, "POST", "/api/jobs/"+id+"/discard/confirm", ""); code != 200 || j["status"] != "descartada" {
		t.Errorf("confirmar: %d %v", code, j)
	}
	if code, j := do(t, ts, "POST", "/api/jobs/"+b.Job.ID+"/discard/reject", ""); code != 200 || j["status"] != "para_revisar" {
		t.Errorf("recusar: %d %v", code, j)
	}
	_, q = do(t, ts, "GET", "/api/jobs?suggested_discard=1", "")
	if len(q["jobs"].([]any)) != 0 {
		t.Error("fila deveria esvaziar")
	}

	// aprovar, descartar com motivo, restaurar
	if code, j := do(t, ts, "POST", "/api/jobs/"+b.Job.ID+"/approve", ""); code != 200 || j["status"] != "aprovada" {
		t.Errorf("aprovar: %d %v", code, j)
	}
	if code, j := do(t, ts, "POST", "/api/jobs/"+b.Job.ID+"/discard", `{"reason":"não gostei"}`); code != 200 || j["discard_reason"] != "não gostei" {
		t.Errorf("descartar: %d %v", code, j)
	}
	if code, _ := do(t, ts, "POST", "/api/jobs/"+b.Job.ID+"/approve", ""); code != 422 {
		t.Errorf("transição inválida: %d", code)
	}
	if code, _ := do(t, ts, "POST", "/api/jobs/"+b.Job.ID+"/restore", ""); code != 200 {
		t.Errorf("restaurar: %d", code)
	}

	// apagar: some de vez; vaga com candidatura não
	if code, _ := do(t, ts, "DELETE", "/api/jobs/"+b.Job.ID, ""); code != 204 {
		t.Errorf("apagar: %d", code)
	}
	if code, _ := do(t, ts, "GET", "/api/jobs/"+b.Job.ID, ""); code != 404 {
		t.Errorf("depois de apagar: %d", code)
	}
	r.CreateApplication(t.Context(), store.ApplicationInput{JobID: id, CVData: json.RawMessage(`{"name":"A","email":"a@b.co","experience":[{"role":"x"}]}`), TemplateVersion: "v1", CompilerVersion: "c"})
	if code, out := do(t, ts, "DELETE", "/api/jobs/"+id, ""); code != 422 || !strings.Contains(out["error"].(string), "candidatura") {
		t.Errorf("apagar com candidatura: %d %v", code, out)
	}
	// outro dono não alcança
	if code, _ := do(t, ts, "DELETE", "/api/jobs/nao-existe", ""); code != 404 {
		t.Errorf("inexistente: %d", code)
	}
}
