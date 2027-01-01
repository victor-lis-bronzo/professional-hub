package collector

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"maps"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/victor-lis-bronzo/professional-hub/internal/store"
)

// Leitor de qualquer página que publique vagas como JobPosting (schema.org), em JSON-LD.
// O endereço é digitado pelo usuário: todo pedido sai de hop, que só aceita https na porta
// 443, e passa pela conferência do IP na conexão (refusePrivate).

const (
	maxPage   = 5 << 20   // a página fica inteira na memória enquanto é lida
	maxRobots = 500 << 10 // o mínimo que a RFC 9309 manda ler
	maxLinked = 100       // vagas ligadas seguidas em uma leitura
	maxHops   = 3         // redirecionamentos por endereço
	// cortes de um anúncio, para a ficha não custar tempo sem limite
	maxText   = 100 << 10
	maxTitle  = 300
	maxPlaces = 20
	// e do que o conteúdo da página faz crescer, também sem limite
	maxURL      = 8 << 10
	maxField    = 300 // cada campo curto do anúncio
	maxTypes    = 10
	maxPostings = 1000 // vagas por página
	maxLinks    = 5000 // links <a> e itens de ItemList examinados por página
)

// Erros da leitura de uma página; o texto pode aparecer na tela.
var (
	errLongAddress  = errors.New("o endereço passa de 8 KiB, e o hub não o abre")
	errAddress      = errors.New("o hub só abre endereços https na porta 443")
	errOtherSite    = errors.New("a página redireciona para outro site; use o endereço final")
	errHops         = errors.New("a página redireciona vezes demais")
	errRobots       = errors.New("o site não deixa o hub abrir essa página (robots.txt)")
	errRobotsUnread = errors.New("não foi possível ler o robots.txt do site, e sem ele o hub não abre a página")
	errPageGone     = errors.New("a página não foi encontrada")
	errRefused      = errors.New("o site não deixou o hub abrir a página")
	errSiteSlow     = errors.New("o site demorou demais para responder")
	errSiteDown     = errors.New("não foi possível falar com o site")
	errNoPostings   = errors.New("o hub não consegue ler esta página: ela não publica as vagas no formato padrão")
	errTestTimeout  = errors.New("o teste passou de 20 segundos e foi interrompido")
)

// checkPage recusa, antes de qualquer pedido, o que não é https na porta 443 e um IP
// interno escrito no endereço. Nomes são conferidos na conexão, depois do DNS.
func checkPage(u *url.URL) error {
	if u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.Port() != "" && u.Port() != "443" {
		return errAddress
	}
	if ip, err := netip.ParseAddr(u.Hostname()); err == nil && !isPublic(ip) {
		return ErrBlockedAddress
	}
	if store.RobotsForbidden(u.Hostname()) {
		return errRobots
	}
	// o caminho é comparado com cada regra do robots.txt e serve de base para os links
	if len(u.String()) > maxURL {
		return errLongAddress
	}
	return nil
}

// normalize tira o que não muda o endereço, para comparar e não repetir pedidos.
func normalize(u *url.URL) *url.URL {
	out := *u
	out.Host = strings.ToLower(strings.TrimSuffix(out.Host, ":443"))
	out.Fragment, out.RawFragment = "", ""
	if out.Path == "" {
		out.Path = "/"
	}
	return &out
}

