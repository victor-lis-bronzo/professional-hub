package db

import (
	"strings"
	"testing"
)

// A migração 0037 cria o registro das buscas do Claude sem mexer nas buscas que já existiam.
func TestMigracaoDaBuscaDoClaude(t *testing.T) {
	const data = `INSERT INTO searches (id, owner_id, kind, day, started_at, ended_at) VALUES ('b1','u','hub','2026-12-30','t1','t2')`
	for name, path := range map[string]string{
		"com dados": oldCopy(t, "0037", data),
		"vazio":     oldCopy(t, "0001", `SELECT 1`),
	} {
		var out strings.Builder
		if err := Check(path, &out); err != nil || !strings.Contains(out.String(), "migração 0037_busca_do_claude: ok") {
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
		if err := d.QueryRow(`SELECT kind || '|' || ended_at || '|' || left_count FROM searches WHERE id = 'b1'`).Scan(&got); err != nil || got != "hub|t2|0" {
			t.Errorf("%q %v", got, err)
		}
		d.Close()
	}
}
