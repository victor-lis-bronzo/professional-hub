package collector

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/victor-lis-bronzo/professional-hub/internal/store"
)

// fake responde no lugar da rede.
type fake func(*http.Request) (*http.Response, error)

func (f fake) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func reply(status int, body io.Reader) *http.Response {
	return &http.Response{StatusCode: status, Header: http.Header{}, Body: io.NopCloser(body), ContentLength: -1}
}

func serve(body string) fake {
	return func(*http.Request) (*http.Response, error) { return reply(200, strings.NewReader(body)), nil }
}

func fixture(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile("testdata/" + name + ".json")
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// read roda em tempo simulado, para não esperar o intervalo entre chamadas.
func read(t *testing.T, rt fake, s Source) (out Reading, err error) {
	t.Helper()
	synctest.Test(t, func(t *testing.T) { out, err = newClient(rt).Fetch(t.Context(), s) })
	return
}

// fetch é read para quem espera a lista inteira.
func fetch(t *testing.T, rt fake, s Source) ([]Posting, error) {
	t.Helper()
	out, err := read(t, rt, s)
	if err == nil && !out.Complete {
		t.Errorf("leitura pela metade: %d vagas, %s", len(out.Postings), out.Reason)
	}
	return out.Postings, err
}

// leverAPI responde como a API com skip e limit. list devolve a lista no momento de cada
// chamada, para simular mudanças durante a leitura.
func leverAPI(list func(call int) []string) fake {
	call := 0
	return func(r *http.Request) (*http.Response, error) {
		call++
		skip, _ := strconv.Atoi(r.URL.Query().Get("skip"))
		limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
		ids := list(call)
		ids = ids[min(skip, len(ids)):]
		ids = ids[:min(limit, len(ids))]
		var jobs []string
		for _, id := range ids {
			jobs = append(jobs, fmt.Sprintf(`{"id":%q,"text":"Vaga","hostedUrl":"https://jobs.lever.co/brisa/%s"}`, id, id))
		}
		return reply(200, strings.NewReader("["+strings.Join(jobs, ",")+"]")), nil
	}
}

func ids(from, to int) (out []string) {
	for i := from; i < to; i++ {
		out = append(out, fmt.Sprintf("j%d", i))
	}
	return
}

func TestPlataformasIguaisAsDoStore(t *testing.T) {
	want := map[string]bool{store.SourcePlatformGreenhouse: true, store.SourcePlatformLever: true, store.SourcePlatformAshby: true}
	for p := range adapters {
		if !want[p] {
			t.Errorf("plataforma %q não existe no store", p)
		}
		delete(want, p)
	}
	if len(want) != 0 {
		t.Errorf("sem leitor: %v", want)
	}
}

func TestGreenhouse(t *testing.T) {
	var asked string
	reading, err := read(t, func(r *http.Request) (*http.Response, error) {
		asked = r.URL.String()
		return reply(200, strings.NewReader(fixture(t, "greenhouse"))), nil
	}, Source{Platform: Greenhouse, Identifier: "aurora"})
	if err != nil {
		t.Fatal(err)
	}
	got := reading.Postings
	if !reading.Complete || reading.Announced != 2 {
		t.Errorf("completa = %v, anunciadas = %d", reading.Complete, reading.Announced)
	}
	if asked != "https://boards-api.greenhouse.io/v1/boards/aurora/jobs?content=true" {
		t.Errorf("endereço = %s", asked)
	}
	want := []Posting{
		{ID: "1001", Title: "Pessoa Desenvolvedora Júnior", URL: "https://job-boards.greenhouse.io/aurora/jobs/1001",
			Text: "Sobre a vaga\nContrato CLT, 40 horas.\nGo & SQL\nReact", Locations: []string{"Remoto, Brasil"}, PublishedAt: "2026-12-20T09:00:00-03:00"},
		{ID: "1002", Title: "Analista de Dados", URL: "https://careers.example.com/vagas/1002"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("vagas:\n%+v\nquer:\n%+v", got, want)
	}
}

func TestLever(t *testing.T) {
	var asked []string
	got, err := fetch(t, func(r *http.Request) (*http.Response, error) {
		asked = append(asked, r.URL.Host+r.URL.Path+" skip="+r.URL.Query().Get("skip"))
		if r.URL.Query().Get("skip") == "1" {
			return reply(200, strings.NewReader(`[{"id":"b2"}]`)), nil
		}
		return reply(200, strings.NewReader(fixture(t, "lever"))), nil
	}, NewSource(Lever, "brisa", "https://jobs.lever.co/brisa"))
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"api.lever.co/v0/postings/brisa skip=0", "api.lever.co/v0/postings/brisa skip=1"}; !reflect.DeepEqual(asked, want) {
		t.Errorf("chamadas = %v", asked)
	}
	want := []Posting{
		{ID: "b1", Title: "Software Engineer", URL: "https://jobs.lever.co/brisa/b1", Country: "BR", WorkMode: "remote", Contract: "Full-time",
			Locations: []string{"São Paulo", "Recife"}, Salary: "BRL 5000-7000 per-month-salary", CreatedAt: time.UnixMilli(1798000000000).UTC().Format(time.RFC3339),
			Text: "Somos a Empresa Brisa.\n\nRequisitos\nGo\nSQL\n\nPlano de saúde."},
		{ID: "b2", Title: "Designer", URL: "https://jobs.lever.co/brisa/b2", Locations: []string{"Curitiba"}, CreatedAt: time.UnixMilli(1798000001000).UTC().Format(time.RFC3339)},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("vagas:\n%+v\nquer:\n%+v", got, want)
	}
}

func TestLeverVariasPaginas(t *testing.T) {
	for _, n := range []int{1, 99, 100, 101, 250} {
		got, err := fetch(t, leverAPI(func(int) []string { return ids(0, n) }), Source{Platform: Lever, Identifier: "brisa"})
		if err != nil || len(got) != n || got[n-1].ID != fmt.Sprintf("j%d", n-1) {
			t.Errorf("%d vagas: leu %d, err = %v", n, len(got), err)
		}
	}
}

func TestLeverEuropa(t *testing.T) {
	var host string
	if _, err := fetch(t, func(r *http.Request) (*http.Response, error) {
		host = r.URL.Host
		return reply(200, strings.NewReader("[]")), nil
	}, NewSource(Lever, "brisa", "https://jobs.eu.lever.co/brisa")); err != nil || host != "api.eu.lever.co" {
		t.Errorf("host = %q, err = %v", host, err)
	}
	if !NewSource(Lever, "brisa", " https://Jobs.EU.Lever.co/brisa").EU {
		t.Error("maiúsculas e espaços não mudam a instância, como no reconhecimento da fonte")
	}
	// o endereço cadastrado escolhe só entre os dois hosts conhecidos
	for _, other := range []string{"https://jobs.eu.lever.co.example.com/brisa", "https://example.com/jobs.eu.lever.co", "::"} {
		if NewSource(Lever, "brisa", other).EU {
			t.Errorf("%q não é o Lever Europa", other)
		}
	}
}

func TestAshby(t *testing.T) {
	got, err := fetch(t, serve(fixture(t, "ashby")), Source{Platform: Ashby, Identifier: "mirante"})
	if err != nil {
		t.Fatal(err)
	}
	want := []Posting{
		{ID: "m1", Title: "Backend Engineer", URL: "https://jobs.ashbyhq.com/mirante/m1", Text: "Go e PostgreSQL.", Contract: "FullTime", WorkMode: "Remote",
			Locations: []string{"Brasil", "Portugal"}, Country: "Brasil", Salary: "R$ 8K - R$ 10K", PublishedAt: "2026-12-21T12:00:00.000+00:00"},
		// m2 é só para quem tem o link; o salário de m3 a empresa não mostra
		{ID: "m3", Title: "Data Engineer", URL: "https://jobs.ashbyhq.com/mirante/m3"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("vagas:\n%+v\nquer:\n%+v", got, want)
	}
}

func TestFonteSemVagas(t *testing.T) {
	for platform, body := range map[string]string{Greenhouse: `{"jobs":[],"meta":{"total":0}}`, Lever: `[]`, Ashby: `{"jobs":[],"apiVersion":"1"}`} {
		if got, err := fetch(t, serve(body), Source{Platform: platform, Identifier: "aurora"}); err != nil || len(got) != 0 {
			t.Errorf("%s: %v %v", platform, got, err)
		}
	}
}

func TestLeituraIncompletaEErro(t *testing.T) {
	gh, lv, as := fixture(t, "greenhouse"), fixture(t, "lever"), fixture(t, "ashby")
	for name, tc := range map[string]struct {
		platform string
		rt       fake
	}{
		"greenhouse cortado no meio":      {Greenhouse, serve(gh[:len(gh)/2])},
		"greenhouse sem o fim":            {Greenhouse, serve(strings.TrimSuffix(strings.TrimSpace(gh), "}"))},
		"greenhouse com total menor":      {Greenhouse, serve(strings.Replace(gh, `"total":2`, `"total":1`, 1))},
		"lever cortado no meio":           {Lever, serve(lv[:len(lv)/2])},
		"lever com um objeto":             {Lever, serve(`{"ok":false}`)},
		"ashby cortado no meio":           {Ashby, serve(as[:len(as)/2])},
		"ashby sem a lista":               {Ashby, serve(`{"apiVersion":"2"}`)},
		"ashby com lista nula":            {Ashby, serve(`{"jobs":null}`)},
		"vaga sem título":                 {Lever, serve(`[{"id":"x","hostedUrl":"https://jobs.lever.co/brisa/x"}]`)},
		"vaga com endereço que executa":   {Lever, serve(`[{"id":"x","text":"Vaga","hostedUrl":"javascript:alert(1)"}]`)},
		"página de erro no lugar do JSON": {Ashby, serve(`<html>`)},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := fetch(t, tc.rt, Source{Platform: tc.platform, Identifier: "brisa"})
			if !errors.Is(err, ErrIncomplete) || got != nil {
				t.Errorf("%d vagas, err = %v", len(got), err)
			}
		})
	}
	t.Run("lever falhando na segunda página", func(t *testing.T) {
		n := 0
		got, err := fetch(t, func(*http.Request) (*http.Response, error) {
			if n++; n > 1 {
				return reply(503, strings.NewReader("")), nil
			}
			return reply(200, strings.NewReader(lv)), nil
		}, Source{Platform: Lever, Identifier: "brisa"})
		if err == nil || got != nil || !strings.Contains(err.Error(), "503") {
			t.Errorf("%d vagas, err = %v", len(got), err)
		}
	})
	t.Run("quadro que não existe", func(t *testing.T) {
		if _, err := fetch(t, func(*http.Request) (*http.Response, error) { return reply(404, strings.NewReader("")), nil },
			Source{Platform: Ashby, Identifier: "brisa"}); !errors.Is(err, ErrNotFound) {
			t.Error(err)
		}
	})
}

