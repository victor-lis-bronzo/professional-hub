package store

import (
	"errors"
	"testing"
)

func TestMergeCompaniesMovesAllRowsNoOrphans(t *testing.T) {
	st, db := newStore(t)
	r := st.ForOwner("u1")

	keepRes := mustJob(t, r, JobInput{
		Title:          "Backend Go",
		URL:            "https://aurora.example.com/vagas/1",
		CompanyName:    "Empresa Aurora",
		CompanyWebsite: "https://aurora.example.com",
		ResearchLinks:  []LinkInput{{Label: "Pesquisa A", URL: "https://avaliacoes.example.com/aurora-a"}},
		Ratings:        map[string]Rating{RatingHours: {n(8), "bom horário"}, RatingBenefits: {n(7), "bons benefícios"}, RatingQuality: {n(8), "boa reputação"}},
	})
	dropRes := mustJob(t, r, JobInput{
		Title:          "Frontend TS",
		URL:            "https://horizonte.example.org/vagas/2",
		CompanyName:    "Consultoria Horizonte",
		CompanyWebsite: "https://horizonte.example.org",
		ResearchLinks:  []LinkInput{{Label: "Pesquisa B", URL: "https://avaliacoes.example.org/horizonte-b"}},
		Ratings:        map[string]Rating{RatingHours: {n(7), "horário ok"}, RatingBenefits: {n(8), "ótimos benefícios"}, RatingQuality: {n(7), "reputação ok"}},
	})
	keepID, dropID := keepRes.Company.ID, dropRes.Company.ID
	if keepID == dropID {
		t.Fatalf("expected distinct companies, got %s", keepID)
	}

	if _, err := r.SetCompanyWatch(ctx, dropID, true, WatchPriorityHigh, ActorAgent); err != nil {
		t.Fatal(err)
	}

	// Adiciona found_jobs em ambas.
	if err := r.tx(ctx, func(q querier) error {
		if _, err := r.upsertFoundJobReview(ctx, q, keepID, JobInput{
			Title: "Vaga F1", URL: "https://aurora.example.com/f/1", Location: "Remoto", Description: "desc",
		}, "aurora.example.com/f/1", "abaixo", Rating{n(8), "boa"}); err != nil {
			return err
		}
		_, err := r.upsertFoundJobReview(ctx, q, dropID, JobInput{
			Title: "Vaga F2", URL: "https://horizonte.example.org/f/2", Location: "Remoto", Description: "desc",
		}, "horizonte.example.org/f/2", "abaixo", Rating{n(9), "ótima"})
		return err
	}); err != nil {
		t.Fatal(err)
	}

	// Adiciona fontes (uma compartilhada com a mesma URL, outra exclusiva de drop).
	if _, err := r.AddCompanySource(ctx, keepID, "https://boards.greenhouse.io/aurora-exemplo", ActorUser); err != nil {
		t.Fatal(err)
	}
	if _, err := r.AddCompanySource(ctx, dropID, "https://boards.greenhouse.io/aurora-exemplo", ActorUser); err != nil {
		t.Fatal(err)
	}
	if _, err := r.AddCompanySource(ctx, dropID, "https://jobs.lever.co/horizonte-exemplo", ActorUser); err != nil {
		t.Fatal(err)
	}

	merged, err := r.MergeCompanies(ctx, keepID, dropID)
	if err != nil {
		t.Fatalf("MergeCompanies: %v", err)
	}
	if merged.Company.ID != keepID {
		t.Fatalf("expected kept id %s, got %s", keepID, merged.Company.ID)
	}
	if c := merged.Company; !c.Watched || c.WatchPriority != WatchPriorityHigh || c.WatchChangedBy != ActorAgent {
		t.Errorf("expected the dropped company's watch to be kept, got %v %q %q", c.Watched, c.WatchPriority, c.WatchChangedBy)
	}
	if len(merged.Jobs) != 2 {
		t.Errorf("expected 2 jobs after merge, got %d", len(merged.Jobs))
	}
	if len(merged.Company.Links) != 2 {
		t.Errorf("expected 2 links after merge, got %d", len(merged.Company.Links))
	}
	if len(merged.RatingHistory) != 6 {
		t.Errorf("expected 6 ratings in history after merge, got %d", len(merged.RatingHistory))
	}

	// Empresa antiga não existe mais.
	if _, err := r.GetCompany(ctx, dropID); !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound for dropped company, got %v", err)
	}

	// Nenhuma linha órfã referenciando dropID.
	checks := []struct {
		table string
		query string
	}{
		{"companies", `SELECT COUNT(*) FROM companies WHERE owner_id = ? AND id = ?`},
		{"jobs", `SELECT COUNT(*) FROM jobs WHERE owner_id = ? AND company_id = ?`},
		{"attachments", `SELECT COUNT(*) FROM attachments WHERE owner_id = ? AND company_id = ?`},
		{"company_ratings", `SELECT COUNT(*) FROM company_ratings WHERE owner_id = ? AND company_id = ?`},
		{"found_jobs", `SELECT COUNT(*) FROM found_jobs WHERE owner_id = ? AND company_id = ?`},
		{"company_sources", `SELECT COUNT(*) FROM company_sources WHERE owner_id = ? AND company_id = ?`},
	}
	for _, tc := range checks {
		var count int
		if err := db.QueryRowContext(ctx, tc.query, r.owner, dropID).Scan(&count); err != nil {
			t.Fatalf("count %s: %v", tc.table, err)
		}
		if count != 0 {
			t.Errorf("orphan rows in %s for dropped company: %d", tc.table, count)
		}
	}

	// Confirma found_jobs e sources movidos (com deduplicação da URL repetida).
	var foundCount, sourceCount int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM found_jobs WHERE owner_id = ? AND company_id = ?`, r.owner, keepID).Scan(&foundCount); err != nil {
		t.Fatal(err)
	}
	if foundCount != 2 {
		t.Errorf("expected 2 found_jobs on kept company, got %d", foundCount)
	}
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM company_sources WHERE owner_id = ? AND company_id = ?`, r.owner, keepID).Scan(&sourceCount); err != nil {
		t.Fatal(err)
	}
	if sourceCount != 2 {
		t.Errorf("expected 2 sources on kept company (1 shared + 1 moved), got %d", sourceCount)
	}
}

