package blob

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const key = "01ARZ3NDEKTSV4RRFFQ69G5FAV"

func TestPutOpenDelete(t *testing.T) {
	f, err := NewFS(filepath.Join(t.TempDir(), "anexos"))
	if err != nil {
		t.Fatal(err)
	}
	if err := f.Put(key, strings.NewReader("conteúdo")); err != nil {
		t.Fatal(err)
	}
	st, _ := os.Stat(filepath.Join(f.dir, key))
	if st.Mode().Perm() != 0o600 {
		t.Errorf("permissão = %v, quer 0600", st.Mode().Perm())
	}
	r, err := f.Open(key)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(r)
	r.Close()
	if string(b) != "conteúdo" {
		t.Errorf("conteúdo = %q", b)
	}
	if err := f.Delete(key); err != nil || f.Delete(key) != nil {
		t.Error("apagar (e apagar de novo) não deveria falhar")
	}
	if _, err := f.Open(key); !errors.Is(err, ErrNotFound) {
		t.Errorf("depois de apagar: %v", err)
	}
	entries, _ := os.ReadDir(f.dir)
	if len(entries) != 0 {
		t.Errorf("sobraram arquivos: %v", entries)
	}
}

func TestChaveInvalidaNaoEscapaDoDiretorio(t *testing.T) {
	f, _ := NewFS(t.TempDir())
	for _, k := range []string{"../x", "a/b", "", "minuscula0000000000000000", strings.Repeat("A", 27)} {
		if f.Put(k, strings.NewReader("x")) == nil {
			t.Errorf("chave %q aceita", k)
		}
	}
}
