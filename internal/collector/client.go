package collector

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"sync"
	"syscall"
	"time"
)

const (
	requestTimeout = 20 * time.Second
	// maxBody vale para uma resposta já descompactada. O Ashby manda cerca de 47 KB por
	// vaga: com 5 MiB, uma empresa de 110 vagas falharia sempre (issue #104).
	maxBody = 50 << 20
	hostGap = time.Second

	userAgent = "professional-hub-collector"
)

// allowedHosts são os únicos endereços que os leitores de plataforma visitam: as aprovadas
// no estudo da issue #104. Um host novo exige a mesma verificação. A página digitada pelo
// usuário passa por outro caminho (jobposting.go).
var allowedHosts = map[string]bool{
	hostGreenhouse: true,
	hostLever:      true,
	hostLeverEU:    true,
	hostAshby:      true,
}

var (
	ErrNotAllowed     = errors.New("endereço fora da lista de plataformas")
	ErrBlockedAddress = errors.New("o endereço aponta para uma rede interna, que o hub não abre")
	ErrTooLarge       = errors.New("resposta maior que o limite")
	ErrNotFound       = errors.New("página de vagas não encontrada na plataforma")
	ErrIncomplete     = errors.New("leitura incompleta das vagas")
)

// Client faz só leituras, por HTTPS: nas plataformas de allowedHosts e nas páginas de vagas
// que o usuário testa.
type Client struct {
	http  *http.Client
	pages *http.Client // não segue redirecionamento: cada salto é conferido antes (follow)

	mu   sync.Mutex
	next map[string]time.Time // quando cada host pode ser chamado de novo
}

// NewClient cria o cliente. Use um só por processo: o intervalo entre chamadas ao
// mesmo host é controlado por ele.
func NewClient() *Client {
	dialer := &net.Dialer{Timeout: 10 * time.Second, Control: refusePrivate}
	return newClient(&http.Transport{
		// Sem proxy: com um, o endereço conferido na conexão seria o do proxy.
		Proxy:               nil,
		DialContext:         dialer.DialContext,
		TLSHandshakeTimeout: 10 * time.Second,
		ForceAttemptHTTP2:   true,
		MaxIdleConnsPerHost: 1,
		IdleConnTimeout:     30 * time.Second,
	})
}

// NewClientWith troca a rede, para testes de fora do pacote. Sem a conexão de NewClient não
// há conferência do IP: não use fora de testes.
func NewClientWith(rt http.RoundTripper) *Client { return newClient(rt) }

func newClient(rt http.RoundTripper) *Client {
	c := &Client{next: map[string]time.Time{}}
	c.http = &http.Client{
		Transport: rt,
		Timeout:   requestTimeout, // inclui a leitura do corpo
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if req.URL.Scheme != "https" || req.URL.Host != via[0].URL.Host {
				return fmt.Errorf("%w: redirecionamento para outro endereço", ErrNotAllowed)
			}
			if len(via) >= 3 {
				return errors.New("redirecionamentos demais")
			}
			return c.wait(req.Context(), req.URL.Host)
		},
	}
	c.pages = &http.Client{
		Transport:     rt,
		Timeout:       requestTimeout,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	return c
}

// refusePrivate roda depois da consulta de DNS, com o IP que vai receber a conexão:
// um nome público que resolve para a rede interna também é recusado.
func refusePrivate(_, address string, _ syscall.RawConn) error {
	ap, err := netip.ParseAddrPort(address)
	if err != nil || !isPublic(ap.Addr()) {
		return ErrBlockedAddress
	}
	return nil
}

// reserved são faixas que passam por IsGlobalUnicast mas não são da internet pública,
// e faixas IPv6 que carregam um IPv4 dentro.
var reserved = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),
	netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("240.0.0.0/4"),
	netip.MustParsePrefix("64:ff9b::/96"),
	netip.MustParsePrefix("64:ff9b:1::/48"),
	netip.MustParsePrefix("2001::/32"),
	netip.MustParsePrefix("2002::/16"),
	netip.MustParsePrefix("::/96"),
	netip.MustParsePrefix("fec0::/10"),
}

func isPublic(ip netip.Addr) bool {
	// com zona ("fe80::1%eth0"), nenhuma faixa casaria
	ip = ip.Unmap().WithZone("")
	if !ip.IsGlobalUnicast() || ip.IsPrivate() {
		return false
	}
	for _, p := range reserved {
		if p.Contains(ip) {
			return false
		}
	}
	return true
}

// wait reserva a vez neste host e espera por ela.
func (c *Client) wait(ctx context.Context, host string) error {
	c.mu.Lock()
	now := time.Now()
	// os hosts digitados pelo usuário não podem acumular aqui
	for h, t := range c.next {
		if t.Before(now) {
			delete(c.next, h)
		}
	}
	at := c.next[host]
	if at.Before(now) {
		at = now
	}
	c.next[host] = at.Add(hostGap)
	c.mu.Unlock()
	t := time.NewTimer(at.Sub(now))
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

// get lê um endereço e entrega o corpo a read, sem guardá-lo inteiro na memória.
func (c *Client) get(ctx context.Context, u *url.URL, read func(io.Reader) error) error {
	if u.Scheme != "https" || !allowedHosts[u.Host] || u.User != nil {
		return ErrNotAllowed
	}
	if err := c.wait(ctx, u.Host); err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", userAgent)
	res, err := c.http.Do(req)
	if err != nil {
		return friendly(err)
	}
	defer res.Body.Close()
	switch {
	case res.StatusCode == http.StatusNotFound:
		return ErrNotFound
	case res.StatusCode != http.StatusOK:
		return fmt.Errorf("a plataforma respondeu com o código %d", res.StatusCode)
	case res.ContentLength > maxBody:
		return ErrTooLarge
	}
	return friendly(read(&capped{r: res.Body, left: maxBody}))
}

// friendly troca os erros de rede, que trazem o endereço e detalhes internos, por um
// texto que pode aparecer na tela.
func friendly(err error) error {
	var timeout net.Error
	switch {
	case err == nil:
		return nil
	case errors.Is(err, context.Canceled):
		return err
	case errors.As(err, &timeout) && timeout.Timeout():
		return errors.New("a plataforma demorou demais para responder")
	}
	for _, known := range []error{ErrNotAllowed, ErrBlockedAddress, ErrTooLarge, ErrIncomplete} {
		if errors.Is(err, known) {
			return known
		}
	}
	var transport *url.Error
	if errors.As(err, &transport) {
		return errors.New("não foi possível falar com a plataforma")
	}
	return err
}

// capped falha ao passar do limite, em vez de fingir que o corpo acabou.
type capped struct {
	r    io.Reader
	left int64
}

func (c *capped) Read(p []byte) (int, error) {
	if int64(len(p)) > c.left+1 {
		p = p[:c.left+1]
	}
	n, err := c.r.Read(p)
	if c.left -= int64(n); c.left < 0 {
		return 0, ErrTooLarge
	}
	return n, err
}
