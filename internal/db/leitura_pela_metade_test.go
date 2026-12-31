package db

import (
	"strings"
	"testing"
)

// A migração 0031 só acrescenta colunas: em banco com dados a página continua como estava,
// sem marca de leitura pela metade; em banco vazio não há nada a perder.
func TestMigracaoDaLeituraPelaMetade(t *testing.T) {
	for name, path := range map[string]string{
		"com dados": oldCopy(t, "0031",
			`INSERT INTO companies (id, owner_id, name, name_key, created_at, updated_at) VALUES ('e1','u','`+segredo+`','aurora','t','t');
			INSERT INTO company_sources (id, owner_id, company_id, url, platform, created_by, last_result, last_count, usual_count, created_at)
				VALUES ('s1','u','e1','https://jobs.lever.co/aurora','lever','usuario','ok',4,4,'t')`),
		"vazio": oldCopy(t, "0001", `SELECT 1`),
	} {
		var out strings.Builder
		if err := Check(path, &out); err != nil || !strings.Contains(out.String(), "migração 0031_leitura_pela_metade: ok") {
			t.Fatalf("%s: %v\n%s", name, err, out.String())
		}
		d, err := connect(path)
		if err != nil {
			t.Fatal(err)
		}
		var marked, kept int
		if err := d.QueryRow(`SELECT COALESCE(SUM(partial + announced_count), 0),
			COUNT(*) FILTER (WHERE last_result = 'ok' AND last_count = 4) FROM company_sources`).Scan(&marked, &kept); err != nil {
			t.Fatal(err)
		}
		d.Close()
		if want := map[string]int{"com dados": 1, "vazio": 0}[name]; marked != 0 || kept != want {
			t.Errorf("%s: marcadas = %d, mantidas = %d", name, marked, kept)
		}
	}
}
