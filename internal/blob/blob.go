// Package blob guarda os arquivos anexados (pesquisa da empresa etc.) fora do
// banco e fora do git (schema R1). Hoje é disco local; S3 entra com o deploy.
package blob

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
)

// ErrNotFound indica que o arquivo não existe no armazenamento.
var ErrNotFound = errors.New("arquivo não encontrado no armazenamento")

var keyRe = regexp.MustCompile(`^[0-9A-Z]{26}$`)

// FS guarda cada arquivo em dir/<chave>, com permissão 0600.
type FS struct{ dir string }

// NewFS cria o diretório (0700) se preciso.
func NewFS(dir string) (*FS, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, fmt.Errorf("armazenamento: criar %s: %w", dir, err)
	}
	return &FS{dir: dir}, nil
}

func (f *FS) path(key string) (string, error) {
	if !keyRe.MatchString(key) { // impede ../ e nomes arbitrários
		return "", fmt.Errorf("armazenamento: chave inválida %q", key)
	}
	return filepath.Join(f.dir, key), nil
}

// Put grava o conteúdo de forma atômica (arquivo temporário e rename).
func (f *FS) Put(key string, r io.Reader) error {
	p, err := f.path(key)
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(f.dir, ".tmp-*")
	if err != nil {
		return fmt.Errorf("armazenamento indisponível: %w", err)
	}
	defer os.Remove(tmp.Name())
	if err := os.Chmod(tmp.Name(), 0o600); err != nil {
		tmp.Close()
		return err
	}
	if _, err := io.Copy(tmp, r); err != nil {
		tmp.Close()
		return fmt.Errorf("armazenamento: gravar arquivo: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), p)
}

// Open abre o arquivo para leitura.
func (f *FS) Open(key string) (io.ReadCloser, error) {
	p, err := f.path(key)
	if err != nil {
		return nil, err
	}
	file, err := os.Open(p)
	if errors.Is(err, os.ErrNotExist) {
		return nil, ErrNotFound
	}
	return file, err
}

// Delete apaga o arquivo; apagar o que não existe não é erro.
func (f *FS) Delete(key string) error {
	p, err := f.path(key)
	if err != nil {
		return err
	}
	if err := os.Remove(p); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}
