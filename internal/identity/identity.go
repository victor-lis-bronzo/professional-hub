// Package identity verifica quem é o usuário da UI (senha e MFA). Hoje há um
// provedor SIMULADO (Mock), com um usuário vindo do ambiente e TOTP real (RFC
// 6238); o Cognito entra no deploy implementando a mesma interface (task #18).
package identity

import (
	"crypto/hmac"
	"crypto/sha1"
	"crypto/subtle"
	"encoding/base32"
	"encoding/binary"
	"errors"
	"fmt"
	"strings"
	"time"
)

// ErrDenied é o erro único de login: não diz se errou usuário, senha ou código.
var ErrDenied = errors.New("usuário, senha ou código inválidos")

// Provider autentica o usuário da interface.
type Provider interface {
	// Login confere usuário, senha e código MFA e devolve o dono dos dados.
	Login(username, password, code string, now time.Time) (owner string, err error)
	// VerifyMFA confere só o código MFA (reconfirmação para ações destrutivas).
	VerifyMFA(owner, code string, now time.Time) bool
}

// Mock é o provedor simulado de usuário único.
type Mock struct {
	Username, Password string
	TOTPSecret         string // base32
	Owner              string
	// FixedCode, se não vazio, é aceito além do TOTP. Só para desenvolvimento local
	// (ver NewMockLocalDev).
	FixedCode string
}

// NewMock valida a configuração: todos os campos são obrigatórios.
func NewMock(user, password, totpSecret, owner string) (*Mock, error) {
	return newMock(user, password, totpSecret, owner, false)
}

// NewMockLocalDev é como NewMock, mas aceita senha curta. Só para desenvolvimento
// em máquina local: quem chama garante que o servidor escuta apenas em loopback.
func NewMockLocalDev(user, password, totpSecret, owner string) (*Mock, error) {
	return newMock(user, password, totpSecret, owner, true)
}

func newMock(user, password, totpSecret, owner string, allowShort bool) (*Mock, error) {
	if user == "" || password == "" || totpSecret == "" {
		return nil, errors.New("login simulado incompleto: defina HUB_MOCK_USER, HUB_MOCK_PASSWORD e HUB_MOCK_TOTP_SECRET")
	}
	if !allowShort && len(password) < 12 {
		return nil, errors.New("HUB_MOCK_PASSWORD deve ter ao menos 12 caracteres")
	}
	if _, err := decodeSecret(totpSecret); err != nil {
		return nil, fmt.Errorf("HUB_MOCK_TOTP_SECRET não é base32 válido: %w", err)
	}
	return &Mock{Username: user, Password: password, TOTPSecret: totpSecret, Owner: owner}, nil
}

func eq(a, b string) bool { return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1 }

func (m *Mock) Login(username, password, code string, now time.Time) (string, error) {
	// Os três testes sempre rodam, para o tempo não revelar qual falhou.
	u, p, c := eq(username, m.Username), eq(password, m.Password), m.VerifyMFA(m.Owner, code, now)
	if u && p && c {
		return m.Owner, nil
	}
	return "", ErrDenied
}

func (m *Mock) VerifyMFA(owner, code string, now time.Time) bool {
	if owner != m.Owner {
		return false
	}
	key, err := decodeSecret(m.TOTPSecret)
	if err != nil {
		return false
	}
	ok := m.FixedCode != "" && eq(code, m.FixedCode)
	for _, skew := range []int{-1, 0, 1} { // tolera 30 s de diferença de relógio
		if eq(code, TOTP(key, now.Add(time.Duration(skew)*30*time.Second))) {
			ok = true
		}
	}
	return ok
}

func decodeSecret(s string) ([]byte, error) {
	s = strings.ToUpper(strings.ReplaceAll(s, " ", ""))
	return base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(strings.TrimRight(s, "="))
}

// TOTP calcula o código de 6 dígitos (RFC 6238, SHA-1, passo de 30 s).
func TOTP(key []byte, t time.Time) string {
	var msg [8]byte
	binary.BigEndian.PutUint64(msg[:], uint64(t.Unix()/30))
	h := hmac.New(sha1.New, key)
	h.Write(msg[:])
	sum := h.Sum(nil)
	off := sum[len(sum)-1] & 0x0f
	v := binary.BigEndian.Uint32(sum[off:off+4]) & 0x7fffffff
	return fmt.Sprintf("%06d", v%1000000)
}

// TOTPNow é o código para o instante `now` a partir do segredo base32 (uso em testes).
func TOTPNow(secret string, now time.Time) string {
	key, _ := decodeSecret(secret)
	return TOTP(key, now)
}
