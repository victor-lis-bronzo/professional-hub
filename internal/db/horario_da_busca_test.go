package db

import (
	"strings"
	"testing"
)

// A migração 0044 cria os horários escolhidos e passa a chave da busca do dia a dizer a hora, sem
// perder busca nenhuma: a de hoje continua sendo a das 6h.
func TestMigracaoDoHorarioDaBusca(t *testing.T) {
	const data = `INSERT INTO searches (id, owner_id, kind, day, started_at, ended_at) VALUES ('b1','u','hub','2026-12-30','t1','t2');
		INSERT INTO searches (id, owner_id, kind, started_at, ended_at) VALUES ('b2','u','claude','t3','t4')`
	for name, path := range map[string]string{
		"com dados": oldCopy(t, "0044", data),
		"vazio":     oldCopy(t, "0001", `SELECT 1`),
	} {
		var out strings.Builder
		if err := Check(path, &out); err != nil || !strings.Contains(out.String(), "migração 0044_horario_da_busca: ok") {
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
		if err := d.QueryRow(`SELECT group_concat(id || ':' || day) FROM (SELECT * FROM searches ORDER BY id)`).Scan(&got); err != nil || got != "b1:2026-12-30T06,b2:" {
			t.Errorf("%q %v", got, err)
		}
		d.Close()
	}
}
