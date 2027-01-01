package db

import (
	"strings"
	"testing"
)

// A migração 0038 guarda a última leitura boa de cada página. Em banco com dados, só a
// página cuja última verificação deu certo e foi até o fim ganha a data; a que falhou ou
// ficou pela metade não ganha uma data inventada. Em banco vazio não há o que mudar.
func TestMigracaoDaUltimaLeituraBoa(t *testing.T) {
	const data = `INSERT INTO companies (id, owner_id, name, name_key, created_at, updated_at) VALUES ('e1','u','Empresa Aurora','aurora','t','t');
		INSERT INTO company_sources (id, owner_id, company_id, url, platform, created_by, last_checked_at, last_result, partial, created_at) VALUES
		('boa','u','e1','https://example.com/1','lever','usuario','t1','ok',0,'t'),
		('ruim','u','e1','https://example.com/2','lever','usuario','t2','erro',0,'t'),
		('metade','u','e1','https://example.com/3','lever','usuario','t3','ok',1,'t')`
	for name, path := range map[string]string{
		"com dados": oldCopy(t, "0038", data),
		"vazio":     oldCopy(t, "0001", `SELECT 1`),
	} {
		var out strings.Builder
		if err := Check(path, &out); err != nil || !strings.Contains(out.String(), "migração 0038_ultima_leitura_boa: ok") {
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
		if err := d.QueryRow(`SELECT group_concat(id || '=' || last_ok_at, ',') FROM (SELECT * FROM company_sources ORDER BY id)`).Scan(&got); err != nil || got != "boa=t1,metade=,ruim=" {
			t.Errorf("%q %v", got, err)
		}
		d.Close()
	}
}
