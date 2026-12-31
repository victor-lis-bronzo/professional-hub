// Package norm reúne as funções puras de normalização usadas para comparar
// empresas, vagas e endereços (BR-005, BR-006, BR-009).
package norm

import (
	"errors"
	"net"
	"net/url"
	"sort"
	"strings"
	"unicode"
)

// NameSimilarityThreshold é o limiar de "nome parecido" (BR-005). O valor exato
// é uma pergunta em aberto no catálogo de negócio; 0,85 é o padrão provisório.
const NameSimilarityThreshold = 0.85

// IsEmpty diz se o texto vale como vazio: "", "N/A", "-" ou "null".
func IsEmpty(s string) bool {
	t := strings.ToLower(Text(s))
	return t == "" || t == "n/a" || t == "-" || t == "null"
}

// Text apara e colapsa espaços.
func Text(s string) string { return strings.Join(strings.Fields(s), " ") }

var accents = map[rune]rune{
	'á': 'a', 'à': 'a', 'â': 'a', 'ã': 'a', 'ä': 'a', 'é': 'e', 'è': 'e', 'ê': 'e', 'ë': 'e',
	'í': 'i', 'ì': 'i', 'î': 'i', 'ï': 'i', 'ó': 'o', 'ò': 'o', 'ô': 'o', 'õ': 'o', 'ö': 'o',
	'ú': 'u', 'ù': 'u', 'û': 'u', 'ü': 'u', 'ç': 'c', 'ñ': 'n',
}

var legalSuffixes = map[string]bool{
	"ltda": true, "sa": true, "me": true, "epp": true, "eireli": true, "ltd": true, "limited": true,
	"inc": true, "incorporated": true, "llc": true, "corp": true, "corporation": true, "gmbh": true,
	"cia": true, "company": true, "co": true, "plc": true,
}

// fold devolve só letras e dígitos minúsculos, sem acento, separados por espaço.
func fold(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if m, ok := accents[r]; ok {
			r = m
		}
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		} else {
			b.WriteRune(' ')
		}
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

// NameKey é a chave de comparação do nome de uma empresa: sem acento, sem
// pontuação e sem sufixo societário ("Ltda", "S.A.", "Inc").
func NameKey(name string) string {
	toks := strings.Fields(fold(name))
	if n := len(toks); n >= 3 && toks[n-2] == "s" && toks[n-1] == "a" { // "S.A." e "S/A"
		toks = append(toks[:n-2], "sa")
	}
	for len(toks) > 1 && legalSuffixes[toks[len(toks)-1]] {
		toks = toks[:len(toks)-1]
	}
	return strings.Join(toks, " ")
}

// TitleKey é a chave de comparação do título de uma vaga.
func TitleKey(title string) string { return fold(title) }

