package store

import "testing"

// Candidatura pendente desta vaga não é tentativa, mesmo quando há mais de uma (#141).
func TestTentativasNaoContamAsPendentesDaVaga(t *testing.T) {
	s, _ := newStore(t)
	r := s.ForOwner("u1")
	const url = "https://careers.example.com/v/1"
	first, err := r.CreateApplication(ctx, appInput(url, "Dev"))
	if err != nil {
		t.Fatal(err)
	}
	add := func(id, jobID, status string) {
		t.Helper()
		if _, err := s.db.ExecContext(ctx, `INSERT INTO applications (id, owner_id, job_id, status, cv_data, cv_template_version, cv_compiler_version, created_at, updated_at)
			SELECT ?, owner_id, ?, ?, cv_data, cv_template_version, cv_compiler_version, created_at, updated_at FROM applications WHERE id = ?`,
			id, jobID, status, first.Application.ID); err != nil {
			t.Fatal(err)
		}
	}
	want := func(id string, n int) {
		t.Helper()
		d, err := r.GetJob(ctx, id)
		if err != nil || d.Job.PastAttempts != n {
			t.Errorf("ficha: tentativas = %d, esperava %d (%v)", d.Job.PastAttempts, n, err)
		}
		js, err := r.ListJobs(ctx, JobFilter{})
		if err != nil {
			t.Fatal(err)
		}
		for _, j := range js {
			if j.ID == id && j.PastAttempts != n {
				t.Errorf("lista: tentativas = %d, esperava %d", j.PastAttempts, n)
			}
		}
	}
	job := first.Application.JobID
	want(job, 0)
	add("pendente-2", job, AppPending)
	want(job, 0)
	add("enviada-1", job, AppSent)
	want(job, 1)

	// em outra vaga da mesma empresa, contam todas as desta
	other, err := r.CreateApplication(ctx, appInput("https://careers.example.com/v/2", "Dev 2"))
	if err != nil {
		t.Fatal(err)
	}
	want(other.Application.JobID, 3)
}
