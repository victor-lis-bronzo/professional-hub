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

func fitPoint(t *testing.T, job map[string]any, key string) map[string]any {
	t.Helper()
	fit, _ := job["fit"].(map[string]any)
	points, _ := fit["points"].([]any)
	for _, p := range points {
		pm, _ := p.(map[string]any)
		if pm["key"] == key {
			return pm
		}
	}
	t.Fatalf("ponto %q não encontrado em fit.points: %v", key, fit)
	return nil
}

func TestConsultarEmpresa(t *testing.T) {
	e := setup(t)
	r := e.st.ForOwner("dono-1")
	tr := true
	big, err := r.SaveCriteria(ctx, store.CriteriaInput{Name: "Grande", Description: "d", Role: store.RoleSize, ShowsFirst: &tr, Activate: true})
	if err != nil {
		t.Fatal(err)
	}

	reg := e.mustCall(t, "registrar_vaga", map[string]any{
		"title":          "Dev Go",
		"url":            "https://vagas.example.com/aurora/1",
		"company_name":   "Empresa Aurora",
		"hours_score":    8,
		"hours_note":     "respeito ao horário",
		"hours_scope":    store.ScopeTI,
		"benefits_score": 7,
		"benefits_note":  "plano de saúde e VR",
		"benefits_scope": store.ScopeGeneral,
		"quality_score":  9,
		"quality_note":   "boa reputação",
		"quality_scope":  store.ScopeGeneral,
	})
	companyID := str(reg, "company", "id")
	jobID := str(reg, "job", "id")

	e.mustCall(t, "avaliar_empresa", map[string]any{
		"company_id":   companyID,
		"company_size": big.ID,
	})
	e.mustCall(t, "registrar_candidatura", e.comOrigens(t, map[string]any{
		"job_id":    jobID,
		"curriculo": curriculo(),
	}))

	byID := e.mustCall(t, "consultar_empresa", map[string]any{"company_id": companyID})
	byName := e.mustCall(t, "consultar_empresa", map[string]any{"company_name": "empresa aurora"})

	for _, out := range []map[string]any{byID, byName} {
		if str(out, "company", "id") != companyID || str(out, "company", "size") != big.ID {
			t.Errorf("company = %v", out["company"])
		}
		if _, ok := out["company"].(map[string]any)["is_target"]; ok {
			t.Errorf("is_target saiu do hub: %v", out["company"])
		}
		ratings, _ := out["ratings"].(map[string]any)
		hp, _ := ratings[store.RatingHours].(map[string]any)
		if hp["score"] != 8.0 || str(hp, "scope") != store.ScopeTI || str(hp, "origin") != store.ActorAgent || str(hp, "created_at") == "" {
			t.Errorf("hours rating = %v", hp)
		}
		jobs, _ := out["jobs"].([]any)
		if len(jobs) != 1 || str(jobs[0].(map[string]any), "status") != store.JobToReview {
			t.Errorf("jobs = %v", jobs)
		}
		apps, _ := out["applications"].([]any)
		if len(apps) != 1 || str(apps[0].(map[string]any), "status") != store.AppPending {
			t.Errorf("applications = %v", apps)
		}
	}

	if _, msg := e.call(t, "consultar_empresa", map[string]any{}); !strings.Contains(msg, "company_id ou company_name") {
		t.Errorf("sem id nem nome: %q", msg)
	}
	if _, msg := e.call(t, "consultar_empresa", map[string]any{"company_name": "Empresa Inexistente"}); !strings.Contains(msg, "não encontrado") {
		t.Errorf("inexistente: %q", msg)
	}
}

