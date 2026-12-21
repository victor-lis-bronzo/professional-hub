// Package httpserver monta o servidor HTTP único: API, MCP e SPA estática.
package httpserver

import (
	"crypto/subtle"
	"encoding/json"
	"io/fs"
	"net/http"
	"path"
	"strings"
)

// Options define o que o servidor expõe.
type Options struct {
	APIToken string       // exigido em /api/* e /mcp (schema R5); vazio = recusa tudo
	MCP      http.Handler // handler do MCP (pode ser nil)
	API      http.Handler // rotas de /api/ já sem o prefixo (pode ser nil)
	Static   fs.FS        // SPA construída (raiz com index.html)
}

// New devolve o handler raiz.
func New(o Options) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	if o.API != nil {
		mux.Handle("/api/", RequireToken(o.APIToken, http.StripPrefix("/api", o.API)))
	}
	if o.MCP != nil {
		mux.Handle("/mcp", RequireToken(o.APIToken, o.MCP))
		mux.Handle("/mcp/", RequireToken(o.APIToken, o.MCP))
	}
	mux.Handle("/", spa(o.Static))
	return mux
}

// RequireToken recusa a chamada sem credencial válida, sem vazar detalhes.
// Se nenhum token foi configurado, recusa tudo (falha fechada).
func RequireToken(token string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if token == "" {
			WriteError(w, http.StatusServiceUnavailable, "acesso desativado: HUB_API_TOKEN não configurado")
			return
		}
		got := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		if got == r.Header.Get("Authorization") || subtle.ConstantTimeCompare([]byte(got), []byte(token)) != 1 {
			w.Header().Set("WWW-Authenticate", "Bearer")
			WriteError(w, http.StatusUnauthorized, "credencial ausente ou inválida")
			return
		}
		next.ServeHTTP(w, r)
	})
}

// WriteJSON escreve v como JSON.
func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

// WriteError escreve um erro padronizado.
func WriteError(w http.ResponseWriter, status int, msg string) {
	WriteJSON(w, status, map[string]string{"error": msg})
}

// spa serve arquivos estáticos e cai no index.html para rotas do cliente.
func spa(static fs.FS) http.Handler {
	files := http.FileServerFS(static)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if p == "" {
			p = "index.html"
		}
		if _, err := fs.Stat(static, p); err != nil {
			if _, err := fs.Stat(static, "index.html"); err != nil {
				http.Error(w, "front-end não construído: rode `make web`", http.StatusServiceUnavailable)
				return
			}
			r.URL.Path = "/"
		}
		files.ServeHTTP(w, r)
	})
}
