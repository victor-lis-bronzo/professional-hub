// Package httpserver monta o servidor HTTP único: API, MCP e SPA estática.
package httpserver

import (
	"crypto/subtle"
	"encoding/json"
	"github.com/victor-lis-bronzo/professional-hub/internal/auth"
	"io/fs"
	"net/http"
	"path"
	"strings"
)

// Options define o que o servidor expõe.
type Options struct {
	APIToken string       // exigido em /api/* e /mcp (schema R5); vazio = recusa tudo
	OwnerID  string       // dono dos dados a que o token dá acesso (schema R6)
	MCP      http.Handler // handler do MCP (pode ser nil)
	API      http.Handler // rotas de /api/ já sem o prefixo (pode ser nil)
	Static   fs.FS        // SPA construída (raiz com index.html)
	Audit    Auditor      // auditoria (pode ser nil)
	Limiter  *Limiter     // limite de chamadas da credencial (pode ser nil)
	// LockdownFile: se este arquivo existir, toda chamada autenticada é recusada
	// (interruptor que "revoga" todos os acessos de uma vez). Vazio desliga.
	LockdownFile string
}

// Auditor recebe os eventos de auditoria do HTTP.
type Auditor interface {
	LoginFailed(r *http.Request)
	Request(r *http.Request, status int)
}

// New devolve o handler raiz.
func New(o Options) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	if o.API != nil {
		mux.Handle("/api/", requireToken(o.APIToken, o.OwnerID, o.Audit, guard(o.LockdownFile, o.Limiter, auditChanges(o.Audit, http.StripPrefix("/api", o.API)))))
	}
	if o.MCP != nil {
		mux.Handle("/mcp", requireToken(o.APIToken, o.OwnerID, o.Audit, guard(o.LockdownFile, o.Limiter, o.MCP)))
		mux.Handle("/mcp/", requireToken(o.APIToken, o.OwnerID, o.Audit, guard(o.LockdownFile, o.Limiter, o.MCP)))
	}
	mux.Handle("/", spa(o.Static))
	return mux
}

// RequireToken recusa a chamada sem credencial válida, sem vazar detalhes, e
// coloca o dono dos dados no contexto. Se nenhum token foi configurado, recusa
// tudo (falha fechada). A autenticação definitiva (Cognito, MFA) vem na task #18.
func RequireToken(token, ownerID string, next http.Handler) http.Handler {
	return requireToken(token, ownerID, nil, next)
}

func requireToken(token, ownerID string, aud Auditor, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if token == "" {
			WriteError(w, http.StatusServiceUnavailable, "acesso desativado: HUB_API_TOKEN não configurado")
			return
		}
		got := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		if got == r.Header.Get("Authorization") || subtle.ConstantTimeCompare([]byte(got), []byte(token)) != 1 {
			if aud != nil {
				aud.LoginFailed(r)
			}
			w.Header().Set("WWW-Authenticate", "Bearer")
			WriteError(w, http.StatusUnauthorized, "credencial ausente ou inválida")
			return
		}
		next.ServeHTTP(w, r.WithContext(auth.WithOwner(r.Context(), ownerID)))
	})
}

// auditChanges registra as chamadas da UI que alteram dados (POST, PUT, DELETE).
func auditChanges(aud Auditor, next http.Handler) http.Handler {
	if aud == nil {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet || r.Method == http.MethodHead {
			next.ServeHTTP(w, r)
			return
		}
		sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(sw, r)
		aud.Request(r, sw.status)
	})
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(code int) { w.status = code; w.ResponseWriter.WriteHeader(code) }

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
