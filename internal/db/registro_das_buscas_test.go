package db

import (
	"strings"
	"testing"
)

// A migração 0033 só cria tabelas: em banco com dados as vagas guardadas continuam como
// estavam, sem busca inventada para elas; em banco vazio não há nada a perder.
func TestMigracaoDoRegistroDasBuscas(t *testing.T) {
	for name, path := range map[string]string{
		"com dados": oldCopy(t, "0033",
			`INSERT INTO companies (id, owner_id, name, name_key, created_at, updated_at) VALUES ('e1','u','`+segredo+`','aurora','t','t');
			INSERT INTO found_jobs (id, owner_id, company_id, title, url, url_key, description, state, reason, cut_kind, created_at, updated_at)
				VALUES ('f1','u','e1','Dev','https://aurora.example.com/1','aurora.example.com/1','Texto','filtrada','motivo','nivel','t','t')`),
		"vazio": oldCopy(t, "0001", `SELECT 1`),
	} {
		var out strings.Builder
		if err := Check(path, &out); err != nil || !strings.Contains(out.String(), "migração 0033_registro_das_buscas: ok") {
			t.Fatalf("%s: %v\n%s", name, err, out.String())
		}
		d, err := connect(path)
		if err != nil {
			t.Fatal(err)
		}
		var recorded, kept int
		if err := d.QueryRow(`SELECT (SELECT COUNT(*) FROM searches) + (SELECT COUNT(*) FROM search_pages) + (SELECT COUNT(*) FROM search_jobs),
			(SELECT COUNT(*) FROM found_jobs WHERE description = 'Texto' AND reason = 'motivo' AND cut_kind = 'nivel')`).Scan(&recorded, &kept); err != nil {
			t.Fatal(err)
		}
		d.Close()
		if want := map[string]int{"com dados": 1, "vazio": 0}[name]; recorded != 0 || kept != want {
			t.Errorf("%s: registradas = %d, mantidas = %d", name, recorded, kept)
		}
	}
}
