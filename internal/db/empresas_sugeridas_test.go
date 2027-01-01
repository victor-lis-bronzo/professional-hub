package db

import (
	"strings"
	"testing"
)

// A migração 0039 só acrescenta colunas: a empresa que já existia continua igual e não vira
// sugerida nem recusada. Em banco vazio não há o que mudar.
func TestMigracaoDasEmpresasSugeridas(t *testing.T) {
	const data = `INSERT INTO companies (id, owner_id, name, name_key, website, notes, watched, created_at, updated_at) VALUES ('e1','u','Empresa Aurora','aurora','https://aurora.example.com','anotação',1,'t','t')`
	for name, path := range map[string]string{
		"com dados": oldCopy(t, "0039", data),
		"vazio":     oldCopy(t, "0001", `SELECT 1`),
	} {
		var out strings.Builder
		if err := Check(path, &out); err != nil || !strings.Contains(out.String(), "migração 0039_empresas_sugeridas: ok") {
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
		if err := d.QueryRow(`SELECT name || '|' || website || '|' || notes || '|' || watched || '|' || suggestion || '|' || refused_at || '|' || suggestion_new FROM companies`).Scan(&got); err != nil ||
			got != "Empresa Aurora|https://aurora.example.com|anotação|1|||0" {
			t.Errorf("%q %v", got, err)
		}
		d.Close()
	}
}
