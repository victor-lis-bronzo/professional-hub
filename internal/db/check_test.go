package db

import (
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const segredo = "Empresa Aurora"

// oldCopy cria um banco parado antes da migração `until`, como a cópia da produção
// que uma versão nova vai migrar, e roda `data` nele.
func oldCopy(t *testing.T, until, data string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "copia.db")
	d, err := sql.Open("sqlite", "file:"+path) // sem chaves estrangeiras, para poder quebrá-las
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	if _, err := d.Exec(`CREATE TABLE schema_migrations (version TEXT PRIMARY KEY, applied_at TEXT NOT NULL) STRICT`); err != nil {
		t.Fatal(err)
	}
	entries, _ := migrationsFS.ReadDir("migrations")
	for _, e := range entries {
		if e.Name() >= until {
			break
		}
		body, _ := migrationsFS.ReadFile("migrations/" + e.Name())
		if _, err := d.Exec(string(body)); err != nil {
			t.Fatalf("%s: %v", e.Name(), err)
		}
		if _, err := d.Exec(`INSERT INTO schema_migrations VALUES (?, '')`, strings.TrimSuffix(e.Name(), ".sql")); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := d.Exec(data); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestCheckMigraACopia(t *testing.T) {
	path := oldCopy(t, "0017", `INSERT INTO search_criteria VALUES ('c1','u','`+segredo+`','CLT','{}',1,'t','t')`)
	var out strings.Builder
	if err := Check(path, &out); err != nil {
		t.Fatalf("%v\n%s", err, out.String())
	}
	for _, want := range []string{"migração 0017_criterios_por_nota: ok", "integridade: ok", "chaves estrangeiras: ok"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("falta %q em:\n%s", want, out.String())
		}
	}
	if strings.Contains(out.String(), "0016") || strings.Contains(out.String(), segredo) {
		t.Errorf("saída com migração antiga ou dado do banco:\n%s", out.String())
	}
	out.Reset()
	if err := Check(path, &out); err != nil || !strings.Contains(out.String(), "nenhuma migração pendente") {
		t.Errorf("segunda execução: %v\n%s", err, out.String())
	}
}

func TestCheckAcusaMigracaoQueFalhaNosDados(t *testing.T) {
	// a tabela já existe: a 0018 passa num banco vazio e quebra neste
	path := oldCopy(t, "0018", `CREATE TABLE company_ratings (nome TEXT); INSERT INTO company_ratings VALUES ('`+segredo+`')`)
	var out strings.Builder
	if err := Check(path, &out); err == nil {
		t.Fatal("quer erro da migração")
	}
	if !strings.Contains(out.String(), "migração 0018_company_ratings: falhou") || strings.Contains(out.String(), "0019") {
		t.Errorf("saída:\n%s", out.String())
	}
	if strings.Contains(out.String(), segredo) {
		t.Errorf("saída com dado do banco:\n%s", out.String())
	}
}

func TestCheckAcusaChaveEstrangeiraQuebrada(t *testing.T) {
	path := oldCopy(t, "9999", `CREATE TABLE pai (id TEXT PRIMARY KEY); CREATE TABLE filho (pai TEXT REFERENCES pai (id));
		INSERT INTO filho VALUES ('`+segredo+`')`)
	var out strings.Builder
	err := Check(path, &out)
	if err == nil || !strings.Contains(out.String(), "chaves estrangeiras: falhou") {
		t.Fatalf("err = %v\n%s", err, out.String())
	}
	if strings.Contains(out.String()+err.Error(), segredo) {
		t.Errorf("saída com dado do banco: %v\n%s", err, out.String())
	}
}

func TestCheckRecusaArquivoErrado(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "nao-existe.db")
	if err := Check(missing, &strings.Builder{}); err == nil {
		t.Error("arquivo inexistente aceito")
	}
	if _, err := os.Stat(missing); err == nil {
		t.Error("criou o arquivo que faltava")
	}
	empty := filepath.Join(t.TempDir(), "vazio.db")
	if err := os.WriteFile(empty, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Check(empty, &strings.Builder{}); err == nil {
		t.Error("arquivo sem o esquema do hub aceito")
	}
}
