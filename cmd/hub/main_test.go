package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/victor-lis-bronzo/professional-hub/internal/collector"
	"github.com/victor-lis-bronzo/professional-hub/internal/db"
	"github.com/victor-lis-bronzo/professional-hub/internal/store"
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

// Ao subir, o hub fecha a busca que o processo anterior deixou aberta. A porta ocupada faz run
// voltar logo depois, sem ler nada (o banco não tem página).
func TestSubirFechaABuscaAberta(t *testing.T) {
	path := filepath.Join(t.TempDir(), "hub.db")
	open := func() *store.Repo {
		d, err := db.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { d.Close() })
		return store.New(d).ForOwner("dono")
	}
	id, err := open().BeginSearch(t.Context(), store.ActorUser)
	if err != nil {
		t.Fatal(err)
	}
	busy, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer busy.Close()
	t.Chdir(t.TempDir()) // sem .env
	t.Setenv("HUB_DB_PATH", path)
	t.Setenv("HUB_FILES_DIR", t.TempDir())
	t.Setenv("HUB_ADDR", busy.Addr().String())
	args := os.Args
	t.Cleanup(func() { os.Args = args })
	os.Args = []string{"hub"}
	if err := run(); err == nil {
		t.Fatal("subiu em uma porta ocupada")
	}
	s, err := open().GetSearch(t.Context(), id)
	if err != nil || !s.Stopped || s.Running {
		t.Errorf("%+v %v", s, err)
	}
}

// Um leitor guardado que o hub já não monta não impede o hub de subir: fica a última versão.
func TestSubirComCodigoQueNaoMonta(t *testing.T) {
	path := filepath.Join(t.TempDir(), "hub.db")
	open := func() *store.Repo {
		d, err := db.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { d.Close() })
		return store.New(d).ForOwner("dono")
	}
	repo := open()
	id, err := repo.SaveEmailAlert(t.Context(), store.EmailAlertInput{Name: "Exemplo", Senders: []string{"vagas@example.com"},
		Code: "function ler(email) { let a; let a }", Sample: []byte(`{"jobs":[]}`)})
	if err != nil {
		t.Fatal(err)
	}
	a, err := repo.GetEmailAlert(t.Context(), id, store.AlertKeyOK)
	if err != nil {
		t.Fatal(err)
	}
	// o código de uma versão antiga do hub, que aceitava o leitor
	old := func(int, []store.ScriptAlert) (string, error) { return "// código antigo\n", nil }
	if _, err := repo.ApproveEmailAlert(t.Context(), id, a.CodeHash(), old); err != nil {
		t.Fatal(err)
	}
	busy, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer busy.Close()
	t.Chdir(t.TempDir()) // sem .env
	t.Setenv("HUB_OWNER_ID", "dono")
	t.Setenv("HUB_DB_PATH", path)
	t.Setenv("HUB_FILES_DIR", t.TempDir())
	t.Setenv("HUB_ADDR", busy.Addr().String())
	args := os.Args
	t.Cleanup(func() { os.Args = args })
	os.Args = []string{"hub"}
	var logs bytes.Buffer
	log.SetOutput(&logs)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })
	var listen *net.OpError // a porta ocupada: run passou da montagem e foi atender
	if err := run(); !errors.As(err, &listen) {
		t.Fatalf("o hub não subiu: %v", err)
	}
	log.SetOutput(os.Stderr) // antes de ler: as limpezas em segundo plano ainda escrevem
	if !strings.Contains(logs.String(), "código dos alertas") {
		t.Errorf("sem aviso no log: %s", logs.String())
	}
	if c, err := open().LatestCode(t.Context()); err != nil || c.Version != 1 || c.Source != "// código antigo\n" {
		t.Errorf("%+v %v", c, err)
	}
}

// Ao desligar, a busca a pedido em andamento para e grava onde parou antes de o banco fechar.
func TestDesligarEncerraABuscaEmAndamento(t *testing.T) {
	d, err := db.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	repo := store.New(d).ForOwner("dono")
	job, err := repo.CreateJob(t.Context(), store.JobInput{Title: "Dev", URL: "https://aurora.example.com/1", CompanyName: "Empresa Aurora"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repo.SetCompanyWatch(t.Context(), job.Company.ID, true, store.ActorUser); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.AddCompanySource(t.Context(), job.Company.ID, "https://jobs.lever.co/aurora", store.ActorUser); err != nil {
		t.Fatal(err)
	}
	col := collector.NewRunner(func(ctx context.Context, _ collector.Source) (collector.Reading, error) {
		<-ctx.Done() // a página que não responde
		return collector.Reading{}, ctx.Err()
	})
	res, err := col.Start(t.Context(), repo, store.ActorUser)
	if err != nil || res.State != collector.StartStarted {
		t.Fatalf("%+v %v", res, err)
	}
	t.Cleanup(col.Stop)
	ctx, cancel := context.WithCancel(t.Context())
	startCollector(ctx, cancel, col, repo)()
	if p := col.Running("dono"); p != nil {
		t.Fatalf("a busca continua: %+v", p)
	}
	if s, err := repo.GetSearch(t.Context(), res.ID); err != nil || !s.Stopped {
		t.Errorf("%+v %v", s, err)
	}
}
