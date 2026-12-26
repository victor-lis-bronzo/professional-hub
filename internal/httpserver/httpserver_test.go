package httpserver

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"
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

func TestWellKnownNaoCaiNaSPA(t *testing.T) {
	for _, p := range []string{"/.well-known/oauth-protected-resource/mcp", "/.well-known/oauth-authorization-server"} {
		if c := do(handler("x"), p, "").Code; c != 404 {
			t.Errorf("%s = %d, quer 404", p, c)
		}
	}
}

func TestLimiteELockdown(t *testing.T) {
	lock := filepath.Join(t.TempDir(), "LOCKDOWN")
	lim := NewLimiter(3, time.Minute)
	ts := httptest.NewServer(New(Options{APIToken: "t", OwnerID: "o", Limiter: lim, LockdownFile: lock,
		API:    http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { WriteJSON(w, 200, map[string]bool{"ok": true}) }),
		Static: fstest.MapFS{"index.html": {Data: []byte("x")}}}))
	defer ts.Close()
	get := func() *http.Response {
		req, _ := http.NewRequest("GET", ts.URL+"/api/x", nil)
		req.Header.Set("Authorization", "Bearer t")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		return resp
	}
	for i := 0; i < 3; i++ {
		if c := get().StatusCode; c != 200 {
			t.Fatalf("chamada %d: %d", i+1, c)
		}
	}
	if r := get(); r.StatusCode != 429 || r.Header.Get("Retry-After") == "" {
		t.Errorf("acima do limite: %d %v", r.StatusCode, r.Header)
	}
	// janela nova libera; o interruptor recusa tudo até o arquivo sumir
	lim.now = func() time.Time { return time.Now().Add(2 * time.Minute) }
	if c := get().StatusCode; c != 200 {
		t.Errorf("nova janela: %d", c)
	}
	os.WriteFile(lock, nil, 0o600)
	if c := get().StatusCode; c != 503 {
		t.Errorf("com interruptor: %d", c)
	}
	os.Remove(lock)
	if c := get().StatusCode; c != 200 {
		t.Errorf("depois de remover o interruptor: %d", c)
	}
}

func TestHTTPSObrigatorio(t *testing.T) {
	h := New(Options{APIToken: "t", OwnerID: "o", RequireHTTPS: true, API: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("ok")) }),
		Static: fstest.MapFS{"index.html": {Data: []byte("x")}}})
	get := func(path, proto string) int {
		r := httptest.NewRequest("GET", path, nil)
		r.Header.Set("Authorization", "Bearer t")
		if proto != "" {
			r.Header.Set("X-Forwarded-Proto", proto)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code
	}
	if c := get("/api/x", ""); c != 400 {
		t.Errorf("http puro: %d", c)
	}
	if c := get("/api/x", "https"); c != 200 {
		t.Errorf("via proxy https: %d", c)
	}
	if c := get("/healthz", ""); c != 200 {
		t.Errorf("healthz deve ficar livre: %d", c)
	}
}

func TestAssetsComprimidosEComCacheLongo(t *testing.T) {
	h := New(Options{Static: fstest.MapFS{
		"index.html":           {Data: []byte("<html>spa</html>")},
		"assets/app-h.wasm":    {Data: []byte("original")},
		"assets/app-h.wasm.br": {Data: []byte("brotli")},
		"assets/app-h.wasm.gz": {Data: []byte("gzip")},
		"assets/mini-h.js":     {Data: []byte("mini")},
	}})
	get := func(path, accept string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("GET", path, nil)
		r.Header.Set("Accept-Encoding", accept)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	const long = "public, max-age=31536000, immutable"
	for _, c := range []struct{ path, accept, body, enc, ctype string }{
		{"/assets/app-h.wasm", "gzip, deflate, br, zstd", "brotli", "br", "application/wasm"},
		{"/assets/app-h.wasm", "gzip, br;q=0", "gzip", "gzip", "application/wasm"},
		{"/assets/app-h.wasm", "", "original", "", "application/wasm"},
		{"/assets/mini-h.js", "br", "mini", "", ""},
	} {
		w := get(c.path, c.accept)
		if w.Code != 200 || w.Body.String() != c.body || w.Header().Get("Content-Encoding") != c.enc || w.Header().Get("Cache-Control") != long {
			t.Errorf("%s (%q) = %d %q %v", c.path, c.accept, w.Code, w.Body.String(), w.Header())
		}
		if c.ctype != "" && (w.Header().Get("Content-Type") != c.ctype || w.Header().Get("Vary") != "Accept-Encoding") {
			t.Errorf("%s (%q): cabeçalhos %v", c.path, c.accept, w.Header())
		}
	}
	// Arquivo de uma versão antiga não pode virar index.html guardado por um ano.
	if w := get("/assets/velho-h.js", "br"); w.Code != 404 || w.Header().Get("Cache-Control") == long {
		t.Errorf("asset ausente = %d %v", w.Code, w.Header())
	}
	for _, p := range []string{"/", "/rota/do/cliente"} {
		if w := get(p, "br"); w.Code != 200 || w.Header().Get("Cache-Control") != "no-cache" {
			t.Errorf("%s = %d %v", p, w.Code, w.Header())
		}
	}
}

// Toda resposta leva os cabeçalhos, inclusive erros e recusas por falta de HTTPS.
func TestCabecalhosDeSeguranca(t *testing.T) {
	seguro := New(Options{Static: fstest.MapFS{}, RequireHTTPS: true})
	for nome, w := range map[string]*httptest.ResponseRecorder{
		"página":    do(handler("x"), "/", ""),
		"API 401":   do(handler("x"), "/api/vagas", ""),
		"API 200":   do(handler("x"), "/api/vagas", "Bearer x"),
		"asset 404": do(handler("x"), "/assets/nada.js", ""),
		"sem HTTPS": do(seguro, "/", ""),
	} {
		csp := w.Header().Get("Content-Security-Policy")
		for _, d := range []string{"default-src 'self'", "script-src 'self' 'unsafe-eval';", "frame-ancestors 'none'", "object-src 'none'"} {
			if !strings.Contains(csp, d) {
				t.Errorf("%s: CSP sem %q: %q", nome, d, csp)
			}
		}
		if strings.Contains(csp, "'unsafe-inline'") {
			t.Errorf("%s: CSP permissiva: %q", nome, csp)
		}
		for k, v := range map[string]string{"X-Frame-Options": "DENY", "X-Content-Type-Options": "nosniff", "Referrer-Policy": "same-origin"} {
			if got := w.Header().Get(k); got != v {
				t.Errorf("%s: %s = %q, quer %q", nome, k, got, v)
			}
		}
	}
}