// AC1: Second job of a rated company can be registered with no rating fields.
func TestSecondJobOfRatedCompanyNeedsNoRatingFields(t *testing.T) {
	e := setup(t)
	e.mustCall(t, "registrar_vaga", map[string]any{
		"title":          "Dev Backend",
		"url":            "https://vagas.example.com/aurora/1",
		"company_name":   "Empresa Aurora",
		"hours_score":    8,
		"hours_note":     "sem horas extras",
		"benefits_score": 8,
		"benefits_note":  "saúde e VR",
		"quality_score":  8,
		"quality_note":   "boa reputação",
	})

	second := e.mustCall(t, "registrar_vaga", map[string]any{
		"title":        "Dev Frontend",
		"url":          "https://vagas.example.com/aurora/2",
		"company_name": "Empresa Aurora",
	})
	job := second["job"].(map[string]any)
	for _, k := range []string{store.RatingHours, store.RatingBenefits, store.RatingQuality} {
		p := fitPoint(t, job, k)
		if p["score"] != 8.0 || str(p, "source") != store.PointSourceCompany {
			t.Errorf("segunda vaga ponto %s = %v", k, p)
		}
	}

	// Empresa nova sem avaliações ainda exige os três textos.
	if _, msg := e.call(t, "registrar_vaga", map[string]any{
		"title":        "Dev",
		"url":          "https://vagas.example.com/nova/1",
		"company_name": "Empresa Nova",
	}); !strings.Contains(msg, "falta horário") {
		t.Errorf("empresa nova sem notas: %q", msg)
	}
}

// AC2: esta_vaga does not change the company.
func TestEstaVagaDoesNotChangeCompany(t *testing.T) {
	e := setup(t)
	first := e.mustCall(t, "registrar_vaga", map[string]any{
		"title":          "Dev Geral",
		"url":            "https://vagas.example.com/aurora/1",
		"company_name":   "Empresa Aurora",
		"hours_score":    4,
		"hours_note":     "relatos de plantão",
		"hours_scope":    store.ScopeGeneral,
		"benefits_score": 8,
		"benefits_note":  "bons benefícios",
		"quality_score":  8,
		"quality_note":   "boa reputação",
	})
	companyID := str(first, "company", "id")

	second := e.mustCall(t, "registrar_vaga", map[string]any{
		"title":        "Dev Time Plataforma",
		"url":          "https://vagas.example.com/aurora/2",
		"company_name": "Empresa Aurora",
		"hours_score":  9,
		"hours_note":   "time sem hora extra",
		"hours_scope":  store.ScopeThisJob,
	})
	secondJobID := str(second, "job", "id")
	if hp := fitPoint(t, second["job"].(map[string]any), store.RatingHours); hp["score"] != 9.0 || str(hp, "source") != store.PointSourceJob {
		t.Errorf("segunda vaga deveria ter exceção 9 da vaga: %v", hp)
	}

	emp := e.mustCall(t, "consultar_empresa", map[string]any{"company_id": companyID})
	ratings, _ := emp["ratings"].(map[string]any)
	if hp := ratings[store.RatingHours].(map[string]any); hp["score"] != 4.0 {
		t.Errorf("esta_vaga alterou a nota da empresa: %v", hp)
	}

	// avaliar_vaga com esta_vaga também não altera a empresa.
	e.mustCall(t, "avaliar_vaga", map[string]any{
		"id":             secondJobID,
		"benefits_score": 10,
		"benefits_note":  "bônus exclusivo do time",
		"benefits_scope": store.ScopeThisJob,
	})
	emp = e.mustCall(t, "consultar_empresa", map[string]any{"company_id": companyID})
	ratings, _ = emp["ratings"].(map[string]any)
	if bp := ratings[store.RatingBenefits].(map[string]any); bp["score"] != 8.0 {
		t.Errorf("avaliar_vaga com esta_vaga alterou a empresa: %v", bp)
	}

	// avaliar_empresa recusa esta_vaga.
	if _, msg := e.call(t, "avaliar_empresa", map[string]any{
		"company_id":  companyID,
		"hours_score": 9,
		"hours_note":  "não cabe na empresa",
		"hours_scope": store.ScopeThisJob,
	}); !strings.Contains(msg, "escopo") {
		t.Errorf("avaliar_empresa deveria recusar esta_vaga: %q", msg)
	}
}

