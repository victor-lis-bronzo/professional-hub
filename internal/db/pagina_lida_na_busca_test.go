package db

import (
	"strings"
	"testing"
)

// A migração 0040 marca as páginas que a busca leu: a que falhou sem nenhuma vaga fica sem a marca.
func TestMigracaoDaPaginaLidaNaBusca(t *testing.T) {
	const data = `INSERT INTO searches (id, owner_id, kind, day, started_at, ended_at) VALUES ('b1','u','hub','2026-12-30','t','t');
		INSERT INTO search_pages (owner_id, search_id, source_id, company_name, url, read_count, problem) VALUES
		('u','b1','s1','Empresa Aurora','https://example.com/1',0,''),
		('u','b1','s2','Empresa Aurora','https://example.com/2',0,'failed'),
		('u','b1','s3','Empresa Aurora','https://example.com/3',4,'failed'),
		('u','b1','s4','Empresa Aurora','https://example.com/4',2,'partial')`
	for name, path := range map[string]string{
		"com dados": oldCopy(t, "0040", data),
		"vazio":     oldCopy(t, "0001", `SELECT 1`),
	} {
		var out strings.Builder
		if err := Check(path, &out); err != nil || !strings.Contains(out.String(), "migração 0040_pagina_lida_na_busca: ok") {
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
		if err := d.QueryRow(`SELECT group_concat(source_id || ':' || read_ok, ' ') FROM (SELECT * FROM search_pages ORDER BY source_id)`).Scan(&got); err != nil || got != "s1:1 s2:0 s3:1 s4:1" {
			t.Errorf("%q %v", got, err)
		}
		d.Close()
	}
}