// A resposta está bem formada, mas não prova que a lista acabou: vêm as vagas, sem repetir,
// marcadas como leitura pela metade.
func TestLeituraPelaMetade(t *testing.T) {
	gh := fixture(t, "greenhouse")
	for name, tc := range map[string]struct {
		platform        string
		rt              fake
		jobs, announced int
	}{
		"greenhouse com total maior": {Greenhouse, serve(strings.Replace(gh, `"total":2`, `"total":3`, 1)), 2, 3},
		"greenhouse sem total":       {Greenhouse, serve(`{"jobs":[]}`), 0, 0},
		"lever: vaga nova no começo": {Lever, leverAPI(func(call int) []string {
			if call == 1 {
				return ids(1, 151)
			}
			return ids(0, 151)
		}), 150, 0},
		"lever: vaga retirada do começo": {Lever, leverAPI(func(call int) []string {
			if call == 1 {
				return ids(0, 150)
			}
			return ids(1, 150)
		}), 150, 0},
		"lever: lista esvaziada": {Lever, leverAPI(func(call int) []string { return ids(0, 150*(call%2)) }), 100, 0},
		"lever: vaga repetida":   {Lever, leverAPI(func(int) []string { return append(ids(0, 150), "j3") }), 150, 0},
		"lever sem fim":          {Lever, leverAPI(func(int) []string { return ids(0, 6000) }), 4951, 0},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := read(t, tc.rt, Source{Platform: tc.platform, Identifier: "brisa"})
			seen := map[string]bool{}
			for _, p := range got.Postings {
				seen[p.ID] = true
			}
			if err != nil || got.Complete || got.Reason == "" || len(got.Postings) != tc.jobs || len(seen) != tc.jobs || got.Announced != tc.announced {
				t.Errorf("completa = %v, %d vagas (%d diferentes) de %d, %q, %v", got.Complete, len(got.Postings), len(seen), got.Announced, got.Reason, err)
			}
		})
	}
}

