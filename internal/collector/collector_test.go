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
	"unicode/utf8"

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
		"224.0.0.1", "::7f00:1", "fec0::1", "fe80::1%eth0", "255.255.255.255", "198.18.0.1", "::1", "::", "fe80::1", "fd00:ec2::254", "::ffff:127.0.0.1", "::ffff:10.0.0.1",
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

// pages responde pelos endereços do mapa (sem o "https://"). "->" no começo é um
// redirecionamento; endereço fora do mapa é 404. asked guarda o que foi pedido.
func pages(m map[string]string, asked *[]string) fake {
	return func(r *http.Request) (*http.Response, error) {
		key := r.URL.Host + r.URL.RequestURI()
		if asked != nil {
			*asked = append(*asked, key)
		}
		body, ok := m[key]
		if !ok {
			return reply(404, strings.NewReader("")), nil
		}
		if to, redirect := strings.CutPrefix(body, "->"); redirect {
			res := reply(302, strings.NewReader(""))
			res.Header.Set("Location", to)
			return res, nil
		}
		return reply(200, strings.NewReader(body)), nil
	}
}

// vaga é um JobPosting inventado.
func vaga(n int) string {
	return fmt.Sprintf(`{"@type":"JobPosting","title":"Vaga %d","identifier":"v%d","jobLocationType":"TELECOMMUTE","employmentType":"CONTRACTOR","description":"&lt;p&gt;Go e SQL.&lt;/p&gt;"}`, n, n)
}

func vagas(n int) string {
	var out []string
	for i := 1; i <= n; i++ {
		out = append(out, vaga(i))
	}
	return strings.Join(out, ",")
}

// pagina monta o HTML com os blocos JSON-LD e o texto visível.
func pagina(text string, blocks ...string) string {
	out := "<html><head>"
	for _, b := range blocks {
		out += `<script type="application/ld+json">` + b + `</script>`
	}
	return out + "</head><body>" + text + "</body></html>"
}

func list(total int, items string) string {
	return fmt.Sprintf(`{"@context":"https://schema.org","@type":"ItemList","numberOfItems":%d,"itemListElement":[%s]}`, total, items)
}

// testar roda o teste da fonte em tempo simulado.
func testar(t *testing.T, rt fake, url string) (out TestResult, took time.Duration) {
	t.Helper()
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		var err error
		if out, err = NewRunner(newClient(rt).Fetch).Test(t.Context(), url); err != nil {
			t.Fatal(err)
		}
		took = time.Since(start)
	})
	return
}

const site = "https://aurora.example.com/vagas"

func TestLeitorDePagina(t *testing.T) {
	t.Run("leitor-de-pagina/T1 doze vagas na página: ok, 12, três exemplos", func(t *testing.T) {
		got, _ := testar(t, pages(map[string]string{"aurora.example.com/vagas": pagina("", list(12, vagas(12)))}, nil), site)
		want := TestResult{Result: ResultOK, Count: 12, Announced: 12, Examples: []Example{
			{"Vaga 1", "remoto", "CONTRACTOR"}, {"Vaga 2", "remoto", "CONTRACTOR"}, {"Vaga 3", "remoto", "CONTRACTOR"}}}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%+v", got)
		}
	})

	t.Run("leitor-de-pagina/T2 quarenta de sessenta: parcial com as duas contagens", func(t *testing.T) {
		got, _ := testar(t, pages(map[string]string{"aurora.example.com/vagas": pagina("<p>Mostrando 40 de 60 vagas</p>",
			`{"@graph":[`+vagas(40)+`]}`)}, nil), site)
		if got.Result != ResultPartial || got.Count != 40 || got.Announced != 60 ||
			got.Reason != "Li 40 vagas, mas a página tem mais" || len(got.Examples) != 3 {
			t.Errorf("%+v", got)
		}
	})

	t.Run("leitor-de-pagina/T3 sem JobPosting: o hub não consegue ler", func(t *testing.T) {
		for name, body := range map[string]string{
			"só texto":      pagina("<h1>Trabalhe conosco</h1>"),
			"outro tipo":    pagina("", `{"@type":"Organization","name":"Empresa Aurora"}`),
			"JSON quebrado": pagina("", `{"@type":"JobPosting",`),
			"em comentário": "<html><!-- " + `<script type="application/ld+json">` + vaga(1) + "</script> --></html>",
		} {
			got, _ := testar(t, pages(map[string]string{"aurora.example.com/vagas": body}, nil), site)
			if got.Result != ResultUnreadable || got.Count != 0 || got.Reason != errNoPostings.Error() || got.Examples == nil {
				t.Errorf("%s: %+v", name, got)
			}
		}
	})

	t.Run("leitor-de-pagina/T4 redirecionamento para IP interno é recusado", func(t *testing.T) {
		for _, to := range []string{"https://127.0.0.1/x", "https://10.0.0.1/x", "https://169.254.169.254/latest/meta-data",
			"https://[::1]/x", "https://[fd00:ec2::254]/x", "https://[::ffff:192.168.0.1]/x", "https://[fe80::1%25eth0]/x", "http://10.0.0.1/x"} {
			var asked []string
			got, _ := testar(t, pages(map[string]string{"aurora.example.com/vagas": "->" + to}, &asked), site)
			want := []string{"aurora.example.com/robots.txt", "aurora.example.com/vagas"}
			if got.Result != ResultUnreadable || got.Reason == "" || !reflect.DeepEqual(asked, want) {
				t.Errorf("%s: %+v, pedidos %v", to, got, asked)
			}
			if strings.HasPrefix(to, "https:") && got.Reason != ErrBlockedAddress.Error() {
				t.Errorf("%s: motivo %q", to, got.Reason)
			}
		}
	})

	t.Run("leitor-de-pagina/T5 robots.txt proíbe a página", func(t *testing.T) {
		var asked []string
		m := map[string]string{
			"aurora.example.com/robots.txt": "User-agent: *\nDisallow:\n\nUser-agent: Professional-Hub\nDisallow: /vagas\n",
			"aurora.example.com/vagas":      pagina("", list(1, vaga(1))),
		}
		got, _ := testar(t, pages(m, &asked), site)
		if got.Result != ResultUnreadable || got.Reason != errRobots.Error() || !reflect.DeepEqual(asked, []string{"aurora.example.com/robots.txt"}) {
			t.Errorf("%+v, pedidos %v", got, asked)
		}
	})
}

