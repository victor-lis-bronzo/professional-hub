// Package identity verifica quem é o usuário da interface pelo Cognito (OpenID
// Connect, fluxo de código com PKCE). Senha, passkey e MFA ficam no Cognito: o
// hub só confere o token de identidade que volta.
package identity

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

// ErrDenied é o erro único de login: não diz o que falhou a quem está fora.
var ErrDenied = errors.New("login recusado")

// maxAuthAge é a idade máxima da autenticação no Cognito. O login sempre pede
// autenticação nova, porque a sessão criada vale como MFA recente (schema R7).
const maxAuthAge = 5 * time.Minute

// Provider é o provedor de identidade da interface.
type Provider interface {
	// AuthURL é o endereço da tela de login para onde o navegador é mandado.
	AuthURL(state, nonce, verifier string) (string, error)
	// Exchange troca o código pelo token e só devolve nil para quem pode entrar.
	Exchange(ctx context.Context, code, nonce, verifier string) error
	// RedirectURL é o endereço de retorno registrado no provedor.
	RedirectURL() *url.URL
}

// Settings é o que vem do ambiente.
type Settings struct {
	Issuer, ClientID, ClientSecret, RedirectURL string
	// AllowedEmail é a única pessoa que entra, mesmo que o pool tenha outras.
	AllowedEmail string
}

// Empty diz se nada foi configurado.
func (s Settings) Empty() bool { return s == Settings{} }

// OIDC implementa Provider.
type OIDC struct {
	s        Settings
	redirect *url.URL
	client   *http.Client

	mu       sync.Mutex
	oauth    *oauth2.Config
	verifier *oidc.IDTokenVerifier
}

// New valida a configuração. A descoberta no provedor fica para o primeiro
// login, para o MCP subir mesmo sem acesso ao Cognito.
func New(s Settings) (*OIDC, error) {
	if s.Issuer == "" || s.ClientID == "" || s.ClientSecret == "" || s.RedirectURL == "" || s.AllowedEmail == "" {
		return nil, errors.New("login incompleto: defina HUB_COGNITO_ISSUER, HUB_COGNITO_CLIENT_ID, HUB_COGNITO_CLIENT_SECRET, HUB_COGNITO_REDIRECT_URL e HUB_COGNITO_ALLOWED_EMAIL")
	}
	u, err := url.Parse(s.RedirectURL)
	if err != nil || u.Host == "" || !(u.Scheme == "https" || u.Scheme == "http" && isLoopback(u.Hostname())) {
		return nil, errors.New("HUB_COGNITO_REDIRECT_URL deve ser https (ou http só em localhost)")
	}
	return &OIDC{s: s, redirect: u, client: &http.Client{Timeout: 10 * time.Second}}, nil
}

func isLoopback(host string) bool {
	ip := net.ParseIP(host)
	return host == "localhost" || ip != nil && ip.IsLoopback()
}

// RedirectURL implementa Provider.
func (o *OIDC) RedirectURL() *url.URL { return o.redirect }

func (o *OIDC) discover() (*oauth2.Config, *oidc.IDTokenVerifier, error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.oauth == nil {
		p, err := oidc.NewProvider(oidc.ClientContext(context.Background(), o.client), o.s.Issuer)
		if err != nil {
			return nil, nil, fmt.Errorf("identity: descobrir o provedor: %w", err)
		}
		o.verifier = p.Verifier(&oidc.Config{ClientID: o.s.ClientID})
		o.oauth = &oauth2.Config{
			ClientID: o.s.ClientID, ClientSecret: o.s.ClientSecret, RedirectURL: o.s.RedirectURL,
			Endpoint: p.Endpoint(), Scopes: []string{oidc.ScopeOpenID, "email"},
		}
	}
	return o.oauth, o.verifier, nil
}

// AuthURL implementa Provider.
func (o *OIDC) AuthURL(state, nonce, verifier string) (string, error) {
	cfg, _, err := o.discover()
	if err != nil {
		return "", err
	}
	return cfg.AuthCodeURL(state, oidc.Nonce(nonce), oauth2.S256ChallengeOption(verifier),
		oauth2.SetAuthURLParam("prompt", "login")), nil
}

// Exchange implementa Provider.
func (o *OIDC) Exchange(ctx context.Context, code, nonce, verifier string) error {
	cfg, idv, err := o.discover()
	if err != nil {
		return err
	}
	ctx = oidc.ClientContext(ctx, o.client)
	tok, err := cfg.Exchange(ctx, code, oauth2.VerifierOption(verifier))
	if err != nil {
		return fmt.Errorf("identity: trocar o código: %w", err)
	}
	raw, ok := tok.Extra("id_token").(string)
	if !ok {
		return errors.New("identity: resposta sem token de identidade")
	}
	id, err := idv.Verify(ctx, raw) // assinatura, emissor, público e validade
	if err != nil {
		return fmt.Errorf("identity: token inválido: %w", err)
	}
	var c struct {
		Email    string `json:"email"`
		Verified any    `json:"email_verified"`
		AuthTime int64  `json:"auth_time"`
		Use      string `json:"token_use"`
	}
	if err := id.Claims(&c); err != nil {
		return fmt.Errorf("identity: ler o token: %w", err)
	}
	switch {
	case nonce == "" || id.Nonce != nonce:
		return errors.New("identity: nonce não confere")
	case c.Use != "id":
		return errors.New("identity: não é um token de identidade")
	case c.Verified != true && c.Verified != "true", !strings.EqualFold(c.Email, o.s.AllowedEmail):
		return errors.New("identity: esta conta não tem acesso ao hub")
	case time.Since(time.Unix(c.AuthTime, 0)) > maxAuthAge:
		return errors.New("identity: autenticação antiga; entre de novo")
	}
	return nil
}
