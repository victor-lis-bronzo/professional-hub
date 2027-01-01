package collector

import (
	"context"
	"net/http"
	"strings"
	"testing"
)

type recorded struct{ hosts []string }

func (r *recorded) RoundTrip(req *http.Request) (*http.Response, error) {
	r.hosts = append(r.hosts, strings.ToLower(req.URL.Hostname()))
	return nil, context.DeadlineExceeded
}

// O hub não abre jobs.lever.co nem inhire.app: nem a página, nem o robots.txt deles.
func TestSitesQueProibemAgentesNaoSaoAbertos(t *testing.T) {
	rec := &recorded{}
	run := NewRunner(NewClientWith(rec).Fetch)
	for _, address := range []string{
		"https://www.jobs.lever.co/oficina-exemplo", "https://WWW.Jobs.Lever.CO/oficina-exemplo", "https://carreiras.jobs.lever.co/oficina-exemplo",
		"https://jobs.lever.co./oficina-exemplo", "https://jobs.lever.co", "https://inhire.app/exemplo", "https://www.inhire.app/exemplo", "https://Exemplo.InHire.App/vagas",
		"https://jobs.eu.lever.co", "https://www.jobs.eu.lever.co/oficina-exemplo",
		// o ponto e as letras que a rede do Go converte antes de conectar
		"https://jobs.lever。co/oficina-exemplo", "https://jobs．lever．co/oficina-exemplo", "https://jobs｡lever｡co/oficina-exemplo",
		"https://ｊｏｂｓ.ｌｅｖｅｒ.co/oficina-exemplo", "https://jobs.le\u00adver.co/oficina-exemplo",
		"https://jobs.lever.co。/oficina-exemplo", "https://www.inhire.app./exemplo",
	} {
		got, err := run.Test(context.Background(), address)
		if err != nil || got.Result != ResultUnreadable || !strings.Contains(got.Reason, "robots.txt") {
			t.Errorf("%s: %+v %v", address, got, err)
		}
	}
	if len(rec.hosts) != 0 {
		t.Errorf("pedidos = %v", rec.hosts)
	}
	// a conta do Lever é lida pela API dele, nunca pela página
	if _, err := run.Test(context.Background(), "https://jobs.lever.co/oficina-exemplo"); err != nil || len(rec.hosts) != 1 || rec.hosts[0] != "api.lever.co" {
		t.Errorf("pedidos = %v %v", rec.hosts, err)
	}
}
