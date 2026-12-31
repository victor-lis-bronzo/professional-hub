package db

import "testing"

// A migração 0022 devolve à situação anterior só as vagas candidatadas sem envio (BR-040).
func TestMigracaoDevolveVagasCandidatadasSemEnvio(t *testing.T) {
	d := openBefore(t, "0022")
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := d.Exec(q, args...); err != nil {
			t.Fatal(err)
		}
	}
	const at = "2026-12-01T00:00:00Z"
	seedCompany(t, d, "c1", "u1", "Empresa Exemplo")
	seedCompany(t, d, "c2", "u2", "Empresa Exemplo")
	type event struct{ kind, from, to, note string }
	situacao := func(from, to, note string) event { return event{"situacao", from, to, note} }
	job := func(owner, id, status string, apps [][2]string, events ...event) {
		t.Helper()
		company := map[string]string{"u1": "c1", "u2": "c2"}[owner]
		seedJob(t, d, seedJobRow{id: id, owner: owner, company: company, title: id, createdAt: at, updatedAt: at})
		exec(`UPDATE jobs SET status = ? WHERE id = ?`, status, id)
		for i, a := range apps {
			exec(`INSERT INTO applications (id, owner_id, job_id, status, cv_data, cv_template_version, cv_compiler_version, sent_at, created_at, updated_at)
				VALUES (?, ?, ?, ?, '{}', 'v1', 'v1', ?, ?, ?)`, id+"-a"+string(rune('0'+i)), owner, id, a[0], a[1], at, at)
		}
		for i, e := range events {
			exec(`INSERT INTO status_events (id, owner_id, entity_type, entity_id, kind, from_status, to_status, actor, note, created_at)
				VALUES (?, ?, 'vaga', ?, ?, ?, ?, 'agente', ?, ?)`, id+"-e"+string(rune('0'+i)), owner, id, e.kind, e.from, e.to, e.note, at)
		}
	}
	pending, sent, archived := [2]string{"pendente", ""}, [2]string{"enviada", at}, [2]string{"arquivada", ""}
	created := situacao("", "para_revisar", "")
	registered := func(from string) event { return situacao(from, "candidatada", "candidatura registrada") }

	job("u1", "revisar", "candidatada", [][2]string{pending}, created, registered("para_revisar"))
	job("u1", "aprovada", "candidatada", [][2]string{pending}, created, situacao("para_revisar", "aprovada", ""), registered("aprovada"))
	job("u1", "descartada", "candidatada", [][2]string{pending}, created, situacao("para_revisar", "descartada", "longe demais"), registered("descartada"))
	job("u1", "sugerida", "candidatada", [][2]string{pending}, created, event{"descarte_sugerido", "para_revisar", "para_revisar", "exige presença"},
		situacao("para_revisar", "descartada", ""), registered("descartada"))
	job("u1", "nasceu", "candidatada", [][2]string{pending}, situacao("", "candidatada", ""))
	job("u1", "sem-historico", "candidatada", [][2]string{pending})
	job("u1", "desistiu", "candidatada", [][2]string{archived}, created, registered("para_revisar"))
	job("u2", "outro-dono", "candidatada", [][2]string{pending}, created, situacao("para_revisar", "aprovada", ""), registered("aprovada"))
	// estas ficam como estão
	job("u1", "enviada", "candidatada", [][2]string{sent}, created, registered("para_revisar"))
	job("u1", "enviada-e-nova", "candidatada", [][2]string{sent, pending}, created, registered("para_revisar"))
	job("u1", "enviada-arquivada", "candidatada", [][2]string{{"arquivada", at}}, created, registered("para_revisar"))
	job("u1", "nunca-candidatada", "aprovada", nil, created, situacao("para_revisar", "aprovada", ""))

	if err := Migrate(d); err != nil {
		t.Fatal(err)
	}
	for id, want := range map[string][2]string{
		"revisar": {"para_revisar", ""}, "aprovada": {"aprovada", ""}, "descartada": {"descartada", "longe demais"},
		"sugerida": {"descartada", "exige presença"}, "nasceu": {"para_revisar", ""}, "sem-historico": {"para_revisar", ""},
		"desistiu": {"para_revisar", ""}, "outro-dono": {"aprovada", ""},
		"enviada": {"candidatada", ""}, "enviada-e-nova": {"candidatada", ""}, "enviada-arquivada": {"candidatada", ""},
		"nunca-candidatada": {"aprovada", ""},
	} {
		var status, reason, updated string
		if err := d.QueryRow(`SELECT status, discard_reason, updated_at FROM jobs WHERE id = ?`, id).Scan(&status, &reason, &updated); err != nil {
			t.Fatal(err)
		}
		if status != want[0] || reason != want[1] {
			t.Errorf("%s: %q %q, quero %q", id, status, reason, want)
		}
		// só quem mudou ganha um evento do sistema, e ele é o último do histórico
		var from, to, actor, when string
		err := d.QueryRow(`SELECT from_status, to_status, actor, created_at FROM status_events
			WHERE entity_id = ? ORDER BY id DESC LIMIT 1`, id).Scan(&from, &to, &actor, &when)
		if err != nil {
			t.Fatalf("%s: %v", id, err)
		}
		if fixed := updated != at; fixed != (actor == "sistema") || fixed && (from != "candidatada" || to != status || len(when) != len(at)) {
			t.Errorf("%s: último evento %s → %s por %s em %s", id, from, to, actor, when)
		}
	}
}