// AC3: Agent cannot override a user rating.
func TestAgentCannotOverrideUserRating(t *testing.T) {
	e := setup(t)
	r := e.st.ForOwner("dono-1")
	tr := true
	big, err := r.SaveCriteria(ctx, store.CriteriaInput{Name: "Grande", Description: "d", Role: store.RoleSize, ShowsFirst: &tr, Activate: true})
	if err != nil {
		t.Fatal(err)
	}
	mid, err := r.SaveCriteria(ctx, store.CriteriaInput{Name: "Média", Description: "d", Role: store.RoleSize, Activate: true})
	if err != nil {
		t.Fatal(err)
	}

	reg := e.mustCall(t, "registrar_vaga", map[string]any{
		"title":          "Dev",
		"url":            "https://vagas.example.com/aurora/1",
		"company_name":   "Empresa Aurora",
		"hours_score":    7,
		"hours_note":     "agente inicial",
		"benefits_score": 8,
		"benefits_note":  "bom",
		"quality_score":  8,
		"quality_note":   "bom",
	})
	companyID := str(reg, "company", "id")
	jobID := str(reg, "job", "id")

	five := 5
	bigID := big.ID
	if _, _, err := r.RateCompanyMany(ctx, companyID,
		map[string]store.Rating{store.RatingHours: {Score: &five, Note: "correção do usuário"}},
		map[string]string{store.RatingHours: store.ScopeTI},
		&bigID, store.ActorUser); err != nil {
		t.Fatal(err)
	}

	// avaliar_empresa não sobrescreve nota nem tamanho do usuário.
	avEmp := e.mustCall(t, "avaliar_empresa", map[string]any{
		"company_id":   companyID,
		"hours_score":  9,
		"hours_note":   "agente tenta sobrescrever",
		"company_size": mid.ID,
	})
	codes := warningCodes(avEmp, "warnings")
	if !slices.Contains(codes, "nota_do_usuario") || !slices.Contains(codes, "tamanho_do_usuario") {
		t.Errorf("esperava avisos nota_do_usuario e tamanho_do_usuario, veio %v", codes)
	}

	// avaliar_vaga com escopo de empresa também não sobrescreve nota do usuário.
	avJob := e.mustCall(t, "avaliar_vaga", map[string]any{
		"id":          jobID,
		"hours_score": 10,
		"hours_note":  "agente tenta via vaga",
		"hours_scope": store.ScopeGeneral,
	})
	if !slices.Contains(warningCodes(avJob, "warnings"), "nota_do_usuario") {
		t.Errorf("esperava aviso nota_do_usuario via avaliar_vaga, veio %v", avJob["warnings"])
	}

	emp := e.mustCall(t, "consultar_empresa", map[string]any{"company_id": companyID})
	ratings, _ := emp["ratings"].(map[string]any)
	hp := ratings[store.RatingHours].(map[string]any)
	if hp["score"] != 5.0 || str(hp, "origin") != store.ActorUser || str(emp, "company", "size") != big.ID {
		t.Errorf("usuário foi sobrescrito: rating=%v company=%v", hp, emp["company"])
	}
}

func TestAvaliarEmpresaSavesBelowMinimum(t *testing.T) {
	e := setup(t)
	e.mustCall(t, "salvar_criterio", map[string]any{
		"name":        "Empresa boa",
		"description": "mínimos",
		"min_hours":   7,
		"active":      true,
		"motivo":      "definir mínimo",
	})
	reg := e.mustCall(t, "registrar_vaga", map[string]any{
		"title":          "Dev",
		"url":            "https://vagas.example.com/aurora/1",
		"company_name":   "Empresa Aurora",
		"hours_score":    8,
		"hours_note":     "ok",
		"benefits_score": 8,
		"benefits_note":  "ok",
		"quality_score":  8,
		"quality_note":   "ok",
	})
	companyID := str(reg, "company", "id")

	av := e.mustCall(t, "avaliar_empresa", map[string]any{
		"company_id":  companyID,
		"hours_score": 2,
		"hours_note":  "denúncias graves de hora extra",
		"hours_scope": store.ScopeTI,
	})
	ratings, _ := av["ratings"].(map[string]any)
	if hp := ratings[store.RatingHours].(map[string]any); hp["score"] != 2.0 {
		t.Errorf("esperava salvar nota 2 abaixo do mínimo, veio %v", hp)
	}
}