func TestPaginaRobotsNasLigadasENoRedirecionamento(t *testing.T) {
	var asked []string
	got, _ := testar(t, pages(map[string]string{
		"aurora.example.com/robots.txt": "User-agent: *\nDisallow: /vagas/2\nDisallow: /privado",
		"aurora.example.com/vagas":      pagina(`<a href="/vagas/1">a</a> <a href="/vagas/2">b</a> <a href="/vagas/3">c</a>`),
		"aurora.example.com/vagas/1":    pagina("", vaga(1)),
		"aurora.example.com/vagas/2":    pagina("", vaga(2)),
		"aurora.example.com/vagas/3":    "->/privado/3",
	}, &asked), site)
	want := []string{"aurora.example.com/robots.txt", "aurora.example.com/vagas", "aurora.example.com/vagas/1", "aurora.example.com/vagas/3"}
	if got.Result != ResultPartial || got.Count != 1 || !reflect.DeepEqual(asked, want) {
		t.Errorf("%+v, pedidos %v", got, asked)
	}
}

func TestPaginaVagasLigadas(t *testing.T) {
	var asked []string
	m := map[string]string{
		"aurora.example.com/vagas": pagina(`<a href="/sobre">Sobre</a>
			<a href="vagas/1#topo">1</a> <a href='https://aurora.example.com/vagas/1'>1 de novo</a>
			<a href="/vagas/2">2</a> <a href="https://brisa.example.com/vagas/9">fora</a>
			<a href="http://aurora.example.com/vagas/8">sem https</a> <a href="https://10.0.0.1/vagas/7">interno</a>
			<a href="https://aurora.example.com:8443/vagas/6">outra porta</a><p>2 vagas abertas</p>`),
		"aurora.example.com/vagas/1": pagina("", vaga(1)),
		"aurora.example.com/vagas/2": pagina("", "[isto não é JSON]", vaga(2)),
	}
	got, took := testar(t, pages(m, &asked), site)
	if got.Result != ResultOK || got.Count != 2 || got.Announced != 2 {
		t.Errorf("%+v", got)
	}
	want := []string{"aurora.example.com/robots.txt", "aurora.example.com/vagas", "aurora.example.com/vagas/1", "aurora.example.com/vagas/2"}
	if !reflect.DeepEqual(asked, want) || took != 3*hostGap {
		t.Errorf("pedidos %v em %v", asked, took)
	}
}

func TestPaginaFimDaLista(t *testing.T) {
	for name, c := range map[string]struct {
		body, result string
		count        int
	}{
		"sem total":              {pagina("", `[`+vagas(3)+`]`), ResultPartial, 3},
		"total em texto":         {pagina("<p>3 vagas abertas</p>", `[`+vagas(3)+`]`), ResultOK, 3},
		"total menor que o lido": {pagina("<p>2 vagas abertas</p>", `[`+vagas(3)+`]`), ResultPartial, 3},
		"tem próxima página":     {pagina(`<a rel="next" href="?p=2">mais</a>`, list(3, vagas(3))), ResultPartial, 3},
		"lista vazia declarada":  {pagina("", list(0, "")), ResultNone, 0},
		"mesma vaga repetida":    {pagina("", list(1, vaga(1)+","+vaga(1))), ResultOK, 1},
		"tipo em lista": {pagina("", list(1, `{"@type":"ListItem","item":{"@type":["https://schema.org/JobPosting"],"name":"Vaga"}}`)),
			ResultOK, 1},
		"sem título":            {pagina("", list(2, vaga(1)+`,{"@type":"JobPosting"}`)), ResultPartial, 1},
		"mais de":               {pagina("<p>mais de 3 vagas abertas</p>", `[`+vagas(3)+`]`), ResultPartial, 3},
		"x de mais de":          {pagina("<p>3 de mais de 3 vagas</p>", `[`+vagas(3)+`]`), ResultPartial, 3},
		"de sem x":              {pagina("<p>uma de 3 vagas</p>", `[`+vagas(3)+`]`), ResultPartial, 3},
		"totais diferentes":     {pagina("<p>2 vagas abertas</p>", list(3, vagas(3))), ResultPartial, 3},
		"zero em texto":         {pagina("<p>0 vagas encontradas</p>"), ResultUnreadable, 0},
		"zero com vaga perdida": {pagina("", list(0, ""), `{"@type":"JobPosting",`), ResultUnreadable, 0},
		"zero com link":         {pagina(`<a href="/vagas/1">1</a>`, list(0, "")), ResultUnreadable, 0},
	} {
		got, _ := testar(t, pages(map[string]string{"aurora.example.com/vagas": c.body}, nil), site)
		if got.Result != c.result || got.Count != c.count {
			t.Errorf("%s: %+v", name, got)
		}
	}
}

