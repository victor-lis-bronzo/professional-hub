package db

import (
	"database/sql"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

// Check aplica as migrações pendentes a uma cópia do banco e confere o resultado.
// O arquivo é alterado: nunca passe o banco em uso.
//
// Em out saem só nomes de migração e ok ou falhou, porque o log do deploy é público.
// O detalhe vai no erro.
func Check(path string, out io.Writer) error {
	// connect criaria um banco vazio, que passaria em tudo.
	if st, err := os.Stat(path); err != nil {
		return fmt.Errorf("ensaio: %w", err)
	} else if !st.Mode().IsRegular() {
		return fmt.Errorf("ensaio: %s não é um arquivo", path)
	}
	d, err := connect(path)
	if err != nil {
		return err
	}
	defer d.Close()

	before, err := applied(d)
	if err != nil {
		return fmt.Errorf("ensaio: o arquivo não é um banco do hub: %w", err)
	}
	migrateErr := Migrate(d)
	after, err := applied(d)
	if err != nil {
		return errors.Join(migrateErr, err)
	}
	entries, err := migrationsFS.ReadDir("migrations")
	if err != nil {
		return errors.Join(migrateErr, err)
	}
	pending := 0
	for _, e := range entries { // ReadDir devolve em ordem de nome, a mesma de Migrate
		version := strings.TrimSuffix(e.Name(), ".sql")
		if before[version] {
			continue
		}
		pending++
		if !after[version] {
			fmt.Fprintf(out, "migração %s: falhou\n", version)
			break
		}
		fmt.Fprintf(out, "migração %s: ok\n", version)
	}
	if migrateErr != nil {
		return migrateErr
	}
	if pending == 0 {
		fmt.Fprintln(out, "nenhuma migração pendente")
	}

	for _, c := range []struct {
		name string
		run  func(*sql.DB) error
	}{{"integridade", checkIntegrity}, {"chaves estrangeiras", checkForeignKeys}} {
		if err := c.run(d); err != nil {
			fmt.Fprintf(out, "%s: falhou\n", c.name)
			return fmt.Errorf("ensaio: %s: %w", c.name, err)
		}
		fmt.Fprintf(out, "%s: ok\n", c.name)
	}
	return nil
}

func applied(d *sql.DB) (map[string]bool, error) {
	rows, err := d.Query(`SELECT version FROM schema_migrations`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	versions := map[string]bool{}
	for rows.Next() {
		var v string
		if err := rows.Scan(&v); err != nil {
			return nil, err
		}
		versions[v] = true
	}
	return versions, rows.Err()
}

func checkIntegrity(d *sql.DB) error {
	var first string // "ok" ou o primeiro problema
	if err := d.QueryRow(`PRAGMA integrity_check(1)`).Scan(&first); err != nil {
		return err
	}
	if first != "ok" {
		return errors.New(first)
	}
	return nil
}

func checkForeignKeys(d *sql.DB) error {
	var table, parent string
	var rowid sql.NullInt64
	var fk int
	err := d.QueryRow(`PRAGMA foreign_key_check`).Scan(&table, &rowid, &parent, &fk)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	return fmt.Errorf("linha de %s aponta para %s inexistente", table, parent)
}
