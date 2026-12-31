package db

import (
	"strings"
	"testing"
)

// A migração 0030 só acrescenta colunas: a vaga já cortada continua como estava, sem tipo de
// corte e sem dúvida.
func TestMigracaoDoCorte(t *testing.T) {
	for name, path := range map[string]string{
		"com dados": oldCopy(t, "0030", `INSERT INTO companies (id, owner_id, name, name_key, created_at, updated_at) VALUES ('e1','u','Empresa Aurora','aurora','t','t');
			INSERT INTO found_jobs (id, owner_id, company_id, title, url, url_key, state, reason, created_at, updated_at)
			VALUES ('f1','u','e1','Dev Exemplo','https://example.com/1','example.com/1','filtrada','motivo antigo','t','t')`),
		"vazio": oldCopy(t, "0001", `SELECT 1`),
	} {
		var out strings.Builder
		if err := Check(path, &out); err != nil || !strings.Contains(out.String(), "migração 0030_corte_da_vaga: ok") {
			t.Fatalf("%s: %v\n%s", name, err, out.String())
		}
		d, err := connect(path)
		if err != nil {
			t.Fatal(err)
		}
		var rows int
		if err := d.QueryRow(`SELECT COUNT(*) FROM found_jobs WHERE reason = 'motivo antigo' AND cut_kind = '' AND in_doubt = 0`).Scan(&rows); err != nil {
			t.Fatal(err)
		}
		if _, err := d.Exec(`UPDATE found_jobs SET cut_kind = 'outro'`); name == "com dados" && err == nil {
			t.Error("tipo de corte fora da lista deveria ser recusado")
		}
		d.Close()
		if want := map[string]int{"com dados": 1, "vazio": 0}[name]; rows != want {
			t.Errorf("%s: vagas = %d", name, rows)
		}
	}
}
