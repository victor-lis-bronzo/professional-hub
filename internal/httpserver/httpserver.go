// Package httpserver monta o servidor HTTP único: API, MCP e SPA estática.
package httpserver

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"github.com/victor-lis-bronzo/professional-hub/internal/auth"
	"github.com/victor-lis-bronzo/professional-hub/internal/ratelimit"
	"io"
	"io/fs"
	"log"
	"mime"
	"net/http"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Options define o que o servidor expõe.
type Options struct {
	APIToken     string           // exigido em /api/* e /mcp (schema R5); vazio = recusa tudo
	OwnerID      string           // dono dos dados a que o token dá acesso (schema R6)
	MCP          http.Handler     // handler do MCP (pode ser nil)
	API          http.Handler     // rotas de /api/ já sem o prefixo (pode ser nil)
	Ingest       http.Handler     // rotas de /ingest/email/ já sem o prefixo (pode ser nil)
	Static       fs.FS            // SPA construída (raiz com index.html)
	Audit        Auditor          // auditoria (pode ser nil)
	Resolve      Resolver         // credenciais do banco; nil usa APIToken/OwnerID (dev e testes)
	Login        http.Handler     // rotas públicas do login e do OAuth (pode ser nil)
	PublicURL    string           // endereço público, sem barra final; anuncia o OAuth no 401 do MCP
	LoginLimiter *ratelimit.Keyed // limite do login por endereço, que não tem credencial ainda
	RequireHTTPS bool             // recusa chamadas que não chegaram por HTTPS (atrás do proxy)
	Limiter      *Limiter         // limite de chamadas da credencial (pode ser nil)
	// AlertsKeyCheck confere a chave antes de cada pedido a /ingest/email/ (pode ser nil).
	AlertsKeyCheck func(ctx context.Context, p auth.Principal) error
	// AlertsKeyUsed é chamada depois de cada pedido que a rota aceitou, com 2xx (pode ser nil).
	AlertsKeyUsed func(ctx context.Context, p auth.Principal) error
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
	resolve, configured := o.Resolve, o.Resolve != nil
	if resolve == nil {
		resolve, configured = StaticResolver(o.APIToken, o.OwnerID), o.APIToken != ""
	}
	if o.Login != nil {
		login := guard(o.LockdownFile, nil, perAddress(o.LoginLimiter, o.Login))
		mux.Handle("/auth/", login)
		mux.Handle("POST /api/auth/session", login)
		mux.Handle("/oauth/", login)
		for _, p := range oauthMetadata {
			mux.Handle(p, login)
		}
	}
	if o.API != nil {
		mux.Handle("/api/", requireToken(resolve, configured, o.Audit, []string{auth.KindSession}, "", guard(o.LockdownFile, o.Limiter, auditChanges(o.Audit, http.StripPrefix("/api", o.API)))))
	}
	if o.MCP != nil {
		metadata := ""
		if o.Login != nil && o.PublicURL != "" {
			metadata = o.PublicURL + "/.well-known/oauth-protected-resource/mcp"
		}
		mux.Handle("/mcp", requireToken(resolve, configured, o.Audit, []string{auth.KindAPI, auth.KindOAuth}, metadata, guard(o.LockdownFile, o.Limiter, notAlertsKey(o.MCP))))
		mux.Handle("/mcp/", requireToken(resolve, configured, o.Audit, []string{auth.KindAPI, auth.KindOAuth}, metadata, guard(o.LockdownFile, o.Limiter, notAlertsKey(o.MCP))))
	}
	if o.Ingest != nil {
		mux.Handle("/ingest/email/", noStore(requireToken(resolve, configured, o.Audit, []string{auth.KindAPI}, "",
			guard(o.LockdownFile, o.Limiter, auditChanges(o.Audit, alertsOnly(o.AlertsKeyCheck, o.AlertsKeyUsed, http.StripPrefix("/ingest/email", o.Ingest)))))))
	}
	// Sem isto a SPA responderia 200 com HTML, e clientes MCP que procuram os
	// metadados de OAuth aqui entenderiam errado.
	mux.Handle("/.well-known/", http.NotFoundHandler())
	mux.Handle("/", spa(o.Static))
	if o.RequireHTTPS {
		return securityHeaders(httpsOnly(mux))
	}
	return securityHeaders(mux)
}

