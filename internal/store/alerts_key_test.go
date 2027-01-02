package store

import (
	"errors"
	"testing"
	"time"

	"github.com/victor-lis-bronzo/professional-hub/internal/auth"
)

func TestChaveDosAlertas(t *testing.T) {
	s, _ := newStore(t)
	now := time.Date(2027, 1, 2, 12, 0, 0, 0, time.UTC)
	s.SetClock(func() time.Time { return now })
	r := s.ForOwner("a")
	const day = 24 * time.Hour
	status := func(want string, days int, next bool) {
		t.Helper()
		if k, err := r.AlertsKeyStatus(ctx); err != nil || k.Status != want || k.DaysLeft != days || (k.Next != nil) != next {
			t.Errorf("%+v %v; quer %s com %d dias, nova: %v", k, err, want, days, next)
		}
	}
	works := func(secret string) bool {
		t.Helper()
		_, err := s.ResolveToken(ctx, secret)
		if err != nil && !errors.Is(err, ErrCredential) {
			t.Fatal(err)
		}
		return err == nil
	}
	use := func(secret string) {
		t.Helper()
		p, err := s.ResolveToken(ctx, secret)
		if err != nil || len(p.Scopes) != 1 || p.Scopes[0] != auth.ScopeAlerts || p.Kind != auth.KindAPI {
			t.Fatalf("%+v %v", p, err)
		}
		if err := r.UseAlertsKey(ctx, p.TokenID); err != nil {
			t.Fatal(err)
		}
	}
	create := func() string {
		t.Helper()
		_, secret, err := r.CreateAlertsKey(ctx)
		if err != nil {
			t.Fatal(err)
		}
		return secret
	}

	status(AlertKeyNone, 0, false)
	_, claude, err := r.CreateAPIToken(ctx, "claude", []string{auth.ScopeVagasRead}, MaxAPITokenTTL)
	if err != nil {
		t.Fatal(err)
	}
	status(AlertKeyNone, 0, false) // a chave do Claude não conta
	old := create()
	status(AlertKeyOK, 90, false)
	use(old)
	now = now.Add(75*day + time.Hour)
	status(AlertKeyOK, 15, false)
	now = now.Add(day)
	status(AlertKeyExpiring, 14, false)

	t.Run("alertas-por-email/T10 a antiga vale até a nova ser usada", func(t *testing.T) {
		fresh := create()
		now = now.Add(time.Minute)
		if !works(old) {
			t.Error("criar a nova derrubou a antiga")
		}
		use(old) // o código ainda usa a antiga: a nova não pode cair
		status(AlertKeyExpiring, 14, true)
		use(fresh)
		if works(old) || !works(fresh) || !works(claude) {
			t.Error("usar a nova revoga a antiga, e só ela")
		}
		status(AlertKeyOK, 90, false)
	})

	now = now.Add(91 * day)
	status(AlertKeyExpired, 0, false)
	create()
	status(AlertKeyExpired, 0, true) // criada e não colada: o código continua com a vencida
	list, err := r.ListTokens(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range list {
		if err := r.RevokeToken(ctx, k.ID); err != nil {
			t.Fatal(err)
		}
	}
	status(AlertKeyRevoked, 0, false)
	if k, err := s.ForOwner("outro").AlertsKeyStatus(ctx); err != nil || k.Status != AlertKeyNone {
		t.Errorf("outro dono: %+v %v", k, err)
	}
}

func TestEscopoDosAlertasNaoSeEscolhe(t *testing.T) {
	r := newRepo(t)
	if _, _, err := r.CreateAPIToken(ctx, "claude", []string{auth.ScopeAlerts}, 24*time.Hour); !errors.Is(err, ErrInvalid) {
		t.Error(err)
	}
}

// Só um pedido aceito em /ingest/email/ conta como uso: reconhecer a chave (como em uma recusa no
// MCP) não troca nada.
func TestChaveDosAlertasSoPedidoAceitoConta(t *testing.T) {
	r, create, resolve := alertsKeys(t)
	old := resolve(create())
	if err := r.UseAlertsKey(ctx, old.TokenID); err != nil {
		t.Fatal(err)
	}
	expires := keyStatus(t, r).ExpiresAt
	r.s.SetClock(func() time.Time { return time.Date(2027, 1, 3, 12, 0, 0, 0, time.UTC) })
	resolve(create())
	if k := keyStatus(t, r); k.ExpiresAt != expires || k.Next == nil {
		t.Errorf("a chave em uso ainda é a antiga, com a nova por colar: %+v", k)
	}
}

// Troca e revogação entre reconhecer a chave e aceitar o pedido.
func TestChaveDosAlertasRevogadaNoMeioDoPedido(t *testing.T) {
	t.Run("nova revogada pelo usuário não derruba a antiga", func(t *testing.T) {
		r, create, resolve := alertsKeys(t)
		old := create()
		fresh := resolve(create())
		if err := r.RevokeToken(ctx, fresh.TokenID); err != nil {
			t.Fatal(err)
		}
		if err := r.UseAlertsKey(ctx, fresh.TokenID); !errors.Is(err, ErrCredential) {
			t.Errorf("%v; quer credencial recusada", err)
		}
		resolve(old)
	})
	t.Run("antiga trocada não é mais aceita", func(t *testing.T) {
		r, create, resolve := alertsKeys(t)
		old := resolve(create())
		if err := r.UseAlertsKey(ctx, resolve(create()).TokenID); err != nil {
			t.Fatal(err)
		}
		if err := r.UseAlertsKey(ctx, old.TokenID); !errors.Is(err, ErrCredential) {
			t.Errorf("%v; quer credencial recusada", err)
		}
	})
}

// "revoked" só quando não há outra chave de alertas valendo.
func TestChaveDosAlertasRevogadaComOutraValendo(t *testing.T) {
	for _, c := range []struct {
		name          string
		use           int // índice da chave usada; -1, nenhuma
		revoke        int
		expireTheRest bool
		want          string
	}{
		{"em uso revogada, nova por usar", 0, 0, false, AlertKeyOK},
		{"nenhuma usada, mais nova revogada", -1, 1, false, AlertKeyOK},
		{"em uso revogada, outra vencida", 0, 0, true, AlertKeyRevoked},
	} {
		t.Run(c.name, func(t *testing.T) {
			r, create, resolve := alertsKeys(t)
			ids := []string{resolve(create()).TokenID, resolve(create()).TokenID}
			if c.use >= 0 {
				if err := r.UseAlertsKey(ctx, ids[c.use]); err != nil {
					t.Fatal(err)
				}
			}
			if err := r.RevokeToken(ctx, ids[c.revoke]); err != nil {
				t.Fatal(err)
			}
			if c.expireTheRest {
				r.s.SetClock(func() time.Time { return time.Date(2027, 6, 1, 12, 0, 0, 0, time.UTC) })
			}
			if k := keyStatus(t, r); k.Status != c.want || k.Next != nil {
				t.Errorf("%+v; quer %s", k, c.want)
			}
		})
	}
}

// alertsKeys abre um banco novo, com o relógio parado, para os casos da chave dos alertas.
func alertsKeys(t *testing.T) (*Repo, func() string, func(string) auth.Principal) {
	t.Helper()
	s, _ := newStore(t)
	s.SetClock(func() time.Time { return time.Date(2027, 1, 2, 12, 0, 0, 0, time.UTC) })
	r := s.ForOwner("a")
	create := func() string {
		t.Helper()
		_, secret, err := r.CreateAlertsKey(ctx)
		if err != nil {
			t.Fatal(err)
		}
		return secret
	}
	resolve := func(secret string) auth.Principal {
		t.Helper()
		p, err := s.ResolveToken(ctx, secret)
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	return r, create, resolve
}

func keyStatus(t *testing.T, r *Repo) AlertsKey {
	t.Helper()
	k, err := r.AlertsKeyStatus(ctx)
	if err != nil {
		t.Fatal(err)
	}
	return k
}
