package api

import (
	"context"
	"github.com/victor-lis-bronzo/professional-hub/internal/blob"
	"github.com/victor-lis-bronzo/professional-hub/internal/db"
	"github.com/victor-lis-bronzo/professional-hub/internal/emailalerts"
	"github.com/victor-lis-bronzo/professional-hub/internal/httpserver"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/victor-lis-bronzo/professional-hub/internal/collector"
	"github.com/victor-lis-bronzo/professional-hub/internal/store"
)

func TestVerificarETestarFonte(t *testing.T) {
	fetch := func(_ context.Context, s collector.Source) (collector.Reading, error) {
		if strings.HasPrefix(s.Identifier, "sumiu") {
			return collector.Reading{}, collector.ErrNotFound
		}
		return collector.Reading{Postings: []collector.Posting{{ID: "1", Title: "Dev", URL: "https://jobs.lever.co/aurora/1"}},
			Complete: s.Identifier != "metade"}, nil // o teste usa endereços que o hub ainda não tem
	}
	ts, st := srvWith(t, "alice", collector.NewRunner(fetch))
	r := st.ForOwner("alice")
	j, err := r.CreateJob(t.Context(), store.JobInput{Title: "Dev", URL: "https://aurora.example.com/1", CompanyName: "Empresa Aurora"})
	if err != nil {
		t.Fatal(err)
	}
	add := func(url string) string {
		s, err := r.AddCompanySource(t.Context(), j.Company.ID, url, store.ActorUser)
		if err != nil {
			t.Fatal(err)
		}
		return s.ID
	}
	ok, broken, page := add("https://jobs.lever.co/aurora"), add("https://jobs.lever.co/sumiu"), add("https://aurora.example.com/vagas")

	if code, b := do(t, ts, "POST", "/api/sources/"+ok+"/check", ""); code != 200 || b["status"] != "em_dia" || b["last_count"] != 1.0 {
		t.Errorf("verificar: %d %v", code, b)
	}
	// a falha da plataforma não é falha da chamada: ela aparece na situação da fonte
	if code, b := do(t, ts, "POST", "/api/sources/"+broken+"/check", ""); code != 200 || b["status"] != "com_erro" || b["error_text"] != collector.ErrNotFound.Error() {
		t.Errorf("com erro: %d %v", code, b)
	}
	if code, _ := do(t, ts, "POST", "/api/sources/"+page+"/check", ""); code != 422 {
		t.Errorf("sem leitor: %d", code)
	}
	if code, _ := do(t, ts, "POST", "/api/sources/nada/check", ""); code != 404 {
		t.Errorf("inexistente: %d", code)
	}

	test := func(url string) (int, map[string]any) {
		return do(t, ts, "POST", "/api/sources/test", `{"url":"`+url+`"}`)
	}
	if code, b := test("https://boards.greenhouse.io/aurora-nova"); code != 200 || b["result"] != "ok" || b["count"] != 1.0 || b["reason"] != "" {
		t.Errorf("testar: %d %v", code, b)
	}
	if code, b := test("https://jobs.lever.co/metade"); code != 200 || b["result"] != "parcial" {
		t.Errorf("testar pela metade: %d %v", code, b)
	}
	// falha de leitura é um resultado do teste, com o motivo
	if code, b := test("https://boards.greenhouse.io/sumiu-nova"); code != 200 || b["result"] != "nao_le" || b["reason"] != collector.ErrNotFound.Error() {
		t.Errorf("testar com erro: %d %v", code, b)
	}
	for _, body := range []string{`{"url":"http://jobs.lever.co/aurora"}`, `{"url":"javascript:alert(1)"}`, `{}`, `x`} {
		if code, _ := do(t, ts, "POST", "/api/sources/test", body); code != 400 {
			t.Errorf("%s: %d", body, code)
		}
	}
}

func TestColetorDesligado(t *testing.T) {
	ts, _ := srv(t, "alice")
	for path, body := range map[string]string{"/api/sources/x/check": "", "/api/sources/test": `{"url":"https://jobs.lever.co/aurora"}`} {
		if code, b := do(t, ts, "POST", path, body); code != 409 || b["error"] != "a leitura automática está desligada neste hub" {
			t.Errorf("%s: %d %v", path, code, b)
		}
	}
}

