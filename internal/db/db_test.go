package db

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOpenAplicaMigracoesComWALeFK(t *testing.T) {
	d, err := Open(filepath.Join(t.TempDir(), "sub", "hub.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	var mode string
	d.QueryRow(`PRAGMA journal_mode`).Scan(&mode)
	if mode != "wal" {
		t.Errorf("journal_mode = %q, quer wal", mode)
	}
	var fk int
	d.QueryRow(`PRAGMA foreign_keys`).Scan(&fk)
	if fk != 1 {
		t.Errorf("foreign_keys = %d, quer 1", fk)
	}
	var n int
	d.QueryRow(`SELECT COUNT(*) FROM schema_migrations`).Scan(&n)
	if n == 0 {
		t.Error("nenhuma migração registrada")
	}
}

func TestArquivoDoBancoEhSoDoDono(t *testing.T) {
	path := filepath.Join(t.TempDir(), "hub.db")
	d, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	d.Exec(`INSERT INTO hub_meta (key, value) VALUES ('k', 'v')`) // força o -wal
	defer d.Close()
	for _, f := range []string{path, path + "-wal", path + "-shm"} {
		st, err := os.Stat(f)
		if err != nil {
			continue
		}
		if st.Mode().Perm()&0o077 != 0 {
			t.Errorf("%s com permissão %v; quer 0600", f, st.Mode().Perm())
		}
	}
}

func TestMigrateEhIdempotente(t *testing.T) {
	d, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	if err := Migrate(d); err != nil {
		t.Fatalf("segunda execução falhou: %v", err)
	}
}

func TestOpenFalhaComMensagemClara(t *testing.T) {
	// um arquivo comum no lugar do diretório impede criar o banco
	blocker := filepath.Join(t.TempDir(), "arquivo")
	if err := os.WriteFile(blocker, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := Open(filepath.Join(blocker, "hub.db"))
	if err == nil || !strings.Contains(err.Error(), "banco:") {
		t.Errorf("quer erro com contexto \"banco:\", veio %v", err)
	}
}

// Guarda de portabilidade (decisão sqlite-no-inicio): as migrações só podem usar
// SQL que o Postgres também aceita, exceto a palavra STRICT (removida na migração).
func TestMigracoesSaoPortaveis(t *testing.T) {
	entries, _ := migrationsFS.ReadDir("migrations")
	banned := []string{"rowid", "json_", "fts5", "autoincrement", "without rowid", "strftime", "pragma", "glob "}
	for _, e := range entries {
		b, _ := migrationsFS.ReadFile("migrations/" + e.Name())
		var code []string
		for _, l := range strings.Split(string(b), "\n") { // ignora comentários
			if i := strings.Index(l, "--"); i >= 0 {
				l = l[:i]
			}
			code = append(code, l)
		}
		sql := strings.ToLower(strings.Join(code, "\n"))
		for _, w := range banned {
			if strings.Contains(sql, w) {
				t.Errorf("%s usa %q, exclusivo do SQLite", e.Name(), w)
			}
		}
	}
}
