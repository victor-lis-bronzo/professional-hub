package mcpserver

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/victor-lis-bronzo/professional-hub/internal/auth"
)

func perfilItem(ref, cat, titulo, texto, prova, vis string) map[string]any {
	return map[string]any{"ref": ref, "categoria": cat, "titulo": titulo, "texto": texto, "prova": prova, "origem": "exemplo.md",
		"situacao": "confirmado", "visibilidade": vis}
}

func list(out map[string]any, key string) []map[string]any {
	var l []map[string]any
	b, _ := json.Marshal(out[key])
	json.Unmarshal(b, &l)
	return l
}

func TestImportarLerEResponderDuvidasDoPerfil(t *testing.T) {
	e := setup(t)
	vazio := e.mustCall(t, "ler_perfil", nil)
	if len(list(vazio, "categorias")) != 10 || !strings.Contains(str(vazio, "aviso"), "vazio") {
		t.Fatalf("perfil vazio = %v", vazio)
	}
	for _, need := range []string{"notas fiscais", "ANTES de enviar", "importacao_id", "ref estável", "Nunca responda por ele", "lugar privado"} {
		if !strings.Contains(str(vazio, "como_usar"), need) {
			t.Errorf("como_usar sem %q", need)
		}
	}
	out := e.mustCall(t, "salvar_no_perfil", map[string]any{"importacao": "Dossiê", "itens": []any{
		perfilItem("p1", "projetos", "Leitor de notas", "Feito em Go", "github.com/exemplo", "publico"),
		perfilItem("p2", "pontos-de-vista", "Sobre reuniões", "Prefiro texto", "", "interno"),
		perfilItem("r1", "regras", "Salário", "Nunca publicar", "", "interno"),
		perfilItem("n1", "numeros", "Vendas", "Cresceram 40%", "", "publico"),
	}})
	if fmt.Sprint(out["resumo"]) != "map[criado:3 duvida:1]" || str(out, "importacao_id") == "" {
		t.Fatalf("salvar = %v", out)
	}
	imp := str(out, "importacao_id")
	out = e.mustCall(t, "salvar_no_perfil", map[string]any{"importacao_id": imp, "itens": []any{perfilItem("p3", "habilidades", "Go", "", "", "curriculo")}})
	if str(out, "importacao_id") != imp {
		t.Errorf("o segundo lote mudou de importação: %v", out)
	}

	tudo := e.mustCall(t, "ler_perfil", nil)
	if len(list(tudo, "itens")) != 3 || len(list(tudo, "regras_de_publicacao")) != 1 || len(list(tudo, "duvidas")) != 1 {
		t.Fatalf("perfil = %v", tudo)
	}
	cv := e.mustCall(t, "ler_perfil", map[string]any{"para_curriculo": true})
	for _, i := range list(cv, "itens") {
		if i["visibilidade"] == "interno" {
			t.Errorf("item interno no currículo: %v", i)
		}
	}
	if len(list(cv, "itens")) != 2 || len(list(cv, "regras_de_publicacao")) != 1 {
		t.Errorf("para currículo = %v", cv)
	}
	if so := e.mustCall(t, "ler_perfil", map[string]any{"categoria": "Regras de publicação"}); len(list(so, "itens")) != 1 {
		t.Errorf("só as regras = %v", so)
	}
	if _, msg := e.call(t, "ler_perfil", map[string]any{"categoria": "inexistente"}); !strings.Contains(msg, "pontos-de-vista") {
		t.Errorf("categoria inexistente: %q", msg)
	}

	d := list(tudo, "duvidas")[0]
	if _, msg := e.call(t, "responder_duvida_do_perfil", map[string]any{"id": d["id"], "aceita": nil}); msg == "" {
		t.Error("aceitou dúvida sem resposta")
	}
	e.mustCall(t, "responder_duvida_do_perfil", map[string]any{"id": d["id"], "aceita": true})
	if n := list(e.mustCall(t, "ler_perfil", map[string]any{"categoria": "numeros"}), "itens"); len(n) != 1 {
		t.Errorf("número aceito = %v", n)
	}

	id := list(cv, "itens")[0]["id"]
	e.mustCall(t, "descartar_item_do_perfil", map[string]any{"id": id})
	if _, msg := e.call(t, "descartar_item_do_perfil", map[string]any{"id": id}); !strings.Contains(msg, "não encontrado") {
		t.Errorf("descartar de novo: %q", msg)
	}
	tr, _ := e.st.ForOwner("dono-1").ListTrash(ctx)
	if len(tr) != 1 {
		t.Errorf("lixeira = %v", tr)
	}
}

