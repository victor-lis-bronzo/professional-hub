package mcpserver

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/victor-lis-bronzo/professional-hub/internal/auth"
	"github.com/victor-lis-bronzo/professional-hub/internal/store"
)

func pt(s string) *string { return &s }

// O agente escreve o currículo: quando a decisão é só dele, o teste confere a orientação que o hub entrega.
func TestExemplosDoCurriculo(t *testing.T) {
	e := setup(t)
	apply := func(t *testing.T, cv map[string]any) (map[string]any, string) {
		t.Helper()
		return e.call(t, "registrar_candidatura", map[string]any{"job_url": "https://careers.example.com/vaga/1", "job_title": "Dev", "curriculo": cv})
	}
	tailoring := str(e.mustCall(t, "obter_template_cv", nil), "adaptacao_a_vaga")

	t.Run("BR-014/E1: nome, e-mail e uma experiência bastam", func(t *testing.T) {
		if out, msg := apply(t, curriculo()); str(out, "application", "status") != store.AppPending {
			t.Errorf("%v %q", out, msg)
		}
	})
	t.Run("BR-014/E2, BR-015/E1, REQ-006/C2: o hub diz o que falta e manda perguntar, não inventar", func(t *testing.T) {
		_, msg := apply(t, map[string]any{"name": "Ana Silva", "email": "ana@example.com"})
		wants(t, msg, "faltam", "experiência", "Pergunte ao usuário", "não invente")
		if strings.Contains(msg, "e-mail") {
			t.Errorf("reclamou do que não falta: %q", msg)
		}
		wants(t, Instructions, "NUNCA invente")
	})
	t.Run("BR-023/E1: anúncio que pede inglês leva o currículo inteiro em inglês, no nível do dossiê", func(t *testing.T) {
		wants(t, tailoring, `"en" se o anúncio está em inglês, ou se ele pede inglês, mesmo como desejável`, "escreva TUDO em inglês", "Não aumente o nível de inglês")
	})
	t.Run("BR-023/E2: o pedido do usuário vale mais", func(t *testing.T) {
		wants(t, tailoring, "O pedido do usuário vale mais que esta regra")
		cv := curriculo()
		cv["lang"] = "pt"
		if out, msg := apply(t, cv); str(out, "application", "cv_data", "lang") != "pt" {
			t.Errorf("%v %q", out, msg)
		}
	})
	t.Run("BR-024/E1, REQ-006/C3: o que a vaga pede e o dossiê comprova ganha destaque", func(t *testing.T) {
		wants(t, tailoring, "O que for verdadeiro sobe para o resumo", "Se a vaga pede IA: cite pelo nome as ferramentas do dossiê", "inclua de 1 a 3 quando comprovarem")
	})
	t.Run("BR-024/E2: estudo aparece como estudo", func(t *testing.T) {
		wants(t, tailoring, "em qual contexto (trabalho ou estudo)", "estudo não vira uso profissional")
	})
	t.Run("BR-017/E1: experiência do dossiê chega ao agente como foi escrita", func(t *testing.T) {
		e := setup(t)
		e.mustCall(t, "salvar_no_perfil", map[string]any{"itens": []any{perfilItem("x", "experiencia", "Analista na Empresa Exemplo", "Cuidou do estoque", "contrato", "curriculo")}})
		i := list(e.mustCall(t, "ler_perfil", map[string]any{"para_curriculo": true}), "itens")
		if len(i) != 1 || i[0]["titulo"] != "Analista na Empresa Exemplo" || i[0]["texto"] != "Cuidou do estoque" {
			t.Errorf("%v", i)
		}
		wants(t, Instructions, "Monte o currículo só com fatos do dossiê")
	})
	t.Run("BR-017/E2, REQ-008/C4: item interno não chega a quem monta o currículo", func(t *testing.T) {
		e := setup(t)
		e.mustCall(t, "salvar_no_perfil", map[string]any{"itens": []any{
			perfilItem("a", "projetos", "Projeto aberto", "x", "link", "publico"), perfilItem("b", "projetos", "Projeto reservado", "x", "link", "interno")}})
		out, _ := json.Marshal(e.mustCall(t, "ler_perfil", map[string]any{"para_curriculo": true}))
		if !strings.Contains(string(out), "Projeto aberto") || strings.Contains(string(out), "Projeto reservado") {
			t.Errorf("%s", out)
		}
	})
}