func TestPaginaVagasParecidas(t *testing.T) {
	igual := func(id string) string {
		return `{"@type":"JobPosting","title":"Dev",` + id + `"description":"Go"}`
	}
	for name, c := range map[string]struct {
		inline, linked string
		count          int
	}{
		"identificadores diferentes": {`"identifier":"v1",`, `"identifier":"v2",`, 2},
		"só um tem identificador":    {`"identifier":"v1",`, ``, 1},
		"name não é identificador":   {`"identifier":{"name":"Empresa Aurora"},`, `"identifier":{"value":"v2"},`, 1},
	} {
		got, _ := testar(t, pages(map[string]string{
			"aurora.example.com/vagas":   pagina(`<a href="/vagas/1">1</a>`, igual(c.inline)),
			"aurora.example.com/vagas/1": pagina("", igual(c.linked)),
		}, nil), site)
		if got.Count != c.count {
			t.Errorf("%s: %+v", name, got)
		}
	}
}

// Comentários sem fim não podem custar tempo quadrático: o prazo não interrompe a análise.
func TestPaginaHostilNaoTravaALeitura(t *testing.T) {
	for _, unit := range []string{"<!--<script></script>", "<script><!--", "<style></style><!--"} {
		start := time.Now()
		parsePage(strings.Repeat(unit, maxPage/len(unit)), &url.URL{Scheme: "https", Host: "aurora.example.com", Path: "/"})
		if took := time.Since(start); took > 5*time.Second {
			t.Errorf("%q: %v", unit, took)
		}
	}
	if got := plainText("a<SCRIPT type=x>b</Script >c<!-- d -->e<scripts>f</scripts><!-- g"); got != "a c ef" {
		t.Errorf("%q", got)
	}
}

// Com mais vagas ligadas do que cabem no prazo, o teste para nos 20 segundos e conta o que leu.
func TestPaginaPrazoELimite(t *testing.T) {
	m := map[string]string{}
	var items []string
	for i := 1; i <= 150; i++ {
		items = append(items, fmt.Sprintf(`{"@type":"ListItem","url":"/vagas/%d"}`, i))
		m[fmt.Sprintf("aurora.example.com/vagas/%d", i)] = pagina("", vaga(i))
	}
	m["aurora.example.com/vagas"] = pagina("", list(150, strings.Join(items, ",")))
	got, took := testar(t, pages(m, nil), site)
	if got.Result != ResultPartial || got.Count < 17 || got.Count > 19 || got.Announced != 150 || took != testTimeout {
		t.Errorf("%+v em %v", got, took)
	}
	// sem o prazo do teste, o limite é o número de vagas ligadas
	synctest.Test(t, func(t *testing.T) {
		var asked []string
		r, err := newClient(pages(m, &asked)).Fetch(t.Context(), Source{Platform: store.SourcePlatformPage, URL: site})
		if err != nil || len(r.Postings) != maxLinked || r.Complete || len(asked) != maxLinked+2 {
			t.Errorf("%d vagas, %d pedidos, %v", len(r.Postings), len(asked), err)
		}
	})
}

// A contagem fecha nas 100 primeiras ligadas, e a 101ª não é pedida.
func TestPaginaLimiteDeLigadasComContagemFechadaNaoEOK(t *testing.T) {
	m := map[string]string{}
	first := fmt.Sprintf("<p>%d vagas abertas</p>", maxLinked)
	for i := range maxLinked + 1 {
		first += fmt.Sprintf(`<a href="/vagas/%d">x</a>`, i)
		m[fmt.Sprintf("aurora.example.com/vagas/%d", i)] = pagina("", vaga(i))
	}
	m["aurora.example.com/vagas"] = pagina(first)
	synctest.Test(t, func(t *testing.T) {
		r, err := newClient(pages(m, nil)).Fetch(t.Context(), Source{Platform: store.SourcePlatformPage, URL: site})
		if err != nil || len(r.Postings) != maxLinked || r.Announced != maxLinked || r.Complete || r.Reason == "" {
			t.Errorf("BR-051: %d de %d, %v %q %v", len(r.Postings), r.Announced, r.Complete, r.Reason, err)
		}
	})
}

func TestPaginaNaoRespondeATempo(t *testing.T) {
	got, took := testar(t, func(r *http.Request) (*http.Response, error) {
		<-r.Context().Done()
		return nil, r.Context().Err()
	}, site)
	if got.Result != ResultUnreadable || got.Reason != errTestTimeout.Error() || took != testTimeout {
		t.Errorf("%+v em %v", got, took)
	}
}

func TestPaginaGrandeDemaisERobotsFora(t *testing.T) {
	big := func(path string, status int, size int) fake {
		return func(r *http.Request) (*http.Response, error) {
			if r.URL.Path != path {
				return reply(404, strings.NewReader("")), nil
			}
			return reply(status, io.LimitReader(endlessBody{}, int64(size))), nil
		}
	}
	for name, c := range map[string]struct {
		rt     fake
		reason string
	}{
		"página grande":     {big("/vagas", 200, maxPage+1), ErrTooLarge.Error()},
		"robots grande":     {big("/robots.txt", 200, maxRobots+1), ErrTooLarge.Error()},
		"robots com erro":   {big("/robots.txt", 503, 0), errRobotsUnread.Error()},
		"robots com recusa": {big("/robots.txt", 403, 0), errRobotsUnread.Error()},
		"página com recusa": {big("/vagas", 403, 0), errRefused.Error()},
		"página que não há": {big("/outra", 200, 0), errPageGone.Error()},
	} {
		if got, _ := testar(t, c.rt, site); got.Result != ResultUnreadable || got.Reason != c.reason {
			t.Errorf("%s: %+v", name, got)
		}
	}
}

