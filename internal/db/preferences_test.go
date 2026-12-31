package db

import (
	"strings"
	"testing"
)

// A migração 0029 só cria as tabelas: em banco com dados nada some nem é marcado como salvo;
// em banco vazio elas nascem vazias.
func TestMigracaoDoQueVer(t *testing.T) {
	for name, path := range map[string]string{
		"com dados": oldCopy(t, "0029", `INSERT INTO search_criteria (id, owner_id, name, description, params, active, created_at, updated_at)
			VALUES ('c1','u','`+segredo+`','CLT','{"contrato":"CLT"}',1,'t','t')`),
		"vazio": oldCopy(t, "0001", `SELECT 1`),
	} {
		var out strings.Builder
		if err := Check(path, &out); err != nil || !strings.Contains(out.String(), "migração 0029_o_que_quero_ver: ok") {
			t.Fatalf("%s: %v\n%s", name, err, out.String())
		}
		d, err := connect(path)
		if err != nil {
			t.Fatal(err)
		}
		var rows, kept int
		if err := d.QueryRow(`SELECT (SELECT COUNT(*) FROM preferences) + (SELECT COUNT(*) FROM preferences_history),
			(SELECT COUNT(*) FROM search_criteria WHERE params = '{"contrato":"CLT"}' AND active = 1)`).Scan(&rows, &kept); err != nil {
			t.Fatal(err)
		}
		d.Close()
		if want := map[string]int{"com dados": 1, "vazio": 0}[name]; rows != 0 || kept != want {
			t.Errorf("%s: preferências = %d, critérios = %d", name, rows, kept)
		}
	}
}
