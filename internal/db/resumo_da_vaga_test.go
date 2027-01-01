package db

import (
	"strings"
	"testing"
)

// A migração 0035 dá às vagas já lidas um resumo vazio, montado na hora de mostrar.
func TestMigracaoDoResumoDaVaga(t *testing.T) {
	const data = `INSERT INTO companies (id, owner_id, name, name_key, created_at, updated_at) VALUES ('e1','u','Empresa Aurora','aurora','t','t');
		INSERT INTO found_jobs (id, owner_id, company_id, title, url, url_key, state, facts, created_at, updated_at) VALUES
		('f1','u','e1','Dev','https://example.com/1','example.com/1','nova','{}','t1','t1')`
	for name, path := range map[string]string{
		"com dados": oldCopy(t, "0035", data),
		"vazio":     oldCopy(t, "0001", `SELECT 1`),
	} {
		var out strings.Builder
		if err := Check(path, &out); err != nil || !strings.Contains(out.String(), "migração 0035_resumo_da_vaga: ok") {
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
		if err := d.QueryRow(`SELECT summary FROM found_jobs WHERE id = 'f1'`).Scan(&got); err != nil || got != "" {
			t.Errorf("%q %v", got, err)
		}
		d.Close()
	}
}