// sameSite: o mesmo nome, com ou sem "www.".
func sameSite(a, b *url.URL) bool {
	name := func(u *url.URL) string { return strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.") }
	return name(a) == name(b)
}

// hop faz um único pedido, sem seguir redirecionamento; next é para onde ele manda.
func (c *Client) hop(ctx context.Context, u *url.URL, limit int64) (status int, next string, body []byte, err error) {
	if err := checkPage(u); err != nil {
		return 0, "", nil, err
	}
	if err := c.wait(ctx, u.Host); err != nil {
		return 0, "", nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return 0, "", nil, errAddress
	}
	req.Header.Set("Accept", "text/html")
	req.Header.Set("User-Agent", userAgent)
	res, err := c.pages.Do(req)
	if err != nil {
		return 0, "", nil, siteError(err)
	}
	defer res.Body.Close()
	switch res.StatusCode {
	case http.StatusOK:
		if res.ContentLength > limit {
			return 0, "", nil, ErrTooLarge
		}
		if body, err = io.ReadAll(&capped{r: res.Body, left: limit}); err != nil {
			return 0, "", nil, siteError(err)
		}
	case http.StatusMovedPermanently, http.StatusFound, http.StatusSeeOther, http.StatusTemporaryRedirect, http.StatusPermanentRedirect:
		next = res.Header.Get("Location")
	}
	return res.StatusCode, next, body, nil
}

// siteError troca os erros de rede, com detalhes internos, por um texto de tela.
func siteError(err error) error {
	var timeout net.Error
	switch {
	case errors.Is(err, ErrBlockedAddress):
		return ErrBlockedAddress
	case errors.Is(err, ErrTooLarge):
		return ErrTooLarge
	case errors.Is(err, context.Canceled):
		return context.Canceled
	case errors.As(err, &timeout) && timeout.Timeout():
		return errSiteSlow
	}
	return errSiteDown
}

// follow pede u e segue os redirecionamentos dentro do mesmo site. allowed, se houver,
// confere cada endereço antes do pedido.
func (c *Client) follow(ctx context.Context, u *url.URL, limit int64, allowed func(*url.URL) error) (int, *url.URL, []byte, error) {
	for range maxHops + 1 {
		u = normalize(u)
		if allowed != nil {
			if err := checkPage(u); err != nil {
				return 0, nil, nil, err
			}
			if err := allowed(u); err != nil {
				return 0, nil, nil, err
			}
		}
		status, location, body, err := c.hop(ctx, u, limit)
		if err != nil || location == "" {
			return status, u, body, err
		}
		// antes de montar: o cabeçalho pode trazer megabytes
		if len(location) > maxURL {
			return 0, nil, nil, errLongAddress
		}
		next, err := u.Parse(location)
		if err != nil {
			return 0, nil, nil, errSiteDown
		}
		// o IP interno é dito como tal, mesmo sendo também outro site
		if err := checkPage(next); err != nil {
			return 0, nil, nil, err
		}
		if !sameSite(u, next) {
			return 0, nil, nil, errOtherSite
		}
		u = next
	}
	return 0, nil, nil, errHops
}

// siteReader é uma leitura: guarda o robots.txt de cada endereço só enquanto ela dura.
type siteReader struct {
	c      *Client
	robots map[string]robots
}

func (r *siteReader) allowed(ctx context.Context) func(*url.URL) error {
	return func(u *url.URL) error {
		rules, ok := r.robots[u.Host]
		if !ok {
			status, _, body, err := r.c.follow(ctx, &url.URL{Scheme: "https", Host: u.Host, Path: "/robots.txt"}, maxRobots, nil)
			switch {
			case err != nil:
				return err
			case status == http.StatusOK:
				rules = parseRobots(string(body))
			// 4xx é "não há robots.txt"; 401, 403 e 429 são recusa, e o hub não contorna
			case status < 400 || status >= 500 || status == 401 || status == 403 || status == 429:
				return errRobotsUnread
			}
			r.robots[u.Host] = rules
		}
		allowed := rules.allows(ctx, u)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if !allowed {
			return errRobots
		}
		return nil
	}
}

// open lê uma página do site, se o robots.txt deixar.
func (r *siteReader) open(ctx context.Context, u *url.URL) (page, error) {
	status, final, body, err := r.c.follow(ctx, u, maxPage, r.allowed(ctx))
	switch {
	case err != nil:
		return page{}, err
	case status == http.StatusNotFound || status == http.StatusGone:
		return page{}, errPageGone
	case status == 401 || status == 403 || status == 429:
		return page{}, errRefused
	case status != http.StatusOK:
		return page{}, fmt.Errorf("o site respondeu com o código %d", status)
	}
	return parsePage(string(body), final), nil
}

// found é uma vaga lida da página. key vazia: nada a distingue de outra igual.
type found struct {
	Posting
	key        string
	identifier string // o declarado no anúncio
	ownURL     string
}

func (f found) content() string {
	return strings.ToLower(f.Title + "\n" + strings.Join(f.Locations, ";"))
}

// page é o que se aproveita de uma página.
type page struct {
	url       *url.URL
	address   string // url por extenso, montado uma vez
	items     int    // itens de ItemList já examinados
	postings  []found
	listed    []string // endereços de um ItemList
	anchors   []string // links <a> com cara de vaga
	announced int      // quantas vagas a página diz ter; 0, não se sabe
	unsure    bool     // o total é aproximado ("mais de 12") ou há totais diferentes
	none      bool     // a lista de vagas da página é declarada vazia
	more      bool     // a lista continua em outra página (rel="next")
	broken    bool     // um bloco não deu para ler
	lost      bool     // uma vaga da página não deu para ler
	truncated bool     // passou de maxPostings
	skipped   bool     // um link, um item de lista ou um pedaço da página ficou sem ser examinado
}

var (
	ldType  = regexp.MustCompile(`(?i)\btype\s*=\s*["']?application/ld\+json`)
	anchor  = regexp.MustCompile(`(?is)<a\b[^>]*?\shref\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s>"']+))`)
	relNext = regexp.MustCompile(`(?i)<(?:a|link)\b[^>]*?\brel\s*=\s*["']?(?:[^"'>]*\s)?next\b`)
	// em um bloco que não deu para ler: pode ser uma vaga ou uma lista delas (e o total)
	citesJob = regexp.MustCompile(`(?i)JobPosting|\bItemList\b`)
	jobsPath = regexp.MustCompile(`(?i)/(?:(?:vagas?|jobs?|positions?|openings?|oportunidades?)/[^/]|(?:vaga|job)-)`)

	// só formas que falam do total da lista ("2 vagas" sozinho pode ser de um anúncio); o
	// primeiro grupo diz se o número é aproximado
	totals = []*regexp.Regexp{
		regexp.MustCompile(`(?i)\b\d+\s+(?:de|of)\s+` + approximate + `(` + number + `)\s+(?:vagas|oportunidades|jobs|positions|openings)\b`),
		regexp.MustCompile(`(?i)` + approximate + `\b(` + number + `)\s+(?:(?:vagas|oportunidades)\s+(?:abertas|dispon[ií]veis|encontradas)|open\s+(?:positions|jobs|roles)|openings|jobs\s+(?:found|available))\b`),
	}
)

const (
	number      = `\d{1,3}(?:[.,]\d{3})+|\d+`
	approximate = `((?:(?:mais de|cerca de|quase|over|more than|about)\s+|\+\s*)?)`
)

// total junta um total declarado pela página; dois diferentes não provam nada.
func (p *page) total(n int) {
	p.unsure = p.unsure || p.announced != 0 && n != p.announced
	p.announced = max(p.announced, n)
}

func parsePage(body string, at *url.URL) page {
	p := page{url: at, address: at.String()}
	markup, whole := visible(body, func(attrs, block string) {
		if !ldType.MatchString(attrs) {
			return
		}
		block = strings.TrimSpace(block)
		for _, wrap := range []string{"<!--", "//<![CDATA[", "<![CDATA[", "-->", "//]]>", "]]>"} {
			block = strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(block, wrap), wrap))
		}
		var data any
		d := json.NewDecoder(bytes.NewReader([]byte(block)))
		d.UseNumber()
		if err := d.Decode(&data); err != nil {
			p.broken, p.lost = true, p.lost || citesJob.MatchString(block)
			return
		}
		p.walk(data)
		// o que sobra depois do primeiro valor não é lido
		if rest := block[d.InputOffset():]; citesJob.MatchString(rest) {
			p.broken, p.lost = true, true
		}
	})
	p.skipped = p.skipped || !whole
	p.more = relNext.MatchString(markup)
	anchors := anchor.FindAllStringSubmatch(markup, maxLinks+1)
	if len(anchors) > maxLinks {
		anchors, p.skipped = anchors[:maxLinks], true
	}
	for _, m := range anchors {
		if u := p.resolve(html.UnescapeString(m[1] + m[2] + m[3])); u != nil && p.looksLikeJob(u) {
			p.anchors = append(p.anchors, u.String())
		}
	}
	text := plainText(body)
	for _, re := range totals {
		for _, m := range re.FindAllStringSubmatch(text, -1) {
			n, err := strconv.Atoi(strings.NewReplacer(".", "", ",", "").Replace(m[2]))
			switch {
			case err != nil: // um número grande demais
				p.unsure = true
			case n == 0: // "0 vagas" solto é o que aparece antes de a lista carregar
			case m[1] != "":
				p.unsure = true
			default:
				p.total(n)
			}
		}
	}
	p.unsure = p.unsure || p.none && p.announced != 0
	// com links de vaga, um zero declarado não é de confiança
	p.none = p.none && p.announced == 0 && len(p.anchors) == 0
	return p
}

