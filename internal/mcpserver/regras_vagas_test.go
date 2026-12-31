package mcpserver

import (
	"slices"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/victor-lis-bronzo/professional-hub/internal/store"
)

func toolNames(t *testing.T, e *env) (names []string) {
	t.Helper()
	res, err := e.session.ListTools(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range res.Tools {
		names = append(names, x.Name)
	}
	return
}

// wants confere que a orientação entregue ao agente diz cada coisa.
func wants(t *testing.T, text string, parts ...string) {
	t.Helper()
	for _, p := range parts {
		if !strings.Contains(text, p) {
			t.Errorf("a orientação não diz %q", p)
		}
	}
}

func TestExemplosDeVagasEEmpresas(t *testing.T) {
	const url = "https://careers.example.com/vaga/1"
	post := func(t *testing.T, e *env, title, company, url string, over map[string]any) map[string]any {
		t.Helper()
		in := map[string]any{"title": title, "company_name": company, "url": url, "hours_note": "sem relatos", "benefits_note": "sem relatos", "quality_note": "sem relatos"}
		for k, v := range over {
			in[k] = v
		}
		return e.mustCall(t, "registrar_vaga", in)
	}
	companies := func(t *testing.T, e *env) int {
		t.Helper()
		l, err := e.st.ForOwner("dono-1").ListCompanies(ctx)
		if err != nil {
			t.Fatal(err)
		}
		return len(l)
	}

	t.Run("BR-002/E1, BR-012/E1: vaga enviada fica ligada à empresa e para revisar", func(t *testing.T) {
		out := post(t, setup(t), "Analista Júnior", "Empresa Exemplo Ltda", url, nil)
		if str(out, "job", "company_name") != "Empresa Exemplo Ltda" || str(out, "job", "status") != store.JobToReview {
			t.Errorf("%v", out)
		}
	})
	t.Run("BR-002/E2: sem empresa clara, o hub não aceita e manda procurar ou perguntar", func(t *testing.T) {
		e := setup(t)
		_, msg := e.call(t, "registrar_vaga", map[string]any{"title": "Dev", "company_name": " ", "url": "https://www.linkedin.com/jobs/view/9",
			"hours_note": "sem relatos", "benefits_note": "sem relatos", "quality_note": "sem relatos"})
		wants(t, msg, "informe o nome da empresa")
		if len(e.mustCall(t, "consultar_vagas", nil)["jobs"].([]any)) != 0 {
			t.Error("a vaga sem empresa entrou")
		}
		wants(t, Instructions, "Se o anúncio não deixar clara a empresa, procure ou pergunte ao usuário antes de enviar")
	})
	t.Run("BR-005/E1: nome parecido liga à empresa que já existe", func(t *testing.T) {
		e := setup(t)
		a := post(t, e, "Dev", "Empresa Exemplo Ltda", "https://boards.greenhouse.io/exemplo/jobs/1", nil)
		b := post(t, e, "QA", "Empresa Exemplo", "https://jobs.lever.co/exemplo/2", nil)
		if str(a, "job", "company_id") != str(b, "job", "company_id") || companies(t, e) != 1 {
			t.Errorf("%v e %v", a, b)
		}
	})
	t.Run("BR-005/E2: nome parecido com site diferente só avisa", func(t *testing.T) {
		e := setup(t)
		post(t, e, "Dev", "Empresa Exemplo", "https://a.example.com/1", map[string]any{"company_website": "https://exemplo.example"})
		b := post(t, e, "Dev", "Empresa Exemplo", "https://b.example.net/1", map[string]any{"company_website": "https://outra.example"})
		if companies(t, e) != 2 || !slices.Contains(warningCodes(b, "warnings"), "empresa_parecida") {
			t.Errorf("%v", b)
		}
	})
	t.Run("BR-005/E3: agregador não junta empresas, e sistema de recrutamento junta", func(t *testing.T) {
		e := setup(t)
		a := post(t, e, "Dev", "Alfa Sistemas", "https://vagas.agregador-novo.test/a/1", nil)
		b := post(t, e, "Dev", "Beta Logística", "https://vagas.agregador-novo.test/b/2", nil)
		if str(a, "job", "company_id") == str(b, "job", "company_id") || !slices.Contains(warningCodes(b, "warnings"), "empresa_mesmo_endereco") {
			t.Errorf("agregador: %v", b)
		}
		c := post(t, e, "Dev", "Acme Corp", "https://acme-corp.gupy.io/jobs/1", nil)
		d := post(t, e, "QA", "Acme Brasil", "https://acme-corp.gupy.io/jobs/2", nil)
		if str(c, "job", "company_id") != str(d, "job", "company_id") {
			t.Errorf("recrutamento: %v e %v", c, d)
		}
	})
	t.Run("BR-006/E1: vaga repetida é registrada com aviso", func(t *testing.T) {
		e := setup(t)
		post(t, e, "Analista Júnior", "Empresa Exemplo", url, nil)
		b := post(t, e, "Analista Júnior", "Empresa Exemplo", url, nil)
		if !slices.Contains(warningCodes(b, "warnings"), "vaga_repetida") || len(e.mustCall(t, "consultar_vagas", nil)["jobs"].([]any)) != 2 {
			t.Errorf("%v", b)
		}
	})
	t.Run("BR-009/E1: a consulta mostra que a vaga já foi descartada", func(t *testing.T) {
		e := setup(t)
		id := str(post(t, e, "Analista Júnior", "Empresa Exemplo", url, nil), "job", "id")
		if _, err := e.st.ForOwner("dono-1").TransitionJob(ctx, id, store.JobDiscarded, store.ActorUser, "longe"); err != nil {
			t.Fatal(err)
		}
		m := list(e.mustCall(t, "checar_vaga", map[string]any{"url": url}), "matches")
		if len(m) != 1 || str(m[0], "job", "id") != id || str(m[0], "job", "status") != store.JobDiscarded {
			t.Errorf("%v", m)
		}
		wants(t, Instructions, "Antes de enviar cada vaga, chame checar_vaga", "não registre de novo")
	})
	t.Run("BR-009/E2: sem conseguir consultar, o agente é instruído a guardar e avisar", func(t *testing.T) {
		wants(t, Instructions, "Se a consulta falhar, não envie: guarde a vaga e avise o usuário")
	})
	t.Run("BR-011: descarte sugerido", func(t *testing.T) {
		e := setup(t)
		r := e.st.ForOwner("dono-1")
		id := str(post(t, e, "Dev", "Empresa Exemplo", url, nil), "job", "id")
		suggest := func() {
			e.mustCall(t, "sugerir_descarte_vaga", map[string]any{"id": id, "motivo": "exige presença no escritório"})
		}
		t.Run("BR-011/E1: espera o usuário, com o motivo", func(t *testing.T) {
			if _, msg := e.call(t, "sugerir_descarte_vaga", map[string]any{"id": id, "motivo": " "}); msg == "" {
				t.Error("aceitou sem motivo")
			}
			suggest()
			if d, _ := r.GetJob(ctx, id); d.Job.Status != store.JobToReview || d.Job.DiscardSuggestedReason != "exige presença no escritório" {
				t.Errorf("%+v", d.Job)
			}
			if j, err := r.ConfirmDiscard(ctx, id); err != nil || j.Status != store.JobDiscarded {
				t.Errorf("%+v %v", j, err)
			}
		})
		t.Run("BR-011/E2: recusado, volta para revisar", func(t *testing.T) {
			if _, err := r.TransitionJob(ctx, id, store.JobToReview, store.ActorUser, ""); err != nil {
				t.Fatal(err)
			}
			suggest()
			if j, err := r.RejectDiscard(ctx, id); err != nil || j.Status != store.JobToReview || j.DiscardSuggestedReason != "" {
				t.Errorf("%+v %v", j, err)
			}
		})
	})
	t.Run("BR-012/E2: aprovada pelo usuário, muda para aprovada", func(t *testing.T) {
		e := setup(t)
		id := str(post(t, e, "Dev", "Empresa Exemplo", url, nil), "job", "id")
		if j, err := e.st.ForOwner("dono-1").TransitionJob(ctx, id, store.JobApproved, store.ActorUser, ""); err != nil || j.Status != store.JobApproved {
			t.Errorf("%+v %v", j, err)
		}
	})
	t.Run("BR-020/E1, BR-025/E2: não há ferramenta de apagar nem de exportar em massa", func(t *testing.T) {
		e := setup(t)
		for _, n := range toolNames(t, e) {
			for _, bad := range []string{"apagar", "excluir", "remover", "exportar"} {
				if strings.Contains(n, bad) {
					t.Errorf("ferramenta %s", n)
				}
			}
		}
		for _, n := range []string{"apagar_vagas", "exportar_tudo"} {
			if res, err := e.session.CallTool(ctx, &mcp.CallToolParams{Name: n}); err == nil && !res.IsError {
				t.Errorf("%s foi aceita", n)
			}
		}
	})
	t.Run("integracoes-e-mcp/T2: toda ferramenta exige uma permissão", func(t *testing.T) {
		for _, n := range toolNames(t, setup(t)) {
			if toolScopes[n] == "" {
				t.Errorf("%s não pede permissão", n)
			}
		}
	})
	t.Run("REQ-004/C1: a pesquisa fica na empresa e aparece em todas as vagas dela", func(t *testing.T) {
		e := setup(t)
		link := map[string]any{"research_links": []any{map[string]any{"label": "Avaliações", "url": "https://avaliacoes.example.org/exemplo"}}}
		a := str(post(t, e, "Dev", "Empresa Exemplo", url, link), "job", "id")
		b := str(post(t, e, "QA", "Empresa Exemplo", "https://careers.example.com/vaga/2", nil), "job", "id")
		for _, id := range []string{a, b} {
			if d, err := e.st.ForOwner("dono-1").GetJob(ctx, id); err != nil || len(d.Company.Links) != 1 || d.Company.Links[0].Label != "Avaliações" {
				t.Errorf("%+v %v", d.Company, err)
			}
		}
	})
}

func TestExemplosDeCandidaturas(t *testing.T) {
	const url = "https://careers.example.com/vaga/42"
	apply := func(t *testing.T, e *env, over map[string]any) map[string]any {
		t.Helper()
		in := map[string]any{"job_url": url, "job_title": "Analista Júnior", "company_name": "Empresa Exemplo Ltda", "curriculo": curriculo()}
		for k, v := range over {
			in[k] = v
		}
		return e.mustCall(t, "registrar_candidatura", e.comOrigens(t, in))
	}
	t.Run("BR-001/E1, BR-004/E1, BR-013/E1, REQ-005/C1: vaga de fora cria vaga, empresa e candidatura pendente", func(t *testing.T) {
		e := setup(t)
		out := apply(t, e, nil)
		if out["job_created"] != true || out["company_created"] != true || str(out, "application", "status") != store.AppPending || str(out, "application", "job_title") != "Analista Júnior" {
			t.Fatalf("%v", out)
		}
		if d, err := e.st.ForOwner("dono-1").GetJob(ctx, str(out, "application", "job_id")); err != nil || d.Company.Name != "Empresa Exemplo Ltda" || len(d.Applications) != 1 {
			t.Errorf("%+v %v", d, err)
		}
	})
	t.Run("BR-001/E2: sem vaga, o hub não aceita e diz que falta a vaga", func(t *testing.T) {
		_, msg := setup(t).call(t, "registrar_candidatura", map[string]any{"curriculo": curriculo()})
		wants(t, msg, "vaga")
	})
	t.Run("BR-004/E2: empresa conhecida, cria só a vaga", func(t *testing.T) {
		e := setup(t)
		a := apply(t, e, nil)
		b := apply(t, e, map[string]any{"job_url": "https://careers.example.com/vaga/43", "job_title": "Analista Pleno"})
		if b["job_created"] != true || b["company_created"] != false {
			t.Fatalf("%v", b)
		}
		r := e.st.ForOwner("dono-1")
		x, _ := r.GetJob(ctx, str(a, "application", "job_id"))
		y, _ := r.GetJob(ctx, str(b, "application", "job_id"))
		if x.Job.CompanyID == "" || x.Job.CompanyID != y.Job.CompanyID {
			t.Errorf("%q e %q", x.Job.CompanyID, y.Job.CompanyID)
		}
	})
	t.Run("BR-003/E1, BR-003/E2, BR-006/E2, REQ-005/C2: segunda candidatura liga à mesma vaga, com aviso", func(t *testing.T) {
		e := setup(t)
		a, b := apply(t, e, nil), apply(t, e, nil)
		if b["job_created"] != false || str(b, "application", "job_id") != str(a, "application", "job_id") || !slices.Contains(warningCodes(b, "warnings"), "candidatura_repetida") {
			t.Fatalf("%v", b)
		}
		if d, _ := e.st.ForOwner("dono-1").GetJob(ctx, str(a, "application", "job_id")); len(d.Applications) != 2 {
			t.Errorf("%d candidaturas", len(d.Applications))
		}
	})
	t.Run("BR-010: marcar como enviada", func(t *testing.T) {
		e := setup(t)
		id := str(apply(t, e, nil), "application", "id")
		approve(t, e.st, "dono-1", id)
		var sent map[string]any
		t.Run("BR-010/E1, BR-013/E2: o agente marca a pendente como enviada, com a data", func(t *testing.T) {
			sent = e.mustCall(t, "marcar_candidatura_enviada", map[string]any{"id": id})
			if str(sent, "status") != store.AppSent || str(sent, "sent_at") == "" {
				t.Errorf("%v", sent)
			}
		})
		t.Run("BR-010/E2: repetir não muda nada nem cria histórico", func(t *testing.T) {
			again := e.mustCall(t, "marcar_candidatura_enviada", map[string]any{"id": id})
			if ev := list(e.mustCall(t, "consultar_candidatura", map[string]any{"id": id}), "events"); str(again, "sent_at") != str(sent, "sent_at") || len(ev) != 2 {
				t.Errorf("%v, %d eventos", again, len(ev))
			}
		})
	})
}
