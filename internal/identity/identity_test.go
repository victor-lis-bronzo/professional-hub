package identity

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-jose/go-jose/v4"
)

// fakeCognito é um provedor OIDC mínimo: descoberta, chaves e token assinado.
func fakeCognito(t *testing.T, claims *map[string]any, signWith **rsa.PrivateKey) (*httptest.Server, *rsa.PrivateKey) {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	var ts *httptest.Server
	ts = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/.well-known/openid-configuration":
			json.NewEncoder(w).Encode(map[string]any{"issuer": ts.URL, "authorization_endpoint": ts.URL + "/authorize",
				"token_endpoint": ts.URL + "/token", "jwks_uri": ts.URL + "/jwks", "id_token_signing_alg_values_supported": []string{"RS256"}})
		case "/jwks":
			json.NewEncoder(w).Encode(jose.JSONWebKeySet{Keys: []jose.JSONWebKey{{Key: &key.PublicKey, KeyID: "k", Algorithm: "RS256", Use: "sig"}}})
		case "/token":
			if r.FormValue("code_verifier") != "verificador" {
				w.WriteHeader(http.StatusBadRequest)
				w.Write([]byte(`{"error":"invalid_grant"}`))
				return
			}
			signer, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.RS256, Key: *signWith}, (&jose.SignerOptions{}).WithHeader("kid", "k"))
			if err != nil {
				t.Error(err)
			}
			payload, _ := json.Marshal(*claims)
			sig, err := signer.Sign(payload)
			if err != nil {
				t.Error(err)
			}
			compact, _ := sig.CompactSerialize()
			json.NewEncoder(w).Encode(map[string]any{"access_token": "a", "token_type": "Bearer", "id_token": compact})
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(ts.Close)
	return ts, key
}

func TestExchangeSoAceitaTokenValidoDaPessoaPermitida(t *testing.T) {
	var claims map[string]any
	var signWith *rsa.PrivateKey
	ts, key := fakeCognito(t, &claims, &signWith)
	other, _ := rsa.GenerateKey(rand.Reader, 2048)
	o, err := New(Settings{Issuer: ts.URL, ClientID: "cliente", ClientSecret: "s",
		RedirectURL: "http://localhost:8080/auth/callback", AllowedEmail: "maria@exemplo.com"})
	if err != nil {
		t.Fatal(err)
	}
	good := func() map[string]any {
		return map[string]any{"iss": ts.URL, "aud": "cliente", "sub": "1", "exp": time.Now().Add(time.Hour).Unix(), "iat": time.Now().Unix(),
			"nonce": "n", "token_use": "id", "email": "maria@exemplo.com", "email_verified": true, "auth_time": time.Now().Unix()}
	}
	signWith, claims = key, good()
	if err := o.Exchange(context.Background(), "codigo", "n", "verificador"); err != nil {
		t.Fatalf("token bom recusado: %v", err)
	}
	for name, change := range map[string]func(map[string]any){
		"outro e-mail":         func(c map[string]any) { c["email"] = "outra@exemplo.com" },
		"e-mail não conferido": func(c map[string]any) { c["email_verified"] = false },
		"nonce errado":         func(c map[string]any) { c["nonce"] = "x" },
		"autenticação antiga":  func(c map[string]any) { c["auth_time"] = time.Now().Add(-time.Hour).Unix() },
		"vencido":              func(c map[string]any) { c["exp"] = time.Now().Add(-time.Hour).Unix() },
		"outra aplicação":      func(c map[string]any) { c["aud"] = "outra" },
		"token de acesso":      func(c map[string]any) { c["token_use"] = "access" },
	} {
		claims = good()
		change(claims)
		if o.Exchange(context.Background(), "codigo", "n", "verificador") == nil {
			t.Errorf("%s: deveria ser recusado", name)
		}
	}
	claims, signWith = good(), other
	if o.Exchange(context.Background(), "codigo", "n", "verificador") == nil {
		t.Error("assinatura de outra chave deveria ser recusada")
	}
	signWith = key
	if o.Exchange(context.Background(), "codigo", "n", "errado") == nil {
		t.Error("PKCE errado deveria ser recusado")
	}
	u, err := o.AuthURL("estado", "n", "verificador")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"state=estado", "nonce=n", "code_challenge=", "code_challenge_method=S256", "prompt=login"} {
		if !strings.Contains(u, want) {
			t.Errorf("URL de login sem %s: %s", want, u)
		}
	}
}

func TestNewRecusaConfiguracaoInsegura(t *testing.T) {
	s := Settings{Issuer: "i", ClientID: "c", ClientSecret: "s", RedirectURL: "http://hub.exemplo.com/auth/callback", AllowedEmail: "a@b.c"}
	if _, err := New(s); err == nil {
		t.Error("http fora de localhost deveria ser recusado")
	}
	s.RedirectURL, s.AllowedEmail = "https://hub.exemplo.com/auth/callback", ""
	if _, err := New(s); err == nil {
		t.Error("sem e-mail permitido deveria ser recusado")
	}
}