func TestPaginaEnderecoDigitado(t *testing.T) {
	for url, reason := range map[string]error{
		"https://aurora.example.com:8443/vagas": errAddress,
		"https://maria@aurora.example.com/x":    errAddress,
		"http://aurora.example.com/vagas":       errAddress,
		"https://127.0.0.1/vagas":               ErrBlockedAddress,
		"https://[::127.0.0.1]/vagas":           ErrBlockedAddress,
	} {
		var asked []string
		if got, _ := testar(t, pages(nil, &asked), url); got.Reason != reason.Error() || len(asked) != 0 {
			t.Errorf("%s: %+v, pedidos %v", url, got, asked)
		}
	}
	// a porta 443 escrita e o "www" não mudam de site
	got, _ := testar(t, pages(map[string]string{"aurora.example.com/vagas": "->https://www.aurora.example.com/vagas",
		"www.aurora.example.com/vagas": pagina("", list(1, vaga(1)))}, nil), "https://Aurora.example.com:443/vagas")
	if got.Result != ResultOK {
		t.Errorf("www: %+v", got)
	}
	got, _ = testar(t, pages(map[string]string{"aurora.example.com/vagas": "->https://brisa.example.com/vagas"}, nil), site)
	if got.Reason != errOtherSite.Error() {
		t.Errorf("outro site: %+v", got)
	}
}

// Depois do DNS: um nome que resolve para a rede interna é recusado na conexão, também no
// redirecionamento e na vaga ligada. A origem é de mentira; o destino usa a conexão de verdade.
func TestPaginaNomeQueResolveParaARedeInterna(t *testing.T) {
	real := NewClient()
	for name, origin := range map[string]string{"direto": "", "redirecionamento": "->https://localhost/vagas",
		"vaga ligada": pagina(`<a href="https://localhost/vagas/1">1</a>`)} {
		c := newClient(fake(func(r *http.Request) (*http.Response, error) {
			if r.URL.Host != "www.localhost" || origin == "" {
				return real.http.Transport.RoundTrip(r)
			}
			if r.URL.Path == "/robots.txt" {
				return reply(404, strings.NewReader("")), nil
			}
			to, redirect := strings.CutPrefix(origin, "->")
			if !redirect {
				return reply(200, strings.NewReader(origin)), nil
			}
			res := reply(302, strings.NewReader(""))
			res.Header.Set("Location", to)
			return res, nil
		}))
		url := "https://localhost/vagas"
		if origin != "" {
			url = "https://www.localhost/vagas"
		}
		got, err := NewRunner(c.Fetch).Test(t.Context(), url)
		if err != nil || got.Result != ResultUnreadable || got.Reason != ErrBlockedAddress.Error() {
			t.Errorf("%s: %+v %v", name, got, err)
		}
	}
}

func TestRobots(t *testing.T) {
	const txt = `# comentário
User-agent: outro
Disallow: /

User-agent: *
User-agent: mais-um
Disallow: /a
Allow: /a/b
Disallow: /*.pdf$
Disallow: /busca?q=
`
	for path, want := range map[string]bool{"/x": true, "/a": false, "/a/b/c": true, "/x/y.pdf": false, "/x/y.pdf?1": true,
		"/busca?q=go": false, "/busca": true, "/%61": false} {
		u, _ := url.Parse("https://aurora.example.com" + path)
		if got := parseRobots(txt).allows(t.Context(), u); got != want {
			t.Errorf("%s: %v", path, got)
		}
	}
	u, _ := url.Parse("https://aurora.example.com/a")
	if !parseRobots(txt+"\nUser-agent: professional-hub-collector\nDisallow: /z\n").allows(t.Context(), u) {
		t.Error("o grupo do hub vale no lugar do *")
	}
}

// Três vagas declaradas e um link com cara de vaga que também tem JobPosting: com uma das
// três perdida, a contagem fecha em 3, mas o hub não chegou ao fim da lista (BR-051).
func TestPaginaLigadaPerdidaNaoEOK(t *testing.T) {
	const banco = "/vagas/banco-de-talentos"
	links := []string{"/vagas/1", "/vagas/2", "/vagas/3", banco}
	var items, anchors []string
	for _, l := range links {
		items = append(items, fmt.Sprintf(`{"@type":"ListItem","url":%q}`, l))
		anchors = append(anchors, fmt.Sprintf(`<a href=%q>x</a>`, l))
	}
	sources := map[string]string{
		"ItemList":    pagina("", list(3, strings.Join(items, ","))),
		"texto e <a>": pagina("<p>3 vagas abertas</p>" + strings.Join(anchors, " ")),
	}
	for source, first := range sources {
		for _, lost := range []string{"404", "robots.txt", "sem JobPosting"} {
			t.Run("BR-051 "+source+" com a vaga 3 "+lost, func(t *testing.T) {
				m := map[string]string{
					"aurora.example.com/vagas":                   first,
					"aurora.example.com/vagas/1":                 pagina("", vaga(1)),
					"aurora.example.com/vagas/2":                 pagina("", vaga(2)),
					"aurora.example.com/vagas/banco-de-talentos": pagina("", vaga(9)),
				}
				switch lost {
				case "robots.txt":
					m["aurora.example.com/robots.txt"] = "User-agent: *\nDisallow: /vagas/3"
					m["aurora.example.com/vagas/3"] = pagina("", vaga(3))
				case "sem JobPosting":
					m["aurora.example.com/vagas/3"] = pagina("<h1>Vaga</h1>")
				}
				got, _ := testar(t, pages(m, nil), site)
				if got.Result != ResultPartial || got.Count != 3 || got.Reason != "algumas vagas não puderam ser lidas" {
					t.Errorf("%+v", got)
				}
			})
		}
	}
}

