package main

import (
	"io"
	"os"
	"path/filepath"
	"testing"
)

// Sem caminho, o ensaio não pode cair no banco de HUB_DB_PATH: migraria a produção.
func TestMigrateCheckExigeOCaminho(t *testing.T) {
	production := filepath.Join(t.TempDir(), "hub.db")
	t.Setenv("HUB_DB_PATH", production)
	args := os.Args
	t.Cleanup(func() { os.Args = args })
	os.Args = []string{"hub", "migrate-check"}
	if err := run(); err == nil {
		t.Error("aceitou rodar sem caminho")
	}
	for _, a := range [][]string{nil, {""}, {"a", "b"}} {
		if err := migrateCheck(a, io.Discard); err == nil {
			t.Errorf("aceitou %q", a)
		}
	}
	if _, err := os.Stat(production); err == nil {
		t.Error("abriu o banco de HUB_DB_PATH")
	}
}
