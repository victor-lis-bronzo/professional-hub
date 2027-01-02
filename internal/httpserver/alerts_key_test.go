package httpserver

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"

	"github.com/victor-lis-bronzo/professional-hub/internal/auth"
)

// A chave dos alertas vale só em /ingest/email/, e nenhuma outra vale lá.
func TestChaveDosAlertasSoEntregaVagas(t *testing.T) {
	ok := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(r.URL.Path)) })
	who := map[string]auth.Principal{
		"alertas": {Owner: "o", TokenID: "k1", Kind: auth.KindAPI, Scopes: []string{auth.ScopeAlerts}},
		"claude":  {Owner: "o", TokenID: "k2", Kind: auth.KindAPI, Scopes: auth.AllScopes},
		"oauth":   {Owner: "o", TokenID: "k3", Kind: auth.KindOAuth, Scopes: auth.AllScopes},
		"sessao":  {Owner: "o", TokenID: "k4", Kind: auth.KindSession},
	}
	var used []string
	h := New(Options{MCP: ok, API: ok, Ingest: ok, Static: fstest.MapFS{"index.html": {Data: []byte("x")}},
		Resolve: func(_ context.Context, secret string) (auth.Principal, error) {
			p, found := who[secret]
			if !found {
				return p, errors.New("não vale")
			}
			return p, nil
		},
		AlertsKeyUsed: func(_ context.Context, p auth.Principal) error { used = append(used, p.TokenID); return nil },
	})
	for _, c := range []struct {
		key, method, path string
		want              int
	}{
		{"alertas", "POST", "/ingest/email/run", 200},
		{"alertas", "GET", "/ingest/email/run", 405},
		{"alertas", "POST", "/mcp", 403},
		{"alertas", "POST", "/mcp/", 403},
		{"alertas", "GET", "/api/jobs", 401},
		{"claude", "POST", "/ingest/email/run", 403},
		{"oauth", "POST", "/ingest/email/run", 401},
		{"sessao", "POST", "/ingest/email/run", 401},
		{"errada", "POST", "/ingest/email/run", 401},
		{"claude", "POST", "/mcp", 200},
	} {
		t.Run("alertas-por-email/T9 "+c.key+" "+c.method+" "+c.path, func(t *testing.T) {
			r := httptest.NewRequest(c.method, c.path, nil)
			r.Header.Set("Authorization", "Bearer "+c.key)
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != c.want {
				t.Errorf("%d %s; quer %d", w.Code, w.Body, c.want)
			}
			if c.want == 200 && c.key == "alertas" && (w.Body.String() != "/run" || w.Header().Get("Cache-Control") != "no-store") {
				t.Errorf("%q %v", w.Body, w.Header())
			}
		})
	}
	if len(used) != 1 || used[0] != "k1" {
		t.Errorf("só o pedido aceito conta como uso: %v", used)
	}
}

// Toda resposta de /ingest/email/ leva no-store, também as recusas antes da rota.
func TestChaveDosAlertasRecusaSemCache(t *testing.T) {
	ok := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})
	lockdown := filepath.Join(t.TempDir(), "LOCKDOWN")
	h := New(Options{Ingest: ok, APIToken: "segredo", OwnerID: "o", LockdownFile: lockdown, Static: fstest.MapFS{"index.html": {Data: []byte("x")}}})
	check := func(secret string, want int) {
		t.Helper()
		r := httptest.NewRequest("POST", "/ingest/email/run", nil)
		r.Header.Set("Authorization", "Bearer "+secret)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != want || w.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("%d %v; quer %d com no-store", w.Code, w.Header(), want)
		}
	}
	check("errada", http.StatusUnauthorized)
	if err := os.WriteFile(lockdown, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	check("segredo", http.StatusServiceUnavailable)
}

// Se a conferência da chave recusa o pedido, a rota não roda.
func TestChaveDosAlertasRecusadaNaConferencia(t *testing.T) {
	for _, c := range []struct {
		err  error
		want int
	}{{auth.ErrCredential, http.StatusUnauthorized}, {errors.New("banco"), http.StatusInternalServerError}} {
		ran := false
		h := New(Options{Ingest: http.HandlerFunc(func(http.ResponseWriter, *http.Request) { ran = true }),
			Static: fstest.MapFS{"index.html": {Data: []byte("x")}},
			Resolve: func(context.Context, string) (auth.Principal, error) {
				return auth.Principal{Owner: "o", TokenID: "k1", Kind: auth.KindAPI, Scopes: []string{auth.ScopeAlerts}}, nil
			},
			AlertsKeyCheck: func(context.Context, auth.Principal) error { return c.err },
		})
		r := httptest.NewRequest("POST", "/ingest/email/run", nil)
		r.Header.Set("Authorization", "Bearer x")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != c.want || ran {
			t.Errorf("%v: %d, rota rodou: %v; quer %d", c.err, w.Code, ran, c.want)
		}
	}
}