// resolve devolve o endereço completo de um link que o hub pode abrir: o mesmo site, em
// https na porta 443. Os outros não interessam.
func (p *page) resolve(ref string) *url.URL {
	// um endereço longo demais pode ser o de uma vaga: fica anotado que não foi examinado
	if len(ref) > maxURL {
		p.skipped = p.skipped || !strings.HasPrefix(ref, "data:")
		return nil
	}
	if ref == "" {
		return nil
	}
	u, err := p.url.Parse(strings.TrimSpace(ref))
	if err != nil {
		p.skipped = true
		return nil
	}
	if err := checkPage(u); err != nil || !sameSite(p.url, u) {
		p.skipped = p.skipped || errors.Is(err, errLongAddress)
		return nil
	}
	if u = normalize(u); u.String() == p.address {
		return nil
	}
	return u
}

// looksLikeJob separa o link de uma vaga do menu do site: um caminho de vaga, ou um abaixo
// do caminho da própria página.
func (p *page) looksLikeJob(u *url.URL) bool {
	base := strings.TrimSuffix(p.url.Path, "/")
	return jobsPath.MatchString(u.Path) || base != "" && strings.HasPrefix(u.Path, base+"/") && u.Path != base+"/"
}

// walk procura JobPosting e ItemList em qualquer lugar do JSON (@graph, listas, itens).
func (p *page) walk(v any) {
	switch v := v.(type) {
	case []any:
		for _, item := range v {
			p.walk(item)
		}
	case map[string]any:
		if typed(v, "JobPosting") {
			p.add(v)
		}
		if typed(v, "ItemList") {
			p.list(v)
		}
		for _, key := range slices.Sorted(maps.Keys(v)) {
			p.walk(v[key])
		}
	}
}

