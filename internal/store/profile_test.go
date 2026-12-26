package store

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func p(s string) *string { return &s }

func agentItem(ref, cat, title, body, proof, vis string) ProfileAgentItem {
	return ProfileAgentItem{Ref: ref, Category: cat, Fields: ProfileItemEdit{Title: p(title), Body: p(body), Proof: p(proof),
		Status: p(ProfileConfirmed), Visibility: p(vis)}}
}

func save(t *testing.T, r *Repo, items ...ProfileAgentItem) (ProfileImport, []ProfileAgentResult) {
	t.Helper()
	imp, res, err := r.SaveProfileItems(ctx, "", "Dossiê", items)
	if err != nil {
		t.Fatal(err)
	}
	return imp, res
}

func wantResult(t *testing.T, res []ProfileAgentResult, want ...string) {
	t.Helper()
	if len(res) != len(want) {
		t.Fatalf("%d resultados, quer %d: %+v", len(res), len(want), res)
	}
	for i, w := range want {
		if res[i].Result != w {
			t.Errorf("item %d: %q, quer %q (%s)", i, res[i].Result, w, res[i].Detail)
		}
	}
}

func profile(t *testing.T, r *Repo) Profile {
	t.Helper()
	p, err := r.GetProfile(ctx)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func item(t *testing.T, r *Repo, ref string) ProfileItem {
	t.Helper()
	for _, i := range profile(t, r).Items {
		if i.Ref == ref {
			return i
		}
	}
	t.Fatalf("item %s não está no perfil", ref)
	return ProfileItem{}
}

func TestPerfilTemDezCategoriasProntasUmaVezSo(t *testing.T) {
	s, d := newStore(t)
	r := s.ForOwner("a")
	profile(t, r)
	if pf := profile(t, r); len(pf.Categories) != 10 || pf.Categories[0].Slug != "quem-sou" || !pf.Categories[9].Builtin {
		t.Fatalf("categorias = %+v", pf.Categories)
	}
	if n := count(t, d, "profile_categories"); n != 10 {
		t.Errorf("%d categorias no banco, quer 10", n)
	}
}

func TestImportarDuasVezesNaoRepete(t *testing.T) {
	s, _ := newStore(t)
	r := s.ForOwner("a")
	items := []ProfileAgentItem{
		agentItem("projeto/leitor", "projetos", "Leitor de notas", "Aplicativo em Go", "github.com/exemplo", VisibilityPublic),
		agentItem("", "Habilidades", "Go", "Uso todo dia", "", VisibilityResume),
	}
	_, res := save(t, r, items...)
	wantResult(t, res, ProfileCreated, ProfileCreated)
	_, res = save(t, r, items...)
	wantResult(t, res, ProfileUnchanged, ProfileUnchanged)
	pf := profile(t, r)
	if len(pf.Items) != 2 || len(pf.Imports) != 1 {
		t.Errorf("itens = %d, importações com mudança = %d; quer 2 e 1", len(pf.Items), len(pf.Imports))
	}
	// o que o agente escreveu, o agente atualiza
	items[0].Fields.Body = p("Aplicativo em Go e React")
	_, res = save(t, r, items[0])
	wantResult(t, res, ProfileUpdated)
}

func TestItemInvalidoNaoImpedeOsOutros(t *testing.T) {
	s, _ := newStore(t)
	r := s.ForOwner("a")
	ruim := agentItem("x", "projetos", "Ruim", "", "", "secreto")
	_, res := save(t, r, ruim, agentItem("y", "projetos", "Bom", "", "", VisibilityPublic), agentItem("z", "", "Sem categoria", "", "", VisibilityPublic),
		agentItem("w", "projetos", "  ", "", "", VisibilityPublic))
	wantResult(t, res, ProfileFailed, ProfileCreated, ProfileFailed, ProfileFailed)
	if n := len(profile(t, r).Items); n != 1 {
		t.Errorf("%d itens, quer 1", n)
	}
	if _, _, err := r.SaveProfileItems(ctx, "", "", nil); !errors.Is(err, ErrInvalid) {
		t.Errorf("lote vazio: %v", err)
	}
	if _, _, err := r.SaveProfileItems(ctx, "", "", make([]ProfileAgentItem, MaxProfileBatch+1)); !errors.Is(err, ErrInvalid) {
		t.Errorf("lote grande demais: %v", err)
	}
}

func TestAgentePerguntaAntesDeTrocarOQueOUsuarioEscreveu(t *testing.T) {
	s, _ := newStore(t)
	r := s.ForOwner("a")
	i, err := r.CreateProfileItem(ctx, ProfileItemEdit{CategoryID: p("numeros"), Title: p("Fechamento diário"), Body: p("De 40 para 5 minutos")})
	if err != nil {
		t.Fatal(err)
	}
	if i.Origin != ActorUser || i.Visibility != VisibilityInternal || i.Ref != "numeros/fechamento-diario" {
		t.Errorf("item do usuário = %+v", i)
	}
	mudanca := agentItem(i.Ref, "numeros", "Fechamento diário", "De 40 para 8 minutos", "planilha", VisibilityInternal)
	_, res := save(t, r, mudanca)
	wantResult(t, res, ProfileAsked)
	if item(t, r, i.Ref).Body != "De 40 para 5 minutos" {
		t.Error("o item mudou sem a resposta do usuário")
	}
	_, again := save(t, r, mudanca)
	wantResult(t, again, ProfileAsked)
	qs := profile(t, r).Questions
	if len(qs) != 1 || qs[0].Kind != "conflito" || again[0].QuestionID != res[0].QuestionID {
		t.Fatalf("dúvidas = %+v", qs)
	}
	if len(qs[0].Changes) != 2 || qs[0].Changes[0].From != "De 40 para 5 minutos" || qs[0].Changes[0].To != "De 40 para 8 minutos" {
		t.Errorf("mudanças = %+v", qs[0].Changes)
	}
	// uma proposta diferente troca a dúvida aberta
	mudanca.Fields.Body = p("De 40 para 9 minutos")
	save(t, r, mudanca)
	qs = profile(t, r).Questions
	if len(qs) != 1 {
		t.Fatalf("%d dúvidas, quer 1", len(qs))
	}
	if _, err := r.AnswerProfileQuestion(ctx, qs[0].ID, false); err != nil {
		t.Fatal(err)
	}
	_, res = save(t, r, mudanca)
	wantResult(t, res, ProfileAnswered) // recusada não volta
	if _, err := r.AnswerProfileQuestion(ctx, qs[0].ID, true); !errors.Is(err, ErrNotFound) {
		t.Errorf("responder de novo: %v", err)
	}
	// confirmada na conversa, passa
	mudanca.Confirmed = true
	_, res = save(t, r, mudanca)
	wantResult(t, res, ProfileUpdated)
	if got := item(t, r, i.Ref); got.Body != "De 40 para 9 minutos" || got.Origin != ActorUser {
		t.Errorf("depois de confirmar = %+v", got)
	}
}

func TestAceitarADuvidaAplicaAProposta(t *testing.T) {
	s, _ := newStore(t)
	r := s.ForOwner("a")
	save(t, r, agentItem("t", "textos", "Resumo", "Desenvolvo sistemas", "", VisibilityInternal))
	_, res := save(t, r, agentItem("t", "textos", "Resumo", "Desenvolvo sistemas", "", VisibilityPublic))
	wantResult(t, res, ProfileAsked)
	if q := profile(t, r).Questions[0]; q.Kind != "visibilidade" || !strings.Contains(q.Question, "público") {
		t.Errorf("dúvida = %+v", q)
	}
	if _, err := r.AnswerProfileQuestion(ctx, res[0].QuestionID, true); err != nil {
		t.Fatal(err)
	}
	if got := item(t, r, "t"); got.Visibility != VisibilityPublic {
		t.Errorf("visibilidade = %s", got.Visibility)
	}
	// deixar menos visível não precisa de resposta
	_, res = save(t, r, agentItem("t", "textos", "Resumo", "Desenvolvo sistemas", "", VisibilityInternal))
	wantResult(t, res, ProfileUpdated)
}

func TestNumeroSemProvaViraDuvida(t *testing.T) {
	s, _ := newStore(t)
	r := s.ForOwner("a")
	_, res := save(t, r,
		agentItem("a", "numeros", "Vendas", "Cresceram 40%", "", VisibilityInternal),
		agentItem("b", "numeros", "Acessos", "Cresceram 40%", "painel de 2025", VisibilityInternal),
		agentItem("c", "projetos", "Site", "Feito em 2024-05 com EC2 e v2 da API, em https://example.com/9", "", VisibilityInternal),
		agentItem("d", "regras", "Prazo", "Esperar 90 dias", "", VisibilityInternal),
	)
	wantResult(t, res, ProfileAsked, ProfileCreated, ProfileCreated, ProfileCreated)
	out, err := r.AnswerProfileQuestion(ctx, res[0].QuestionID, true)
	if err != nil {
		t.Fatal(err)
	}
	wantResult(t, out, ProfileCreated)
	if got := item(t, r, "a"); !strings.HasPrefix(got.Proof, "Confirmado por você em 21/12/2026") {
		t.Errorf("prova = %q", got.Proof)
	}
	_, res = save(t, r, agentItem("a", "numeros", "Vendas", "Cresceram 40%", "", VisibilityInternal))
	wantResult(t, res, ProfileUnchanged) // e a prova não se perde
}

func TestCategoriaNovaEsperaOUsuario(t *testing.T) {
	s, _ := newStore(t)
	r := s.ForOwner("a")
	um := agentItem("v1", "Trabalho voluntário", "Aulas", "Aulas de programação", "", VisibilityPublic)
	um.Confirmed = true // nem confirmado o agente cria categoria: registra a resposta
	_, res := save(t, r, um, agentItem("v2", "trabalho voluntario", "Mutirão", "Limpeza da praça", "", VisibilityPublic))
	wantResult(t, res, ProfileAsked, ProfileAsked)
	pf := profile(t, r)
	if len(pf.Categories) != 10 || len(pf.Items) != 0 || len(pf.Questions) != 1 || len(pf.Questions[0].NewItems) != 2 {
		t.Fatalf("perfil = %+v", pf)
	}
	out, err := r.AnswerProfileQuestion(ctx, pf.Questions[0].ID, true)
	if err != nil {
		t.Fatal(err)
	}
	wantResult(t, out, ProfileCreated, ProfileCreated)
	pf = profile(t, r)
	if len(pf.Categories) != 11 || pf.Categories[10].Items != 2 || pf.Categories[10].Builtin {
		t.Errorf("categorias = %+v", pf.Categories)
	}
	// recusada, não volta
	_, res = save(t, r, agentItem("e", "Esportes", "Corrida", "", "", VisibilityPublic))
	r.AnswerProfileQuestion(ctx, res[0].QuestionID, false)
	_, res = save(t, r, agentItem("e", "Esportes", "Corrida", "", "", VisibilityPublic))
	wantResult(t, res, ProfileAnswered)
}

func TestDesfazerImportacao(t *testing.T) {
	s, _ := newStore(t)
	r := s.ForOwner("a")
	save(t, r, agentItem("velho", "projetos", "Velho", "antes", "", VisibilityPublic))
	imp, _ := save(t, r,
		agentItem("velho", "projetos", "Velho", "depois", "", VisibilityPublic),
		agentItem("novo", "projetos", "Novo", "x", "", VisibilityPublic),
		agentItem("mexido", "projetos", "Mexido", "x", "", VisibilityPublic),
		agentItem("duvida", "numeros", "Dúvida", "50 vendas", "", VisibilityPublic))
	if imp.Items != 3 {
		t.Errorf("a importação diz %d itens, quer 3", imp.Items)
	}
	if _, err := r.UpdateProfileItem(ctx, item(t, r, "mexido").ID, ProfileItemEdit{Body: p("meu texto")}); err != nil {
		t.Fatal(err)
	}
	u, err := r.UndoProfileImport(ctx, imp.ID)
	if err != nil {
		t.Fatal(err)
	}
	if u != (ProfileUndo{Removed: 1, Reverted: 1, Kept: 1}) {
		t.Errorf("desfazer = %+v", u)
	}
	pf := profile(t, r)
	if len(pf.Items) != 2 || len(pf.Questions) != 0 || item(t, r, "velho").Body != "antes" || item(t, r, "mexido").Body != "meu texto" {
		t.Errorf("perfil depois de desfazer = %+v", pf)
	}
	if _, err := r.UndoProfileImport(ctx, imp.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("desfazer de novo: %v", err)
	}
	if _, _, err := r.SaveProfileItems(ctx, imp.ID, "", []ProfileAgentItem{agentItem("z", "projetos", "Z", "", "", VisibilityPublic)}); !errors.Is(err, ErrInvalid) {
		t.Errorf("continuar importação desfeita: %v", err)
	}
	// importar de novo traz de volta o que foi desfeito, sem repetir
	imp2, res := save(t, r, agentItem("novo", "projetos", "Novo", "y", "", VisibilityPublic))
	wantResult(t, res, ProfileCreated)
	if u, _ = r.UndoProfileImport(ctx, imp2.ID); u.Removed != 1 {
		t.Errorf("desfazer a segunda = %+v", u)
	}
}

func TestItemDescartadoNaoVoltaNaImportacao(t *testing.T) {
	s, d := newStore(t)
	r := s.ForOwner("a")
	a := agentItem("a", "projetos", "A", "", "", VisibilityPublic)
	b := agentItem("", "projetos", "B", "", "", VisibilityPublic)
	_, res := save(t, r, a, b)
	for _, x := range res {
		if _, err := r.TrashProfileItem(ctx, x.ID, ActorUser); err != nil {
			t.Fatal(err)
		}
	}
	_, res = save(t, r, a, b)
	wantResult(t, res, ProfileInTrash, ProfileInTrash)
	tr, err := r.ListTrash(ctx)
	if err != nil || len(tr) != 2 || tr[0].Kind != "perfil" {
		t.Fatalf("lixeira = %+v, %v", tr, err)
	}
	if err := r.RestoreFromTrash(ctx, "perfil", res[0].ID); err != nil {
		t.Fatal(err)
	}
	if h, _ := r.ProfileItemHistory(ctx, res[0].ID); len(h) != 3 || h[0].Action != "restaurado" {
		t.Errorf("histórico = %+v", h)
	}
	// nem depois de a lixeira esvaziar
	if _, err := s.PurgeTrash(ctx, time.Date(2027, 6, 1, 0, 0, 0, 0, time.UTC)); err != nil {
		t.Fatal(err)
	}
	if n := count(t, d, "profile_items"); n != 1 {
		t.Errorf("%d itens no banco, quer 1", n)
	}
	_, res = save(t, r, b)
	wantResult(t, res, ProfileInTrash)
}

func TestUsuarioTrocaOTituloEAImportacaoAchaOMesmoItem(t *testing.T) {
	s, _ := newStore(t)
	r := s.ForOwner("a")
	in := agentItem("", "projetos", "Leitor", "", "", VisibilityPublic)
	_, res := save(t, r, in)
	if _, err := r.UpdateProfileItem(ctx, res[0].ID, ProfileItemEdit{Title: p("Leitor de notas")}); err != nil {
		t.Fatal(err)
	}
	_, res = save(t, r, in)
	wantResult(t, res, ProfileAsked)
	if n := len(profile(t, r).Items); n != 1 {
		t.Errorf("%d itens, quer 1", n)
	}
}

func TestCategoriasDoUsuario(t *testing.T) {
	s, _ := newStore(t)
	r := s.ForOwner("a")
	c, err := r.CreateProfileCategory(ctx, "Trabalho voluntário", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.CreateProfileCategory(ctx, "trabalho  VOLUNTARIO", ""); !errors.Is(err, ErrInvalid) {
		t.Errorf("nome repetido: %v", err)
	}
	i, err := r.CreateProfileItem(ctx, ProfileItemEdit{CategoryID: &c.ID, Title: p("Aulas")})
	if err != nil {
		t.Fatal(err)
	}
	if err := r.DeleteProfileCategory(ctx, c.ID); !errors.Is(err, ErrInvalid) {
		t.Errorf("apagar com item: %v", err)
	}
	if _, err := r.UpdateProfileItem(ctx, i.ID, ProfileItemEdit{CategoryID: p(profile(t, r).Categories[3].ID)}); err != nil {
		t.Fatal(err)
	}
	if err := r.DeleteProfileCategory(ctx, c.ID); err != nil {
		t.Errorf("apagar vazia: %v", err)
	}
	proj := profile(t, r).Categories[3]
	if err := r.DeleteProfileCategory(ctx, proj.ID); !errors.Is(err, ErrInvalid) {
		t.Errorf("apagar pronta: %v", err)
	}
	hidden := true
	if _, err := r.UpdateProfileCategory(ctx, proj.ID, ProfileCategoryEdit{Name: p("Coisas que fiz"), Hidden: &hidden}); err != nil {
		t.Fatal(err)
	}
	// renomeada e escondida, o agente ainda a acha pelo nome de fábrica
	_, res := save(t, r, agentItem("n", "Projetos", "Novo", "", "", VisibilityPublic))
	wantResult(t, res, ProfileCreated)
	if got := profile(t, r).Categories[3]; got.Items != 2 || !got.Hidden || got.Name != "Coisas que fiz" {
		t.Errorf("categoria = %+v", got)
	}
}

func TestPerfilIsoladoPorDono(t *testing.T) {
	s, _ := newStore(t)
	a, b := s.ForOwner("a"), s.ForOwner("b")
	it, err := a.CreateProfileItem(ctx, ProfileItemEdit{CategoryID: p("projetos"), Title: p("Segredo")})
	if err != nil {
		t.Fatal(err)
	}
	imp, res := save(t, a, agentItem("n", "numeros", "N", "50 vendas", "", VisibilityPublic), agentItem("p", "projetos", "P", "", "", VisibilityPublic))
	cat := profile(t, a).Categories[3].ID
	if pf := profile(t, b); len(pf.Items)+len(pf.Questions)+len(pf.Imports) != 0 {
		t.Errorf("dono b vê %+v", pf)
	}
	for nome, f := range map[string]func() error{
		"editar":      func() error { _, e := b.UpdateProfileItem(ctx, it.ID, ProfileItemEdit{Title: p("x")}); return e },
		"lixeira":     func() error { _, e := b.TrashProfileItem(ctx, it.ID, ActorUser); return e },
		"histórico":   func() error { _, e := b.ProfileItemHistory(ctx, it.ID); return e },
		"categoria":   func() error { _, e := b.UpdateProfileCategory(ctx, cat, ProfileCategoryEdit{Name: p("x")}); return e },
		"apagar cat.": func() error { return b.DeleteProfileCategory(ctx, cat) },
		"responder":   func() error { _, e := b.AnswerProfileQuestion(ctx, res[0].QuestionID, true); return e },
		"desfazer":    func() error { _, e := b.UndoProfileImport(ctx, imp.ID); return e },
		"continuar":   func() error { _, _, e := b.SaveProfileItems(ctx, imp.ID, "", []ProfileAgentItem{{}}); return e },
		"restaurar":   func() error { return b.RestoreFromTrash(ctx, "perfil", it.ID) },
	} {
		if err := f(); !errors.Is(err, ErrNotFound) {
			t.Errorf("%s com o dono errado: %v, quer não encontrado", nome, err)
		}
	}
	if _, err := b.CreateProfileItem(ctx, ProfileItemEdit{CategoryID: &cat, Title: p("x")}); !errors.Is(err, ErrInvalid) {
		t.Errorf("criar na categoria de outro dono: %v", err)
	}
	porID := agentItem("", "projetos", "x", "", "", VisibilityPublic)
	porID.ID = it.ID
	_, res = save(t, b, porID)
	wantResult(t, res, ProfileFailed)
	if item(t, a, it.Ref).Title != "Segredo" {
		t.Error("o item do dono a mudou")
	}
}

func TestExportarPerfilTrazTudo(t *testing.T) {
	s, _ := newStore(t)
	r := s.ForOwner("a")
	save(t, r, agentItem("n", "numeros", "Vendas", "Cresceram 40%", "painel", VisibilityInternal))
	hidden := true
	r.UpdateProfileCategory(ctx, profile(t, r).Categories[5].ID, ProfileCategoryEdit{Hidden: &hidden})
	md, err := r.ExportProfile(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range []string{"## Números", "### Vendas", "Cresceram 40%", "- Prova: painel", "- Visibilidade: interno", "- Referência: n"} {
		if !strings.Contains(md, w) {
			t.Errorf("falta %q em:\n%s", w, md)
		}
	}
}
