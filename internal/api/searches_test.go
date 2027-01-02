package api

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/victor-lis-bronzo/professional-hub/internal/collector"
	"github.com/victor-lis-bronzo/professional-hub/internal/store"
)

func TestBuscasRotasSessaoEIsolamento(t *testing.T) {
	ts, st := srv(t, "alice")
	// cria uma empresa com página e uma leitura com uma vaga cortada
	record := func(owner, name string) {
		t.Helper()
		r := st.ForOwner(owner)
		j, err := r.CreateJob(t.Context(), store.JobInput{Title: "Dev", URL: "https://" + name + ".example.com/1", CompanyName: "Empresa " + name})
		if err != nil {
			t.Fatal(err)
		}
		src, err := r.AddCompanySource(t.Context(), j.Company.ID, "https://boards.greenhouse.io/"+name, store.ActorUser)
		if err != nil {
			t.Fatal(err)
		}
		if err := r.RecordCollection(t.Context(), src.ID, 2, []store.CollectedJob{{Title: "Dev Sênior", URL: "https://boards.greenhouse.io/" + name + "/jobs/1",
			Reason: "O título diz 'Sênior', nível que você não marcou", CutKind: "nivel"}}); err != nil {
			t.Fatal(err)
		}
	}
	record("bob", "brisa")
	items, _, err := st.ForOwner("bob").ListSearches(t.Context(), "")
	if err != nil || len(items) != 1 {
		t.Fatal(items, err)
	}
	other := "/api/searches/" + items[0].ID

	for _, path := range []string{"/api/searches", other, other + "/cuts/nivel"} {
		if code := doNoAuth(t, ts.URL, "GET", path, ""); code != 401 {
			t.Errorf("sem sessão %s: %d", path, code)
		}
	}
	// outro dono não vê nada
	code, b := do(t, ts, "GET", "/api/searches", "")
	if list, ok := b["items"].([]any); code != 200 || !ok || len(list) != 0 || b["next"] != nil {
		t.Errorf("lista de outro dono: %d %v", code, b)
	}
	for _, path := range []string{other, other + "/cuts/nivel"} {
		if code, _ := do(t, ts, "GET", path, ""); code != 404 {
			t.Errorf("isolamento %s: %d", path, code)
		}
	}

	record("alice", "aurora")
	code, b = do(t, ts, "GET", "/api/searches", "")
	list, _ := b["items"].([]any)
	if code != 200 || len(list) != 1 {
		t.Fatalf("lista: %d %v", code, b)
	}
	item := list[0].(map[string]any)
	if item["kind"] != "hub" || item["phrase"] != "" || item["started_at"] == "" || item["read"] != 2.0 || item["kept"] != 0.0 || item["problem"] != nil {
		t.Errorf("linha: %v", item)
	}
	path := "/api/searches/" + item["id"].(string)
	code, b = do(t, ts, "GET", path, "")
	cuts, _ := b["cuts"].(map[string]any)
	back, isMap := b["brought_back"].(map[string]any)
	pages, isList := b["pages_with_problem"].([]any)
	if code != 200 || b["read"] != 2.0 || b["seen"] != 1.0 || b["new"] != 0.0 || b["in_doubt"] != 0.0 ||
		cuts["nivel"] != 1.0 || cuts["area"] != 0.0 || !isMap || len(back) != 0 || !isList || len(pages) != 0 {
		t.Errorf("busca: %d %v", code, b)
	}
	code, b = do(t, ts, "GET", path+"/cuts/nivel", "")
	if list, _ := b["items"].([]any); code != 200 || len(list) != 1 || list[0].(map[string]any)["company_name"] != "Empresa aurora" || list[0].(map[string]any)["brought_back"] != false || list[0].(map[string]any)["state"] != "filtrada" {
		t.Errorf("corte: %d %v", code, b)
	}
	code, b = do(t, ts, "GET", path+"/cuts/area", "")
	if list, ok := b["items"].([]any); code != 200 || !ok || len(list) != 0 {
		t.Errorf("corte sem vaga: %d %v", code, b)
	}
	for _, p := range []string{path + "/cuts/vista", "/api/searches/nada"} {
		if code, _ := do(t, ts, "GET", p, ""); code != 404 {
			t.Errorf("%s: %d", p, code)
		}
	}
}