// AC4: A token without vagas:escrever cannot call avaliar_empresa.
func TestTokenWithoutVagasEscreverCannotCallAvaliarEmpresa(t *testing.T) {
	next := func(context.Context, string, mcp.Request) (mcp.Result, error) { return &mcp.CallToolResult{}, nil }
	readOnly := auth.WithPrincipal(ctx, auth.Principal{Owner: "dono-1", Scopes: []string{auth.ScopeVagasRead}})
	writer := auth.WithPrincipal(ctx, auth.Principal{Owner: "dono-1", Scopes: []string{auth.ScopeVagasWrite}})

	res, err := requireScope(next)(readOnly, "tools/call", &mcp.CallToolRequest{Params: &mcp.CallToolParamsRaw{Name: "avaliar_empresa"}})
	if err != nil || !res.(*mcp.CallToolResult).IsError {
		t.Errorf("avaliar_empresa sem vagas:escrever deveria falhar: res=%v err=%v", res, err)
	}
	res, err = requireScope(next)(readOnly, "tools/call", &mcp.CallToolRequest{Params: &mcp.CallToolParamsRaw{Name: "consultar_empresa"}})
	if err != nil || res.(*mcp.CallToolResult).IsError {
		t.Errorf("consultar_empresa com vagas:ler deveria passar: res=%v err=%v", res, err)
	}
	res, err = requireScope(next)(writer, "tools/call", &mcp.CallToolRequest{Params: &mcp.CallToolParamsRaw{Name: "avaliar_empresa"}})
	if err != nil || res.(*mcp.CallToolResult).IsError {
		t.Errorf("avaliar_empresa com vagas:escrever deveria passar: res=%v err=%v", res, err)
	}
}

func TestRegistrarVagaWarnsEmpresaJaTentada(t *testing.T) {
	e := setup(t)
	first := e.mustCall(t, "registrar_vaga", map[string]any{
		"title":          "Dev 1",
		"url":            "https://vagas.example.com/aurora/1",
		"company_name":   "Empresa Aurora",
		"hours_score":    8,
		"hours_note":     "ok",
		"benefits_score": 8,
		"benefits_note":  "ok",
		"quality_score":  8,
		"quality_note":   "ok",
	})
	e.mustCall(t, "registrar_candidatura", e.comOrigens(t, map[string]any{
		"job_id":    str(first, "job", "id"),
		"curriculo": curriculo(),
	}))

	second := e.mustCall(t, "registrar_vaga", map[string]any{
		"title":        "Dev 2",
		"url":          "https://vagas.example.com/aurora/2",
		"company_name": "Empresa Aurora",
	})
	found := false
	for _, w := range second["warnings"].([]any) {
		wm := w.(map[string]any)
		if wm["code"] == "empresa_ja_tentada" && strings.Contains(wm["message"].(string), "1 candidatura") {
			found = true
		}
	}
	if !found {
		t.Errorf("esperava aviso empresa_ja_tentada com contagem 1, veio %v", second["warnings"])
	}
}

func TestProtocolAndComoDecidirMentionConsultarEmpresa(t *testing.T) {
	e := setup(t)
	e.mustCall(t, "salvar_criterio", map[string]any{
		"name":        "Base",
		"description": "remoto",
		"active":      true,
		"motivo":      "ativo",
	})
	out := e.mustCall(t, "ler_criterio_ativo", nil)
	if !strings.Contains(str(out, "como_decidir"), "consultar_empresa") {
		t.Errorf("como_decidir não menciona consultar_empresa: %s", str(out, "como_decidir"))
	}
	if !strings.Contains(str(out, "protocolo_de_busca"), "consultar_empresa") {
		t.Errorf("protocolo_de_busca não menciona consultar_empresa: %s", str(out, "protocolo_de_busca"))
	}
}