// greenhouseBoard responde com n vagas inventadas e o total informado; total negativo, sem ele.
func greenhouseBoard(n, total int) fake {
	var jobs []string
	for i := range n {
		jobs = append(jobs, fmt.Sprintf(`{"id":%d,"title":"Dev","absolute_url":"https://job-boards.greenhouse.io/exemplo/jobs/%d"}`, i+1, i+1))
	}
	meta := ""
	if total >= 0 {
		meta = fmt.Sprintf(`,"meta":{"total":%d}`, total)
	}
	return serve(`{"jobs":[` + strings.Join(jobs, ",") + `]` + meta + `}`)
}

// Exemplos da BR-051, da resposta do site até a situação da página.
func TestBR051(t *testing.T) {
	for _, tc := range []struct {
		name             string
		jobs, total      int
		status           string
		count, announced int
	}{
		{"BR-051/E1: a página anuncia 60 vagas e o hub lê 40", 40, 60, store.SourceStatusPartial, 40, 60},
		{"BR-051/E2: sem total e sem o fim da lista, fica pela metade", 40, -1, store.SourceStatusPartial, 40, 0},
		{"BR-051/E3: a página informa 12 vagas e o hub lê 12", 12, 12, store.SourceStatusUpToDate, 12, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := newHub(t)
			a := h.source("Exemplo", "https://job-boards.greenhouse.io/exemplo")
			h.run = NewRunner(newClient(greenhouseBoard(tc.jobs, tc.total)).Fetch)
			h.collect()
			s := h.status(a.ID)
			if s.Status != tc.status || s.LastCount != tc.count || s.AnnouncedCount != tc.announced || len(h.found(store.FoundNew)) != tc.count {
				t.Errorf("fonte = %+v, %d novas", s, len(h.found(store.FoundNew)))
			}
		})
	}
}