// O contrato de POST /api/searches e o andamento em GET (issue #238).
func TestPedirBusca(t *testing.T) {
	gate := make(chan struct{})
	col := collector.NewRunner(func(context.Context, collector.Source) (collector.Reading, error) {
		<-gate
		return collector.Reading{Complete: true}, nil
	})
	ts, st := srvWith(t, "alice", col)
	var once sync.Once
	release := func() { once.Do(func() { close(gate) }) }
	t.Cleanup(func() { release(); col.Wait() })

	if code, b := do(t, ts, "POST", "/api/searches", ""); code != 422 || b["state"] != "no_pages" {
		t.Errorf("sem páginas: %d %v", code, b)
	}
	if code := doNoAuth(t, ts.URL, "POST", "/api/searches", ""); code != 401 {
		t.Errorf("sem sessão: %d", code)
	}
	r := st.ForOwner("alice")
	j, err := r.CreateJob(t.Context(), store.JobInput{Title: "Dev", URL: "https://aurora.example.com/1", CompanyName: "Empresa Aurora"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.SetCompanyWatch(t.Context(), j.Company.ID, true, store.ActorUser); err != nil {
		t.Fatal(err)
	}
	if _, err := r.AddCompanySource(t.Context(), j.Company.ID, "https://boards.greenhouse.io/aurora", store.ActorUser); err != nil {
		t.Fatal(err)
	}
	code, b := do(t, ts, "POST", "/api/searches", "")
	id, _ := b["id"].(string)
	if code != 202 || b["state"] != "started" || b["pages"] != 1.0 || id == "" {
		t.Fatalf("começar: %d %v", code, b)
	}
	if code, b := do(t, ts, "POST", "/api/searches", ""); code != 409 || b["state"] != "running" || b["id"] != id || b["done"] != 0.0 || b["pages"] != 1.0 {
		t.Errorf("em andamento: %d %v", code, b)
	}
	_, b = do(t, ts, "GET", "/api/searches", "")
	running, _ := b["running"].(map[string]any)
	if running["id"] != id || running["done"] != 0.0 || running["pages"] != 1.0 || running["asked_by"] != "usuario" || b["retry_at"] != nil {
		t.Errorf("andamento: %v", b)
	}
	release()
	col.Wait()
	if code, b := do(t, ts, "POST", "/api/searches", ""); code != 429 || b["state"] != "wait" || !strings.HasSuffix(b["retry_at"].(string), "-03:00") {
		t.Errorf("espera: %d %v", code, b)
	}
	if _, b = do(t, ts, "GET", "/api/searches", ""); b["running"] != nil || b["retry_at"] == nil {
		t.Errorf("depois: %v", b)
	}
	off, _ := srv(t, "alice")
	if code, _ := do(t, off, "POST", "/api/searches", ""); code != 409 {
		t.Errorf("coletor desligado: %d", code)
	}
}

// A busca que termina no meio da resposta de GET não deixa um item em andamento sem `running`: a
// tela pararia de conferir e o aviso do fim não sairia.
func TestBuscaQueTerminaDuranteAResposta(t *testing.T) {
	gate := make(chan struct{})
	col := collector.NewRunner(func(context.Context, collector.Source) (collector.Reading, error) {
		<-gate
		return collector.Reading{Complete: true}, nil
	})
	ts, st := srvWith(t, "alice", col)
	var once sync.Once
	release := func() { once.Do(func() { close(gate) }) }
	t.Cleanup(func() { release(); col.Wait() })
	var skew, calls, finishAt atomic.Int64
	st.SetClock(func() time.Time {
		// no pedido marcado, a leitura acaba antes de o hub responder
		if calls.Add(1) == finishAt.Load() {
			release()
			col.Wait()
		}
		return time.Date(2026, 12, 30, 18, 0, 0, 0, time.UTC).Add(time.Duration(skew.Load()))
	})
	r := st.ForOwner("alice")
	j, err := r.CreateJob(t.Context(), store.JobInput{Title: "Dev", URL: "https://aurora.example.com/1", CompanyName: "Empresa Aurora"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.SetCompanyWatch(t.Context(), j.Company.ID, true, store.ActorUser); err != nil {
		t.Fatal(err)
	}
	if _, err := r.AddCompanySource(t.Context(), j.Company.ID, "https://boards.greenhouse.io/aurora", store.ActorUser); err != nil {
		t.Fatal(err)
	}
	// uma busca já terminada, para a resposta trazer também a hora do próximo pedido
	if code, b := do(t, ts, "POST", "/api/searches", ""); code != 202 {
		t.Fatalf("começar: %d %v", code, b)
	}
	gate <- struct{}{}
	col.Wait()
	skew.Store(int64(time.Hour))
	if code, b := do(t, ts, "POST", "/api/searches", ""); code != 202 {
		t.Fatalf("segunda: %d %v", code, b)
	}
	// conta as leituras do relógio de um GET; no seguinte, a busca acaba na última delas
	calls.Store(0)
	do(t, ts, "GET", "/api/searches", "")
	n := calls.Load()
	calls.Store(0)
	finishAt.Store(n)
	_, b := do(t, ts, "GET", "/api/searches", "")
	if calls.Load() < n {
		t.Fatalf("a busca não acabou durante a resposta: %d de %d", calls.Load(), n)
	}
	first := b["items"].([]any)[0].(map[string]any)
	if first["running"] == true && b["running"] == nil {
		t.Errorf("item em andamento sem `running`: %v", b)
	}
}

// GET e PUT /api/search-times (issue #239); valem também com a leitura automática desligada.
func TestHorariosDaBusca(t *testing.T) {
	ts, st := srv(t, "alice")
	st.SetClock(func() time.Time { return time.Date(2026, 12, 30, 18, 0, 0, 0, time.UTC) }) // 15h em São Paulo
	code, b := do(t, ts, "GET", "/api/search-times", "")
	if code != 200 || fmt.Sprint(b["times"]) != "[06:00]" || b["next_at"] != "2026-12-31T06:00:00-03:00" {
		t.Errorf("sem escolha: %d %v", code, b)
	}
	code, b = do(t, ts, "PUT", "/api/search-times", `{"times":["18:00","00:00"]}`)
	if code != 200 || fmt.Sprint(b["times"]) != "[00:00 18:00]" || b["next_at"] != "2026-12-30T18:00:00-03:00" {
		t.Errorf("mudar: %d %v", code, b)
	}
	if code, b := do(t, ts, "PUT", "/api/search-times", `{"times":["06:00","06:00"]}`); code != 422 || !strings.Contains(b["error"].(string), "um ou dois horários diferentes") {
		t.Errorf("repetidos: %d %v", code, b)
	}
	if code, _ := do(t, ts, "PUT", "/api/search-times", `x`); code != 400 {
		t.Errorf("corpo inválido: %d", code)
	}
	if _, b := do(t, ts, "GET", "/api/search-times", ""); fmt.Sprint(b["times"]) != "[00:00 18:00]" {
		t.Errorf("depois: %v", b)
	}
	if code := doNoAuth(t, ts.URL, "PUT", "/api/search-times", `{"times":["09:00"]}`); code != 401 {
		t.Errorf("sem sessão: %d", code)
	}
}
