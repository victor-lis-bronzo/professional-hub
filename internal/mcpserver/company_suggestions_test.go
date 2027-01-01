package mcpserver

import (
	"strings"
	"testing"
)

func suggestionArgs(name string) map[string]any {
	note := func(score int, text string) map[string]any { return map[string]any{"nota": score, "texto": text} }
	return map[string]any{"nome": name, "site": "https://oficina.example", "pagina_de_vagas": "https://jobs.lever.co/oficina-exemplo",
		"motivo": "Contrata júnior com frequência.", "notas": map[string]any{
			"horario": note(8, "Relatos de horário respeitado."), "beneficios": note(7, "Plano de saúde."),
			"reputacao": note(8, "Boa avaliação em dois sites."),
		}}
}

func suggestItems(e *env, t *testing.T, items ...map[string]any) []any {
	t.Helper()
	out := e.mustCall(t, "sugerir_empresas", map[string]any{"empresas": items})
	got, _ := out["itens"].([]any)
	if len(got) != len(items) {
		t.Fatalf("itens = %v", out)
	}
	return got
}

// Toda ferramenta do hub entra aqui: uma nova precisa ser avaliada contra a BR-054.
func TestSugeridaSoOUsuarioEscolhe(t *testing.T) {
	t.Run("BR-054/E2 nenhuma ação do agente tira a empresa de sugerida", func(t *testing.T) {
		e := setup(t)
		items := suggestItems(e, t, suggestionArgs("Oficina Exemplo"), suggestionArgs("oficina exemplo"), map[string]any{"nome": 3})
		first := items[0].(map[string]any)
		id, _ := first["company_id"].(string)
		if first["estado"] != "sugerida" || id == "" || !strings.Contains(str(items[1].(map[string]any), "erro"), "já está sugerida") ||
			str(items[2].(map[string]any), "estado") != "erro" {
			t.Fatalf("itens = %v", items)
		}
		source := e.mustCall(t, "consultar_empresa", map[string]any{"company_id": id})["sources"].([]any)[0].(map[string]any)["id"]

		still := func(after string) {
			t.Helper()
			c := e.mustCall(t, "consultar_empresa", map[string]any{"company_id": id})
			if c["company"].(map[string]any)["watched"] != false || str(c, "company", "suggestion") != "sugerida" {
				t.Fatalf("depois de %s: %v", after, c["company"])
			}
			for _, s := range c["sources"].([]any) {
				if s.(map[string]any)["active"] != false {
					t.Fatalf("depois de %s a página foi ligada: %v", after, s)
				}
			}
			if s, _ := e.mustCall(t, "consultar_watchlist", map[string]any{})["sources"].([]any); len(s) != 0 {
				t.Fatalf("depois de %s há leitura: %v", after, s)
			}
		}
		for name, args := range map[string]map[string]any{
			"observar_empresa": {"company_id": id, "watched": true},
			"ativar_fonte":     {"source_id": source, "active": true},
		} {
			if _, msg := e.call(t, name, args); !strings.Contains(msg, "só o usuário escolhe") {
				t.Errorf("%s devia recusar: %q", name, msg)
			}
			still(name)
		}
		if _, msg := e.call(t, "observar_empresa", map[string]any{"company_id": id, "watched": true, "nome_citado": "Casa Brisa"}); msg == "" {
			t.Error("o nome citado precisa ser o dela")
		}
		still("nome citado errado")

		// outra empresa com a mesma página não serve de atalho
		other := e.mustCall(t, "registrar_empresa", map[string]any{"name": "Casa Brisa"})
		otherID := str(other, "company", "id")
		e.mustCall(t, "observar_empresa", map[string]any{"company_id": otherID, "watched": true})
		copied := e.mustCall(t, "sugerir_fonte", map[string]any{"company_id": otherID, "url": "https://www.jobs.lever.co/oficina-exemplo/"})
		if _, msg := e.call(t, "ativar_fonte", map[string]any{"source_id": copied["id"], "active": true}); msg == "" {
			t.Error("a página dela não é ligada por outra empresa")
		}
		e.mustCall(t, "observar_empresa", map[string]any{"company_id": otherID, "watched": false})

		// todas as outras ferramentas, com os argumentos que apontam para a empresa
		rating := map[string]any{"company_id": id, "hours_score": 9, "hours_note": "horário combinado"}
		job := map[string]any{"title": "Desenvolvedora", "url": "https://jobs.lever.co/oficina-exemplo/1", "company_name": "Oficina Exemplo",
			"hours_score": 8, "hours_note": "a", "benefits_score": 8, "benefits_note": "b", "quality_score": 8, "quality_note": "c"}
		calls := map[string]map[string]any{
			"registrar_empresa":           {"name": "Oficina Exemplo", "website": "https://oficina.example"},
			"avaliar_empresa":             rating,
			"registrar_pesquisa_empresa":  {"company_id": id, "notes": "anotação"},
			"sugerir_fonte":               {"company_id": id, "url": "https://oficina.example/carreiras"},
			"registrar_verificacao_fonte": {"source_id": source, "result": "ok", "count": 3},
			"observar_empresa":            {"company_id": id, "watched": false},
			"ativar_fonte":                {"source_id": source, "active": false},
			"registrar_vaga":              job,
			"registrar_candidatura":       {"job_url": "https://jobs.lever.co/oficina-exemplo/2", "job_title": "Analista", "company_name": "Oficina Exemplo", "curriculo": map[string]any{}},
		}
		for name := range toolScopes {
			if args, ok := calls[name]; ok {
				e.call(t, name, args)
			} else if name != "sugerir_empresas" {
				e.call(t, name, map[string]any{"company_id": id, "source_id": source, "id": id, "job_id": id, "found_id": id,
					"company_name": "Oficina Exemplo", "watched": true, "active": true, "nome": "Oficina Exemplo"})
			}
			still(name)
		}
		again := e.mustCall(t, "registrar_empresa", map[string]any{"name": "Oficina Exemplo"})
		if again["created"] != false {
			t.Errorf("registrar_empresa = %v", again)
		}

		// a exceção: o usuário citou o nome
		c := e.mustCall(t, "observar_empresa", map[string]any{"company_id": id, "watched": true, "nome_citado": "oficina exemplo"})
		if c["watched"] != true || c["watch_changed_by"] != "agente" || c["suggestion"] != nil {
			t.Fatalf("nome citado = %v", c)
		}
		list, _ := e.mustCall(t, "consultar_watchlist", map[string]any{})["sources"].([]any)
		if len(list) != 1 || list[0].(map[string]any)["id"] != source {
			t.Errorf("a página da sugestão é ligada: %v", list)
		}
	})

	t.Run("BR-055/E1 o agente fica sabendo que foi recusada", func(t *testing.T) {
		e := setup(t)
		id := str(suggestItems(e, t, suggestionArgs("Oficina Exemplo"))[0].(map[string]any), "company_id")
		if _, err := e.st.ForOwner("dono-1").RefuseSuggestion(ctx, id); err != nil {
			t.Fatal(err)
		}
		item := suggestItems(e, t, suggestionArgs("OFICINA exemplo"))[0].(map[string]any)
		if item["estado"] != "recusada_pelo_usuario" || !strings.Contains(str(item, "erro"), "recusou") {
			t.Fatalf("item = %v", item)
		}
		if s, err := e.st.ForOwner("dono-1").SuggestedCompanies(ctx); err != nil || len(s) != 0 {
			t.Errorf("sugeridas = %v %v", s, err)
		}
		source := e.mustCall(t, "consultar_empresa", map[string]any{"company_id": id})["sources"].([]any)[0].(map[string]any)["id"]
		for name, args := range map[string]map[string]any{
			"observar_empresa": {"company_id": id, "watched": true},
			"ativar_fonte":     {"source_id": source, "active": true},
		} {
			if _, msg := e.call(t, name, args); msg == "" {
				t.Errorf("%s devia recusar a recusada", name)
			}
		}
	})
}
