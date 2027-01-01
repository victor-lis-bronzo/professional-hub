package mcpserver

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/victor-lis-bronzo/professional-hub/internal/store"
)

// Um teste por exemplo das regras de notas na empresa (wiki/business), com o id no nome.
func TestExemplosDasRegrasDeNotasNaEmpresa(t *testing.T) {
	t.Run("BR-033/E4: vaga abaixo do mínimo com compatibilidade 8 fica em Empresa abaixo do seu mínimo e guarda notas da empresa", func(t *testing.T) {
		e, big, _, vaga := regras(t)
		j, msg := vaga(big, 3, map[string]any{
			"company_name": "Empresa Aurora",
			"compat_score": 8,
			"compat_note":  "aderência alta",
		})
		if j != nil || !strings.Contains(msg, "horário 3, mínimo 7") || !strings.Contains(msg, "Empresa abaixo do seu mínimo") || strings.Contains(msg, "reavaliar") {
			t.Fatalf("esperava recusa dizendo o grupo, veio job=%v msg=%q", j, msg)
		}
		r := e.st.ForOwner("dono-1")
		if jobs, err := r.ListJobs(ctx, store.JobFilter{}); err != nil || len(jobs) != 0 {
			t.Fatalf("vaga barrada não deveria entrar na fila: jobs=%d err=%v", len(jobs), err)
		}
		review, err := r.ListReview(ctx)
		if err != nil || len(review) != 1 || review[0].State != store.FoundReview || *review[0].CompatScore != 8 {
			t.Fatalf("esperava 1 item abaixo do mínimo com compat 8, veio %+v err=%v", review, err)
		}
		emp := e.mustCall(t, "consultar_empresa", map[string]any{"company_id": review[0].CompanyID})
		ratings, _ := emp["ratings"].(map[string]any)
		if hp := ratings[store.RatingHours].(map[string]any); hp["score"] != 3.0 {
			t.Errorf("esperava nota de horário 3 guardada na empresa, veio %v", hp)
		}
	})

	t.Run("BR-036/E1: segunda vaga sem nota própria herda as notas da empresa e fica abaixo do mínimo", func(t *testing.T) {
		e, big, _, _ := regras(t)
		r := e.st.ForOwner("dono-1")
		four := 4
		// Cria empresa via vaga inicial e atualiza notas na empresa.
		first := e.mustCall(t, "registrar_vaga", map[string]any{
			"title":          "Dev 1",
			"company_name":   "Empresa Aurora",
			"url":            "https://vagas.example.com/aurora/e1-1",
			"company_size":   big,
			"hours_score":    8,
			"hours_note":     "inicial",
			"benefits_score": 8,
			"benefits_note":  "saúde e VR",
			"quality_score":  8,
			"quality_note":   "boa reputação",
		})
		companyID := str(first, "company", "id")
		if _, _, err := r.RateCompanyMany(ctx, companyID,
			map[string]store.Rating{store.RatingHours: {Score: &four, Note: "relatos de hora extra"}},
			map[string]string{store.RatingHours: store.ScopeGeneral},
			nil, store.ActorAgent); err != nil {
			t.Fatal(err)
		}
		// Segunda vaga sem nota própria: herda horário 4 da empresa e fica barrada.
		out, msg := e.call(t, "registrar_vaga", map[string]any{
			"title":        "Dev 2",
			"company_name": "Empresa Aurora",
			"url":          "https://vagas.example.com/aurora/e1-2",
		})
		if out["job"] != nil || !strings.Contains(msg, "horário 4, mínimo 7") {
			t.Errorf("segunda vaga deveria herdar horário 4 da empresa: out=%v msg=%q", out, msg)
		}
		second, err := r.CreateJob(ctx, store.JobInput{
			Title:       "Dev 3",
			CompanyName: "Empresa Aurora",
			URL:         "https://vagas.example.com/aurora/e1-3",
			Origin:      "manual",
		})
		if err != nil {
			t.Fatal(err)
		}
		if second.Job.Fit.Group != store.GroupBelow {
			t.Errorf("vaga sem nota própria deveria cair em %q, veio %+v", store.GroupBelow, second.Job.Fit)
		}
		if hp := second.Job.Fit.Points[0]; hp.Source != store.PointSourceCompany || hp.Score == nil || *hp.Score != 4 {
			t.Errorf("esperava ponto herdado da empresa=4, veio %+v", hp)
		}
	})

	t.Run("BR-036/E2: exceção esta_vaga libera só aquela vaga e não altera a empresa", func(t *testing.T) {
		e, big, _, _ := regras(t)
		r := e.st.ForOwner("dono-1")
		four := 4
		first := e.mustCall(t, "registrar_vaga", map[string]any{
			"title":          "Dev Geral",
			"company_name":   "Empresa Aurora",
			"url":            "https://vagas.example.com/aurora/e2-1",
			"company_size":   big,
			"hours_score":    8,
			"hours_note":     "inicial",
			"benefits_score": 8,
			"benefits_note":  "bons benefícios",
			"quality_score":  8,
			"quality_note":   "boa reputação",
		})
		companyID := str(first, "company", "id")
		if _, _, err := r.RateCompanyMany(ctx, companyID,
			map[string]store.Rating{store.RatingHours: {Score: &four, Note: "horas ruins na empresa"}},
			map[string]string{store.RatingHours: store.ScopeGeneral},
			nil, store.ActorAgent); err != nil {
			t.Fatal(err)
		}
		other, err := r.CreateJob(ctx, store.JobInput{
			Title:       "Dev Outro Time",
			CompanyName: "Empresa Aurora",
			URL:         "https://vagas.example.com/aurora/e2-other",
			Origin:      "manual",
		})
		if err != nil {
			t.Fatal(err)
		}

		exc := e.mustCall(t, "registrar_vaga", map[string]any{
			"title":        "Dev Time Plataforma",
			"company_name": "Empresa Aurora",
			"url":          "https://vagas.example.com/aurora/e2-plat",
			"company_size": big,
			"hours_score":  9,
			"hours_note":   "time sem hora extra",
			"hours_scope":  store.ScopeThisJob,
		})
		excJob := exc["job"].(map[string]any)
		if str(excJob, "fit", "group") != store.GroupFirst {
			t.Errorf("vaga com exceção deveria entrar em %q, veio %v", store.GroupFirst, excJob["fit"])
		}
		if hp := fitPoint(t, excJob, store.RatingHours); hp["source"] != store.PointSourceJob || hp["score"] != 9.0 {
			t.Errorf("esperava exceção da vaga=9, veio %v", hp)
		}
		// Nota da empresa e outra vaga permanecem em 4.
		emp := e.mustCall(t, "consultar_empresa", map[string]any{"company_id": companyID})
		if hp := emp["ratings"].(map[string]any)[store.RatingHours].(map[string]any); hp["score"] != 4.0 {
			t.Errorf("esta_vaga não deve mudar a empresa: %v", hp)
		}
		otherDet, err := r.GetJob(ctx, other.Job.ID)
		if err != nil || otherDet.Job.Fit.Group != store.GroupBelow {
			t.Errorf("outra vaga deveria continuar em %q, veio %+v err=%v", store.GroupBelow, otherDet.Job.Fit, err)
		}
	})

	t.Run("BR-036/E3: correção do usuário na empresa não é sobrescrita pelo agente", func(t *testing.T) {
		e, big, _, _ := regras(t)
		r := e.st.ForOwner("dono-1")
		five := 5
		first := e.mustCall(t, "registrar_vaga", map[string]any{
			"title":          "Dev",
			"company_name":   "Empresa Aurora",
			"url":            "https://vagas.example.com/aurora/e3-1",
			"company_size":   big,
			"hours_score":    8,
			"hours_note":     "inicial",
			"benefits_score": 8,
			"benefits_note":  "bom",
			"quality_score":  8,
			"quality_note":   "bom",
		})
		companyID := str(first, "company", "id")
		if _, _, err := r.RateCompanyMany(ctx, companyID,
			map[string]store.Rating{store.RatingHours: {Score: &five, Note: "correção do usuário"}},
			map[string]string{store.RatingHours: store.ScopeTI},
			nil, store.ActorUser); err != nil {
			t.Fatal(err)
		}
		av := e.mustCall(t, "avaliar_empresa", map[string]any{
			"company_id":  companyID,
			"hours_score": 9,
			"hours_note":  "agente tenta sobrescrever",
		})
		if !slices.Contains(warningCodes(av, "warnings"), "nota_do_usuario") {
			t.Errorf("esperava aviso nota_do_usuario, veio %v", av["warnings"])
		}
		emp := e.mustCall(t, "consultar_empresa", map[string]any{"company_id": companyID})
		hp := emp["ratings"].(map[string]any)[store.RatingHours].(map[string]any)
		if hp["score"] != 5.0 || str(hp, "origin") != store.ActorUser {
			t.Errorf("nota do usuário foi alterada: %v", hp)
		}
	})

	t.Run("BR-037/E1: crítica de outro setor não barra e entra em Falta saber algo", func(t *testing.T) {
		_, big, _, vaga := regras(t)
		j, msg := vaga(big, 2, map[string]any{
			"company_name": "Empresa Aurora",
			"hours_scope":  store.ScopeOtherDept,
			"hours_note":   "crítica de outro setor",
		})
		if j == nil {
			t.Fatalf("crítica de outro setor não deveria barrar: %q", msg)
		}
		fit := j["fit"].(map[string]any)
		if fit["group"] != store.GroupConfirm || !slices.Contains(fit["missing"].([]any), any("horário")) {
			t.Errorf("esperava Falta saber algo com horário, veio %v", fit)
		}
	})

	t.Run("BR-037/E2: crítica de TI ou geral abaixo do mínimo barra a vaga", func(t *testing.T) {
		_, big, _, vaga := regras(t)
		for _, scope := range []string{store.ScopeTI, store.ScopeGeneral} {
			j, msg := vaga(big, 2, map[string]any{
				"company_name": "Empresa Aurora " + scope,
				"hours_scope":  scope,
				"hours_note":   "relato da área",
			})
			if j != nil || !strings.Contains(msg, "horário 2, mínimo 7") {
				t.Errorf("escopo %s deveria barrar: job=%v msg=%q", scope, j, msg)
			}
		}
	})

	t.Run("BR-038/E1: usuário libera vaga barrada com motivo e ela entra para revisar", func(t *testing.T) {
		e, big, _, vaga := regras(t)
		vaga(big, 3, map[string]any{
			"company_name": "Empresa Boreal",
			"compat_score": 8,
			"compat_note":  "ótima aderência",
		})
		r := e.st.ForOwner("dono-1")
		review, err := r.ListReview(ctx)
		if err != nil || len(review) != 1 {
			t.Fatalf("esperava 1 vaga abaixo do mínimo, veio %+v err=%v", review, err)
		}
		reason := "quero conversar com o time"
		job, err := r.Release(ctx, review[0].ID, reason)
		if err != nil {
			t.Fatalf("Release falhou: %v", err)
		}
		if job.Status != store.JobToReview || job.HoursOrigin != store.ActorUser || job.HoursNote != reason {
			t.Errorf("vaga liberada inesperada: %+v", job)
		}
	})

	t.Run("BR-038/E2: usuário não consegue liberar vaga barrada sem motivo", func(t *testing.T) {
		e, big, _, vaga := regras(t)
		vaga(big, 3, map[string]any{
			"company_name": "Empresa Boreal",
			"compat_score": 8,
			"compat_note":  "ótima aderência",
		})
		r := e.st.ForOwner("dono-1")
		review, err := r.ListReview(ctx)
		if err != nil || len(review) != 1 {
			t.Fatalf("esperava 1 vaga abaixo do mínimo, veio %+v err=%v", review, err)
		}
		if _, err := r.Release(ctx, review[0].ID, "   "); !errors.Is(err, store.ErrInvalid) {
			t.Errorf("esperava ErrInvalid sem motivo, veio %v", err)
		}
		if after, err := r.ListReview(ctx); err != nil || len(after) != 1 {
			t.Errorf("vaga deveria continuar abaixo do mínimo: %+v err=%v", after, err)
		}
	})

	t.Run("BR-038/E3: não existe ferramenta MCP para o agente liberar vaga barrada", func(t *testing.T) {
		e := setup(t)
		for _, name := range toolNames(t, e) {
			for _, bad := range []string{"liberar", "reavaliar", "release"} {
				if strings.Contains(name, bad) {
					t.Errorf("ferramenta inesperada para liberar vaga barrada: %s", name)
				}
			}
		}
	})
}
