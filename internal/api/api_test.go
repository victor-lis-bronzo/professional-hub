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
