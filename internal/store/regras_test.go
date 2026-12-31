package store

import (
	"errors"
	"testing"
)

func TestModeloEPipeline(t *testing.T) {
	t.Run("modelo-de-dominio/T1: o banco recusa candidatura sem vaga e vaga sem empresa", func(t *testing.T) {
		_, d := newStore(t)
		for _, q := range []string{
			`INSERT INTO jobs (id, owner_id, company_id, title, title_key, url, url_key, origin, status, created_at, updated_at) VALUES ('j','o','nenhuma','t','t','u','u','agente','para_revisar','x','x')`,
			`INSERT INTO applications (id, owner_id, job_id, status, cv_data, cv_template_version, cv_compiler_version, created_at, updated_at) VALUES ('a','o','nenhuma','pendente','{}','v2','c','x','x')`,
		} {
			if _, err := d.Exec(q); err == nil {
				t.Errorf("aceito: %s", q)
			}
		}
	})
	t.Run("modelo-de-dominio/T2: um dono não lê a vaga nem a candidatura de outro", func(t *testing.T) {
		s, _ := newStore(t)
		a := newApplication(t, s.ForOwner("alice"), "")
		bob := s.ForOwner("bob")
		if _, err := bob.GetApplication(ctx, a.ID); !errors.Is(err, ErrNotFound) {
			t.Errorf("candidatura: %v", err)
		}
		if _, err := bob.GetJob(ctx, a.JobID); !errors.Is(err, ErrNotFound) {
			t.Errorf("vaga: %v", err)
		}
	})
	t.Run("pipeline-de-vagas/T1: vaga aprovada só vira candidatada quando a candidatura é enviada", func(t *testing.T) {
		s, _ := newStore(t)
		r := s.ForOwner("u1")
		j := mustJob(t, r, JobInput{Title: "Dev", URL: "https://careers.example.com/1", CompanyName: "Empresa Exemplo"}).Job
		if _, err := r.TransitionJob(ctx, j.ID, JobApproved, ActorUser, ""); err != nil {
			t.Fatal(err)
		}
		in := appInput("", "")
		in.JobID = j.ID
		res, err := r.CreateApplication(ctx, in)
		if err != nil {
			t.Fatal(err)
		}
		if d, _ := r.GetJob(ctx, j.ID); d.Job.Status != JobApproved {
			t.Errorf("com a candidatura pendente: %s", d.Job.Status)
		}
		if _, err := r.SendWithoutApproval(ctx, res.Application.ID, "enviei pelo site"); err != nil {
			t.Fatal(err)
		}
		if d, _ := r.GetJob(ctx, j.ID); d.Job.Status != JobApplied {
			t.Errorf("com a candidatura enviada: %s", d.Job.Status)
		}
	})
	t.Run("pipeline-de-vagas/T2: candidatura pendente não pula para entrevista", func(t *testing.T) {
		s, _ := newStore(t)
		r := s.ForOwner("u1")
		if _, err := r.TransitionApplication(ctx, newApplication(t, r, "").ID, AppInterview, ActorUser, ""); !errors.Is(err, ErrTransition) {
			t.Errorf("%v", err)
		}
	})
}
