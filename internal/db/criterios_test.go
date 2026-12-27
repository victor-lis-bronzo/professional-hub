package db

import (
	"database/sql"
	"strings"
	"testing"
)

// A migração 0017 refaz o histórico de critérios: nada pode se perder no caminho.
func TestMigracaoDeCriteriosGuardaOQueExistia(t *testing.T) {
	d, err := sql.Open("sqlite", "file::memory:?_pragma=foreign_keys(1)")
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	d.SetMaxOpenConns(1)
	entries, _ := migrationsFS.ReadDir("migrations")
	d.Exec(`CREATE TABLE schema_migrations (version TEXT PRIMARY KEY, applied_at TEXT NOT NULL) STRICT`)
	for _, e := range entries {
		if e.Name() >= "0017" {
			break
		}
		body, _ := migrationsFS.ReadFile("migrations/" + e.Name())
		if _, err := d.Exec(string(body)); err != nil {
			t.Fatalf("%s: %v", e.Name(), err)
		}
		d.Exec(`INSERT INTO schema_migrations VALUES (?, '')`, strings.TrimSuffix(e.Name(), ".sql"))
	}
	if _, err := d.Exec(`INSERT INTO search_criteria VALUES ('c1','u','Vaga','CLT','{"nivel":"junior"}',1,'t','t');
		INSERT INTO search_criteria_history VALUES ('h1','u','c1','criado','Vaga','CLT','{}','t1'), ('h2','u','c1','ativado','Vaga','CLT','{}','t2')`); err != nil {
		t.Fatal(err)
	}
	if err := Migrate(d); err != nil {
		t.Fatal(err)
	}
	var role, actor string
	var min, first, last sql.NullInt64
	if err := d.QueryRow(`SELECT role, min_hours FROM search_criteria WHERE id = 'c1' AND active = 1 AND params = '{"nivel":"junior"}'`).Scan(&role, &min); err != nil || role != "obrigatorio" || min.Valid {
		t.Errorf("critério = %q %v %v", role, min, err)
	}
	d.QueryRow(`SELECT active, actor FROM search_criteria_history WHERE id = 'h1' AND created_at = 't1'`).Scan(&first, &actor)
	d.QueryRow(`SELECT active FROM search_criteria_history WHERE id = 'h2'`).Scan(&last)
	if first.Valid || actor != "usuario" || last.Int64 != 1 {
		t.Errorf("histórico = %v %q %v", first, actor, last)
	}
}
