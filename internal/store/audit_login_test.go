package store

import (
	"context"
	"testing"
	"time"
)

// Só falha de login entra na contagem do alerta: autorizar ou negar um cliente
// OAuth grava a mesma origem, com o dono identificado.
func TestAlertaDeLoginIgnoraAutorizacaoOAuth(t *testing.T) {
	st, _ := newStore(t)
	st.SetClock(time.Now)
	ctx := context.Background()
	since := time.Now().Add(-time.Hour)
	for _, outcome := range []string{"ok", "ok", "negado"} {
		if err := st.ForOwner("dono").Audit(ctx, "login", "OAuth: autorizar x", outcome, ""); err != nil {
			t.Fatal(err)
		}
	}
	for want := 1; want <= 2; want++ {
		if n, err := st.AuditLoginFailure(ctx, "", since); err != nil || n != want {
			t.Errorf("falhas = %d (%v), quer %d", n, err, want)
		}
	}
}
