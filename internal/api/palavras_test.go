package api

import (
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"github.com/victor-lis-bronzo/professional-hub/internal/store"
)

// A lista "Nunca apareçam na tela" (docs/design/busca/regras/palavras.md) vale também para o
// que o servidor manda para o usuário. As telas são conferidas em web/checks/palavras.mjs.
var forbidden = regexp.MustCompile(`\b(fontes?|watchlists?|adaptador(es)?|plataformas?|coletor(es)?|coletadas?|filtradas?|lotes?|funil|funis|triage(m|ns)|fichas?|coberturas?|prioridades?|focos?|reconhec\w*|lacunas?|mcp|groq|tokens?|agentes?)\b`)

func TestPalavrasDoServidor(t *testing.T) {
	ts, st := srv(t, "alice")
	r := st.ForOwner("alice")
	j, err := r.CreateJob(t.Context(), store.JobInput{Title: "Dev", URL: "https://aurora.example.com/1", CompanyName: "Empresa Aurora"})
	if err != nil {
		t.Fatal(err)
	}
	src, err := r.AddCompanySource(t.Context(), j.Company.ID, "https://boards.greenhouse.io/aurora", store.ActorUser)
	if err != nil {
		t.Fatal(err)
	}
	if err := r.RecordCollection(t.Context(), src.ID, 1, []store.CollectedJob{{Title: "Dev Go", URL: "https://boards.greenhouse.io/aurora/jobs/1", Facts: `{}`}}); err != nil {
		t.Fatal(err)
	}
	_, items := do(t, ts, "GET", "/api/collected", "")
	found := items["items"].([]any)[0].(map[string]any)["id"].(string)
	company := "/api/companies/" + j.Company.ID

	t.Run("tela-nomes-e-enderecos/T1 erros do servidor", func(t *testing.T) {
		for _, c := range []struct{ method, path, body string }{
			{"POST", company + "/sources", `{"url":"http://example.com/vagas"}`},
			{"POST", company + "/sources", `{"url":"https://boards.greenhouse.io/aurora"}`},
			{"PATCH", "/api/sources/nada", `{"active":false}`},
			{"POST", "/api/collected/" + found + "/recover", ""},
			{"POST", "/api/collected/" + found + "/recover/undo", ""},
			{"POST", "/api/tokens", `{"name":"","scopes":["vagas:ler"],"days":1}`},
			{"DELETE", "/api/tokens/nada", ""},
		} {
			code, b := do(t, ts, c.method, c.path, c.body)
			msg, _ := b["error"].(string)
			if code < 400 || msg == "" || forbidden.MatchString(strings.ToLower(msg)) {
				t.Errorf("%s %s: %d %q", c.method, c.path, code, msg)
			}
		}
	})

	t.Run("tela-nomes-e-enderecos/T1 contexto copiado", func(t *testing.T) {
		if forbidden.MatchString(strings.ToLower(store.ContextInstruction)) {
			t.Errorf("contexto: %q", store.ContextInstruction)
		}
	})

	t.Run("tela-nomes-e-enderecos/T1 páginas do login de aplicativos", func(t *testing.T) {
		e := oauthSetup(t, "vagas:ler")
		c := browser()
		_, page := e.consentPage(t, c, e.request(nil))
		res, err := http.Get(e.ts.URL + "/oauth/authorize?" + url.Values{"client_id": {"nada"}}.Encode())
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		problem, _ := io.ReadAll(res.Body)
		for _, html := range []string{page, string(problem)} {
			text := regexp.MustCompile(`(?s)<style>.*?</style>|<[^>]*>`).ReplaceAllString(html, " ")
			if w := forbidden.FindString(strings.ToLower(text)); w != "" {
				t.Errorf("%q em %s", w, text)
			}
		}
	})
}
