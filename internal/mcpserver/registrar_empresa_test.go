package mcpserver

import (
	"strings"
	"testing"
)

// #180: do banco vazio até a fonte na watchlist, sem nenhuma vaga.
func TestEmpresaSemVagaDoRegistroAWatchlist(t *testing.T) {
	e := setup(t)
	if jobs, _ := e.mustCall(t, "consultar_vagas", map[string]any{})["jobs"].([]any); len(jobs) != 0 {
		t.Fatalf("o banco devia estar vazio: %v", jobs)
	}

	reg := e.mustCall(t, "registrar_empresa", map[string]any{"name": "Empresa Aurora", "website": "https://aurora.example.com"})
	company := reg["company"].(map[string]any)
	id := company["id"].(string)
	if reg["created"] != true || len(reg["warnings"].([]any)) != 0 || company["name"] != "Empresa Aurora" {
		t.Fatalf("registrar_empresa = %v", reg)
	}

	rated := e.mustCall(t, "avaliar_empresa", map[string]any{"company_id": id, "hours_score": 8, "hours_note": "horário combinado"})
	if rated["company"].(map[string]any)["id"] != id {
		t.Errorf("avaliar_empresa = %v", rated)
	}
	e.mustCall(t, "registrar_pesquisa_empresa", map[string]any{
		"company_id": id, "notes": "Anotação inventada",
		"links": []map[string]any{{"label": "Avaliações", "url": "https://reviews.example.com/aurora"}},
	})
	detail := e.mustCall(t, "consultar_empresa", map[string]any{"company_id": id})
	saved, _ := detail["company"].(map[string]any)
	if links, _ := saved["links"].([]any); len(links) != 1 || saved["notes"] != "Anotação inventada" {
		t.Errorf("pesquisa = %v", saved)
	}

	// plataforma sem leitor: a página da própria empresa
	src := e.mustCall(t, "sugerir_fonte", map[string]any{"company_id": id, "url": "https://aurora.example.com/carreiras"})
	if src["platform"] != "pagina" {
		t.Errorf("plataforma = %v, queria uma sem leitor", src["platform"])
	}
	sid := src["id"].(string)
	if src["active"] != false {
		t.Errorf("a fonte sugerida entra inativa: %v", src)
	}

	// sem observar nem ativar, a watchlist continua vazia
	if s, _ := e.mustCall(t, "consultar_watchlist", map[string]any{})["sources"].([]any); len(s) != 0 {
		t.Errorf("watchlist antes de observar: %v", s)
	}
	e.mustCall(t, "observar_empresa", map[string]any{"company_id": id, "watched": true, "priority": "alta"})
	e.mustCall(t, "ativar_fonte", map[string]any{"source_id": sid, "active": true})
	list, _ := e.mustCall(t, "consultar_watchlist", map[string]any{})["sources"].([]any)
	if len(list) != 1 || list[0].(map[string]any)["id"] != sid {
		t.Errorf("a fonte devia aparecer na watchlist: %v", list)
	}

	// repetir não duplica
	again := e.mustCall(t, "registrar_empresa", map[string]any{"name": " empresa AURORA "})
	if again["created"] != false || again["company"].(map[string]any)["id"] != id {
		t.Errorf("repetida: %v", again)
	}
	// nome igual e site diferente cria e avisa
	other := e.mustCall(t, "registrar_empresa", map[string]any{"name": "Empresa Aurora", "website": "https://outra.example.org"})
	if other["created"] != true || len(other["warnings"].([]any)) != 1 {
		t.Errorf("site diferente: %v", other)
	}
	// recusas não criam nada
	for _, args := range []map[string]any{{"name": "  "}, {"name": "X", "website": "javascript:alert(1)"}} {
		if _, msg := e.call(t, "registrar_empresa", args); msg == "" || strings.Contains(msg, "sql") {
			t.Errorf("%v devia ser recusado com mensagem clara: %q", args, msg)
		}
	}
	if _, msg := e.call(t, "consultar_empresa", map[string]any{"company_name": "X"}); msg == "" {
		t.Error("a recusa não devia criar a empresa X")
	}
}

// registrar_empresa é de escrita e do mesmo escopo das outras de empresa.
func TestRegistrarEmpresaEhDeEscrita(t *testing.T) {
	if toolScopes["registrar_empresa"] != toolScopes["avaliar_empresa"] {
		t.Errorf("escopo = %q", toolScopes["registrar_empresa"])
	}
}
