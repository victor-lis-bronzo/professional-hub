package api

import (
	"context"
	"strings"
	"testing"

	"github.com/victor-lis-bronzo/professional-hub/internal/store"
)

func TestPerfilPelaAPI(t *testing.T) {
	ts, st := srv(t, "dono")
	code, pf := do(t, ts, "GET", "/api/profile", "")
	cats, _ := pf["categories"].([]any)
	if code != 200 || len(cats) != 10 || pf["items"] == nil || pf["questions"] == nil || pf["imports"] == nil {
		t.Fatalf("perfil vazio: %d %v", code, pf)
	}
	cat := cats[3].(map[string]any)["id"].(string)
	code, it := do(t, ts, "POST", "/api/profile/items", `{"category_id":"`+cat+`","title":"Leitor","body":"x"}`)
	if code != 201 || it["origin"] != "usuario" {
		t.Fatalf("criar: %d %v", code, it)
	}
	id := it["id"].(string)
	if code, it = do(t, ts, "PATCH", "/api/profile/items/"+id, `{"visibility":"publico"}`); code != 200 || it["visibility"] != "publico" || it["body"] != "x" {
		t.Errorf("editar: %d %v", code, it)
	}
	if code, _ = do(t, ts, "PATCH", "/api/profile/items/"+id, `{"visibility":"todos"}`); code != 422 {
		t.Errorf("visibilidade inválida: %d", code)
	}
	if code, h := do(t, ts, "GET", "/api/profile/items/"+id+"/history", ""); code != 200 || len(h["history"].([]any)) != 2 {
		t.Errorf("histórico: %d %v", code, h)
	}
	if code, ex := do(t, ts, "GET", "/api/profile/export", ""); code != 200 || !strings.Contains(ex["text"].(string), "### Leitor") {
		t.Errorf("exportar: %d %v", code, ex)
	}
	if code, _ = do(t, ts, "DELETE", "/api/profile/items/"+id, ""); code != 200 {
		t.Errorf("lixeira: %d", code)
	}
	if code, _ = do(t, ts, "POST", "/api/trash/perfil/"+id+"/restore", ""); code != 200 && code != 204 {
		t.Errorf("restaurar: %d", code)
	}

	code, c := do(t, ts, "POST", "/api/profile/categories", `{"name":"Voluntariado"}`)
	if code != 201 {
		t.Fatalf("categoria: %d %v", code, c)
	}
	cid := c["id"].(string)
	if code, c = do(t, ts, "PATCH", "/api/profile/categories/"+cid, `{"hidden":true}`); code != 200 || c["hidden"] != true || c["name"] != "Voluntariado" {
		t.Errorf("esconder: %d %v", code, c)
	}
	if code, _ = do(t, ts, "DELETE", "/api/profile/categories/"+cid, ""); code != 204 {
		t.Errorf("apagar categoria: %d", code)
	}

	title, body := "Vendas", "50 por mês"
	imp, res, err := st.ForOwner("dono").SaveProfileItems(context.Background(), "", "Dossiê", []store.ProfileAgentItem{
		{Category: "numeros", Fields: store.ProfileItemEdit{Title: &title, Body: &body}}, {Category: "projetos", Fields: store.ProfileItemEdit{Title: &title}}})
	if err != nil {
		t.Fatal(err)
	}
	q := "/api/profile/questions/" + res[0].QuestionID + "/answer"
	if code, _ = do(t, ts, "POST", q, `{}`); code != 400 {
		t.Errorf("responder sem resposta: %d", code)
	}
	if code, _ = do(t, ts, "POST", q, `{"accept":true}`); code != 200 {
		t.Errorf("responder: %d", code)
	}
	if code, _ = do(t, ts, "POST", q, `{"accept":true}`); code != 404 {
		t.Errorf("responder de novo: %d", code)
	}
	if code, u := do(t, ts, "POST", "/api/profile/imports/"+imp.ID+"/undo", ""); code != 200 || u["removed"] != float64(1) {
		t.Errorf("desfazer: %d %v", code, u)
	}
}