// contentPolicy limita o que a página carrega e quem pode exibi-la. Tudo vem do
// próprio hub, sem script embutido na página. As exceções são da pré-visualização
// do currículo: o PDF é um blob: num quadro, e o compilador (typst.ts) cria funções
// a partir de texto, o que exige 'unsafe-eval' ('wasm-unsafe-eval' não basta).
const contentPolicy = "default-src 'self'; script-src 'self' 'unsafe-eval'; " +
	"frame-src blob:; object-src 'none'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'"

// securityHeaders vale para toda resposta: impede que outro site exiba o hub num
// quadro (clickjacking), que o navegador adivinhe o tipo de um arquivo e que o
// endereço da página vá para outros sites. O HSTS fica no Caddy.
func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", contentPolicy)
		h.Set("X-Frame-Options", "DENY")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "same-origin")
		next.ServeHTTP(w, r)
	})
}

// oauthMetadata são os únicos caminhos de /.well-known/ que existem.
var oauthMetadata = []string{
	"/.well-known/oauth-protected-resource",
	"/.well-known/oauth-protected-resource/mcp",
	"/.well-known/oauth-authorization-server",
}

// Resolver confere o segredo e devolve quem ele representa.
type Resolver func(ctx context.Context, secret string) (auth.Principal, error)

// StaticResolver é o resolvedor de desenvolvimento e de testes: um segredo fixo
// com acesso total ao dono dado. A produção usa tokens do banco.
func StaticResolver(token, ownerID string) Resolver {
	return func(_ context.Context, secret string) (auth.Principal, error) {
		if token == "" || subtle.ConstantTimeCompare([]byte(secret), []byte(token)) != 1 {
			return auth.Principal{}, errors.New("credencial inválida")
		}
		return auth.Principal{Owner: ownerID, Kind: auth.KindStatic, Scopes: []string{auth.ScopeAll}, MFAAt: time.Now()}, nil
	}
}

// RequireToken recusa a chamada sem credencial válida, sem vazar detalhes, e
// coloca o chamador no contexto. Sem token configurado, recusa tudo (falha fechada).
func RequireToken(token, ownerID string, next http.Handler) http.Handler {
	return requireToken(StaticResolver(token, ownerID), token != "", nil, nil, "", next)
}

// requireToken aceita só credenciais dos tipos `kinds` (vazio = qualquer um).
// A API aceita sessões da UI; o MCP aceita só tokens de API e de OAuth: um token
// vazado de um cliente não alcança a API da interface (ações destrutivas, tokens).
// `metadata`, se houver, diz no 401 onde o cliente descobre como fazer login.
func requireToken(resolve Resolver, configured bool, aud Auditor, kinds []string, metadata string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !configured {
			WriteError(w, http.StatusServiceUnavailable, "acesso desativado: nenhuma credencial configurada")
			return
		}
		got := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		var p auth.Principal
		var err error
		if got == r.Header.Get("Authorization") || got == "" {
			err = errors.New("sem credencial")
		} else {
			p, err = resolve(r.Context(), got)
		}
		if err == nil && len(kinds) > 0 && !slices.Contains(kinds, p.Kind) && p.Kind != auth.KindStatic {
			err = errors.New("tipo de credencial não vale aqui")
		}
		if err != nil {
			if aud != nil {
				aud.LoginFailed(r)
			}
			challenge := "Bearer"
			if metadata != "" {
				challenge += ` resource_metadata="` + metadata + `"`
				if got != "" {
					challenge += `, error="invalid_token"` // o cliente sabe que é hora de renovar
				}
			}
			w.Header().Set("WWW-Authenticate", challenge)
			WriteError(w, http.StatusUnauthorized, "credencial ausente ou inválida")
			return
		}
		next.ServeHTTP(w, r.WithContext(auth.WithPrincipal(r.Context(), p)))
	})
}

// notAlertsKey recusa no MCP a chave dos alertas por e-mail: ela fica no Google e só entrega vagas.
func notAlertsKey(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if p, ok := auth.From(r.Context()); ok && slices.Contains(p.Scopes, auth.ScopeAlerts) {
			WriteError(w, http.StatusForbidden, "esta chave só entrega as vagas dos alertas por e-mail")
			return
		}
		next.ServeHTTP(w, r)
	})
}

