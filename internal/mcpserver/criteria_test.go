package mcpserver

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/victor-lis-bronzo/professional-hub/internal/auth"
	"github.com/victor-lis-bronzo/professional-hub/internal/store"
)

func TestAgenteEditaCriterioComMotivoESemApagarOResto(t *testing.T) {
	e := setup(t)
	if _, msg := e.call(t, "salvar_criterio", map[string]any{"name": "x", "description": "y", "motivo": " "}); !strings.Contains(msg, "motivo") {
		t.Errorf("sem motivo: %q", msg)
	}
	out := e.mustCall(t, "salvar_criterio", map[string]any{"name": "Empresa boa", "description": "respeita o horário", "min_hours": 6, "min_benefits": 7, "motivo": "pediu um critério de empresa"})
	id := str(out, "criterio", "id")
	if out["criterio"].(map[string]any)["active"] != false {
		t.Errorf("critério novo começa oculto: %v", out)
	}
	out = e.mustCall(t, "salvar_criterio", map[string]any{"id": id, "min_hours": 7, "active": true, "motivo": "quer mais rigor com horário"})
	c := out["criterio"].(map[string]any)
	m := c["minimums"].(map[string]any)
	if m["hours"] != 7.0 || m["benefits"] != 7.0 || m["reputation"] != nil || c["active"] != true || c["description"] != "respeita o horário" {
		t.Errorf("edição parcial = %v", c)
	}
	// params é mesclado, e condição da vaga não se mistura com nota mínima
	vagaID := str(e.mustCall(t, "salvar_criterio", map[string]any{"name": "Vaga", "description": "CLT", "params": map[string]any{"nivel": "junior", "remoto": true}, "motivo": "pediu"}), "criterio", "id")
	p := e.mustCall(t, "salvar_criterio", map[string]any{"id": vagaID, "params": map[string]any{"nivel": "pleno"}, "motivo": "pediu"})["criterio"].(map[string]any)["params"].(map[string]any)
	if p["nivel"] != "pleno" || p["remoto"] != true {
		t.Errorf("params = %v", p)
	}
	if _, msg := e.call(t, "salvar_criterio", map[string]any{"id": vagaID, "min_hours": 7, "motivo": "quer horário 7"}); !strings.Contains(msg, "critérios separados") {
		t.Errorf("critério misto: %q", msg)
	}
	// a ferramenta avisa os limites que o hub não consegue conferir sozinho
	tools, err := e.session.ListTools(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, tool := range tools.Tools {
		if tool.Name == "salvar_criterio" && (!strings.Contains(tool.Description, "em params ou na descrição") || !strings.Contains(tool.Description, "não consegue tirar uma nota mínima")) {
			t.Errorf("descrição da ferramenta: %s", tool.Description)
		}
	}
	h, _ := e.st.ForOwner("dono-1").CriteriaHistory(ctx, id)
	if len(h) != 2 || h[0].Actor != store.ActorAgent || h[0].Reason != "quer mais rigor com horário" {
		t.Errorf("histórico = %+v", h)
	}
	if out = e.mustCall(t, "ler_criterio_ativo", nil); !strings.Contains(str(out, "como_decidir"), "Não há média") {
		t.Errorf("ler_criterio_ativo sem a regra: %v", out)
	}
	if cs := e.mustCall(t, "consultar_criterios", nil)["criterios"].([]any); len(cs) != 2 {
		t.Errorf("critérios = %v", cs)
	}

	// reputação 9 não salva horário 3
	vaga := map[string]any{"title": "Dev Júnior", "url": "https://vagas.example.com/1", "company_name": "Mirante Global", "hours_score": 3, "hours_note": "queixas de mensagem à noite",
		"benefits_score": 9, "benefits_note": "saúde e VR", "quality_score": 9, "quality_note": "boa em duas fontes"}
	if _, msg := e.call(t, "registrar_vaga", vaga); !strings.Contains(msg, "horário 3, mínimo 7") {
		t.Errorf("abaixo do mínimo: %q", msg)
	}
	delete(vaga, "hours_score")
	job := e.mustCall(t, "registrar_vaga", vaga)["job"].(map[string]any)
	if str(job, "fit", "group") != store.GroupConfirm {
		t.Errorf("sem dado de horário: %v", job["fit"])
	}
}

// BR-035: mudar critério exige uma permissão própria, que nunca vem de brinde.
func TestCriteriosExigemEscopoProprio(t *testing.T) {
	if slices.Contains(auth.DefaultScopes, auth.ScopeCritWrite) || len(auth.DefaultScopes) != len(auth.AllScopes)-1 {
		t.Errorf("escopos padrão = %v", auth.DefaultScopes)
	}
	next := func(context.Context, string, mcp.Request) (mcp.Result, error) { return &mcp.CallToolResult{}, nil }
	for _, tool := range []string{"salvar_criterio", "consultar_criterios"} {
		for _, c := range []struct {
			scopes []string
			ok     bool
		}{{auth.DefaultScopes, false}, {[]string{auth.ScopeCritWrite}, true}} {
			res, err := requireScope(next)(auth.WithPrincipal(ctx, auth.Principal{Owner: "dono-1", Scopes: c.scopes}), "tools/call",
				&mcp.CallToolRequest{Params: &mcp.CallToolParamsRaw{Name: tool}})
			if err != nil || res.(*mcp.CallToolResult).IsError == c.ok {
				t.Errorf("%s com %v: liberado = %v, %v", tool, c.scopes, !c.ok, err)
			}
		}
	}
}
