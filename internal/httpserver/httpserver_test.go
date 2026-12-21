package httpserver

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"
)

func handler(token string) http.Handler {
	ok := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("ok")) })
	return New(Options{
		APIToken: token, OwnerID: "o1", MCP: ok, API: ok,
		Static: fstest.MapFS{"index.html": {Data: []byte("<html>spa</html>")}},
	})
}

func do(h http.Handler, path, auth string) *httptest.ResponseRecorder {
	r := httptest.NewRequest("GET", path, nil)
	if auth != "" {
		r.Header.Set("Authorization", auth)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func TestRotasProtegidasExigemToken(t *testing.T) {
	h := handler("segredo")
	for _, p := range []string{"/mcp", "/api/vagas"} {
		if c := do(h, p, "").Code; c != 401 {
			t.Errorf("%s sem token = %d, quer 401", p, c)
		}
		if c := do(h, p, "Bearer errado").Code; c != 401 {
			t.Errorf("%s token errado = %d, quer 401", p, c)
		}
		if c := do(h, p, "Bearer segredo").Code; c != 200 {
			t.Errorf("%s token certo = %d, quer 200", p, c)
		}
	}
}

func TestSemTokenConfiguradoFalhaFechada(t *testing.T) {
	if c := do(handler(""), "/mcp", "Bearer ").Code; c != 503 {
		t.Errorf("sem HUB_API_TOKEN = %d, quer 503", c)
	}
}

func TestHealthzEhPublicoESpaTemFallback(t *testing.T) {
	h := handler("x")
	if c := do(h, "/healthz", "").Code; c != 200 {
		t.Errorf("healthz = %d", c)
	}
	if w := do(h, "/rota/do/cliente", ""); w.Code != 200 || w.Body.String() != "<html>spa</html>" {
		t.Errorf("fallback da SPA falhou: %d %q", w.Code, w.Body.String())
	}
}
