package identity

import (
	"testing"
	"time"
)

func TestTOTPVetorDaRFC6238(t *testing.T) {
	// Vetor da RFC 6238 (SHA-1, segredo "12345678901234567890"), 6 dígitos.
	key := []byte("12345678901234567890")
	for _, c := range []struct {
		unix int64
		want string
	}{{59, "287082"}, {1111111109, "081804"}, {1234567890, "005924"}} {
		if got := TOTP(key, time.Unix(c.unix, 0)); got != c.want {
			t.Errorf("t=%d: %s, quer %s", c.unix, got, c.want)
		}
	}
}

func TestMockLogin(t *testing.T) {
	m, err := NewMock("maria", "senha-bem-longa-123", "JBSWY3DPEHPK3PXP", "dono")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Unix(1700000000, 0)
	code := TOTPNow(m.TOTPSecret, now)
	if o, err := m.Login("maria", "senha-bem-longa-123", code, now); err != nil || o != "dono" {
		t.Fatalf("login válido: %q %v", o, err)
	}
	if _, err := m.Login("maria", "senha-bem-longa-123", code, now.Add(15*time.Second)); err != nil {
		t.Errorf("código do passo anterior deveria valer (tolerância): %v", err)
	}
	for name, args := range map[string][3]string{
		"senha errada":   {"maria", "outra-senha-longa", code},
		"usuário errado": {"joao", "senha-bem-longa-123", code},
		"sem código":     {"maria", "senha-bem-longa-123", ""},
		"código errado":  {"maria", "senha-bem-longa-123", "000000"},
	} {
		if _, err := m.Login(args[0], args[1], args[2], now); err != ErrDenied {
			t.Errorf("%s: %v", name, err)
		}
	}
	if _, err := m.Login("maria", "senha-bem-longa-123", code, now.Add(10*time.Minute)); err != ErrDenied {
		t.Error("código velho não deveria valer")
	}
	if _, err := NewMock("a", "curta", "JBSWY3DPEHPK3PXP", "o"); err == nil {
		t.Error("senha curta aceita")
	}
	if _, err := NewMock("a", "senha-bem-longa-123", "não é base32!", "o"); err == nil {
		t.Error("segredo inválido aceito")
	}
}

func TestCodigoFixoSoQuandoConfigurado(t *testing.T) {
	m, err := NewMockLocalDev("u", "x", "JBSWY3DPEHPK3PXP", "o")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	if m.VerifyMFA("o", "111111", now) {
		t.Error("sem FixedCode, 111111 não pode passar")
	}
	m.FixedCode = "111111"
	if !m.VerifyMFA("o", "111111", now) {
		t.Error("com FixedCode, 111111 deveria passar")
	}
	if m.VerifyMFA("o", "222222", now) {
		t.Error("outro código não pode passar")
	}
}
