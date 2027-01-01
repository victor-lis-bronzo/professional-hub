package db

import (
	"strings"
	"testing"
)

// A migração 0034 marca como trazida de volta a nova que já tinha mudado depois de lida: só o
// usuário devolve uma cortada às novas.
func TestMigracaoDeAplicarAsJaLidas(t *testing.T) {
	const data = `INSERT INTO companies (id, owner_id, name, name_key, created_at, updated_at) VALUES ('e1','u','Empresa Aurora','aurora','t','t');
		INSERT INTO found_jobs (id, owner_id, company_id, title, url, url_key, state, facts, created_at, updated_at) VALUES
		('f1','u','e1','Dev','https://example.com/1','example.com/1','nova','{}','t1','t1'),
		('f2','u','e1','Dev','https://example.com/2','example.com/2','nova','{}','t1','t2'),
		('f3','u','e1','Dev','https://example.com/3','example.com/3','filtrada','{}','t1','t2')`
	for name, path := range map[string]string{
		"com dados": oldCopy(t, "0034", data),
		"vazio":     oldCopy(t, "0001", `SELECT 1`),
	} {
		var out strings.Builder
		if err := Check(path, &out); err != nil || !strings.Contains(out.String(), "migração 0034_aplicar_as_ja_lidas: ok") {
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
		if err := d.QueryRow(`SELECT group_concat(id || ':' || brought_back_at || ':' || cut_at || ':' || posting, ' ')
			FROM (SELECT * FROM found_jobs ORDER BY id)`).Scan(&got); err != nil || got != "f1::: f2:t2:: f3:::" {
			t.Errorf("%q %v", got, err)
		}
		d.Close()
	}
}
