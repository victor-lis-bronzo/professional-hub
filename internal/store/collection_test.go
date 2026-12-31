package store

import (
	"testing"
	"time"
)

// Vaga coletada que virou vaga e foi para a lixeira: a limpeza apaga a vaga, e a coletada
// fica, para o coletor não a trazer de volta.
func TestPurgeTrashComVagaColetada(t *testing.T) {
	s := newScene(t)
	j, err := s.r.CreateJob(ctx, JobInput{Title: "Dev", URL: "https://boards.greenhouse.io/aurora/jobs/0", CompanyName: "Empresa Aurora"})
	if err != nil {
		t.Fatal(err)
	}
	src, err := s.r.AddCompanySource(ctx, j.Company.ID, "https://boards.greenhouse.io/aurora", ActorUser)
	if err != nil {
		t.Fatal(err)
	}
	const url = "https://boards.greenhouse.io/aurora/jobs/1"
	if err := s.r.RecordCollection(ctx, src.ID, 1, []CollectedJob{{Title: "Dev Go", URL: url}}); err != nil {
		t.Fatal(err)
	}
	found, err := s.r.ListFound(ctx, FoundNew)
	if err != nil || len(found) != 1 {
		t.Fatal(found, err)
	}
	res, err := s.r.CreateJob(ctx, JobInput{FoundID: found[0].ID})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.r.DeleteJob(ctx, res.Job.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.r.s.PurgeTrash(ctx, time.Now().Add(24*time.Hour)); err != nil {
		t.Fatalf("limpeza da lixeira: %v", err)
	}
	if trash, err := s.r.ListTrash(ctx); err != nil || len(trash) != 0 {
		t.Errorf("lixeira = %v %v", trash, err)
	}
	if f, err := s.r.ListFound(ctx, FoundPromoted); err != nil || len(f) != 1 || f[0].JobID != "" {
		t.Errorf("coletada = %+v %v", f, err)
	}
	if urls, err := s.r.UnknownURLs(ctx, []string{url}); err != nil || len(urls) != 0 {
		t.Errorf("a vaga apagada voltaria: %v %v", urls, err)
	}
}