// REQ-008: exportar, levar embora e importar de volta não perde nem repete nada.
func TestPerfilVaiEVoltaSemDiferenca(t *testing.T) {
	a, b := setup(t), setup(t)
	texto := strings.Repeat("Texto com acentuação, **Markdown** e\n\n- lista\n", 200) // ~9.000 caracteres por item
	for lote := 0; lote < 2; lote++ {
		var itens []any
		for i := 0; i < 10; i++ {
			itens = append(itens, perfilItem(fmt.Sprintf("x/%d-%d", lote, i), "projetos", fmt.Sprintf("Projeto %c%c", 'A'+lote, 'A'+i), texto, "repositório", "publico"))
		}
		a.mustCall(t, "salvar_no_perfil", map[string]any{"itens": itens})
	}
	a.mustCall(t, "salvar_no_perfil", map[string]any{"itens": []any{perfilItem("r", "regras", "Regra", "Não publicar", "", "interno")}})

	export := func(e *env) (all []map[string]any, pages int) {
		args := map[string]any{}
		for {
			out := e.mustCall(t, "ler_perfil", args)
			pages++
			all = append(all, list(out, "regras_de_publicacao")...)
			all = append(all, list(out, "itens")...)
			next := str(out, "mais_itens_depois_de")
			if next == "" {
				return
			}
			args["depois_de"] = next
		}
	}
	itens, pages := export(a)
	if len(itens) != 21 || pages < 5 {
		t.Fatalf("%d itens em %d páginas", len(itens), pages)
	}
	envio := make([]any, len(itens))
	for i, x := range itens {
		envio[i] = x // com id e escrito_por, como vieram
	}
	if out := b.mustCall(t, "salvar_no_perfil", map[string]any{"itens": envio}); fmt.Sprint(out["resumo"]) != "map[criado:21]" {
		t.Errorf("importar em outro hub = %v", out["resumo"])
	}
	if out := a.mustCall(t, "salvar_no_perfil", map[string]any{"itens": envio}); fmt.Sprint(out["resumo"]) != "map[igual:21]" {
		t.Errorf("importar de volta = %v", out["resumo"])
	}
	volta, _ := export(b)
	for _, x := range itens {
		delete(x, "id")
		delete(x, "escrito_por")
	}
	for _, x := range volta {
		delete(x, "id")
		delete(x, "escrito_por")
	}
	if !reflect.DeepEqual(itens, volta) {
		t.Error("o perfil mudou na ida e volta")
	}
}

func TestPerfilExigeEscopoProprio(t *testing.T) {
	next := func(context.Context, string, mcp.Request) (mcp.Result, error) { return &mcp.CallToolResult{}, nil }
	call := func(tool string, scopes ...string) bool {
		c := auth.WithPrincipal(ctx, auth.Principal{Owner: "dono-1", Scopes: scopes})
		res, err := requireScope(next)(c, "tools/call", &mcp.CallToolRequest{Params: &mcp.CallToolParamsRaw{Name: tool}})
		if err != nil {
			t.Fatal(err)
		}
		return !res.(*mcp.CallToolResult).IsError
	}
	antigos := []string{auth.ScopeVagasRead, auth.ScopeVagasWrite, auth.ScopeCandRead, auth.ScopeCandWrite}
	if call("ler_perfil", antigos...) || call("salvar_no_perfil", auth.ScopePerfilRead) {
		t.Error("perfil liberado sem o escopo dele")
	}
	if !call("ler_perfil", auth.ScopePerfilRead) || !call("salvar_no_perfil", auth.ScopePerfilWrite) {
		t.Error("o escopo do perfil não libera as ferramentas")
	}
}

// BR-027: nada interno ou sem prova chega a quem monta currículo, nem por dúvida.
func TestDuvidasForaDoCurriculoEResumidas(t *testing.T) {
	e := setup(t)
	longo := strings.Repeat("a", 5000)
	e.mustCall(t, "salvar_no_perfil", map[string]any{"itens": []any{perfilItem("s", "projetos", "Segredo", "SEGREDO "+longo, "", "interno")}})
	e.mustCall(t, "salvar_no_perfil", map[string]any{"itens": []any{perfilItem("s", "projetos", "Segredo", "SEGREDO "+longo, "", "publico")}})
	e.mustCall(t, "salvar_no_perfil", map[string]any{"itens": []any{perfilItem("n", "numeros", "Ganho", "SEGREDO economizou 99%", "", "interno")}})
	cv := e.mustCall(t, "ler_perfil", map[string]any{"para_curriculo": true})
	if b, _ := json.Marshal(cv["itens"]); strings.Contains(string(b)+fmt.Sprint(cv["duvidas"]), "SEGREDO") || fmt.Sprint(cv["duvidas_pendentes"]) != "2" {
		t.Errorf("currículo = %v", cv)
	}
	tudo := e.mustCall(t, "ler_perfil", nil)
	d := list(tudo, "duvidas")
	if len(d) != 2 {
		t.Fatalf("dúvidas = %v", d)
	}
	if _, msg := e.call(t, "ler_perfil", map[string]any{"duvida": d[0]["id"], "para_curriculo": true}); msg == "" {
		t.Error("leu dúvida ao montar currículo")
	}
	if so := e.mustCall(t, "ler_perfil", map[string]any{"duvida": d[0]["id"]}); so["duvida"] == nil {
		t.Errorf("dúvida por id = %v", so)
	}
}
