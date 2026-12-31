package db

import "testing"

// A migração 0028 só acrescenta a origem das afirmações: com candidaturas no banco ou
// sem elas, nada se perde.
func TestMigracaoDaOrigemDasAfirmacoes(t *testing.T) {
	for name, seeded := range map[string]bool{"banco vazio": false, "banco com dados": true} {
		t.Run(name, func(t *testing.T) {
			d := openBefore(t, "0028")
			if seeded {
				seedCompany(t, d, "c1", "u1", "Empresa Aurora")
				seedJob(t, d, seedJobRow{id: "j1", owner: "u1", company: "c1", title: "Dev", createdAt: "2026-12-01T00:00:00Z", updatedAt: "2026-12-01T00:00:00Z"})
				if _, err := d.Exec(`INSERT INTO applications (id, owner_id, job_id, status, cv_data, cv_template_version, cv_compiler_version, notes, created_at, updated_at)
					VALUES ('a1','u1','j1','pendente','{"name":"Maria Exemplo Silva"}','v2','c','nota','2026-12-01T00:00:00Z','2026-12-01T00:00:00Z')`); err != nil {
					t.Fatal(err)
				}
			}
			if err := Migrate(d); err != nil {
				t.Fatal(err)
			}
			var n int
			var rest string
			if err := d.QueryRow(`SELECT COUNT(*), COALESCE(MAX(cv_data || notes || cv_origins || cv_changes), '') FROM applications`).Scan(&n, &rest); err != nil {
				t.Fatal(err)
			}
			want := map[bool]string{true: `{"name":"Maria Exemplo Silva"}nota[][]`}[seeded]
			if n != map[bool]int{true: 1}[seeded] || rest != want {
				t.Errorf("candidaturas = %d, %q", n, rest)
			}
		})
	}
}