// Um endereço que o hub descarta sem pedir também é uma vaga não lida.
func TestPaginaEnderecoDescartadoNaoEOK(t *testing.T) {
	long := "/vagas/" + strings.Repeat("a", maxURL)
	item := func(u string) string { return fmt.Sprintf(`{"@type":"ListItem","url":%q}`, u) }
	items := func(third string) string {
		return pagina("", list(3, item("/vagas/1")+","+item("/vagas/2")+","+item(third)+","+item("/vagas/banco")))
	}
	for name, first := range map[string]string{
		"ItemList com endereço longo": items(long),
		"ItemList com http":           items("http://aurora.example.com/vagas/3"),
		"link <a> longo": pagina(`<p>3 vagas abertas</p><a href="/vagas/1">1</a><a href="/vagas/2">2</a>
			<a href="` + long + `">3</a><a href="/vagas/banco">b</a>`),
		"links demais": pagina(`<p>3 vagas abertas</p><a href="/vagas/1">1</a><a href="/vagas/2">2</a><a href="/vagas/banco">b</a>` +
			strings.Repeat(`<a href="#">x</a>`, maxLinks)),
	} {
		var asked []string
		got, _ := testar(t, pages(map[string]string{
			"aurora.example.com/vagas":       first,
			"aurora.example.com/vagas/1":     pagina("", vaga(1)),
			"aurora.example.com/vagas/2":     pagina("", vaga(2)),
			"aurora.example.com/vagas/banco": pagina("", vaga(9)),
		}, &asked), site)
		if got.Result != ResultPartial || got.Count != 3 || len(asked) != 5 {
			t.Errorf("BR-051 %s: %+v, %d pedidos", name, got, len(asked))
		}
	}
}

func TestPaginaPrazoComContagemFechadaNaoEOK(t *testing.T) {
	served := pages(map[string]string{
		"aurora.example.com/vagas": pagina(`<p>3 vagas abertas</p><a href="/vagas/banco">b</a><a href="/vagas/1">1</a>
			<a href="/vagas/2">2</a><a href="/vagas/3">3</a>`),
		"aurora.example.com/vagas/banco": pagina("", vaga(9)),
		"aurora.example.com/vagas/1":     pagina("", vaga(1)),
		"aurora.example.com/vagas/2":     pagina("", vaga(2)),
	}, nil)
	got, _ := testar(t, func(r *http.Request) (*http.Response, error) {
		if r.URL.Path == "/vagas/3" {
			<-r.Context().Done()
			return nil, r.Context().Err()
		}
		return served(r)
	}, site)
	if got.Result != ResultPartial || got.Count != 3 {
		t.Errorf("BR-051: %+v", got)
	}
}

func TestPaginaEnderecoLongo(t *testing.T) {
	long := "/vagas/" + strings.Repeat("a", maxURL)
	for name, c := range map[string]struct {
		url, first string
		asked      int
	}{
		"digitado": {"https://aurora.example.com" + long, "", 0},
		"Location": {site, "->" + long, 2},
	} {
		var asked []string
		got, _ := testar(t, pages(map[string]string{"aurora.example.com/vagas": c.first}, &asked), c.url)
		if got.Result != ResultUnreadable || got.Reason != errLongAddress.Error() || len(asked) != c.asked {
			t.Errorf("%s: %+v, %d pedidos", name, got, len(asked))
		}
	}
	// o link longo não é pedido, e o "url" longo de um anúncio não vale
	var asked []string
	testar(t, pages(map[string]string{"aurora.example.com/vagas": pagina(`<a href="` + long + `">1</a>`)}, &asked), site)
	if len(asked) != 2 {
		t.Errorf("link: %d pedidos", len(asked))
	}
	p := parsePage(pagina("", `{"@type":"JobPosting","title":"Dev","url":"`+long+`"}`), mustURL(t, site))
	if len(p.postings) != 1 || p.postings[0].URL != site || p.postings[0].ownURL != "" {
		t.Errorf("url do anúncio: %d vagas", len(p.postings))
	}
}

func mustURL(t *testing.T, s string) *url.URL {
	t.Helper()
	u, err := url.Parse(s)
	if err != nil {
		t.Fatal(err)
	}
	return u
}

func TestPaginaCamposCortados(t *testing.T) {
	big := strings.Repeat("é", maxField) // 2 bytes por letra
	p := parsePage(pagina("", `{"@type":"JobPosting","title":"Dev","identifier":"a`+big+`",
		"datePosted":"2026-01-02T03:04:05.`+strings.Repeat("1", maxField)+`Z",
		"employmentType":[`+strings.Repeat(`"a`+big+`",`, 100)+`"x"],
		"jobLocation":[{"address":{"addressLocality":"a`+big+`","addressRegion":"b`+big+`","addressCountry":"c`+big+`"}},{"address":"d`+big+`"}],
		"baseSalary":{"currency":"a`+big+`","value":{"value":"a`+big+`","unitText":"a`+big+`"}}}`), mustURL(t, site))
	if len(p.postings) != 1 {
		t.Fatalf("%d vagas", len(p.postings))
	}
	f := p.postings[0]
	for name, s := range map[string]string{"contrato": f.Contract, "país": f.Country, "salário": f.Salary,
		"identificador": f.identifier, "local": f.Locations[0], "local em texto": f.Locations[1]} {
		limit := maxField
		switch name {
		case "contrato":
			limit = maxTypes * (maxField + 2)
		case "local":
			limit = 3*maxField + 4
		}
		if s == "" || len(s) > limit || !utf8.ValidString(s) {
			t.Errorf("%s: %d bytes", name, len(s))
		}
	}
	if n := len(strings.Split(f.Contract, ", ")); n > maxTypes {
		t.Errorf("%d tipos de contrato", n)
	}
	if f.PublishedAt != "" {
		t.Errorf("data: %d bytes", len(f.PublishedAt))
	}
}

