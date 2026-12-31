package mcpserver

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/victor-lis-bronzo/professional-hub/internal/store"
)

// vagaEm cria uma vaga e a leva, pelo usuário, à situação pedida.
func vagaEm(t *testing.T, e *env, status string) string {
	t.Helper()
	r := e.st.ForOwner("dono-1")
	res, err := r.CreateJob(ctx, store.JobInput{Title: "Dev", URL: "https://careers.example.com/vaga/1", CompanyName: "Empresa Exemplo"})
	if err != nil {
		t.Fatal(err)
	}
	if status != store.JobToReview {
		if _, err := r.TransitionJob(ctx, res.Job.ID, status, store.ActorUser, "motivo"); err != nil {
			t.Fatal(err)
		}
	}
	return res.Job.ID
}

func candidatar(t *testing.T, e *env, jobID string) string {
	t.Helper()
	return str(e.mustCall(t, "registrar_candidatura", e.comOrigens(t, map[string]any{"job_id": jobID, "curriculo": curriculo()})), "application", "id")
}

// Só o usuário aprova ou descarta uma vaga; ela só vira candidatada no envio.
func TestSituacaoDaVagaSoMudaNoEnvio(t *testing.T) {
	for _, c := range []struct{ name, from string }{
		{"BR-040/E1: vaga aprovada só vira candidatada no envio", store.JobApproved},
		{"BR-040/E2: vaga para revisar continua para revisar até o envio", store.JobToReview},
		{"BR-040/E3: vaga descartada continua descartada até o envio", store.JobDiscarded},
	} {
		t.Run(c.name, func(t *testing.T) {
			e := setup(t)
			r := e.st.ForOwner("dono-1")
			id := vagaEm(t, e, c.from)
			check := func(status string, pending bool) {
				t.Helper()
				d, err := r.GetJob(ctx, id)
				if err != nil || d.Job.Status != status || d.Job.PendingApplication != pending {
					t.Fatalf("situação %q pendente=%v, quero %q %v (%v)", d.Job.Status, d.Job.PendingApplication, status, pending, err)
				}
			}
			app := candidatar(t, e, id)
			check(c.from, true)
			approve(t, e.st, "dono-1", app)
			check(c.from, true)
			e.mustCall(t, "marcar_candidatura_enviada", map[string]any{"id": app})
			check(store.JobApplied, false)
		})
	}
}

func TestSoOUsuarioDecideAVaga(t *testing.T) {
	t.Run("BR-039/E1: o usuário aprova a vaga que já tem currículo pronto", func(t *testing.T) {
		e := setup(t)
		id := vagaEm(t, e, store.JobToReview)
		candidatar(t, e, id)
		j, err := e.st.ForOwner("dono-1").TransitionJob(ctx, id, store.JobApproved, store.ActorUser, "")
		if err != nil || j.Status != store.JobApproved || !j.PendingApplication {
			t.Fatalf("%+v %v", j, err)
		}
	})

	// Cada ferramenta recebe, em um hub novo, argumentos aceitos pelo próprio esquema
	// apontando para a vaga; onde cabe uma situação, pede para aprovar ou descartar.
	t.Run("BR-039/E2: nenhuma ferramenta do agente aprova nem descarta a vaga", func(t *testing.T) {
		accepted := map[string]bool{}
		tools, err := setup(t).session.ListTools(ctx, nil)
		if err != nil {
			t.Fatal(err)
		}
		for _, tool := range tools.Tools {
			for _, from := range []string{store.JobToReview, store.JobApproved, store.JobDiscarded} {
				for _, want := range []string{store.JobApproved, store.JobDiscarded} {
					e := setup(t)
					id := vagaEm(t, e, from)
					app := candidatar(t, e, id)
					approve(t, e.st, "dono-1", app)
					target := id
					if strings.Contains(tool.Name, "candidatura") || strings.Contains(tool.Name, "curriculo") {
						target = app
					}
					res, err := e.session.CallTool(ctx, &mcp.CallToolParams{Name: tool.Name, Arguments: e.comOrigens(t, argsFor(t, tool, id, app, target, want))})
					if err == nil && !res.IsError {
						accepted[tool.Name] = true
					}
					d, err := e.st.ForOwner("dono-1").GetJob(ctx, id)
					if err != nil {
						t.Fatal(err)
					}
					if d.Job.Status != from && !(tool.Name == "marcar_candidatura_enviada" && d.Job.Status == store.JobApplied) {
						t.Errorf("%s levou a vaga de %q para %q", tool.Name, from, d.Job.Status)
					}
				}
			}
		}
		// sem isto o teste passaria com todas as chamadas recusadas por argumento errado
		for _, name := range []string{"sugerir_descarte_vaga", "editar_vaga", "avaliar_vaga", "registrar_candidatura", "editar_candidatura", "marcar_candidatura_enviada"} {
			if !accepted[name] {
				t.Errorf("%s recusou todas as chamadas: o teste não provou nada sobre ela", name)
			}
		}
	})
}

// argsFor preenche as propriedades do esquema da ferramenta que dizem respeito à vaga.
func argsFor(t *testing.T, tool *mcp.Tool, job, app, target, status string) map[string]any {
	t.Helper()
	var schema struct {
		Properties map[string]json.RawMessage `json:"properties"`
	}
	b, _ := json.Marshal(tool.InputSchema)
	if err := json.Unmarshal(b, &schema); err != nil {
		t.Fatal(err)
	}
	values := map[string]any{"id": target, "job_id": job, "application_id": app, "status": status, "situacao": status,
		"reason": "motivo", "motivo": "motivo", "curriculo": curriculo(), "title": "Dev", "compat_score": 8, "compat_note": "bate com o perfil"}
	args := map[string]any{}
	for name := range schema.Properties {
		if v, ok := values[name]; ok {
			args[name] = v
		}
	}
	return args
}
