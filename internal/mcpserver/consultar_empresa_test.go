package mcpserver

import "testing"

// BR-005: a consulta por nome acha a empresa de nome parecido, sem juntar nem mudar nada.
func TestConsultarEmpresaPorNomeParecido(t *testing.T) {
	e := setup(t)
	register := func(name, website string) string {
		reg := e.mustCall(t, "registrar_empresa", map[string]any{"name": name, "website": website})
		return reg["company"].(map[string]any)["id"].(string)
	}
	query := func(name string) map[string]any {
		return e.mustCall(t, "consultar_empresa", map[string]any{"company_name": name})
	}
	brasil := register("Acme Brasil", "https://acme-exemplo.test")
	solo := register("Empresa Aurora", "https://aurora-exemplo.test")

	// uma só parecida: devolve os dados dela, avisando que o nome não é o mesmo
	for _, name := range []string{"Acme", "acme brasil tecnologia", "Empresa Auroras"} {
		got := query(name)
		want := brasil
		if name == "Empresa Auroras" {
			want = solo
		}
		company, _ := got["company"].(map[string]any)
		warns, _ := got["warnings"].([]any)
		if company["id"] != want || len(warns) != 1 || warns[0].(map[string]any)["code"] != "empresa_parecida" {
			t.Errorf("consultar %q = %v", name, got)
		}
	}
	// nome igual não leva aviso
	if got := query("ACME Brasil Ltda"); got["company"].(map[string]any)["id"] != brasil || got["warnings"] != nil {
		t.Errorf("nome igual: %v", got)
	}

	// mais de uma: lista as candidatas, sem escolher
	labs := register("Acme Labs", "https://acmelabs-exemplo.test")
	got := query("Acme")
	list, _ := got["candidates"].([]any)
	if got["company"] != nil || len(list) != 2 || list[0].(map[string]any)["id"] != brasil || list[1].(map[string]any)["id"] != labs {
		t.Fatalf("candidatas = %v", got)
	}
	// o mesmo vale para duas de nome igual e sites diferentes
	other := register("Empresa Aurora", "https://outra-exemplo.test")
	list, _ = query("Empresa Aurora")["candidates"].([]any)
	if len(list) != 2 || list[0].(map[string]any)["id"] != solo || list[1].(map[string]any)["id"] != other {
		t.Errorf("nome repetido = %v", list)
	}

	// pedaço de palavra não vale, e a consulta não cria empresa
	for _, name := range []string{"Acm", "Rasil", "Empresa Inexistente"} {
		if _, msg := e.call(t, "consultar_empresa", map[string]any{"company_name": name}); msg == "" {
			t.Errorf("%q não devia achar nada", name)
		}
	}
	if reg := e.mustCall(t, "registrar_empresa", map[string]any{"name": "Acme"}); reg["created"] != true {
		t.Errorf("a consulta não devia ter criado nem juntado empresas: %v", reg)
	}
}