func TestTestarNaoGrava(t *testing.T) {
	site := map[string]string{
		"/ok":      `<script type="application/ld+json">{"@type":"ItemList","numberOfItems":1,"itemListElement":[{"@type":"JobPosting","title":"Vaga 1"}]}</script>`,
		"/metade":  `<script type="application/ld+json">{"@type":"JobPosting","title":"Vaga 2"}</script>`,
		"/nenhuma": `<script type="application/ld+json">{"@type":"ItemList","numberOfItems":0}</script>`,
		"/nada":    `<p>sem vagas</p>`,
	}
	client := collector.NewClientWith(roundTrip(func(r *http.Request) (*http.Response, error) {
		body, ok := site[r.URL.Path]
		status := 200
		if !ok {
			status = 404
		}
		return &http.Response{StatusCode: status, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(body))}, nil
	}))
	d, err := db.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	st := store.New(d)
	files, err := blob.NewFS(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(httpserver.New(httpserver.Options{APIToken: "t", OwnerID: "alice",
		API: New(st, files, collector.NewRunner(client.Fetch), emailalerts.NewScript("https://hub.example.com")), Static: fstest.MapFS{"index.html": {Data: []byte("x")}}}))
	t.Cleanup(ts.Close)

	// o banco inteiro, de todos os donos
	count := func() (out [7]int) {
		for i, table := range []string{"companies", "company_sources", "jobs", "found_jobs", "searches", "search_pages", "search_jobs"} {
			if err := d.QueryRow("SELECT COUNT(*) FROM " + table).Scan(&out[i]); err != nil {
				t.Fatal(err)
			}
		}
		return
	}
	j, err := st.ForOwner("bob").CreateJob(t.Context(), store.JobInput{Title: "Dev", URL: "https://brisa.example.com/1", CompanyName: "Empresa Brisa"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.ForOwner("bob").AddCompanySource(t.Context(), j.Company.ID, "https://brisa.example.com/vagas", store.ActorUser); err != nil {
		t.Fatal(err)
	}

	t.Run("leitor-de-pagina/T6 o teste não cria empresa, página nem vaga", func(t *testing.T) {
		before := count()
		for path, want := range map[string]string{"/ok": "ok", "/metade": "parcial", "/nenhuma": "nenhuma", "/nada": "nao_le"} {
			code, b := do(t, ts, "POST", "/api/sources/test", `{"url":"https://aurora.example.com`+path+`"}`)
			examples, isList := b["examples"].([]any)
			if code != 200 || b["result"] != want || !isList || (want == "ok") != (b["count"] == 1.0 && b["announced"] == 1.0 && len(examples) == 1) {
				t.Errorf("%s: %d %v", path, code, b)
			}
		}
		if after := count(); after != before {
			t.Errorf("antes %v, depois %v", before, after)
		}
	})
}

func TestTestarEnderecoJaCadastrado(t *testing.T) {
	read := 0
	fetch := func(context.Context, collector.Source) (collector.Reading, error) {
		read++
		return collector.Reading{Postings: []collector.Posting{{ID: "1", Title: "Dev", URL: "https://aurora.example.com/1"}}, Complete: true}, nil
	}
	ts, st := srvWith(t, "alice", collector.NewRunner(fetch))
	add := func(owner, company, url string) {
		j, err := st.ForOwner(owner).CreateJob(t.Context(), store.JobInput{Title: "Dev", URL: url + "/1", CompanyName: company})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := st.ForOwner(owner).AddCompanySource(t.Context(), j.Company.ID, url, store.ActorUser); err != nil {
			t.Fatal(err)
		}
	}
	add("alice", "Empresa Aurora", "https://aurora.example.com/vagas")
	add("bob", "Empresa Brisa", "https://brisa.example.com/vagas")
	test := func(url string) map[string]any {
		code, b := do(t, ts, "POST", "/api/sources/test", `{"url":"`+url+`"}`)
		if code != 200 {
			t.Fatalf("%s: %d %v", url, code, b)
		}
		return b
	}

	t.Run("tela-adicionar-pagina/T5 o teste diz de que empresa é o endereço", func(t *testing.T) {
		// o mesmo endereço, escrito de outro jeito
		for _, url := range []string{"https://aurora.example.com/vagas", "https://www.aurora.example.com/vagas/?utm_source=x"} {
			if b := test(url); b["result"] != "repetida" || b["company_name"] != "Empresa Aurora" {
				t.Errorf("%s: %v", url, b)
			}
		}
		if read != 0 {
			t.Errorf("a página repetida foi aberta %d vezes", read)
		}
		// o endereço de outro dono não aparece
		if b := test("https://brisa.example.com/vagas"); b["result"] != "ok" || b["company_name"] != nil {
			t.Errorf("outro dono: %v", b)
		}
	})
	// só das três plataformas o hub faz a leitura diária
	for url, daily := range map[string]bool{"https://jobs.lever.co/aurora": true, "https://aurora.example.com/outra": false} {
		if b := test(url); b["daily"] != daily {
			t.Errorf("%s: %v", url, b)
		}
	}
}

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
