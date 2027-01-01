package db

import (
	"strings"
	"testing"
)

// A migração 0042 cria a conferência semanal dos cortes sem mexer nas vagas lidas.
func TestMigracaoDaConferencia(t *testing.T) {
	const data = `INSERT INTO companies (id, owner_id, name, name_key, created_at, updated_at) VALUES ('c1','u','Empresa Aurora','empresa aurora','t','t');
		INSERT INTO found_jobs (id, owner_id, company_id, title, url, url_key, state, cut_kind, created_at, updated_at)
		VALUES ('f1','u','c1','Vaga exemplo','https://example.com/1','example.com/1','filtrada','nivel','t','t')`
	for name, path := range map[string]string{
		"com dados": oldCopy(t, "0042", data),
		"vazio":     oldCopy(t, "0001", `SELECT 1`),
	} {
		var out strings.Builder
		if err := Check(path, &out); err != nil || !strings.Contains(out.String(), "migração 0042_conferencia_dos_cortes: ok") {
			t.Fatalf("%s: %v\n%s", name, err, out.String())
		}
		d, err := connect(path)
		if err != nil {
			t.Fatal(err)
		}
		var jobs int
		if err := d.QueryRow(`SELECT COUNT(*) FROM found_jobs WHERE state = 'filtrada' AND cut_kind = 'nivel'`).Scan(&jobs); err != nil || (name == "com dados") != (jobs == 1) {
			t.Errorf("%s: %d vagas, %v", name, jobs, err)
		}
		if name == "com dados" {
			if _, err := d.Exec(`INSERT INTO cut_checks (id, owner_id, week, created_at) VALUES ('k1','u','2026-12-28','t');
				INSERT INTO cut_check_jobs (owner_id, check_id, found_id, position, cut_kind) VALUES ('u','k1','f1',0,'nivel')`); err != nil {
				t.Error(err)
			}
			// um sorteio por dono e por semana
			if _, err := d.Exec(`INSERT INTO cut_checks (id, owner_id, week, created_at) VALUES ('k2','u','2026-12-28','t')`); err == nil {
				t.Error("dois sorteios na mesma semana")
			}
		}
		d.Close()
	}
}
