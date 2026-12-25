// Package auditlog liga a auditoria (task #24) ao HTTP e ao MCP. Registra quem
// chamou o quê, de onde e com que resultado; nunca corpo, argumentos, tokens ou
// conteúdo de documentos.
package auditlog

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/victor-lis-bronzo/professional-hub/internal/auth"
	"github.com/victor-lis-bronzo/professional-hub/internal/ratelimit"
	"github.com/victor-lis-bronzo/professional-hub/internal/store"
)

const (
	// AlertThreshold falhas de login em AlertWindow disparam o alerta.
	AlertThreshold = 5
	AlertWindow    = 10 * time.Minute
)

// Recorder grava a auditoria no banco. Falha ao gravar nunca derruba a chamada.
type Recorder struct {
	store *store.Store
	now   func() time.Time
	// failures limita quantas falhas de login viram registro: sem isso, uma
	// enxurrada de chamadas sem credencial enche o disco.
	failures *ratelimit.Keyed
}

// Teto de registros de falha por minuto: por endereço e somados.
const (
	failuresPerAddress = 10
	failuresPerMinute  = 30
)

func New(s *store.Store) *Recorder {
	return &Recorder{store: s, now: time.Now, failures: ratelimit.New(failuresPerAddress, failuresPerMinute, time.Minute)}
}

// Remote é o endereço que vai para a auditoria (ver ratelimit.ClientAddr).
func Remote(r *http.Request) string { return ratelimit.ClientAddr(r) }

// Tool registra a chamada de uma ferramenta MCP (só o nome, sem argumentos).
func (a *Recorder) Tool(ctx context.Context, name string, failed bool) {
	owner, ok := auth.Owner(ctx)
	if !ok {
		return
	}
	outcome := "ok"
	if failed {
		outcome = "erro"
	}
	a.write(ctx, owner, "mcp", name, outcome, "")
}

// Request registra uma mudança feita pela UI (métodos que alteram dados).
func (a *Recorder) Request(r *http.Request, status int) {
	owner, ok := auth.Owner(r.Context())
	if !ok {
		return
	}
	outcome := "ok"
	switch {
	case status == http.StatusUnauthorized || status == http.StatusForbidden:
		outcome = "negado"
	case status >= 400:
		outcome = "erro"
	}
	a.write(r.Context(), owner, "api", r.Method+" "+r.URL.Path, outcome, Remote(r))
}

// LoginFailed registra a falha e dispara o alerta quando se repete.
func (a *Recorder) LoginFailed(r *http.Request) {
	if ok, _ := a.failures.Allow(Remote(r)); !ok {
		return
	}
	n, err := a.store.AuditLoginFailure(r.Context(), Remote(r), a.now().Add(-AlertWindow))
	if err != nil {
		log.Printf("auditoria: não gravou falha de login: %v", err)
		return
	}
	if n >= AlertThreshold {
		log.Printf("ALERTA: %d falhas de login nos últimos %v (último endereço: %s)", n, AlertWindow, Remote(r))
	}
}

func (a *Recorder) write(ctx context.Context, owner, origin, action, outcome, remote string) {
	// Contexto próprio: a auditoria vale mesmo se o cliente desistiu da chamada.
	ctx = context.WithoutCancel(ctx)
	if err := a.store.ForOwner(owner).Audit(ctx, origin, action, outcome, remote); err != nil {
		log.Printf("auditoria: não gravou %s %s: %v", origin, action, err)
	}
}

// Purge apaga o que passou da retenção e repete todo dia, até ctx terminar.
func (a *Recorder) Purge(ctx context.Context, retention time.Duration) {
	run := func() {
		n, err := a.store.PurgeAudit(ctx, a.now().Add(-retention))
		if err != nil {
			log.Printf("auditoria: limpeza falhou: %v", err)
		} else if n > 0 {
			log.Printf("auditoria: %d registros além da retenção apagados", n)
		}
	}
	run()
	t := time.NewTicker(24 * time.Hour)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			run()
		}
	}
}
