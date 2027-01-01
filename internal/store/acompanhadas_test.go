package store

import (
	"testing"
)

// A lista de Acompanhadas mostra a última leitura boa da página que falhou e as vagas novas
// de cada uma, só as do dono (tela-acompanhadas/T2).
func TestAcompanhadasUltimaLeituraBoaEVagasNovas(t *testing.T) {
	st, _ := newStore(t)
	ctx := t.Context()
	r, other := st.ForOwner("alice"), st.ForOwner("bob")
	c, _, _, err := r.CreateCompany(ctx, "Empresa Aurora", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.SetCompanyWatch(ctx, c.ID, true, ActorUser); err != nil {
		t.Fatal(err)
	}
	src, err := r.AddCompanySource(ctx, c.ID, "https://jobs.lever.co/aurora", ActorUser)
	if err != nil {
		t.Fatal(err)
	}
	source := func(repo *Repo) []WatchlistSource {
		t.Helper()
		w, err := repo.GetWatchlist(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if len(w.Companies) == 0 {
			return nil
		}
		return w.Companies[0].Sources
	}
	if got := source(r)[0]; got.LastOKAt != "" || got.NewCount != 0 {
		t.Fatalf("antes da primeira leitura: %+v", got)
	}
	jobs := []CollectedJob{
		{Title: "Desenvolvedora Júnior", URL: "https://example.com/v/1"},
		{Title: "Analista Júnior", URL: "https://example.com/v/2"},
		{Title: "Vaga cortada", URL: "https://example.com/v/3", Reason: "fora do Brasil"},
	}
	if err := r.RecordCollection(ctx, src.ID, 3, jobs); err != nil {
		t.Fatal(err)
	}
	read := source(r)[0]
	if read.LastOKAt == "" || read.LastOKAt != read.LastCheckedAt || read.NewCount != 2 {
		t.Fatalf("depois da leitura boa: %+v", read)
	}
	if err := r.RecordCollectionError(ctx, src.ID, "a página não respondeu"); err != nil {
		t.Fatal(err)
	}
	if got := source(r)[0]; got.LastOKAt != read.LastOKAt || got.Status != SourceStatusError {
		t.Errorf("a falha não apaga a última leitura boa: %+v", got)
	}
	if err := r.RecordPartialCollection(ctx, src.ID, 2, 9, nil); err != nil {
		t.Fatal(err)
	}
	if got := source(r)[0]; got.LastOKAt != read.LastOKAt {
		t.Errorf("pela metade não conta como leitura boa: %+v", got)
	}
	if got := source(other); got != nil {
		t.Errorf("outro dono vê as páginas: %+v", got)
	}
}

// "Nome repetido": a consulta acha a empresa pelo nome como o cadastro acharia, sem criar
// nada nem mostrar a de outro dono (tela-acompanhadas/T5).
func TestEmpresaPeloNome(t *testing.T) {
	st, db := newStore(t)
	ctx := t.Context()
	r := st.ForOwner("alice")
	c, _, _, err := r.CreateCompany(ctx, "Instituto Módelo", "https://modelo.example.com")
	if err != nil {
		t.Fatal(err)
	}
	got, err := r.FindCompanyByName(ctx, "  instituto modelo ")
	if err != nil || got == nil || got.ID != c.ID {
		t.Fatalf("mesmo nome: %+v %v", got, err)
	}
	for _, name := range []string{"Porto Névoa"} {
		if got, err := r.FindCompanyByName(ctx, name); err != nil || got != nil {
			t.Errorf("%s: %+v %v", name, got, err)
		}
	}
	if got, err := st.ForOwner("bob").FindCompanyByName(ctx, "Instituto Módelo"); err != nil || got != nil {
		t.Errorf("outro dono: %+v %v", got, err)
	}
	if _, err := r.FindCompanyByName(ctx, "  "); err == nil {
		t.Error("nome vazio deve ser recusado")
	}
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM companies`).Scan(&n); err != nil || n != 1 {
		t.Errorf("a consulta criou empresa: %d %v", n, err)
	}
}

// Em Todas, a linha diz quantas vagas foram aprovadas e quantas estão para decidir; a
// barrada pelo mínimo não está para decidir (tela-acompanhadas/T6).
func TestContasDaLinhaDeTodas(t *testing.T) {
	st, db := newStore(t)
	ctx := t.Context()
	r := st.ForOwner("alice")
	c, _, _, err := r.CreateCompany(ctx, "Rede Costa Azul", "")
	if err != nil {
		t.Fatal(err)
	}
	for i, status := range []string{JobApproved, JobToReview, JobToReview} {
		if _, err := db.Exec(`INSERT INTO jobs (id, owner_id, company_id, title, title_key, url, url_key, status, origin, created_at, updated_at)
			VALUES (?, 'alice', ?, 'Dev', 'dev', 'https://example.com', ?, ?, 'agente', 't', 't')`, i, c.ID, i, status); err != nil {
			t.Fatal(err)
		}
	}
	counts := func() (int, int, int) {
		t.Helper()
		cs, err := r.ListCompanySummaries(ctx)
		if err != nil || len(cs) != 1 {
			t.Fatal(cs, err)
		}
		return cs[0].JobCount, cs[0].ApprovedCount, cs[0].ReviewCount
	}
	if jobs, approved, review := counts(); jobs != 3 || approved != 1 || review != 2 {
		t.Errorf("jobs=%d approved=%d review=%d", jobs, approved, review)
	}
	hours := 6
	if _, err := r.SaveCriteria(ctx, CriteriaInput{Name: "Horário", Description: "mínimo", Role: RoleRequired, Minimums: &Minimums{Hours: &hours}, Activate: true}); err != nil {
		t.Fatal(err)
	}
	score := 3
	if _, _, err := r.RateCompanyMany(ctx, c.ID, map[string]Rating{RatingHours: {Score: &score, Note: "Nota inventada."}}, nil, nil, ActorUser); err != nil {
		t.Fatal(err)
	}
	if _, approved, review := counts(); approved != 1 || review != 0 {
		t.Errorf("abaixo do mínimo: approved=%d review=%d", approved, review)
	}
	if cs, err := st.ForOwner("bob").ListCompanySummaries(ctx); err != nil || len(cs) != 0 {
		t.Errorf("outro dono: %+v %v", cs, err)
	}
}