// list guarda os endereços e o total de um ItemList de vagas; os de outra coisa (produtos,
// menus) não contam.
func (p *page) list(m map[string]any) {
	var items []any
	switch e := m["itemListElement"].(type) {
	case []any:
		items = e
	case map[string]any, string:
		items = []any{e}
	}
	jobs := len(items) == 0
	var urls []string
	skipped := false // um endereço da lista que o hub não vai pedir
	if left := maxLinks - p.items; len(items) > left {
		// já aqui: sem item examinado, a lista nem parece ser de vagas
		items, p.skipped = items[:left], true
	}
	p.items += len(items)
	for _, item := range items {
		ref := ""
		switch v := item.(type) {
		case string:
			ref = v
		case map[string]any:
			inner, ok := v["item"].(map[string]any)
			if typed(v, "JobPosting") || ok && typed(inner, "JobPosting") {
				jobs = true
			}
			if typed(v, "JobPosting") || ok && typed(inner, "JobPosting") && named(inner) {
				continue // a vaga está aqui mesmo, e quem a lê é add
			}
			if ref = str(v["url"]); ref == "" {
				if ref = str(v["item"]); ok {
					ref = str(inner["url"])
					if ref == "" {
						ref = str(inner["@id"])
					}
				}
			}
		}
		// sem endereço e sem a vaga no próprio item, não há o que ler
		if m, _ := item.(map[string]any); ref == "" {
			inner, _ := m["item"].(map[string]any)
			skipped = skipped || !named(m) && !named(inner)
		}
		if u := p.resolve(ref); u != nil {
			urls = append(urls, u.String())
			jobs = jobs || p.looksLikeJob(u)
		} else if ref != "" && !p.self(ref) {
			skipped = true
			jobs = jobs || jobsPath.MatchString(cut(ref, maxURL))
		}
	}
	if !jobs {
		return
	}
	p.listed = append(p.listed, urls...)
	p.skipped = p.skipped || skipped
	total := str(m["numberOfItems"])
	switch n, err := strconv.Atoi(total); {
	case total == "" && m["numberOfItems"] == nil:
	case err != nil || n < 0: // há um total, e o hub não o entende
		p.unsure = true
	case n == 0:
		p.none = true
	default:
		p.total(n)
	}
}