// noStore proíbe guardar qualquer resposta, inclusive as recusas antes da rota.
func noStore(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

// alertsOnly deixa passar só a chave dos alertas por e-mail, e só POST. `check` recusa a que deixou
// de valer; `used` só é avisada do pedido que a rota aceitou, e é ele que troca a chave.
func alertsOnly(check, used func(context.Context, auth.Principal) error, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p, ok := auth.From(r.Context())
		if !ok || !p.Has(auth.ScopeAlerts) {
			WriteError(w, http.StatusForbidden, "esta chave não entrega vagas dos alertas por e-mail; crie a chave em Alertas por e-mail")
			return
		}
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", http.MethodPost)
			WriteError(w, http.StatusMethodNotAllowed, "use POST")
			return
		}
		if check != nil {
			err := check(r.Context(), p)
			if errors.Is(err, auth.ErrCredential) { // revogada ou trocada depois de reconhecida
				w.Header().Set("WWW-Authenticate", "Bearer")
				WriteError(w, http.StatusUnauthorized, err.Error())
				return
			}
			if err != nil {
				log.Printf("alertas: conferir a chave: %v", err)
				WriteError(w, http.StatusInternalServerError, "erro interno ao acessar o banco; nada foi alterado, tente novamente")
				return
			}
		}
		sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(sw, r)
		if used == nil || sw.status < 200 || sw.status > 299 {
			return
		}
		// o pedido já foi gravado: uma falha aqui só adia a troca para o próximo pedido aceito
		if err := used(context.WithoutCancel(r.Context()), p); err != nil {
			log.Printf("alertas: registrar o uso da chave: %v", err)
		}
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
		_, err := fs.Stat(static, p)
		// assets/ tem o hash do conteúdo no nome: guarda por um ano. O resto (index.html)
		// é sempre conferido, senão o navegador ficaria preso a uma versão antiga.
		if strings.HasPrefix(p, "assets/") {
			if err != nil { // arquivo de outra versão: 404, nunca o index.html no lugar
				http.NotFound(w, r)
				return
			}
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
			if serveCompressed(w, r, static, p) {
				return
			}
		} else {
			w.Header().Set("Cache-Control", "no-cache")
		}
		if err != nil {
			if _, err := fs.Stat(static, "index.html"); err != nil {
				http.Error(w, "front-end não construído: rode `make web`", http.StatusServiceUnavailable)
				return
			}
			r.URL.Path = "/"
		}
		files.ServeHTTP(w, r)
	})
}

// serveCompressed entrega a cópia .br ou .gz feita na construção do front-end
// (web/vite.config.ts), se existir e o navegador aceitar. Devolve false se não serviu.
func serveCompressed(w http.ResponseWriter, r *http.Request, static fs.FS, p string) bool {
	for _, enc := range []struct{ name, ext string }{{"br", ".br"}, {"gzip", ".gz"}} {
		f, err := static.Open(p + enc.ext)
		if err != nil {
			continue
		}
		defer f.Close()
		w.Header().Set("Vary", "Accept-Encoding")
		info, err := f.Stat()
		if err != nil || !acceptsEncoding(r.Header.Get("Accept-Encoding"), enc.name) {
			continue
		}
		ctype := mime.TypeByExtension(path.Ext(p))
		if ctype == "" {
			ctype = "application/octet-stream"
		}
		w.Header().Set("Content-Type", ctype)
		w.Header().Set("Content-Encoding", enc.name)
		w.Header().Set("Content-Length", strconv.FormatInt(info.Size(), 10))
		io.Copy(w, f)
		return true
	}
	return false
}

// acceptsEncoding diz se o cabeçalho Accept-Encoding aceita `name` (q=0 recusa).
func acceptsEncoding(header, name string) bool {
	for _, part := range strings.Split(header, ",") {
		enc, params, _ := strings.Cut(part, ";")
		if !strings.EqualFold(strings.TrimSpace(enc), name) {
			continue
		}
		q, ok := strings.CutPrefix(strings.ReplaceAll(params, " ", ""), "q=")
		v, err := strconv.ParseFloat(q, 64)
		return !ok || (err == nil && v > 0)
	}
	return false
}

// httpsOnly recusa o que não chegou por HTTPS. O TLS é terminado no proxy da
// instância, que informa o protocolo em X-Forwarded-Proto; /healthz fica livre
// para o balanceador.
func httpsOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/healthz" && r.TLS == nil && r.Header.Get("X-Forwarded-Proto") != "https" {
			WriteError(w, http.StatusBadRequest, "HTTPS obrigatório")
			return
		}
		next.ServeHTTP(w, r)
	})
}
