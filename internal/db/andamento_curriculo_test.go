package db

import "testing"

// A migração 0027 só cria o andamento do currículo: com vagas no banco ou sem elas,
// nada se perde.
func TestMigracaoDoAndamentoDoCurriculo(t *testing.T) {
	for name, seeded := range map[string]bool{"banco vazio": false, "banco com dados": true} {
		t.Run(name, func(t *testing.T) {
			d := openBefore(t, "0027")
			if seeded {
				seedCompany(t, d, "c1", "u1", "Empresa Aurora")
				seedJob(t, d, seedJobRow{id: "j1", owner: "u1", company: "c1", title: "Dev", createdAt: "2026-12-01T00:00:00Z", updatedAt: "2026-12-01T00:00:00Z"})
			}
			if err := Migrate(d); err != nil {
				t.Fatal(err)
			}
			var jobs, progress int
			if err := d.QueryRow(`SELECT (SELECT COUNT(*) FROM jobs), (SELECT COUNT(*) FROM resume_progress)`).Scan(&jobs, &progress); err != nil {
				t.Fatal(err)
			}
			if want := map[bool]int{true: 1}[seeded]; jobs != want || progress != 0 {
				t.Errorf("vagas = %d, andamentos = %d", jobs, progress)
			}
		})
	}
}