func TestPaginaVagasELinksDemais(t *testing.T) {
	one := `{"@type":"JobPosting","title":"Dev"}`
	many := strings.Repeat(one+",", maxPostings) + one
	p := parsePage(pagina("", "["+many+"]"), mustURL(t, site))
	if len(p.postings) != maxPostings || !p.truncated {
		t.Errorf("%d vagas, %v", len(p.postings), p.truncated)
	}
	total := fmt.Sprintf("<p>%d vagas abertas</p>", maxPostings)
	linked := strings.Repeat(one+",", maxPostings) + one
	for name, m := range map[string]map[string]string{
		"na página": {"aurora.example.com/vagas": pagina(total, "["+many+"]")},
		"na vaga ligada": {"aurora.example.com/vagas": pagina(`<p>1000 vagas abertas</p><a href="/vagas/1">1</a>`),
			"aurora.example.com/vagas/1": pagina("", "["+distinct(maxPostings)+","+linked+"]")},
	} {
		got, _ := testar(t, pages(m, nil), site)
		if got.Result != ResultPartial || got.Count != maxPostings {
			t.Errorf("BR-051 %s: %+v", name, got)
		}
	}

	p = parsePage(pagina(strings.Repeat(`<a href="?p=1">x</a>`, 2*maxLinks)), mustURL(t, site))
	if len(p.anchors) > maxLinks || !p.skipped {
		t.Errorf("%d links", len(p.anchors))
	}
	item := `{"@type":"ListItem","url":"/vagas/1"}`
	block := list(1, strings.Repeat(item+",", maxLinks)+item)
	p = parsePage(pagina("", block, block), mustURL(t, site))
	if len(p.listed) > maxLinks || !p.skipped {
		t.Errorf("%d endereços", len(p.listed))
	}
}

// distinct são n vagas com identificadores diferentes.
func distinct(n int) string {
	var out []string
	for i := range n {
		out = append(out, fmt.Sprintf(`{"@type":"JobPosting","title":"Dev","identifier":"%d"}`, i))
	}
	return strings.Join(out, ",")
}

// A conferência do robots.txt não passa do prazo, por maior que ele seja.
func TestRobotsPrazo(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	r := &siteReader{robots: map[string]robots{"aurora.example.com": parseRobots("User-agent: *\nDisallow: /x")}}
	if err := r.allowed(ctx)(mustURL(t, site)); !errors.Is(err, context.Canceled) {
		t.Errorf("%v", err)
	}
}

// Mais três jeitos de uma vaga sumir enquanto outra fecha a contagem (BR-051).
func TestPaginaVagaSumidaNaoEOK(t *testing.T) {
	links := `<p>3 vagas abertas</p><a href="/vagas/1">1</a><a href="/vagas/2">2</a><a href="/vagas/banco">b</a>`
	item := func(u string) string { return fmt.Sprintf(`{"@type":"ListItem","url":%q}`, u) }
	three := func(third string) string {
		return pagina("", list(3, item("/vagas/1")+","+item("/vagas/2")+","+third+","+item("/vagas/banco")))
	}
	products := list(1, strings.Repeat(`"/produtos/1",`, maxLinks-1)+`"/produtos/1"`)
	for name, c := range map[string]struct{ first, third string }{
		"lista depois do limite de itens": {pagina(links, products, list(3, item("/vagas/3"))), ""},
		"item sem endereço":               {three(`{"@type":"ListItem","position":3}`), ""},
		"vaga sem título nem endereço":    {three(`{"@type":"JobPosting"}`), ""},
		"item com vaga sem nome":          {three(`{"@type":"ListItem","item":{"@type":"JobPosting"}}`), ""},
		"volta para a lista":              {pagina("<p>3 vagas abertas</p>", vaga(1)) + `<a href="/vagas/3">3</a><a href="/vagas/banco">b</a><a href="/vagas/2">2</a>`, "->/vagas"},
		"vai para outra vaga":             {pagina(links + `<a href="/vagas/3">3</a>`), "->/vagas/2"},
	} {
		m := map[string]string{
			"aurora.example.com/vagas":       c.first,
			"aurora.example.com/vagas/1":     pagina("", vaga(1)),
			"aurora.example.com/vagas/2":     pagina("", vaga(2)),
			"aurora.example.com/vagas/banco": pagina("", vaga(9)),
		}
		if c.third != "" {
			m["aurora.example.com/vagas/3"] = c.third
		}
		got, _ := testar(t, pages(m, nil), site)
		if got.Result != ResultPartial || got.Count != 3 {
			t.Errorf("BR-051 %s: %+v", name, got)
		}
	}
}

