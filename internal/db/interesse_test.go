package db

import (
	"strings"
	"testing"
)

// A migração 0036 cria as marcas de interesse e de "não serve" e o histórico delas, sem
// mexer nas vagas que já existiam.
func TestMigracaoDoInteresse(t *testing.T) {
	const data = `INSERT INTO companies (id, owner_id, name, name_key, created_at, updated_at) VALUES ('e1','u','Empresa Aurora','aurora','t','t');
		INSERT INTO found_jobs (id, owner_id, company_id, title, url, url_key, state, reason, facts, created_at, updated_at) VALUES
		('f1','u','e1','Dev','https://example.com/1','example.com/1','dispensada','exige inglês fluente','{}','t1','t2')`
	for name, path := range map[string]string{
		"com dados": oldCopy(t, "0036", data),
		"vazio":     oldCopy(t, "0001", `SELECT 1`),
	} {
		var out strings.Builder
		if err := Check(path, &out); err != nil || !strings.Contains(out.String(), "migração 0036_interesse_e_nao_serve: ok") {
			t.Fatalf("%s: %v\n%s", name, err, out.String())
		}
		if name == "vazio" {
			continue
		}
		d, err := connect(path)
		if err != nil {
			t.Fatal(err)
		}
		var got string
		if err := d.QueryRow(`SELECT state || '|' || reason || '|' || interest_at || '|' || unfit_at || '|' || updated_at FROM found_jobs WHERE id = 'f1'`).Scan(&got); err != nil || got != "dispensada|exige inglês fluente|||t2" {
			t.Errorf("%q %v", got, err)
		}
		d.Close()
	}
}
