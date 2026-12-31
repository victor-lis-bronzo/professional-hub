package store

import "testing"

// A lista de candidaturas leva as etapas marcadas de ontem em diante (#153). O relógio do teste está em 21/12/2026.
func TestListaDeCandidaturasLevaEtapasMarcadas(t *testing.T) {
	s, _ := newStore(t)
	r := s.ForOwner("dono")
	with := mustApp(t, r, "https://careers.exemplo.com.br/vaga/1", "Analista")
	without := mustApp(t, r, "https://careers.exemplo.com.br/vaga/2", "Dev")
	note := func(app, when string) ApplicationNote {
		t.Helper()
		n, err := r.AddNote(ctx, NoteInput{ApplicationID: app, Kind: NoteInterview, Title: "Entrevista", HappenedAt: when})
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	note(with.ID, "2026-12-29T14:00:00-03:00")
	note(with.ID, "2026-12-20") // ontem em UTC ainda pode ser hoje para quem olha
	note(with.ID, "2026-12-19")
	gone := note(with.ID, "2026-12-30")
	if err := r.DeleteNote(ctx, gone.ID); err != nil {
		t.Fatal(err)
	}
	note(without.ID, "2026-12-10")

	list, err := r.ListApplications(ctx, "")
	if err != nil || len(list) != 2 {
		t.Fatalf("lista: %d %v", len(list), err)
	}
	for _, a := range list {
		if a.ID == without.ID && len(a.Scheduled) != 0 {
			t.Errorf("só etapas passadas: %+v", a.Scheduled)
		}
		if a.ID == with.ID && (len(a.Scheduled) != 2 || a.Scheduled[0].HappenedAt != "2026-12-20" || a.Scheduled[1] != ScheduledNote{NoteInterview, "2026-12-29T17:00:00.000Z"}) {
			t.Errorf("etapas marcadas: %+v", a.Scheduled)
		}
	}
	if other, _ := s.ForOwner("outro").ListApplications(ctx, ""); len(other) != 0 {
		t.Errorf("outro dono vê %d candidaturas", len(other))
	}
}
