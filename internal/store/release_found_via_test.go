package store

import (
	"errors"
	"testing"
)

// A vaga barrada pela nota da empresa e liberada pelo usuário continua achada pelo hub.
func TestVagaDoHubLiberadaContinuaDoColetor(t *testing.T) {
	s := newScene(t)
	first, err := s.r.CreateJob(ctx, JobInput{Title: "Dev", URL: "https://vagas.example.com/0", CompanyName: "Empresa Aurora"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.r.SetCompanyWatch(ctx, first.Company.ID, true, ActorUser); err != nil {
		t.Fatal(err)
	}
	src, err := s.r.AddCompanySource(ctx, first.Company.ID, "https://boards.greenhouse.io/aurora", ActorUser)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.r.DeleteJob(ctx, first.Job.ID); err != nil {
		t.Fatal(err)
	}
	const barred = "https://boards.greenhouse.io/aurora/jobs/2"
	if err := s.r.RecordCollection(ctx, src.ID, 1, []CollectedJob{{Title: "Dev Web", URL: barred, Facts: `{}`}}); err != nil {
		t.Fatal(err)
	}
	// barrada só pela nota da empresa e liberada pelo usuário
	found, err := s.r.ListFound(ctx, FoundNew)
	if err != nil || len(found) != 1 {
		t.Fatal(found, err)
	}
	three, eight := 3, 8
	bad := ratings(&three, &eight, &eight)
	bad[RatingCompat] = Rating{Score: &eight, Note: "combina"}
	if _, err := s.r.CreateJob(ctx, JobInput{FoundID: found[0].ID, Ratings: bad}); !errors.Is(err, ErrBelowMinimum) {
		t.Fatalf("queria barrada: %v", err)
	}
	released, err := s.r.Release(ctx, found[0].ID, "o time é outro")
	if err != nil || released.FoundVia != FoundViaCollector {
		t.Fatalf("liberada = %q %v", released.FoundVia, err)
	}
}