// Cada ponto do leitor que descarta algo, com outra vaga (a 9) fechando a contagem em 3 de 3:
// a leitura não pode aparecer como completa (BR-051).
func TestPaginaDescarteNaoEOK(t *testing.T) {
	const host = "aurora.example.com"
	text := "<p>3 vagas abertas</p>"
	a := func(links ...string) (out string) {
		for _, l := range links {
			out += `<a href="` + l + `">x</a>`
		}
		return
	}
	item := func(u string) string { return fmt.Sprintf(`{"@type":"ListItem","url":%q}`, u) }
	job := func(fields string) string { return `{"@type":"JobPosting",` + fields + `}` }
	three := vaga(1) + "," + vaga(2) + "," + vaga(9)
	inline := "[" + three + "]"
	all := a("/vagas/1", "/vagas/2", "/vagas/3", "/vagas/9")
	linked := func(third string) map[string]string {
		return map[string]string{"/vagas": pagina(text + all), "/vagas/3": third}
	}
	page := func(body string) map[string]string { return map[string]string{"/vagas": body} }
	products := func(n int) string {
		return `{"@type":"ItemList","itemListElement":[` + strings.Repeat(`"/produtos/1",`, n-1) + `"/produtos/1"]}`
	}
	noTitle := `{"@type":"JobPosting"}`
	at := func(n int, url string) string {
		return job(fmt.Sprintf(`"title":"Vaga %d","identifier":"v%d","url":%q`, n, n, url))
	}
	invalid := `{"@type":"JobPosting","title":"x`
	long := strings.Repeat("a", maxField+1)

	for name, m := range map[string]map[string]string{
		// a contagem fecha na própria página
		"itens de lista demais":                     page(pagina("", list(3, three), products(maxLinks-3), list(60, item("/vagas/4")))),
		"links demais":                              page(pagina(text+strings.Repeat(`<a href="#">x</a>`, maxLinks+1), inline)),
		"link longo demais":                         page(pagina(text+a("/vagas/"+strings.Repeat("a", maxURL)), inline)),
		"link que não é um endereço":                page(pagina(text+a("/vagas/%zz"), inline)),
		"lista com endereço de outro site":          page(pagina("", list(3, item("https://brisa.example.com/vagas/3")), inline)),
		"lista com endereço sem https":              page(pagina("", list(3, item("http://aurora.example.com/vagas/3")), inline)),
		"lista com item vazio":                      page(pagina("", list(3, three+`,{"@type":"ListItem","position":4}`))),
		"lista com vaga que falha":                  page(pagina("", list(3, item("/vagas/3")), inline)),
		"link <a> com vaga que falha":               page(pagina(text+a("/vagas/3"), inline)),
		"lista de um texto só":                      page(pagina("", `{"@type":"ItemList","numberOfItems":3,"itemListElement":"/vagas/3"}`, inline)),
		"vaga sem título":                           page(pagina("", list(3, vaga(1)+","+vaga(2)+","+noTitle), vaga(9))),
		"vaga sem título fora da lista":             page(pagina(text, inline, noTitle)),
		"vaga sem título dentro de outra":           page(pagina(text, "["+vaga(1)+","+vaga(2)+","+job(`"title":"Vaga 9","identifier":"v9","isRelatedTo":`+noTitle)+"]")),
		"bloco inválido com JobPosting":             page(pagina(text, inline, invalid)),
		"bloco inválido com ItemList":               page(pagina(text, inline, `{"@type":"ItemList","numberOfItems":60,`)),
		"sobra depois do primeiro valor":            page(pagina(text, inline+vaga(3))),
		"script sem fim":                            page(pagina(text, inline) + `<script type="application/ld+json">` + vaga(3)),
		"comentário sem fim":                        page(pagina(text, inline) + `<!-- ` + a("/vagas/3")),
		"vagas demais":                              page(pagina(fmt.Sprintf("<p>%d vagas abertas</p>", maxPostings), "["+distinct(maxPostings+1)+"]")),
		"total que não é número":                    page(pagina(text, inline, `{"@type":"ItemList","numberOfItems":"60+"}`)),
		"total em texto grande demais":              page(pagina(text+"<p>99999999999999999999 vagas abertas</p>", inline)),
		"total zero e total três":                   page(pagina(text, inline, list(0, ""))),
		"continua em outra página":                  page(pagina(text+`<a rel="next" href="?p=2">mais</a>`, inline)),
		"título cortado":                            page(pagina(text, "["+vaga(1)+","+vaga(2)+","+job(`"identifier":"v9","title":"`+long+`"`)+"]")),
		"identificador cortado":                     page(pagina(text, "["+vaga(1)+","+vaga(2)+","+job(`"title":"Vaga 9","identifier":"`+long+`"`)+"]")),
		"repetida sem identificador":                page(pagina(text, "["+vaga(1)+","+job(`"title":"Dev"`)+","+job(`"title":"Dev"`)+"]")),
		"mesmo identificador com títulos":           page(pagina(text, "["+vaga(1)+","+vaga(2)+","+job(`"title":"Vaga dois","identifier":"v2"`)+"]")),
		"mesmo identificador em outro local":        page(pagina(text, "["+three+","+job(`"title":"Vaga 9","identifier":"v9","jobLocation":{"address":"Recife"}`)+"]")),
		"mesmo identificador em endereço diferente": page(pagina(text, "["+vaga(1)+","+vaga(2)+","+job(`"title":"Dev","identifier":"d","url":"/x/3"`)+","+job(`"title":"Dev","identifier":"d","url":"/x/4"`)+"]")),

		"mesmo identificador com outro anúncio": page(pagina(text, "["+three+","+job(`"title":"Vaga 9","identifier":"v9","jobLocationType":"TELECOMMUTE","description":"Java."`)+"]")),
		"ligada com a vaga 2 da página": {"/vagas": pagina(text+a("/vagas/3"), "["+at(1, "/vagas/1")+","+at(2, "/vagas/2")+","+at(9, "/vagas/9")+"]"),
			"/vagas/3": pagina("", at(2, "/vagas/2"))},

		// a contagem fecha com as ligadas
		"ligada com a vaga 2 e o endereço dela": {"/vagas": pagina(text + all), "/vagas/2": pagina("", at(2, "/vagas/2")), "/vagas/3": pagina("", at(2, "/vagas/2"))},
		"ligada com a vaga 2 e o endereço dela, antes": {"/vagas": pagina(text + a("/vagas/3", "/vagas/1", "/vagas/2", "/vagas/9")),
			"/vagas/2": pagina("", at(2, "/vagas/2")), "/vagas/3": pagina("", at(2, "/vagas/2"))},
		"ligada com a vaga 2 em um terceiro endereço": {"/vagas": pagina(text + a("/vagas/3", "/vagas/1", "/vagas/2", "/vagas/9")),
			"/vagas/2": pagina("", at(2, "/x/2")), "/vagas/3": pagina("", at(2, "/x/2"))},
		"ligada que falha":                  linked(""),
		"ligada sem JobPosting":             linked(pagina("<h1>Vaga</h1>")),
		"ligada proibida no robots.txt":     {"/vagas": pagina(text + all), "/vagas/3": pagina("", vaga(3)), "/robots.txt": "User-agent: *\nDisallow: /vagas/3"},
		"ligada que vai para outro site":    linked("->https://brisa.example.com/vagas/3"),
		"ligada que vai para a rede":        linked("->https://10.0.0.1/vagas/3"),
		"ligada que não para de ir":         linked("->/vagas/3"),
		"ligada que volta para a lista":     linked("->/vagas"),
		"ligada que vai para a vaga 2":      linked("->/vagas/2"),
		"ligada que vai para a 2, antes":    {"/vagas": pagina(text + a("/vagas/3", "/vagas/1", "/vagas/2", "/vagas/9")), "/vagas/3": "->/vagas/2"},
		"ligada grande demais":              linked(strings.Repeat("a", maxPage+1)),
		"ligada com a vaga 2":               linked(pagina("", vaga(2))),
		"ligada com bloco inválido e outra": {"/vagas": pagina(text + a("/vagas/1", "/vagas/2", "/vagas/3")), "/vagas/3": pagina("", invalid, vaga(9))},
		"ligada sem título e outra":         {"/vagas": pagina(text + a("/vagas/1", "/vagas/2", "/vagas/3")), "/vagas/3": pagina("", noTitle, vaga(9))},
		"ligada com links demais":           {"/vagas": pagina(text + a("/vagas/1", "/vagas/2", "/vagas/9")), "/vagas/9": pagina(strings.Repeat(`<a href="#">x</a>`, maxLinks+1), vaga(9))},
		"ligada que lista outra vaga":       {"/vagas": pagina(text + a("/vagas/1", "/vagas/2", "/vagas/9")), "/vagas/9": pagina("", vaga(9), list(1, item("/vagas/3")))},
		"ligada parecida com a da página": {"/vagas": pagina(text+a("/vagas/2", "/vagas/3", "/vagas/9"), job(`"title":"Dev"`)),
			"/vagas/3": pagina("", job(`"title":"Dev","identifier":"v3"`))},
	} {
		site3 := map[string]string{host + "/vagas/1": pagina("", vaga(1)), host + "/vagas/2": pagina("", vaga(2)), host + "/vagas/9": pagina("", vaga(9))}
		for path, body := range m {
			if body != "" {
				site3[host+path] = body
			}
		}
		got, _ := testar(t, pages(site3, nil), site)
		if got.Result != ResultPartial || got.Count != got.Announced || got.Reason == "" {
			got.Examples = nil
			t.Errorf("BR-051 %s: %+v", name, got)
		}
	}
}

