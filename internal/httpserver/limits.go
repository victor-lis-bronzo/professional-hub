package httpserver

import (
	"log"
	"net/http"
	"os"
	"strconv"
	"sync"
	"time"

	"github.com/victor-lis-bronzo/professional-hub/internal/ratelimit"
)

// Limiter é uma janela fixa por credencial: no máximo `max` chamadas por `window`.
// Contém o estrago de uma credencial vazada ou de um agente em laço (task #25).
type Limiter struct {
	mu      sync.Mutex
	max     int
	window  time.Duration
	now     func() time.Time
	start   time.Time
	count   int
	alerted bool
}

func NewLimiter(max int, window time.Duration) *Limiter {
	return &Limiter{max: max, window: window, now: time.Now}
}

// Allow diz se a chamada passa. Na primeira recusa de cada janela registra um
// alerta no log do processo.
func (l *Limiter) Allow() (ok bool, retryAfter time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()
	t := l.now()
	if t.Sub(l.start) >= l.window {
		l.start, l.count, l.alerted = t, 0, false
	}
	l.count++
	if l.count <= l.max {
		return true, 0
	}
	if !l.alerted {
		l.alerted = true
		log.Printf("ALERTA: limite de %d chamadas por %v estourado (pico de uso)", l.max, l.window)
	}
	return false, l.window - t.Sub(l.start)
}

// guard aplica o interruptor e o limite depois da autenticação.
func guard(lockdownFile string, lim *Limiter, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if lockdownFile != "" {
			if _, err := os.Stat(lockdownFile); err == nil {
				WriteError(w, http.StatusServiceUnavailable, "acesso suspenso pelo interruptor de emergência; remova o arquivo "+lockdownFile+" para reativar")
				return
			}
		}
		if lim != nil {
			if ok, wait := lim.Allow(); !ok {
				w.Header().Set("Retry-After", strconv.Itoa(int(wait.Seconds())+1))
				WriteError(w, http.StatusTooManyRequests, "muitas chamadas; aguarde e tente de novo")
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// perAddress limita as rotas sem credencial por endereço, para que um robô não
// consiga bloquear o login dos outros.
func perAddress(lim *ratelimit.Keyed, next http.Handler) http.Handler {
	if lim == nil {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if ok, wait := lim.Allow(ratelimit.ClientAddr(r)); !ok {
			w.Header().Set("Retry-After", strconv.Itoa(int(wait.Seconds())+1))
			WriteError(w, http.StatusTooManyRequests, "muitas chamadas; aguarde e tente de novo")
			return
		}
		next.ServeHTTP(w, r)
	})
}
