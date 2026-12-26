package store

import (
	"errors"
	"strings"
	"testing"
	"time"
)

// Casos achados na revisão do perfil (PR #65).

const oculto = VisibilityInternal

func newRepo(t *testing.T) *Repo {
	t.Helper()
	s, _ := newStore(t)
	return s.ForOwner("a")
}

func TestItensDiferentesNaoSeAtropelam(t *testing.T) {
	r := newRepo(t)
	save(t, r, agentItem("exp/a", "experiencia", "Desenvolvedor", "Empresa A", "", oculto), agentItem("exp/b", "experiencia", "Desenvolvedor", "Empresa B", "", oculto))
	_, res := save(t, r, agentItem("", "habilidades", "C", "", "", oculto), agentItem("", "habilidades", "C++", "", "", oculto),
		agentItem("", "habilidades", "C#", "", "", oculto), agentItem("", "habilidades", "c #", "outro", "", oculto))
	wantResult(t, res, ProfileCreated, ProfileCreated, ProfileCreated, ProfileFailed)
	if n := len(profile(t, r).Items); n != 5 {
		t.Errorf("%d itens, quer 5", n)
	}
}

func TestDesfazerGuardaAEdicaoDoUsuarioEOrdemDasImportacoes(t *testing.T) {
	r := newRepo(t)
	save(t, r, agentItem("x", "projetos", "X", "v0", "", oculto))
	imp, _ := save(t, r, agentItem("x", "projetos", "X", "v1", "", oculto))
	if _, err := r.UpdateProfileItem(ctx, item(t, r, "x").ID, ProfileItemEdit{Body: p("meu texto")}); err != nil {
		t.Fatal(err)
	}
	lote := agentItem("x", "projetos", "X2", "meu texto", "", oculto)
	lote.Confirmed = true
	if _, _, err := r.SaveProfileItems(ctx, imp.ID, "", []ProfileAgentItem{lote}); err != nil {
		t.Fatal(err)
	}
	if _, err := r.UndoProfileImport(ctx, imp.ID); err != nil {
		t.Fatal(err)
	}
	if i := item(t, r, "x"); i.Body != "meu texto" || i.Title != "X" {
		t.Errorf("item = %+v", i)
	}
	for _, ordem := range [][]int{{0, 1}, {1, 0}} {
		r := newRepo(t)
		um, _ := save(t, r, agentItem("y", "projetos", "Y", "v1", "", oculto))
		dois, _ := save(t, r, agentItem("y", "projetos", "Y", "v2", "", oculto))
		ids := []string{um.ID, dois.ID}
		for _, k := range ordem {
			if _, err := r.UndoProfileImport(ctx, ids[k]); err != nil {
				t.Fatal(err)
			}
		}
		if n := len(profile(t, r).Items); n != 0 {
			t.Errorf("ordem %v: sobraram %d itens", ordem, n)
		}
	}
}

func TestDesfazerNaoTravaEmCategoriaApagada(t *testing.T) {
	r := newRepo(t)
	c, _ := r.CreateProfileCategory(ctx, "Minha", "")
	save(t, r, agentItem("x", "Minha", "X", "v", "", oculto))
	muda := agentItem("x", "projetos", "X", "v2", "", oculto)
	imp, _ := save(t, r, muda)
	if err := r.DeleteProfileCategory(ctx, c.ID); err != nil {
		t.Fatal(err)
	}
	if u, err := r.UndoProfileImport(ctx, imp.ID); err != nil || u.Reverted != 1 || item(t, r, "x").Body != "v" {
		t.Errorf("desfazer = %+v, %v", u, err)
	}
}

func TestNumeroNovoNaoHerdaProvaEDuvidaMostraOQueApaga(t *testing.T) {
	r := newRepo(t)
	_, res := save(t, r, agentItem("n", "numeros", "Vendas", "Cresceram 40%", "", oculto))
	r.AnswerProfileQuestion(ctx, res[0].QuestionID, true)
	_, res = save(t, r, agentItem("n", "numeros", "Vendas", "Cresceram 90%", "", oculto))
	wantResult(t, res, ProfileAsked)

	i, _ := r.CreateProfileItem(ctx, ProfileItemEdit{CategoryID: p("projetos"), Title: p("P"), Body: p("meu texto longo")})
	save(t, r, agentItem(i.Ref, "projetos", "P", "", "", oculto))
	for _, q := range profile(t, r).Questions {
		if q.ItemID == i.ID && (len(q.Changes) == 0 || q.Changes[0].From != "meu texto longo" || q.Changes[0].To != "") {
			t.Errorf("a dúvida esconde o que apaga: %+v", q.Changes)
		}
	}
}

func TestDuvidaNaoPassaPorCimaDoUsuario(t *testing.T) {
	r := newRepo(t)
	_, res := save(t, r, agentItem("", "numeros", "Vendas", "Cresceram 40%", "", oculto))
	r.CreateProfileItem(ctx, ProfileItemEdit{CategoryID: p("numeros"), Title: p("Vendas"), Body: p("meu")})
	if _, err := r.AnswerProfileQuestion(ctx, res[0].QuestionID, true); !errors.Is(err, ErrNotFound) {
		t.Errorf("a proposta antiga ainda vale: %v", err)
	}
	// o usuário editou o texto enquanto a dúvida só pedia para publicar
	save(t, r, agentItem("x", "textos", "X", "antigo", "", oculto))
	_, res = save(t, r, agentItem("x", "textos", "X", "antigo", "", VisibilityPublic))
	r.UpdateProfileItem(ctx, item(t, r, "x").ID, ProfileItemEdit{Body: p("novo")})
	r.AnswerProfileQuestion(ctx, res[0].QuestionID, true)
	if i := item(t, r, "x"); i.Body != "novo" || i.Visibility != VisibilityPublic {
		t.Errorf("item = %+v", i)
	}
}

