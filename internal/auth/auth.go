// Package auth leva a identidade do chamador pelo contexto. A identidade vem
// da credencial verificada, nunca do corpo da requisição (schema R6).
package auth

import (
	"context"
	"errors"
	"time"
)

// Tipos de credencial.
const (
	KindAPI     = "api"      // token de um cliente MCP (Claude, Codex, Gemini)
	KindOAuth   = "oauth"    // token de acesso obtido por login OAuth: vale só no MCP
	KindSession = "sessao"   // sessão da UI, depois de senha e MFA
	KindStatic  = "estatico" // só em testes e desenvolvimento: acesso total
)

// Escopos dos tokens de API (schema R7: privilégio mínimo).
const (
	ScopeVagasRead   = "vagas:ler"
	ScopeVagasWrite  = "vagas:escrever"
	ScopeCandRead    = "candidaturas:ler"
	ScopeCandWrite   = "candidaturas:escrever"
	ScopePerfilRead  = "perfil:ler"
	ScopePerfilWrite = "perfil:escrever"
	ScopeCritWrite   = "criterios:escrever" // opcional: o usuário liga por agente (BR-035)
	ScopeAll         = "*"
)

// ScopeAlerts é o da chave que o código do Google usa para entregar as vagas dos alertas por e-mail.
// Fica fora de AllScopes de propósito: não é padrão, não se escolhe ao criar uma chave do Claude e
// não vale no MCP.
const ScopeAlerts = "alertas:entregar"

// AllScopes lista os escopos que um token de API pode ter.
var AllScopes = []string{ScopeVagasRead, ScopeVagasWrite, ScopeCandRead, ScopeCandWrite, ScopePerfilRead, ScopePerfilWrite, ScopeCritWrite}

// DefaultScopes são os que um token recebe quando ninguém escolhe: todos, menos o de mudar
// critérios, que precisa ser pedido pelo nome.
var DefaultScopes = AllScopes[:len(AllScopes)-1]

// Principal é quem fez a chamada, já verificado.
type Principal struct {
	Owner   string
	TokenID string
	Kind    string
	Scopes  []string
	MFAAt   time.Time // último MFA (só sessões)
}

// Has diz se a credencial tem o escopo pedido.
func (p Principal) Has(scope string) bool {
	for _, s := range p.Scopes {
		if s == scope || s == ScopeAll {
			return true
		}
	}
	return false
}

// MFARecent diz se o MFA foi confirmado há menos de `within`.
func (p Principal) MFARecent(now time.Time, within time.Duration) bool {
	return !p.MFAAt.IsZero() && now.Sub(p.MFAAt) <= within
}

type principalKey struct{}

// WithPrincipal devolve um contexto que carrega quem chamou (e o dono dos dados).
func WithPrincipal(ctx context.Context, p Principal) context.Context {
	return context.WithValue(WithOwner(ctx, p.Owner), principalKey{}, p)
}

// From devolve o chamador autenticado.
func From(ctx context.Context) (Principal, bool) {
	p, ok := ctx.Value(principalKey{}).(Principal)
	return p, ok
}

type ownerKey struct{}

// WithOwner devolve um contexto que carrega o dono dos dados da chamada.
func WithOwner(ctx context.Context, ownerID string) context.Context {
	return context.WithValue(ctx, ownerKey{}, ownerID)
}

// Owner devolve o dono autenticado da chamada.
func Owner(ctx context.Context) (string, bool) {
	id, ok := ctx.Value(ownerKey{}).(string)
	return id, ok && id != ""
}

// ErrCredential é devolvido quando o segredo não vale (inexistente, expirado ou revogado).
// A mensagem é a mesma nos três casos, para não ajudar quem tenta adivinhar.
var ErrCredential = errors.New("credencial ausente ou inválida")