// named diz se m é uma vaga que add consegue ler.
func named(m map[string]any) bool {
	return typed(m, "JobPosting") && (str(m["title"]) != "" || str(m["name"]) != "")
}

// self diz se ref aponta para a própria página, como "#vaga-2".
func (p *page) self(ref string) bool {
	if len(ref) > maxURL {
		return false
	}
	u, err := p.url.Parse(strings.TrimSpace(ref))
	return err == nil && normalize(u).String() == p.address
}

// add monta a vaga. O que o anúncio não traz fica vazio (BR-041).
func (p *page) add(m map[string]any) {
	if len(p.postings) >= maxPostings {
		p.truncated = true
		return
	}
	full := str(m["title"])
	title := plain(cut(full, maxTitle))
	if title == "" {
		full = str(m["name"])
		title = plain(cut(full, maxTitle))
	}
	if title == "" {
		p.lost = true
		return
	}
	// cortados, o título e o identificador já não separam uma vaga da outra
	code := identifier(m["identifier"])
	p.skipped = p.skipped || len(full) > maxTitle || len(code) > maxField
	f := found{Posting: Posting{Title: title, URL: p.address, Text: plain(cut(str(m["description"]), maxText))}}
	if ref := str(m["url"]); ref != "" && len(ref) <= maxURL {
		if u, err := p.url.Parse(ref); err == nil && (u.Scheme == "https" || u.Scheme == "http") && u.Host != "" {
			if u = normalize(u); u.String() != f.URL && len(u.String()) <= maxURL {
				f.URL, f.ownURL = u.String(), u.String()
			}
		}
	}
	if f.identifier = cut(code, maxField); f.identifier != "" {
		f.ID, f.key = f.identifier, "id:"+f.identifier+"\n"+title
	} else if f.ownURL != "" {
		f.ID, f.key = f.ownURL, "url:"+f.ownURL+"\n"+title
	} else {
		f.ID = p.address + "#" + strconv.Itoa(len(p.postings)+1)
	}
	places, ok := m["jobLocation"].([]any)
	if !ok {
		places = []any{m["jobLocation"]}
	}
	for i, place := range places[:min(maxPlaces, len(places))] {
		where, _ := place.(map[string]any)
		address, ok := where["address"].(map[string]any)
		if !ok {
			f.Locations = append(f.Locations, cut(str(where["address"]), maxField))
			continue
		}
		field := func(key string) string { return cut(str(address[key]), maxField) }
		f.Locations = append(f.Locations, strings.Join(nonEmpty(field("addressLocality"), field("addressRegion"), field("addressCountry")), ", "))
		// o país do anúncio é o do primeiro local: o de outro não vale para os demais (BR-047)
		if i == 0 {
			f.Country = field("addressCountry")
		}
	}
	f.Locations = nonEmpty(f.Locations...)
	if slices.ContainsFunc(strs(m["jobLocationType"]), func(s string) bool { return strings.EqualFold(s, "TELECOMMUTE") }) {
		f.WorkMode = "remoto"
	}
	types := m["employmentType"]
	if list, ok := types.([]any); ok {
		types = list[:min(maxTypes, len(list))]
	}
	var contracts []string
	for _, s := range strs(types) {
		contracts = append(contracts, cut(s, maxField))
	}
	f.Contract = strings.Join(contracts, ", ")
	if s, ok := m["baseSalary"].(map[string]any); ok {
		f.Salary = cut(salary(s), maxField)
	}
	date := str(m["datePosted"])
	for _, layout := range []string{time.RFC3339, time.DateOnly} {
		if _, err := time.Parse(layout, date); err == nil && len(date) <= maxField {
			f.PublishedAt = date
		}
	}
	p.postings = append(p.postings, f)
}