func TestExemplosDaRevisaoDoCurriculo(t *testing.T) {
	e := setup(t)
	r := e.st.ForOwner("dono-1")
	seq := 0
	create := func(t *testing.T) (id string, review func(missing, gaps []any) map[string]any) {
		t.Helper()
		seq++
		id = str(e.mustCall(t, "registrar_candidatura", map[string]any{"job_url": fmt.Sprintf("https://careers.example.com/vaga/%d", seq), "job_title": "Dev", "curriculo": curriculo()}), "application", "id")
		return id, func(missing, gaps []any) map[string]any {
			d, _ := r.GetApplication(ctx, id)
			return map[string]any{"id": id, "cv_version": d.Application.Review.CVVersion, "language": map[string]any{"ok": true, "detail": "português"},
				"keywords": map[string]any{"present": []any{"Go"}, "missing": missing, "gaps": gaps},
				"knockout": map[string]any{"detail": "remoto", "problems": []any{}, "gaps": []any{}}, "faithful": map[string]any{"detail": "conferido", "problems": []any{}}}
		}
	}
	term := func(name string) []any {
		return []any{map[string]any{"term": name, "detail": "detalhe", "accepted": true}}
	}
	send := func(t *testing.T, id string) string {
		t.Helper()
		_, msg := e.call(t, "marcar_candidatura_enviada", map[string]any{"id": id})
		return msg
	}
	t.Run("BR-029/E1: com correção pendente, o hub recusa e diz o que corrigir", func(t *testing.T) {
		id, review := create(t)
		e.mustCall(t, "revisar_curriculo_ats", review(term("Docker"), []any{}))
		wants(t, send(t, id), "Docker")
	})
	t.Run("BR-029/E2: envio feito por fora exige motivo e fica marcado", func(t *testing.T) {
		id, _ := create(t)
		if _, err := r.SendWithoutApproval(ctx, id, ""); err == nil {
			t.Error("aceitou sem motivo")
		}
		a, err := r.SendWithoutApproval(ctx, id, "enviei pelo portal")
		d, _ := r.GetApplication(ctx, id)
		if note := d.Events[len(d.Events)-1].Note; err != nil || a.Status != store.AppSent || !strings.Contains(note, "Sem aprovação") || !strings.Contains(note, "enviei pelo portal") {
			t.Errorf("%+v %v, nota %q", a, err, note)
		}
	})
	t.Run("BR-030/E1: o agente justifica a lacuna, e só o usuário a aceita", func(t *testing.T) {
		id, review := create(t)
		if v := e.mustCall(t, "revisar_curriculo_ats", review([]any{}, term("Kubernetes"))); str(v, "state") != store.ReviewGaps {
			t.Fatalf("o agente aceitou a lacuna: %v", v)
		}
		if send(t, id) == "" {
			t.Error("enviou com lacuna aberta")
		}
		if v, err := r.SetGapAccepted(ctx, id, store.CritKeywords, "Kubernetes", true); err != nil || v.State == store.ReviewGaps {
			t.Errorf("%+v %v", v, err)
		}
	})
	t.Run("BR-030/E2: o que o usuário passou a comprovar vira correção na revisão seguinte", func(t *testing.T) {
		id, review := create(t)
		e.mustCall(t, "revisar_curriculo_ats", review([]any{}, term("Kubernetes")))
		r.SetGapAccepted(ctx, id, store.CritKeywords, "Kubernetes", true)
		if v := e.mustCall(t, "revisar_curriculo_ats", review(term("Kubernetes"), []any{})); str(v, "state") != store.ReviewFix {
			t.Errorf("%v", v)
		}
	})
	t.Run("BR-031: currículo alterado", func(t *testing.T) {
		id, review := create(t)
		old := review([]any{}, []any{})
		approve(t, e.st, "dono-1", id)
		cv := curriculo()
		cv["summary"] = "Outro resumo"
		t.Run("BR-031/E1: volta a pedir revisão", func(t *testing.T) {
			e.mustCall(t, "editar_candidatura", map[string]any{"id": id, "curriculo": cv})
			if d, _ := r.GetApplication(ctx, id); d.Application.Review.State != store.ReviewOutdated || send(t, id) == "" {
				t.Errorf("%+v", d.Application.Review)
			}
		})
		t.Run("BR-031/E2: revisão da versão antiga é recusada e pede a atual", func(t *testing.T) {
			_, msg := e.call(t, "revisar_curriculo_ats", old)
			wants(t, msg, "mudou")
		})
	})
	t.Run("BR-032/E1: currículo enviado não aceita troca de conteúdo", func(t *testing.T) {
		id, _ := create(t)
		approve(t, e.st, "dono-1", id)
		e.mustCall(t, "marcar_candidatura_enviada", map[string]any{"id": id})
		cv := curriculo()
		cv["experience"] = []any{map[string]any{"role": "Outro cargo"}}
		_, msg := e.call(t, "editar_candidatura", map[string]any{"id": id, "curriculo": cv})
		wants(t, msg, "congelado")
		if d, _ := r.GetApplication(ctx, id); strings.Contains(string(d.Application.CVData), "Outro cargo") {
			t.Error("o conteúdo mudou")
		}
	})
}

