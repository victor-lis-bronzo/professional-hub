// Package auth leva a identidade do chamador pelo contexto. A identidade vem
// da credencial verificada, nunca do corpo da requisição (schema R6).
package auth

import "context"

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