func salary(m map[string]any) string {
	value, ok := m["value"].(map[string]any)
	if !ok {
		value = map[string]any{"value": m["value"]}
	}
	amount := strings.Join(nonEmpty(str(value["minValue"]), str(value["maxValue"])), "-")
	if amount == "" {
		amount = str(value["value"])
	}
	currency := str(m["currency"])
	if amount == "" || currency == "" {
		return ""
	}
	return strings.TrimSpace(currency + " " + amount + " " + str(value["unitText"]))
}

// identifier lê só o código da vaga: em um PropertyValue, o name costuma ser o da empresa.
func identifier(v any) string {
	switch v := v.(type) {
	case []any:
		for _, item := range v {
			if id := identifier(item); id != "" {
				return id
			}
		}
		return ""
	case map[string]any:
		return identifier(v["value"])
	}
	return str(v)
}

// cut corta s sem partir uma letra ao meio.
func cut(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return strings.ToValidUTF8(s[:n], "")
}

// plain tira o HTML, que costuma vir escapado dentro do JSON.
func plain(s string) string { return plainText(html.UnescapeString(s)) }

// typed confere o @type, que pode ser um texto, uma lista ou o endereço completo do tipo.
func typed(m map[string]any, name string) bool {
	return slices.ContainsFunc(strs(m["@type"]), func(t string) bool {
		return t[strings.LastIndexAny(t, "/:")+1:] == name
	})
}

// str lê um valor de JSON-LD como texto; um objeto vale pelo value ou pelo name.
func str(v any) string {
	switch v := v.(type) {
	case string:
		return strings.TrimSpace(v)
	case json.Number:
		return v.String()
	case []any:
		for _, item := range v {
			if s := str(item); s != "" {
				return s
			}
		}
	case map[string]any:
		for _, key := range []string{"value", "name", "@value"} {
			if s := str(v[key]); s != "" {
				return s
			}
		}
	}
	return ""
}

func strs(v any) []string {
	items, ok := v.([]any)
	if !ok {
		items = []any{v}
	}
	var out []string
	for _, item := range items {
		if s := str(item); s != "" {
			out = append(out, s)
		}
	}
	return out
}

// slashless é o endereço sem a barra do fim: com ou sem ela, é a mesma vaga.
func slashless(address string) string { return strings.TrimSuffix(address, "/") }

// counted é o que se guarda de uma vaga já contada, para comparar com uma repetida.
type counted struct{ content, text, from, address string }

