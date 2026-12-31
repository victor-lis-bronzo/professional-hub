package mcpserver

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/victor-lis-bronzo/professional-hub/internal/auth"
	"github.com/victor-lis-bronzo/professional-hub/internal/store"
)

// BR-029 a BR-031 pelo MCP: o agente revisa, o hub deriva a situação.
func TestRevisaoDeATSPeloMCP(t *testing.T) {
	e := setup(t)
	out := e.mustCall(t, "registrar_candidatura", e.comOrigens(t, map[string]any{"job_url": "https://careers.example.com/vaga/7",
		"job_title": "Dev", "curriculo": curriculo()}))
	id := str(out["application"].(map[string]any), "id")

	det := e.mustCall(t, "consultar_candidatura", map[string]any{"id": id})
	if !strings.Contains(str(det, "como_revisar"), "revisar_curriculo_ats") {
		t.Fatalf("sem orientação: %v", det)
	}
	version := str(det, "application", "ats_review", "cv_version")

	review := map[string]any{
		"id": id, "cv_version": version,
		"language": map[string]any{"ok": true, "detail": "português"},
		"keywords": map[string]any{"present": []any{"Go"},
			"missing": []any{map[string]any{"term": "Docker", "detail": "o perfil comprova"}},
			"gaps":    []any{map[string]any{"term": "Kubernetes", "detail": "sem experiência", "accepted": true}}},
		"knockout": map[string]any{"detail": "remoto", "problems": []any{}, "gaps": []any{}},
		"faithful": map[string]any{"detail": "conferido", "problems": []any{}},
	}
	got := e.mustCall(t, "revisar_curriculo_ats", review)
	if str(got, "state") != "corrigir" || got["gaps"] != float64(1) {
		t.Fatalf("o agente não aceita lacuna: %v", got)
	}
	review["cv_version"] = "outra"
	if _, msg := e.call(t, "revisar_curriculo_ats", review); !strings.Contains(msg, "mudou") {
		t.Errorf("versão antiga: %q", msg)
	}
}

// A credencial que grava o currículo fica registrada, para avisar se ela mesma revisar.
func TestAvisaQuandoQuemRevisaMontouOCurriculo(t *testing.T) {
	e := setup(t)
	out := e.mustCall(t, "registrar_candidatura", e.comOrigens(t, map[string]any{"job_url": "https://careers.example.com/vaga/8",
		"job_title": "Dev", "curriculo": curriculo()}))
	id := str(out["application"].(map[string]any), "id")
	repo := e.st.ForOwner("dono-1")
	cred := auth.WithPrincipal(ctx, auth.Principal{Owner: "dono-1", TokenID: "tok-a"})
	if err := markAuthor(cred, repo, &store.ApplicationResult{Application: store.Application{ID: id}}); err != nil {
		t.Fatal(err)
	}
	d, err := repo.GetApplication(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	var in store.AgentReview
	json.Unmarshal([]byte(`{"language":{"ok":true,"detail":"pt"},"keywords":{"present":["Go"]},"knockout":{"detail":"ok"},"faithful":{"detail":"ok"}}`), &in)
	v, err := repo.SaveAgentReview(ctx, id, d.Application.Review.CVVersion, "tok-a", in)
	if err != nil || !v.SameAuthor {
		t.Errorf("mesmo autor: %+v %v", v, err)
	}
}