// O que não esconde vaga nenhuma não impede o ok.
func TestPaginaSemDescarteEOK(t *testing.T) {
	text := "<p>3 vagas abertas</p>"
	item := func(u string) string { return fmt.Sprintf(`{"@type":"ListItem","url":%q}`, u) }
	listed := list(3, item("/vagas/1")+","+item("/vagas/2")+","+item("/vagas/3"))
	slash := `<a href="/vagas/1/">1</a>`
	for name, c := range map[string]struct{ first, slash string }{
		"bloco ruim que não é de vaga":       {pagina(text, "["+vagas(3)+"]", `{"@type":"Organization",`, `{"@type":"BreadcrumbList","itemListElement":[`), ""},
		"lista de produtos":                  {pagina("", list(3, vagas(3)), list(60, `"/produtos/1"`)), ""},
		"vagas na página e na lista":         {pagina("", listed, "["+vagas(3)+"]"), ""},
		"comentário curto":                   {"<!-->" + pagina(text, "["+vagas(3)+"]"), ""},
		"ligada com vagas parecidas ao lado": {pagina(text + `<a href="/vagas/4">4</a><a href="/vagas/2">2</a><a href="/vagas/3">3</a>`), ""},
		"barra no fim que redireciona":       {pagina(slash, listed), "->/vagas/1"},
		"barra no fim, na ordem inversa":     {pagina(text + slash + `<a href="/vagas/1">1</a><a href="/vagas/2">2</a><a href="/vagas/3">3</a>`), "->/vagas/1"},
		"barra no fim, a mesma página":       {pagina(slash, listed), pagina("", vaga(1))},
	} {
		m := map[string]string{"aurora.example.com/vagas": c.first}
		for i := 1; i <= 3; i++ {
			m[fmt.Sprintf("aurora.example.com/vagas/%d", i)] = pagina("", vaga(i))
		}
		m["aurora.example.com/vagas/4"] = pagina("", vaga(1), `{"@type":"JobPosting","title":"Vaga 2","identifier":"v2","url":"/vagas/2"}`)
		if c.slash != "" {
			m["aurora.example.com/vagas/1/"] = c.slash
		}
		if got, _ := testar(t, pages(m, nil), site); got.Result != ResultOK || got.Count != 3 || got.Announced != 3 {
			t.Errorf("%s: %+v", name, got)
		}
	}
}
