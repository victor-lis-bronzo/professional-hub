package db

import (
	"strings"
	"testing"
)

// A migração 0041 deixa as vagas lidas antes como achadas pelo hub.
func TestMigracaoDaVarrida(t *testing.T) {
	const data = `INSERT INTO companies (id, owner_id, name, name_key, created_at, updated_at) VALUES ('e1','u','Empresa Aurora','aurora','t','t');
		INSERT INTO found_jobs (id, owner_id, company_id, title, url, url_key, state, reason, created_at, updated_at)
		VALUES ('f1','u','e1','Desenvolvedora','https://example.com/1','example.com/1','nova','','t','t')`
	for name, path := range map[string]string{
		"com dados": oldCopy(t, "0041", data),
		"vazio":     oldCopy(t, "0001", `SELECT 1`),
	} {
		var out strings.Builder
		if err := Check(path, &out); err != nil || !strings.Contains(out.String(), "migração 0041_varrida: ok") {
			t.Fatalf("%s: %v\n%s", name, err, out.String())
		}
		if name == "vazio" {
			continue
		}
		d, err := connect(path)
		if err != nil {
			t.Fatal(err)
		}
		var by string
		if err := d.QueryRow(`SELECT found_by FROM found_jobs WHERE id = 'f1'`).Scan(&by); err != nil || by != "" {
			t.Errorf("%q %v", by, err)
		}
		d.Close()
	}
}
