package mcpserver

import (
	"encoding/json"
	"os/exec"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/victor-lis-bronzo/professional-hub/internal/store"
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

	t.Run("BR-054/E2 cada ferramenta executa e ela continua só sugerida", func(t *testing.T) {
		tools, err := setup(t).session.ListTools(ctx, nil)
		if err != nil {
			t.Fatal(err)
		}
		for _, tool := range tools.Tools {
			t.Run(tool.Name, func(t *testing.T) {
				e := setup(t)
				w := suggestedWorld(t, e)
				calls, ok := w.calls(t, e)[tool.Name]
				if !ok {
					t.Fatalf("%s não tem entrada neste teste: avalie a ferramenta nova contra a BR-054", tool.Name)
				}
				for _, c := range calls {
					res, err := e.session.CallTool(ctx, &mcp.CallToolParams{Name: tool.Name, Arguments: c.args})
					if err != nil {
						t.Fatalf("erro de protocolo: %v", err)
					}
					var text string
					if tc, ok := res.Content[0].(*mcp.TextContent); ok {
						text = tc.Text
					}
					// recusa só a esperada: esquema ou argumento errado não provam nada
					if res.IsError != (c.refused != "") || !strings.Contains(text, c.refused) {
						t.Fatalf("%v: erro=%v %s", c.args, res.IsError, text)
					}
					if !res.IsError {
						var out struct {
							Itens []map[string]any `json:"itens"`
						}
						b, _ := json.Marshal(res.StructuredContent)
						json.Unmarshal(b, &out)
						for _, item := range out.Itens {
							if msg := str(item, "erro"); (msg != "") != (c.itemErr != "") || !strings.Contains(msg, c.itemErr) {
								t.Fatalf("%v: item %v", c.args, item)
							}
						}
					}
					w.still(t, e, tool.Name)
				}
			})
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

// world é um hub com a Oficina Exemplo sugerida e, dela, tudo o que uma ferramenta pode mirar:
// página, vagas, candidatura, vaga coletada e item do perfil.
type world struct {
	company, source, job, waiting, app, found, item, doubt string
}

// still confere que ela continua só sugerida, sem página ligada e sem leitura.
func (w world) still(t *testing.T, e *env, after string) {
	t.Helper()
	c := e.mustCall(t, "consultar_empresa", map[string]any{"company_id": w.company})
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

func scored(args map[string]any) map[string]any {
	for _, k := range []string{"hours", "benefits", "quality"} {
		args[k+"_score"], args[k+"_note"] = 8, "Relato inventado."
	}
	return args
}

func oficinaJob(slug string) map[string]any {
	return scored(map[string]any{"title": "Desenvolvedora " + slug, "url": "https://jobs.lever.co/oficina-exemplo/" + slug, "company_name": "Oficina Exemplo"})
}

func suggestedWorld(t *testing.T, e *env) (w world) {
	t.Helper()
	r := e.st.ForOwner("dono-1")
	w.company = str(suggestItems(e, t, suggestionArgs("Oficina Exemplo"))[0].(map[string]any), "company_id")
	w.source = str(e.mustCall(t, "consultar_empresa", map[string]any{"company_id": w.company})["sources"].([]any)[0].(map[string]any), "id")
	if _, err := r.SaveCriteria(ctx, store.CriteriaInput{Name: "Fase 1", Description: "remoto, júnior", Activate: true}); err != nil {
		t.Fatal(err)
	}
	w.job = str(e.mustCall(t, "registrar_vaga", oficinaJob("1")), "job", "id")
	w.waiting = str(e.mustCall(t, "registrar_vaga", oficinaJob("2")), "job", "id")
	if _, err := r.TransitionJob(ctx, w.waiting, store.JobApproved, store.ActorUser, ""); err != nil {
		t.Fatal(err)
	}
	w.app = str(e.mustCall(t, "registrar_candidatura", e.comOrigens(t, map[string]any{"job_id": w.job, "curriculo": curriculo()})), "application", "id")
	if err := r.RecordCollection(ctx, w.source, 1, []store.CollectedJob{{Title: "Desenvolvedora Go Júnior", URL: "https://jobs.lever.co/oficina-exemplo/9",
		Location: "Brasil", Description: collectedText, Facts: `{"work_mode":{"value":"remoto","origin":"texto"}}`}}); err != nil {
		t.Fatal(err)
	}
	w.found = foundIn(t, e, store.FoundNew)[0].ID
	p, err := r.GetProfile(ctx)
	if err != nil {
		t.Fatal(err)
	}
	title := "Oficina Exemplo"
	item, err := r.CreateProfileItem(ctx, store.ProfileItemEdit{CategoryID: pt(p.Categories[0].ID), Title: &title})
	if err != nil {
		t.Fatal(err)
	}
	w.item = item.ID
	saved := e.mustCall(t, "salvar_no_perfil", map[string]any{"itens": []any{map[string]any{"id": w.item, "texto": "Quero trabalhar na Oficina Exemplo."}}})
	w.doubt = str(saved["itens"].([]any)[0].(map[string]any), "question_id")
	if w.doubt == "" {
		t.Fatalf("sem dúvida: %v", saved)
	}
	return w
}

type toolCall struct {
	args    map[string]any
	refused string // trecho do erro esperado; vazio: a chamada tem de dar certo
	itemErr string // idem, em cada item das respostas item a item
}

// calls são os argumentos de cada ferramenta, mirando a empresa sugerida sempre que ela aceita
// empresa, vaga, página ou algo delas.
func (w world) calls(t *testing.T, e *env) map[string][]toolCall {
	t.Helper()
	ok := func(args ...map[string]any) (out []toolCall) {
		for _, a := range args {
			out = append(out, toolCall{args: a})
		}
		return out
	}
	none := ok(map[string]any{})
	company := map[string]any{"company_id": w.company}
	job := map[string]any{"id": w.job}
	app := map[string]any{"id": w.app}
	version := str(e.mustCall(t, "consultar_candidatura", app), "application", "ats_review", "cv_version")
	// a busca do pedido em curso, para responder_vagas
	search := str(e.mustCall(t, "proximas_vagas", map[string]any{}), "busca_id")
	answer := func(a map[string]any) map[string]any {
		a["id"] = w.found
		return map[string]any{"busca_id": search, "respostas": []any{a}}
	}
	pdf := ok(app)
	for _, bin := range []string{"typst", "pdftotext", "pdftoppm"} {
		if _, err := exec.LookPath(bin); err != nil {
			t.Logf("%s não instalado: ver_pdf_curriculo não gera o PDF", bin)
			pdf[0].refused = "indisponível"
		}
	}
	approve(t, e.st, "dono-1", w.app) // para marcar_candidatura_enviada
	return map[string][]toolCall{
		"ler_criterio_ativo":          none,
		"consultar_criterios":         none,
		"salvar_criterio":             ok(map[string]any{"motivo": "o usuário pediu", "name": "Oficina Exemplo", "description": "vagas da Oficina Exemplo", "active": true}),
		"checar_vaga":                 ok(map[string]any{"url": "https://jobs.lever.co/oficina-exemplo/1", "company_name": "Oficina Exemplo"}),
		"registrar_vaga":              ok(oficinaJob("3"), scored(map[string]any{"found_id": w.found})),
		"consultar_vagas":             ok(map[string]any{"company_id": w.company}),
		"consultar_vaga":              ok(job),
		"editar_vaga":                 ok(map[string]any{"id": w.job, "title": "Desenvolvedora Go"}),
		"avaliar_vaga":                ok(scored(map[string]any{"id": w.job})),
		"sugerir_descarte_vaga":       ok(map[string]any{"id": w.job, "motivo": "pede presença"}),
		"proximas_vagas":              ok(map[string]any{"novo_pedido": true}),
		"responder_vagas":             ok(answer(map[string]any{"sugerir": scored(map[string]any{"compat_score": 8, "compat_note": "bate com o perfil"})})),
		"consultar_coletadas":         ok(map[string]any{"found_id": w.found}),
		"dispensar_coletada":          ok(map[string]any{"id": w.found, "motivo": "não serve"}),
		"registrar_empresa":           ok(map[string]any{"name": "Oficina Exemplo", "website": "https://oficina.example"}),
		"sugerir_empresas":            {{args: map[string]any{"empresas": []any{suggestionArgs("Oficina Exemplo")}}, itemErr: "já está sugerida"}},
		"consultar_empresa":           ok(company),
		"avaliar_empresa":             ok(map[string]any{"company_id": w.company, "hours_score": 9, "hours_note": "horário combinado"}),
		"registrar_pesquisa_empresa":  ok(map[string]any{"company_id": w.company, "notes": "anotação", "links": []any{map[string]any{"url": "https://oficina.example/sobre"}}}),
		"consultar_watchlist":         none,
		"buscar_agora":                {{args: map[string]any{}, refused: "desligada"}},
		"consultar_busca":             none,
		"consultar_alertas_email":     none,
		"testar_alerta_email":         {{args: map[string]any{"codigo": alertReader, "emails": []any{jobEmail("2026-12-29", "Vagas", "Analista")}}}},
		"salvar_alerta_email":         {{args: map[string]any{"nome": "LinkedIn", "remetentes": []any{"vagas@example.com"}, "codigo": alertReader, "emails": []any{jobEmail("2026-12-29", "Vagas", "Analista")}}}},
		"mudar_horario_da_busca":      ok(map[string]any{"horarios": []string{"06:00"}}),
		"sugerir_fonte":               ok(map[string]any{"company_id": w.company, "url": "https://oficina.example/carreiras"}),
		"registrar_verificacao_fonte": ok(map[string]any{"source_id": w.source, "result": "ok", "count": 3}),
		"observar_empresa": {
			{args: map[string]any{"company_id": w.company, "watched": true}, refused: "só o usuário escolhe"},
			{args: map[string]any{"company_id": w.company, "watched": false}},
		},
		"ativar_fonte": {
			{args: map[string]any{"source_id": w.source, "active": true}, refused: "só o usuário escolhe"},
			{args: map[string]any{"source_id": w.source, "active": false}},
		},
		"obter_template_cv": none,
		"validar_curriculo": ok(curriculo()),
		"registrar_candidatura": ok(e.comOrigens(t, map[string]any{"job_url": "https://jobs.lever.co/oficina-exemplo/4", "job_title": "Analista",
			"company_name": "Oficina Exemplo", "curriculo": curriculo()})),
		"editar_candidatura":                ok(e.comOrigens(t, map[string]any{"id": w.app, "curriculo": curriculo()})),
		"marcar_candidatura_enviada":        ok(app),
		"consultar_candidaturas":            none,
		"consultar_candidatura":             ok(app),
		"contexto_candidatura":              ok(map[string]any{"job_id": w.job}),
		"registrar_anotacao_candidatura":    ok(map[string]any{"application_id": w.app, "kind": "nota", "body": "A Oficina Exemplo respondeu."}),
		"consultar_aprovadas_sem_curriculo": none,
		"registrar_andamento_curriculo":     ok(map[string]any{"job_id": w.waiting, "estado": "fazendo"}),
		"revisar_curriculo_ats": ok(map[string]any{"id": w.app, "cv_version": version,
			"language": map[string]any{"ok": true, "detail": "português"},
			"keywords": map[string]any{"present": []any{"Go"}, "missing": []any{}, "gaps": []any{}},
			"knockout": map[string]any{"detail": "remoto", "problems": []any{}, "gaps": []any{}},
			"faithful": map[string]any{"detail": "conferido", "problems": []any{}}}),
		"paginas_para_varrer": none,
		"registrar_varrida":   {{args: map[string]any{"paginas": []any{map[string]any{"id": w.source, "vagas": []any{}}}}, itemErr: "não está em paginas_para_varrer"}},
		// sem citar a sugerida: outra empresa entra, e a página dela não serve de atalho
		"adicionar_empresa": {
			{args: map[string]any{"nome": "Casa Brisa"}},
			{args: map[string]any{"nome": "Casa Brisa", "pagina_de_vagas": "https://www.jobs.lever.co/oficina-exemplo"}, refused: "já está na Oficina Exemplo"},
		},
		"ver_pdf_curriculo":          pdf,
		"ler_perfil":                 none,
		"salvar_no_perfil":           ok(map[string]any{"itens": []any{map[string]any{"categoria": "projetos", "titulo": "Oficina Exemplo", "texto": "Projeto inventado."}}}),
		"descartar_item_do_perfil":   ok(map[string]any{"id": w.item}),
		"responder_duvida_do_perfil": ok(map[string]any{"id": w.doubt, "aceita": true}),
	}
}
