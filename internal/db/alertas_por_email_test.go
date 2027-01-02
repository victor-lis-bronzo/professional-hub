package db

import (
	"strings"
	"testing"
)

// alertas-por-email/T1: a migração 0045 cria as tabelas dos alertas e o canal das buscas, sem
// mudar nenhuma busca já gravada.
func TestMigracaoDosAlertasPorEmail(t *testing.T) {
	const data = `INSERT INTO searches (id, owner_id, kind, day, started_at, ended_at) VALUES ('b1','u','hub','2026-12-30T06','t1','t2');
		INSERT INTO searches (id, owner_id, kind, started_at, ended_at) VALUES ('b2','u','claude','t3','t4');
		INSERT INTO searches (id, owner_id, kind, started_at, ended_at) VALUES ('b3','u','varrida','t5','t6');
		INSERT INTO companies (id, owner_id, name, name_key, created_at, updated_at) VALUES ('e1','u','Empresa Aurora','aurora','t','t');
		INSERT INTO found_jobs (id, owner_id, company_id, title, url, url_key, state, facts, created_at, updated_at) VALUES
		('f1','u','e1','Dev','https://example.com/1','example.com/1','nova','{}','t','t')`
	for name, path := range map[string]string{
		"com dados": oldCopy(t, "0045", data),
		"vazio":     oldCopy(t, "0001", `SELECT 1`),
	} {
		t.Run("alertas-por-email/T1 "+name, func(t *testing.T) {
			var out strings.Builder
			if err := Check(path, &out); err != nil || !strings.Contains(out.String(), "migração 0045_alertas_por_email: ok") {
				t.Fatalf("%v\n%s", err, out.String())
			}
			d, err := connect(path)
			if err != nil {
				t.Fatal(err)
			}
			defer d.Close()
			if name == "com dados" {
				var got string
				if err := d.QueryRow(`SELECT group_concat(id || ':' || kind || ':' || day || ':' || channel) FROM (SELECT * FROM searches ORDER BY id)`).Scan(&got); err != nil || got != "b1:hub:2026-12-30T06:,b2:claude::,b3:varrida::" {
					t.Errorf("%q %v", got, err)
				}
				if err := d.QueryRow(`SELECT c.name || ':' || c.from_email || ':' || f.title || ':' || f.alert_id FROM found_jobs f JOIN companies c ON c.id = f.company_id`).Scan(&got); err != nil || got != "Empresa Aurora:0:Dev:" {
					t.Errorf("%q %v", got, err)
				}
			}
			// uma busca por e-mail por dia
			const ins = `INSERT INTO searches (id, owner_id, kind, channel, day, started_at, ended_at) VALUES (?,'u','varrida','email','2027-01-02','t','t')`
			if _, err := d.Exec(ins, "e1"); err != nil {
				t.Fatal(err)
			}
			if _, err := d.Exec(ins, "e2"); err == nil {
				t.Error("aceitou duas buscas por e-mail no mesmo dia")
			}
		})
	}
}
