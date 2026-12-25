package auditlog

import (
	"net/http/httptest"
	"testing"
)

func TestRemoteAtrasDoProxy(t *testing.T) {
	casos := []struct{ peer, xff, quer string }{
		{"127.0.0.1:5000", "203.0.113.7", "203.0.113.7"},
		{"[::1]:5000", "198.51.100.1, 203.0.113.7", "203.0.113.7"}, // vale o último, posto pelo proxy
		{"127.0.0.1:5000", "", "127.0.0.1"},
		{"127.0.0.1:5000", "lixo", "127.0.0.1"},
		{"192.0.2.9:5000", "203.0.113.7", "192.0.2.9"}, // de fora, o cabeçalho é ignorado
	}
	for _, c := range casos {
		r := httptest.NewRequest("GET", "/", nil)
		r.RemoteAddr = c.peer
		if c.xff != "" {
			r.Header.Set("X-Forwarded-For", c.xff)
		}
		if got := Remote(r); got != c.quer {
			t.Errorf("Remote(%q, %q) = %q, quer %q", c.peer, c.xff, got, c.quer)
		}
	}
}