// Similarity vai de 0 a 1 (1 = iguais), pela distância de edição.
func Similarity(a, b string) float64 {
	ra, rb := []rune(a), []rune(b)
	if len(ra) == 0 && len(rb) == 0 {
		return 1
	}
	if len(ra) == 0 || len(rb) == 0 {
		return 0
	}
	prev := make([]int, len(rb)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(ra); i++ {
		cur := make([]int, len(rb)+1)
		cur[0] = i
		for j := 1; j <= len(rb); j++ {
			cost := 1
			if ra[i-1] == rb[j-1] {
				cost = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
		}
		prev = cur
	}
	longest := max(len(ra), len(rb))
	return 1 - float64(prev[len(rb)])/float64(longest)
}

// ParseURL aceita endereço com ou sem esquema e exige http(s) com host.
func ParseURL(raw string) (*url.URL, error) {
	raw = Text(raw)
	if raw == "" {
		return nil, errors.New("endereço vazio")
	}
	if !strings.Contains(raw, "://") {
		raw = "https://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" {
		return nil, errors.New("endereço inválido: use um link http(s) completo")
	}
	if !strings.Contains(u.Hostname(), ".") && net.ParseIP(u.Hostname()) == nil {
		return nil, errors.New("endereço inválido: host sem domínio")
	}
	return u, nil
}

var trackingParams = map[string]bool{
	"gclid": true, "fbclid": true, "ref": true, "refid": true, "trk": true, "trackingid": true,
	"source": true, "src": true, "mc_cid": true, "mc_eid": true, "origin": true,
}

// URLKey é a chave de comparação de um endereço: sem esquema, "www", fragmento,
// parâmetros de rastreio nem barra final.
func URLKey(raw string) (string, error) {
	u, err := ParseURL(raw)
	if err != nil {
		return "", err
	}
	host := strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
	q := u.Query()
	var keep []string
	for k, vs := range q {
		lk := strings.ToLower(k)
		if strings.HasPrefix(lk, "utm_") || trackingParams[lk] {
			continue
		}
		for _, v := range vs {
			keep = append(keep, k+"="+v)
		}
	}
	sort.Strings(keep)
	key := host + strings.TrimRight(u.EscapedPath(), "/")
	if len(keep) > 0 {
		key += "?" + strings.Join(keep, "&")
	}
	return key, nil
}

var twoLevelSuffixes = map[string]bool{
	"com.br": true, "org.br": true, "net.br": true, "gov.br": true, "edu.br": true, "ind.br": true,
	"co.uk": true, "org.uk": true, "com.au": true, "com.ar": true, "com.mx": true, "co.jp": true, "co.in": true,
}

// Domain devolve o domínio "registrável" (ex.: careers.exemplo.com.br -> exemplo.com.br).
func Domain(rawURLOrHost string) string {
	host := strings.ToLower(Text(rawURLOrHost))
	if strings.Contains(host, "://") || strings.ContainsAny(host, "/") {
		u, err := ParseURL(host)
		if err != nil {
			return ""
		}
		host = u.Hostname()
	}
	host = strings.TrimPrefix(strings.Split(host, ":")[0], "www.")
	if host == "" || net.ParseIP(host) != nil {
		return host
	}
	labels := strings.Split(host, ".")
	n := 2
	if len(labels) >= 3 && twoLevelSuffixes[strings.Join(labels[len(labels)-2:], ".")] {
		n = 3
	}
	if len(labels) <= n {
		return host
	}
	return strings.Join(labels[len(labels)-n:], ".")
}

// Sites de vagas: o endereço não diz qual é a empresa.
var jobBoards = map[string]bool{
	"linkedin.com": true, "indeed.com": true, "indeed.com.br": true, "glassdoor.com": true,
	"glassdoor.com.br": true, "vagas.com.br": true, "infojobs.com.br": true, "catho.com.br": true,
	"jooble.org": true, "trabalhabrasil.com.br": true, "remotar.com.br": true, "workana.com": true,
	"google.com": true, "ziprecruiter.com": true, "weworkremotely.com": true, "remoteok.com": true,
	// agregadores e divulgadores de vagas brasileiros: o endereço é do site, não da empresa
	"guiadeti.com.br": true, "empregos.com.br": true, "devvagas.com.br": true, "programathor.com.br": true,
	"geekhunter.com.br": true, "trampos.co": true, "bne.com.br": true, "solides.jobs": true,
	"jobatus.com.br": true, "emprego.pt": true, "talent.com": true, "jobrapido.com": true, "br.indeed.com": true,
}

// Sistemas de recrutamento que hospedam a página da empresa: o nome dela vem
// do subdomínio ou do primeiro trecho do caminho.
var atsBySubdomain = map[string]bool{"gupy.io": true, "breezy.hr": true, "recruitee.com": true, "bamboohr.com": true, "myworkdayjobs.com": true, "inhire.app": true, "pandape.infojobs.com.br": true}
var atsByPath = map[string]bool{"greenhouse.io": true, "lever.co": true, "workable.com": true, "ashbyhq.com": true, "smartrecruiters.com": true}

// IsJobBoard diz se o endereço é de um site de vagas genérico.
func IsJobBoard(raw string) bool { return jobBoards[Domain(raw)] }

func atsSlug(u string) (domain, slug string, ok bool) {
	p, err := ParseURL(u)
	if err != nil {
		return "", "", false
	}
	d := Domain(p.Hostname())
	host := strings.TrimPrefix(strings.ToLower(p.Hostname()), "www.")
	switch {
	case atsBySubdomain[d]:
		if host == d {
			return "", "", false // o endereço da plataforma, sem empresa
		}
		sub := strings.TrimSuffix(host, "."+d)
		if sub == "" || sub == d || strings.Contains(sub, ".") && d != "myworkdayjobs.com" {
			// subdomínios compostos (ex.: empresa.wd5.myworkdayjobs.com) usam o primeiro rótulo
			sub = strings.Split(sub, ".")[0]
		}
		if sub == "" || sub == d || sub == "portal" || sub == "app" {
			return "", "", false
		}
		return d, sub, true
	case atsByPath[d]:
		seg := strings.Split(strings.Trim(p.Path, "/"), "/")[0]
		if seg == "" {
			return "", "", false
		}
		return d, strings.ToLower(seg), true
	}
	return "", "", false
}

// PublishAddress é o "endereço de divulgação" da empresa a que o link pertence
// (BR-005): o domínio dela, ou o endereço dela dentro do sistema de recrutamento.
// Vazio quando o link é de um site de vagas genérico.
func PublishAddress(raw string) string {
	if d, slug, ok := atsSlug(raw); ok {
		return d + "/" + slug
	}
	if IsJobBoard(raw) {
		return ""
	}
	return Domain(raw)
}

// CompanySite é a identidade do site de uma empresa, para saber se dois cadastros são a mesma
// (BR-005): o endereço dela no sistema de recrutamento (dominio/empresa), a página dela no
// LinkedIn (linkedin.com/company/slug, em minúsculas, sem query, barra final nem subdomínio de
// país), a chave do endereço em outro site de vagas, ou o domínio próprio. Não serve para
// links de vaga: para eles vale PublishAddress.
func CompanySite(raw string) string {
	if d, slug, ok := atsSlug(raw); ok {
		return d + "/" + slug
	}
	d := Domain(raw)
	if d == "linkedin.com" {
		if u, err := ParseURL(raw); err == nil {
			parts := strings.Split(strings.Trim(strings.ToLower(u.EscapedPath()), "/"), "/")
			if len(parts) >= 2 && parts[0] == "company" && parts[1] != "" {
				return "linkedin.com/company/" + parts[1]
			}
		}
	}
	if atsBySubdomain[d] || atsByPath[d] {
		// endereço da plataforma sem a empresa (ex.: portal.gupy.io): nunca junta empresas
		return ""
	}
	if jobBoards[d] {
		u, err := ParseURL(raw)
		if err != nil {
			return ""
		}
		path := strings.Trim(strings.ToLower(u.EscapedPath()), "/")
		if path == "" || d == "linkedin.com" && (path == "jobs" || strings.HasPrefix(path, "jobs/")) {
			// o site de vagas puro, ou a busca de vagas dele: não diz qual é a empresa
			return ""
		}
		k, err := URLKey(raw)
		if err != nil {
			return ""
		}
		return strings.ToLower(k)
	}
	return d
}

// CompanyFromURL deduz nome e site da empresa a partir do endereço da vaga
// (BR-004). Devolve vazios quando não dá para saber (site de vagas genérico).
func CompanyFromURL(raw string) (name, website string) {
	if _, slug, ok := atsSlug(raw); ok {
		return titleCase(strings.NewReplacer("-", " ", "_", " ").Replace(slug)), ""
	}
	if IsJobBoard(raw) {
		return "", ""
	}
	d := Domain(raw)
	if d == "" {
		return "", ""
	}
	return titleCase(strings.Split(d, ".")[0]), "https://" + d
}

func titleCase(s string) string {
	words := strings.Fields(s)
	for i, w := range words {
		r := []rune(w)
		r[0] = unicode.ToUpper(r[0])
		words[i] = string(r)
	}
	return strings.Join(words, " ")
}