// sameTitle resume as vagas contadas com um mesmo título.
type sameTitle struct {
	n         int
	anonymous bool // uma delas não tem identificador
}

// tally junta as vagas da página e das ligadas sem repetir. Só o identificador prova que
// duas parecidas são a mesma ou não; sem a prova, doubt fica ligado: a contagem pode ter
// uma vaga a mais ou a menos.
type tally struct {
	out    []Posting
	doubt  bool
	seen   map[string]*counted
	inline map[string][]string // vagas da página sem endereço próprio, por título e local: os identificadores
	titles map[string]*sameTitle
	codes  map[string]string // o título de cada identificador
}

// add conta f, salvo se ela já foi lida. from é a página ligada de onde veio; vazio, a
// própria página. Falso: f é a vaga de outro endereço, que já a trouxe.
func (l *tally) add(f found, from string) bool {
	content, address := f.content(), slashless(f.ownURL)
	if address == "" {
		address = slashless(from)
	}
	if f.key != "" {
		if old := l.seen[f.key]; old != nil {
			// entre a lista e a página da vaga, um texto diferente é só o resumo
			l.doubt = l.doubt || old.content != content || old.from == from && old.text != f.Text ||
				old.address != "" && address != "" && old.address != address
			fresh := old.address == "" || old.address == slashless(from)
			if old.address == "" {
				old.address = address
			}
			return fresh
		}
		l.seen[f.key] = &counted{content, f.Text, from, address}
	}
	switch {
	case from != "" && l.twin(content, f.identifier):
		l.doubt = true
		return true
	case from == "" && f.ownURL == "":
		l.inline[content] = append(l.inline[content], f.identifier)
	}
	l.out = append(l.out, f.Posting)

	title := strings.ToLower(f.Title)
	same := l.titles[title]
	if same == nil {
		same = &sameTitle{}
		l.titles[title] = same
	}
	same.n++
	same.anonymous = same.anonymous || f.identifier == ""
	l.doubt = l.doubt || same.n > 1 && same.anonymous
	if f.identifier != "" {
		if other, ok := l.codes[f.identifier]; ok && other != f.Title {
			l.doubt = true
		}
		l.codes[f.identifier] = f.Title
	}
	return true
}

// twin acha a vaga da página que parece a mesma de uma ligada e a gasta. Dois
// identificadores diferentes são duas vagas.
func (l *tally) twin(content, id string) bool {
	ids := l.inline[content]
	i := slices.IndexFunc(ids, func(other string) bool { return other == "" || id == "" || other == id })
	if i < 0 {
		return false
	}
	l.inline[content] = slices.Delete(ids, i, i+1)
	return true
}