func TestMergeCompaniesRejectsSelfAndOtherOwner(t *testing.T) {
	st, _ := newStore(t)
	alice := st.ForOwner("alice")
	bob := st.ForOwner("bob")

	aliceCo := mustJob(t, alice, JobInput{
		Title:          "Backend",
		URL:            "https://aurora.example.com/1",
		CompanyName:    "Empresa Aurora",
		CompanyWebsite: "https://aurora.example.com",
	}).Company
	bobCo := mustJob(t, bob, JobInput{
		Title:          "SRE",
		URL:            "https://boreal.example.org/1",
		CompanyName:    "Empresa Boreal",
		CompanyWebsite: "https://boreal.example.org",
	}).Company

	// Mesclar com ela mesma -> ErrInvalid.
	if _, err := alice.MergeCompanies(ctx, aliceCo.ID, aliceCo.ID); !errors.Is(err, ErrInvalid) {
		t.Errorf("self merge: expected ErrInvalid, got %v", err)
	}
	// IDs vazios -> ErrInvalid.
	if _, err := alice.MergeCompanies(ctx, "", aliceCo.ID); !errors.Is(err, ErrInvalid) {
		t.Errorf("empty keepID: expected ErrInvalid, got %v", err)
	}
	if _, err := alice.MergeCompanies(ctx, aliceCo.ID, "   "); !errors.Is(err, ErrInvalid) {
		t.Errorf("empty dropID: expected ErrInvalid, got %v", err)
	}
	// Mesclar com empresa de outro dono -> ErrNotFound (em ambas as direções).
	if _, err := alice.MergeCompanies(ctx, aliceCo.ID, bobCo.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("other owner dropID: expected ErrNotFound, got %v", err)
	}
	if _, err := alice.MergeCompanies(ctx, bobCo.ID, aliceCo.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("other owner keepID: expected ErrNotFound, got %v", err)
	}

	// Ambas as empresas continuam intactas.
	if _, err := alice.GetCompany(ctx, aliceCo.ID); err != nil {
		t.Errorf("alice company should still exist: %v", err)
	}
	if _, err := bob.GetCompany(ctx, bobCo.ID); err != nil {
		t.Errorf("bob company should still exist: %v", err)
	}
}

func TestMergeCompaniesKeepsStrongestWatch(t *testing.T) {
	type watch struct {
		on       bool
		priority string
	}
	high, normal, off := watch{true, WatchPriorityHigh}, watch{true, WatchPriorityNormal}, watch{false, WatchPriorityNormal}
	for _, c := range []struct{ keep, drop, want watch }{
		{normal, high, high}, {high, normal, high}, {high, off, high}, {off, normal, normal}, {off, off, off},
		{normal, watch{false, WatchPriorityHigh}, normal}, // prioridade de quem não é observada não conta
	} {
		s, _ := newStore(t)
		r := s.ForOwner("u1")
		var ids []string
		for i, w := range []watch{c.keep, c.drop} {
			host := []string{"aurora.example.com", "horizonte.example.org"}[i]
			id := mustJob(t, r, JobInput{Title: "Dev", URL: "https://" + host + "/1", CompanyName: []string{"Empresa Aurora", "Consultoria Horizonte"}[i], CompanyWebsite: "https://" + host}).Company.ID
			if _, err := r.SetCompanyWatch(ctx, id, w.on, w.priority, ActorUser); err != nil {
				t.Fatal(err)
			}
			ids = append(ids, id)
		}
		d, err := r.MergeCompanies(ctx, ids[0], ids[1])
		if err != nil {
			t.Fatal(err)
		}
		if got := (watch{d.Company.Watched, d.Company.WatchPriority}); got != c.want {
			t.Errorf("%v + %v = %v, quero %v", c.keep, c.drop, got, c.want)
		}
	}
}