func TestIdentificadorInvalido(t *testing.T) {
	c := newClient(fake(func(r *http.Request) (*http.Response, error) {
		t.Errorf("chamou %s", r.URL)
		return nil, errors.New("não devia chamar")
	}))
	for _, id := range []string{"", "a/b", "..", "a?x=1", "a#b", "a b", "a%2Fb", "aurora\n", "@example.com", "é", strings.Repeat("a", 81)} {
		if _, err := c.Fetch(t.Context(), Source{Platform: Greenhouse, Identifier: id}); !errors.Is(err, ErrIdentifier) {
			t.Errorf("%q: %v", id, err)
		}
	}
	for _, platform := range []string{"pagina", "gupy", ""} {
		if _, err := c.Fetch(t.Context(), Source{Platform: platform, Identifier: "aurora"}); !errors.Is(err, ErrPlatform) {
			t.Errorf("%q: %v", platform, err)
		}
	}
}

func TestEnderecoForaDaLista(t *testing.T) {
	c := newClient(fake(func(r *http.Request) (*http.Response, error) {
		t.Errorf("chamou %s", r.URL)
		return nil, errors.New("não devia chamar")
	}))
	for _, raw := range []string{"http://api.lever.co/", "https://example.com/", "https://api.lever.co:8443/", "https://api.lever.co.example.com/",
		"https://user@api.lever.co/", "https://jobs.lever.co/", "https://127.0.0.1/", "file:///etc/passwd"} {
		u, _ := url.Parse(raw)
		if err := c.get(t.Context(), u, nil); !errors.Is(err, ErrNotAllowed) {
			t.Errorf("%s: %v", raw, err)
		}
	}
}