func TestExemplosDoPerfil(t *testing.T) {
	proj := func(ref, title, text string) map[string]any {
		return perfilItem(ref, "projetos", title, text, "link", "publico")
	}
	save := func(t *testing.T, e *env, items ...any) map[string]any {
		t.Helper()
		return e.mustCall(t, "salvar_no_perfil", map[string]any{"importacao": "Pasta", "itens": items})
	}
	find := func(t *testing.T, e *env, ref string) map[string]any {
		t.Helper()
		for _, i := range list(e.mustCall(t, "ler_perfil", nil), "itens") {
			if i["ref"] == ref {
				return i
			}
		}
		return nil
	}
	guide := str(setup(t).mustCall(t, "ler_perfil", nil), "como_usar")

	t.Run("BR-025/E1: o agente recebe todos os itens, inclusive os internos", func(t *testing.T) {
		e := setup(t)
		save(t, e, proj("a", "Aberto", "x"), perfilItem("b", "pontos-de-vista", "Reservado", "x", "", "interno"))
		if find(t, e, "a") == nil || find(t, e, "b") == nil {
			t.Error("faltou item")
		}
		if auth.ScopePerfilRead == toolScopes["consultar_vagas"] || auth.ScopePerfilRead == toolScopes["consultar_candidaturas"] {
			t.Error("a liberação do perfil abre vagas ou candidaturas")
		}
	})
	t.Run("BR-026: mudar o que o usuário escreveu", func(t *testing.T) {
		e := setup(t)
		r := e.st.ForOwner("dono-1")
		i, err := r.CreateProfileItem(ctx, store.ProfileItemEdit{CategoryID: pt("numeros"), Title: pt("Fechamento"), Body: pt("de 40 para 5 minutos")})
		if err != nil {
			t.Fatal(err)
		}
		change := perfilItem(i.Ref, "numeros", "Fechamento", "de 40 para 8 minutos", "planilha", "interno")
		var question string
		t.Run("BR-026/E1: vira dúvida com as duas versões", func(t *testing.T) {
			save(t, e, change)
			p, _ := r.GetProfile(ctx)
			if len(p.Questions) != 1 || find(t, e, i.Ref)["texto"] != "de 40 para 5 minutos" {
				t.Fatalf("%+v", p.Questions)
			}
			question = p.Questions[0].ID
			b, _ := json.Marshal(p.Questions[0].Changes)
			wants(t, string(b), "de 40 para 5 minutos", "de 40 para 8 minutos")
		})
		t.Run("BR-026/E2: recusada, não volta na importação seguinte", func(t *testing.T) {
			e.mustCall(t, "responder_duvida_do_perfil", map[string]any{"id": question, "aceita": false})
			save(t, e, change)
			if p, _ := r.GetProfile(ctx); len(p.Questions) != 0 || find(t, e, i.Ref)["texto"] != "de 40 para 5 minutos" {
				t.Errorf("%+v", p.Questions)
			}
		})
	})
	t.Run("BR-027/E1: nota fiscal fica de fora, com aviso", func(t *testing.T) {
		wants(t, guide, "Nunca guarde contratos, notas fiscais", "o que você deixou de fora e por quê")
	})
	t.Run("BR-027/E2: na dúvida sobre sigilo, pergunta antes de guardar", func(t *testing.T) {
		wants(t, guide, "nomes sob sigilo", "pergunte ao usuário na conversa ANTES de enviar")
	})
	t.Run("regras-de-publicacao/T1: número sem prova vira dúvida e não chega ao currículo", func(t *testing.T) {
		e := setup(t)
		save(t, e, perfilItem("n", "numeros", "Vendas", "Cresceram 40%", "", "publico"))
		p, _ := e.st.ForOwner("dono-1").GetProfile(ctx)
		cv, _ := json.Marshal(e.mustCall(t, "ler_perfil", map[string]any{"para_curriculo": true}))
		if len(p.Questions) != 1 || strings.Contains(string(cv), "40%") {
			t.Errorf("%d dúvidas, currículo: %s", len(p.Questions), cv)
		}
	})
	t.Run("BR-028/E1: categoria nova só existe se o usuário aceitar", func(t *testing.T) {
		e := setup(t)
		r := e.st.ForOwner("dono-1")
		save(t, e, perfilItem("v", "Trabalho voluntário", "Aulas", "x", "", "publico"))
		p, _ := r.GetProfile(ctx)
		if len(p.Categories) != 10 || len(p.Questions) != 1 {
			t.Fatalf("%d categorias, %d dúvidas", len(p.Categories), len(p.Questions))
		}
		r.AnswerProfileQuestion(ctx, p.Questions[0].ID, true)
		if p, _ = r.GetProfile(ctx); len(p.Categories) != 11 || p.Categories[10].Name != "Trabalho voluntário" {
			t.Errorf("%+v", p.Categories)
		}
	})
	t.Run("BR-028/E2: item de categoria escondida continua valendo para o agente", func(t *testing.T) {
		e := setup(t)
		r := e.st.ForOwner("dono-1")
		save(t, e, proj("a", "Leitor de notas", "x"))
		p, _ := r.GetProfile(ctx)
		hidden := true
		for _, c := range p.Categories {
			if c.Slug == "projetos" {
				if _, err := r.UpdateProfileCategory(ctx, c.ID, store.ProfileCategoryEdit{Hidden: &hidden}); err != nil {
					t.Fatal(err)
				}
			}
		}
		if find(t, e, "a") == nil {
			t.Error("o item sumiu para o agente")
		}
	})
	t.Run("REQ-008/C1: a importação entra com a origem e sai inteira de uma vez", func(t *testing.T) {
		e := setup(t)
		imp := str(save(t, e, proj("a", "Um", "x"), proj("b", "Dois", "x")), "importacao_id")
		if i := find(t, e, "a"); i["origem"] != "exemplo.md" {
			t.Errorf("%v", i)
		}
		if _, err := e.st.ForOwner("dono-1").UndoProfileImport(ctx, imp); err != nil || find(t, e, "a") != nil || find(t, e, "b") != nil {
			t.Errorf("sobrou item: %v", err)
		}
	})
	t.Run("REQ-008/C2: importar de novo não repete nem desfaz o que o usuário fez", func(t *testing.T) {
		e := setup(t)
		r := e.st.ForOwner("dono-1")
		items := []any{proj("a", "Um", "da pasta"), proj("b", "Dois", "da pasta"), proj("c", "Três", "da pasta")}
		save(t, e, items...)
		if _, err := r.UpdateProfileItem(ctx, find(t, e, "a")["id"].(string), store.ProfileItemEdit{Body: pt("do usuário")}); err != nil {
			t.Fatal(err)
		}
		if _, err := r.TrashProfileItem(ctx, find(t, e, "b")["id"].(string), store.ActorUser); err != nil {
			t.Fatal(err)
		}
		save(t, e, items...)
		if n := len(list(e.mustCall(t, "ler_perfil", nil), "itens")); n != 2 || find(t, e, "a")["texto"] != "do usuário" || find(t, e, "b") != nil {
			t.Errorf("%d itens, a = %v, b = %v", n, find(t, e, "a"), find(t, e, "b"))
		}
	})
	t.Run("REQ-008/C3: pelo agente ou baixando, saem todos os itens", func(t *testing.T) {
		e := setup(t)
		save(t, e, proj("a", "Um", "texto um"), perfilItem("b", "pontos-de-vista", "Dois", "texto dois", "", "interno"))
		md, err := e.st.ForOwner("dono-1").ExportProfile(ctx)
		if err != nil || find(t, e, "a")["texto"] != "texto um" || find(t, e, "b")["texto"] != "texto dois" {
			t.Errorf("pelo agente: %v", err)
		}
		wants(t, md, "texto um", "texto dois", "- Referência: a", "- Referência: b")
	})
}
