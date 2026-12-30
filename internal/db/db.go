// Package db abre o SQLite (driver em Go puro, sem CGO) e aplica as migrações.
package db

import (
	"database/sql"
	"embed"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	_ "modernc.org/sqlite"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

// Open abre (criando, se preciso) o banco em WAL, com chaves estrangeiras
// ligadas, e aplica as migrações pendentes.
func Open(path string) (*sql.DB, error) {
	if path != ":memory:" {
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			return nil, fmt.Errorf("banco: criar diretório de %s: %w", path, err)
		}
		// dados pessoais: arquivo só do dono (0600); os arquivos -wal e -shm herdam.
		f, err := os.OpenFile(path, os.O_CREATE|os.O_RDONLY, 0o600)
		if err != nil {
			return nil, fmt.Errorf("banco: criar %s: %w", path, err)
		}
		f.Close()
		if err := os.Chmod(path, 0o600); err != nil {
			return nil, fmt.Errorf("banco: restringir permissões de %s: %w", path, err)
		}
	}
	d, err := connect(path)
	if err != nil {
		return nil, err
	}
	if err := Migrate(d); err != nil {
		d.Close()
		return nil, err
	}
	return d, nil
}

// connect abre a conexão já configurada, sem migrar.
func connect(path string) (*sql.DB, error) {
	dsn := "file:" + path +
		"?_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)" +
		"&_pragma=busy_timeout(5000)&_pragma=synchronous(NORMAL)"
	d, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("banco: abrir %s: %w", path, err)
	}
	// SQLite tem um único escritor; uma conexão evita "database is locked"
	// e mantém o consumo de memória baixo.
	d.SetMaxOpenConns(1)
	if err := d.Ping(); err != nil {
		d.Close()
		return nil, fmt.Errorf("banco: não foi possível acessar %s: %w", path, err)
	}
	return d, nil
}

// Migrate aplica, em ordem e cada uma em sua transação, as migrações ainda
// não registradas. Falha em uma migração desfaz só ela, sem corromper dados.
func Migrate(d *sql.DB) error {
	if _, err := d.Exec(`CREATE TABLE IF NOT EXISTS schema_migrations (
		version TEXT PRIMARY KEY, applied_at TEXT NOT NULL) STRICT`); err != nil {
		return fmt.Errorf("migração: criar schema_migrations: %w", err)
	}
	entries, err := migrationsFS.ReadDir("migrations")
	if err != nil {
		return err
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		names = append(names, e.Name())
	}
	sort.Strings(names)
	for _, name := range names {
		version := strings.TrimSuffix(name, ".sql")
		var seen int
		if err := d.QueryRow(`SELECT COUNT(*) FROM schema_migrations WHERE version = ?`, version).Scan(&seen); err != nil {
			return fmt.Errorf("migração %s: %w", version, err)
		}
		if seen > 0 {
			continue
		}
		body, err := migrationsFS.ReadFile("migrations/" + name)
		if err != nil {
			return err
		}
		tx, err := d.Begin()
		if err != nil {
			return fmt.Errorf("migração %s: %w", version, err)
		}
		if _, err := tx.Exec(string(body)); err != nil {
			tx.Rollback()
			return fmt.Errorf("migração %s falhou (nada foi alterado): %w", version, err)
		}
		if _, err := tx.Exec(`INSERT INTO schema_migrations(version, applied_at) VALUES (?, strftime('%Y-%m-%dT%H:%M:%SZ','now'))`, version); err != nil {
			tx.Rollback()
			return fmt.Errorf("migração %s: %w", version, err)
		}
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("migração %s: %w", version, err)
		}
	}
	return nil
}