func TestRedirecionamentoParaOutroHost(t *testing.T) {
	for _, to := range []string{"https://example.com/x", "http://api.ashbyhq.com/x", "https://169.254.169.254/latest", "https://api.lever.co/x"} {
		calls := 0
		_, err := fetch(t, func(*http.Request) (*http.Response, error) {
			calls++
			r := reply(302, strings.NewReader(""))
			r.Header.Set("Location", to)
			return r, nil
		}, Source{Platform: Ashby, Identifier: "mirante"})
		if !errors.Is(err, ErrNotAllowed) || calls != 1 {
			t.Errorf("%s: %d chamadas, %v", to, calls, err)
		}
	}
}

func TestRedirecionamentoNoMesmoHostEspera(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		calls, start := 0, time.Now()
		_, err := newClient(fake(func(*http.Request) (*http.Response, error) {
			if calls++; calls > 1 {
				return reply(200, strings.NewReader(`{"jobs":[]}`)), nil
			}
			r := reply(302, strings.NewReader(""))
			r.Header.Set("Location", "/outro")
			return r, nil
		})).Fetch(t.Context(), Source{Platform: Ashby, Identifier: "mirante"})
		if err != nil || calls != 2 || time.Since(start) != hostGap {
			t.Errorf("%d chamadas em %v, %v", calls, time.Since(start), err)
		}
	})
}

func TestIPDeRedeInterna(t *testing.T) {
	for _, ip := range []string{"127.0.0.1", "10.0.0.1", "172.16.0.1", "192.168.1.1", "169.254.169.254", "100.100.100.200", "0.0.0.0", "0.1.2.3",
		"224.0.0.1", "255.255.255.255", "198.18.0.1", "::1", "::", "fe80::1", "fd00:ec2::254", "::ffff:127.0.0.1", "::ffff:10.0.0.1",
		"64:ff9b::7f00:1", "2002:7f00:1::", "ff02::1"} {
		if err := refusePrivate("tcp", netip.AddrPortFrom(netip.MustParseAddr(ip), 443).String(), nil); !errors.Is(err, ErrBlockedAddress) {
			t.Errorf("%s deveria ser recusado: %v", ip, err)
		}
	}
	for _, ip := range []string{"8.8.8.8", "104.18.0.1", "2606:4700::1111"} {
		if err := refusePrivate("tcp", netip.AddrPortFrom(netip.MustParseAddr(ip), 443).String(), nil); err != nil {
			t.Errorf("%s: %v", ip, err)
		}
	}
	if refusePrivate("tcp", "sem-ip", nil) == nil {
		t.Error("endereço ilegível deveria ser recusado")
	}
}

// O cliente de verdade não chega a falar com um servidor da rede interna, mesmo que o
// nome dele esteja na lista.
func TestClienteNaoConectaNaRedeInterna(t *testing.T) {
	reached := false
	ts := httptest.NewTLSServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { reached = true }))
	defer ts.Close()
	u, _ := url.Parse(ts.URL)
	allowedHosts[u.Host] = true
	defer delete(allowedHosts, u.Host)
	if err := NewClient().get(t.Context(), u, func(io.Reader) error { return nil }); !errors.Is(err, ErrBlockedAddress) || reached {
		t.Errorf("err = %v, chegou = %v", err, reached)
	}
}

