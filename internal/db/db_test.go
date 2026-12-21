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