func TestDuvidaDeCategoriaEntreImportacoesERenomeada(t *testing.T) {
	r := newRepo(t)
	_, um := save(t, r, agentItem("a", "Nova", "A", "", "", oculto))
	dois, res := save(t, r, agentItem("b", "Nova", "B", "", "", oculto))
	if res[0].QuestionID != um[0].QuestionID {
		t.Fatalf("o id da dúvida mudou: %s e %s", um[0].QuestionID, res[0].QuestionID)
	}
	r.UndoProfileImport(ctx, dois.ID)
	out, err := r.AnswerProfileQuestion(ctx, um[0].QuestionID, true)
	if err != nil || len(out) != 1 {
		t.Fatalf("aceitar = %+v, %v", out, err)
	}
	c := profile(t, r).Categories[10]
	r.UpdateProfileCategory(ctx, c.ID, ProfileCategoryEdit{Name: p("Outro nome")})
	_, res = save(t, r, agentItem("c", "Nova", "C", "", "", oculto))
	wantResult(t, res, ProfileCreated)
}

func TestRespostaNaoGuardaConteudoETituloLongoVale(t *testing.T) {
	s, d := newStore(t)
	r := s.ForOwner("a")
	_, res := save(t, r, agentItem("n", "numeros", "Vendas", "SEGREDO 40%", "", oculto))
	out, _ := r.AnswerProfileQuestion(ctx, res[0].QuestionID, true)
	r.TrashProfileItem(ctx, out[0].ID, ActorUser)
	s.PurgeTrash(ctx, time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC))
	var n int
	d.QueryRow(`SELECT COUNT(*) FROM profile_questions WHERE proposal <> '' OR reason <> '' OR subject <> ''`).Scan(&n)
	if n != 0 {
		t.Error("conteúdo apagado continua na dúvida respondida")
	}
	if _, err := r.CreateProfileItem(ctx, ProfileItemEdit{CategoryID: p("projetos"), Title: p(strings.Repeat("a", 295))}); err != nil {
		t.Errorf("título longo: %v", err)
	}
}

func TestReferenciaDoTituloNaoDerrubaOLote(t *testing.T) {
	r := newRepo(t)
	_, res := save(t, r, agentItem("", "numeros", "Vendas", "Cresceram 40%", "", oculto))
	out, _ := r.AnswerProfileQuestion(ctx, res[0].QuestionID, true)
	r.UpdateProfileItem(ctx, out[0].ID, ProfileItemEdit{Title: p("Vendas do mês")})
	save(t, r, agentItem("projetos/leitor", "projetos", "Leitor", "", "", oculto))
	r.UpdateProfileItem(ctx, item(t, r, "projetos/leitor").ID, ProfileItemEdit{Title: p("Outro")})
	_, res = save(t, r, agentItem("", "numeros", "Vendas", "", "", oculto), agentItem("", "projetos", "Leitor", "", "", oculto))
	if len(res) != 2 || len(profile(t, r).Items) != 2 {
		t.Errorf("resultados = %+v", res)
	}
}

func TestRefNovaNaoJuntaNemGravaItemInvalido(t *testing.T) {
	r := newRepo(t)
	a := agentItem("", "experiencia", "Desenvolvedor", "Empresa A", "", oculto)
	b := agentItem("exp/b", "experiencia", "Desenvolvedor", "Empresa B", "", oculto)
	_, res := save(t, r, a, b)
	wantResult(t, res, ProfileCreated, ProfileCreated)
	_, res = save(t, r, a, b) // importar de novo não repete nem fica ambíguo
	wantResult(t, res, ProfileUnchanged, ProfileUnchanged)
	// dois itens do usuário com o mesmo título: a ref diz que este é outro
	for range 2 {
		r.CreateProfileItem(ctx, ProfileItemEdit{CategoryID: p("experiencia"), Title: p("Analista"), Body: p("meu")})
	}
	_, res = save(t, r, agentItem("exp/c", "experiencia", "Analista", "Empresa C", "", oculto))
	wantResult(t, res, ProfileCreated)

	_, res = save(t, r, agentItem("", "projetos", "X", "", "", oculto))
	_, res = save(t, r, agentItem(strings.Repeat("r", 400), "projetos", "X", "", "", oculto))
	wantResult(t, res, ProfileFailed)
	if _, err := r.UpdateProfileItem(ctx, item(t, r, "projetos/x").ID, ProfileItemEdit{Body: p("meu")}); err != nil {
		t.Errorf("o item ficou com ref inválida: %v", err)
	}
}

func TestCategoriaNovaNaoPerdeItemDeMesmoTitulo(t *testing.T) {
	r := newRepo(t)
	_, res := save(t, r, agentItem("", "Nova", "Dev", "Empresa A", "", oculto), agentItem("", "Nova", "Dev", "Empresa B", "", oculto))
	wantResult(t, res, ProfileAsked, ProfileFailed)
}

func TestLoteNaoEscreveDuasVezesNoMesmoItem(t *testing.T) {
	r := newRepo(t)
	save(t, r, agentItem("n/c", "projetos", "Dev", "antigo", "", oculto))
	_, res := save(t, r, agentItem("", "projetos", "Dev", "primeiro", "", oculto), agentItem("n/c", "projetos", "Dev", "segundo", "", oculto))
	wantResult(t, res, ProfileUpdated, ProfileFailed)
}
