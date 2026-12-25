// Package ratelimit limita chamadas sem credencial por endereço de rede.
package ratelimit

import (
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

// maxKeys limita a memória: endereços além disso dividem uma mesma cota por janela.
const maxKeys = 10_000

// Keyed é uma janela fixa com cota por chave e, opcionalmente, um teto somado.
type Keyed struct {
	mu            sync.Mutex
	perKey, total int
	window        time.Duration
	now           func() time.Time
	start         time.Time
	counts        map[string]int
	sum           int
}

// New aceita até perKey chamadas por chave e total somadas em cada janela
// (total 0 = sem teto somado).
func New(perKey, total int, window time.Duration) *Keyed {
	return &Keyed{perKey: perKey, total: total, window: window, now: time.Now}
}

// Allow diz se a chamada de addr passa e, se não, quanto falta para a janela virar.
func (k *Keyed) Allow(addr string) (ok bool, retryAfter time.Duration) {
	k.mu.Lock()
	defer k.mu.Unlock()
	t := k.now()
	if k.counts == nil || t.Sub(k.start) >= k.window {
		k.start, k.counts, k.sum = t, map[string]int{}, 0
	}
	key := Key(addr)
	if _, seen := k.counts[key]; !seen && len(k.counts) >= maxKeys {
		key = ""
	}
	// Quem já estourou a própria cota não consome o teto somado.
	if k.counts[key] >= k.perKey || (k.total > 0 && k.sum >= k.total) {
		return false, k.window - t.Sub(k.start)
	}
	k.counts[key]++
	k.sum++
	return true, 0
}

// Key agrupa IPv6 pelo /64, que costuma ser de um único cliente.
func Key(addr string) string {
	ip := net.ParseIP(addr)
	if ip == nil || ip.To4() != nil {
		return addr
	}
	return ip.Mask(net.CIDRMask(64, 128)).String()
}

// ClientAddr extrai só o endereço de rede (sem porta). X-Forwarded-For só vale
// quando a conexão vem da própria máquina (o proxy com TLS), e só o último
// endereço, que é o que o proxy viu; os anteriores podem ter sido forjados.
func ClientAddr(r *http.Request) string {
	h, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	if ip := net.ParseIP(h); ip != nil && ip.IsLoopback() {
		if v := r.Header.Values("X-Forwarded-For"); len(v) > 0 {
			parts := strings.Split(v[len(v)-1], ",")
			if fwd := net.ParseIP(strings.TrimSpace(parts[len(parts)-1])); fwd != nil {
				return fwd.String()
			}
		}
	}
	return h
}