// endless é um corpo que nunca acaba.
type endlessBody struct{}

func (endlessBody) Read(p []byte) (int, error) {
	for i := range p {
		p[i] = ' '
	}
	return len(p), nil
}

func TestRespostaGrandeDemais(t *testing.T) {
	s := Source{Platform: Ashby, Identifier: "mirante"}
	if _, err := fetch(t, func(*http.Request) (*http.Response, error) {
		return reply(200, io.MultiReader(strings.NewReader(`{"jobs":[`), endlessBody{})), nil
	}, s); !errors.Is(err, ErrTooLarge) {
		t.Errorf("sem tamanho declarado: %v", err)
	}
	if _, err := fetch(t, func(*http.Request) (*http.Response, error) {
		r := reply(200, strings.NewReader("{}"))
		r.ContentLength = maxBody + 1
		return r, nil
	}, s); !errors.Is(err, ErrTooLarge) {
		t.Errorf("com tamanho declarado: %v", err)
	}
	// exatamente no limite ainda passa
	b, err := io.ReadAll(&capped{r: strings.NewReader("12345"), left: 5})
	if string(b) != "12345" || err != nil {
		t.Errorf("no limite: %q %v", b, err)
	}
	if _, err := io.ReadAll(&capped{r: strings.NewReader("123456"), left: 5}); !errors.Is(err, ErrTooLarge) {
		t.Errorf("um byte acima: %v", err)
	}
}

func TestIntervaloEntreChamadas(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var at []time.Time
		c := newClient(fake(func(r *http.Request) (*http.Response, error) {
			if r.URL.Host == hostLever {
				at = append(at, time.Now())
			}
			return reply(200, strings.NewReader("[]")), nil
		}))
		start := time.Now()
		for range 3 {
			if _, err := c.Fetch(t.Context(), Source{Platform: Lever, Identifier: "brisa"}); err != nil {
				t.Fatal(err)
			}
		}
		for i := range at {
			if got := at[i].Sub(start); got != time.Duration(i)*time.Second {
				t.Errorf("chamada %d em %v", i, got)
			}
		}
		// outro host não espera; desistir interrompe a espera
		before := time.Now()
		c.Fetch(t.Context(), Source{Platform: Lever, Identifier: "brisa", EU: true})
		if time.Since(before) != 0 {
			t.Error("hosts diferentes não dividem o intervalo")
		}
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		if _, err := c.Fetch(ctx, Source{Platform: Lever, Identifier: "brisa"}); !errors.Is(err, context.Canceled) {
			t.Error(err)
		}
	})
}

func TestTempoLimite(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		_, err := newClient(fake(func(r *http.Request) (*http.Response, error) {
			<-r.Context().Done()
			return nil, r.Context().Err()
		})).Fetch(t.Context(), Source{Platform: Ashby, Identifier: "mirante"})
		if err == nil || !strings.Contains(err.Error(), "demorou demais") || time.Since(start) != requestTimeout {
			t.Errorf("%v depois de %v", err, time.Since(start))
		}
	})
}

func TestTextoPuro(t *testing.T) {
	for in, want := range map[string]string{
		"<p>Um</p><p>Dois<br/>Três</p>":        "Um\nDois\nTrês",
		"Até 5 &lt; 10 anos &amp; mais":        "Até 5 < 10 anos & mais",
		"<script>alert('x')</script><b>Oi</b>": "Oi",
		"<style>p{}</style><!-- nota --><p>a":  "a",
		"<div><img src=x onerror=alert(1)>fim": "fim",
		"  espaços \u00a0 demais\n\n\n aqui  ": "espaços demais\naqui",
	} {
		if got := plainText(in); got != want {
			t.Errorf("%q = %q, quer %q", in, got, want)
		}
	}
}
