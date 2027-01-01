package db

import (
	"strings"
	"testing"
)

// A migração 0043 acrescenta a busca a pedido sem perder as buscas que já existiam: o fim das
// leituras antigas do hub é a última mudança delas.
func TestMigracaoDaBuscaAPedido(t *testing.T) {
	const data = `INSERT INTO searches (id, owner_id, kind, day, started_at, ended_at) VALUES ('b1','u','hub','2026-12-30','t1','t2');
		INSERT INTO searches (id, owner_id, kind, started_at, ended_at) VALUES ('b2','u','claude','t3','t4')`
	for name, path := range map[string]string{
		"com dados": oldCopy(t, "0043", data),
		"vazio":     oldCopy(t, "0001", `SELECT 1`),
	} {
		var out strings.Builder
		if err := Check(path, &out); err != nil || !strings.Contains(out.String(), "migração 0043_busca_a_pedido: ok") {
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
		if err := d.QueryRow(`SELECT group_concat(id || ':' || asked_by || ':' || state || ':' || finished_at) FROM (SELECT * FROM searches ORDER BY id)`).Scan(&got); err != nil || got != "b1:::t2,b2:::" {
			t.Errorf("%q %v", got, err)
		}
		d.Close()
	}
}
