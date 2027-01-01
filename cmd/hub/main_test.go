package main

import (
	"context"
	"io"
	"net"
	"os"
	"path/filepath"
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
