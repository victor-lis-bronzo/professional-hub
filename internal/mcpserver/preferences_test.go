package mcpserver

import (
	"slices"
	"strings"
	"testing"

	"github.com/victor-lis-bronzo/professional-hub/internal/store"
)

func strs(m map[string]any, key string) (out []string) {
	for _, v := range m[key].([]any) {
		out = append(out, v.(string))
	}
	return
}

func TestAgenteLeEMudaOQueVer(t *testing.T) {
	e := setup(t)
	r := e.st.ForOwner("dono-1")
	e.mustCall(t, "salvar_criterio", map[string]any{"name": "Vaga", "description": "CLT", "params": map[string]any{"contrato": "CLT"}, "active": true, "motivo": "pediu"})
	read := func() map[string]any { return e.mustCall(t, "ler_criterio_ativo", nil)["quero_ver"].(map[string]any) }
	before := read()
	if before["saved"] != false || slices.Contains(strs(before, "contracts"), "pj") || len(strs(before, "areas")) != 6 {
		t.Fatalf("antes de salvar = %v", before)
	}

	if _, msg := e.call(t, "salvar_criterio", map[string]any{"quero_ver": map[string]any{}, "motivo": "pediu"}); !strings.Contains(msg, "diga o que mudar") {
		t.Errorf("quero_ver vazio: %q", msg)
	}
	if h, _ := r.PreferencesHistory(ctx); read()["saved"] != false || len(h) != 0 {
		t.Errorf("quero_ver vazio gravou: %+v", h)
	}

	t.Run("criterios-de-corte/T4 o agente muda um campo e o resto fica", func(t *testing.T) {
		check := func(got map[string]any) {
			t.Helper()
			for _, k := range []string{"areas", "levels", "contracts", "cities"} {
				if !slices.Equal(strs(got, k), strs(before, k)) {
					t.Errorf("%s = %v, antes %v", k, got[k], before[k])
				}
			}
			if !slices.Equal(strs(got, "modes"), []string{"remoto"}) || got["updated_by"] != store.ActorAgent || got["saved"] != true {
				t.Errorf("quero_ver = %v", got)
			}
		}
		out := e.mustCall(t, "salvar_criterio", map[string]any{"quero_ver": map[string]any{"modes": []string{"remoto"}}, "motivo": "pediu só remoto"})
		check(out["quero_ver"].(map[string]any))
		check(read())
		h, err := r.PreferencesHistory(ctx)
		if err != nil || len(h) != 1 || h[0].Actor != store.ActorAgent || h[0].Reason != "pediu só remoto" {
			t.Errorf("histórico = %+v %v", h, err)
		}
		if cs, _ := r.ListCriteria(ctx); len(cs) != 1 {
			t.Errorf("criou um critério junto: %v", cs)
		}
	})

	// lista vazia de cidades vale: é "qualquer cidade"
	e.mustCall(t, "salvar_criterio", map[string]any{"quero_ver": map[string]any{"cities": []string{"Recife"}}, "motivo": "pediu"})
	if got := e.mustCall(t, "salvar_criterio", map[string]any{"quero_ver": map[string]any{"cities": []string{}}, "motivo": "pediu"}); len(strs(got["quero_ver"].(map[string]any), "cities")) != 0 {
		t.Errorf("cidades = %v", got)
	}
	if _, msg := e.call(t, "salvar_criterio", map[string]any{"quero_ver": map[string]any{"areas": []string{}}, "motivo": "pediu"}); !strings.Contains(msg, "Marque ao menos uma área") {
		t.Errorf("área vazia: %q", msg)
	}
	if _, msg := e.call(t, "salvar_criterio", map[string]any{"name": "x", "description": "y", "quero_ver": map[string]any{"levels": []string{"pleno"}}, "motivo": "pediu"}); !strings.Contains(msg, "separad") {
		t.Errorf("mistura: %q", msg)
	}
	if cs, _ := r.ListCriteria(ctx); len(cs) != 1 {
		t.Errorf("a mistura gravou um critério: %v", cs)
	}
	if !slices.Equal(strs(read(), "levels"), strs(before, "levels")) {
		t.Error("a mistura mudou o nível")
	}
}
