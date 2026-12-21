package store

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Schema R6: todo acesso a dados passa pela camada única. Nenhum outro pacote
// pode executar SQL (só internal/store e internal/db, que aplica migrações).
func TestSQLSoNaCamadaDeDados(t *testing.T) {
	root := filepath.Join("..", "..")
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && (d.Name() == "node_modules" || d.Name() == ".git") {
			return filepath.SkipDir
		}
		slash := filepath.ToSlash(path)
		if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") ||
			strings.Contains(slash, "internal/store/") || strings.Contains(slash, "internal/db/") {
			return nil
		}
		b, _ := os.ReadFile(path)
		if strings.Contains(string(b), `"database/sql"`) {
			t.Errorf("%s importa database/sql fora da camada de dados", slash)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