// readPage lê as vagas de uma página e das ligadas a ela no mesmo site. Se o prazo de ctx
// acabar no meio, o que foi lido vale, como leitura incompleta. Sem vaga nenhuma, é erro,
// salvo se a própria página diz que não há vaga.
func (c *Client) readPage(ctx context.Context, address string) (Reading, error) {
	u, err := url.Parse(strings.TrimSpace(address))
	if err != nil {
		return Reading{}, errAddress
	}
	r := &siteReader{c: c, robots: map[string]robots{}}
	first, err := r.open(ctx, u)
	if err != nil {
		if ctx.Err() != nil {
			err = errTestTimeout
		}
		return Reading{}, err
	}

	l := &tally{inline: map[string][]string{}, seen: map[string]*counted{}, titles: map[string]*sameTitle{}, codes: map[string]string{}}
	opened := map[string]bool{first.url.String(): true}
	for _, f := range first.postings {
		l.add(f, "")
		opened[f.ownURL] = true
	}
	// Todas as ligadas são seguidas, mesmo com a contagem já fechada na página: ela pode ter
	// fechado com outra vaga no lugar de uma da lista.
	links := append(slices.Clone(first.listed), first.anchors...)
	known := map[string]bool{}
	for _, link := range slices.Concat(links, slices.Collect(maps.Keys(opened))) {
		known[slashless(link)] = true
	}

	// missed: algo da página ou de uma ligada não foi lido
	broken, missed, truncated := first.broken, first.lost || first.skipped, first.truncated
	timedOut, over := false, false
	var failure error // a última, para quando nada foi lido
	// de onde as páginas vieram, depois dos redirecionamentos, e por qual link
	served := map[string]string{first.url.String(): ""}
	followed := 0
links:
	for _, link := range links {
		if opened[link] {
			continue
		}
		opened[link] = true
		if followed == maxLinked {
			over = true
			break
		}
		followed++
		target, err := url.Parse(link)
		if err != nil {
			missed = true
			continue
		}
		next, err := r.open(ctx, target)
		if ctx.Err() != nil {
			timedOut = true
			break
		}
		if err != nil {
			failure, missed = err, true
			continue
		}
		// Um redirecionamento para uma página já lida (a lista, outra vaga) não leu esta;
		// só a barra no fim não faz outra vaga.
		if by, again := served[next.address]; again {
			missed = missed || by != slashless(link)
			continue
		}
		served[next.address] = slashless(link)
		broken = broken || next.broken
		truncated = truncated || next.truncated
		missed = missed || next.lost || next.skipped ||
			// a ligada lista uma vaga que a página não mostra
			slices.ContainsFunc(next.listed, func(u string) bool { return !known[slashless(u)] })
		own := false // a ligada trouxe a vaga dela, e não só a de outro endereço
		for _, f := range next.postings {
			if ctx.Err() != nil {
				timedOut = true
				break links
			}
			fresh, at := l.add(f, next.address), slashless(f.ownURL)
			own = own || fresh && (!known[at] || at == "" || at == slashless(link) || at == slashless(next.address))
		}
		missed = missed || !own
	}
	if errors.Is(ctx.Err(), context.Canceled) {
		return Reading{}, ctx.Err()
	}

	// A única prova do fim da lista é ler o total que a página declara, sem deixar nada pelo
	// caminho (BR-051): a contagem pode fechar com outra vaga no lugar da perdida.
	out := l.out
	whole := !missed && !timedOut && !over && !truncated && !l.doubt && !first.unsure && !first.more
	result := Reading{Postings: out, Announced: first.announced}
	if len(out) == 0 {
		switch {
		case timedOut:
			return Reading{}, errTestTimeout
		case failure != nil:
			return Reading{}, failure
		case first.none && whole && !broken:
			result.Complete = true
			return result, nil
		}
		return Reading{}, errNoPostings
	}
	switch {
	case first.announced == len(out) && whole:
		result.Complete = true
	case first.announced > len(out):
		noun := "vagas"
		if len(out) == 1 {
			noun = "vaga"
		}
		result.Reason = fmt.Sprintf("Li %d %s, mas a página tem mais", len(out), noun)
	case timedOut:
		result.Reason = "o teste passou do tempo antes de ler todas as vagas"
	case over:
		result.Reason = fmt.Sprintf("a página liga mais de %d vagas, e o hub lê até esse número", maxLinked)
	case truncated:
		result.Reason = fmt.Sprintf("a página tem vagas demais, e o hub lê até %d por página", maxPostings)
	case missed:
		result.Reason = "algumas vagas não puderam ser lidas"
	case l.doubt:
		result.Reason = "há vagas parecidas, e o hub não sabe se são a mesma"
	case first.more:
		result.Reason = "a lista de vagas continua em outras páginas"
	case first.unsure:
		result.Reason = "o total que a página informa não é certo"
	case first.announced == 0:
		result.Reason = "a página não diz quantas vagas tem"
	default:
		result.Reason = "o total que a página informa não bate com o que o hub leu"
	}
	return result, nil
}
