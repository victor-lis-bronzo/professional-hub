package collector

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"github.com/victor-lis-bronzo/professional-hub/internal/norm"
	"github.com/victor-lis-bronzo/professional-hub/internal/store"
)

// Tipos de corte, na ordem em que são conferidos: o primeiro decide.
const (
	CutArea     = "area"
	CutLevel    = "nivel"
	CutContract = "contrato"
	CutPlace    = "lugar"
)

// Cut é por que a vaga foi cortada. O valor zero quer dizer que ela passa.
type Cut struct {
	Kind   string // "area" | "nivel" | "contrato" | "lugar" | ""
	Word   string // literal, do anúncio
	Reason string // frase para o usuário
}

// Filter compara o anúncio com o que o usuário quer ver (BR-047): corta só o que o anúncio
// afirma e não está marcado; o que ele não diz nunca corta. inDoubt: a vaga passa, mas o
// título não diz a área, que por isso não a corta (BR-048).
func Filter(p Posting, f Facts, prefs store.Preferences) (cut Cut, inDoubt bool) {
	areas := tokenize(p.Title).find(areaWords, ignoredForArea)
	if len(areas) > 0 && !slices.ContainsFunc(areas, func(m match) bool { return slices.Contains(prefs.Areas, m.option) }) {
		return said(CutArea, areas[0].word, OriginTitle, "área"), false
	}
	for _, check := range []func() Cut{
		func() Cut { return cutByLevel(p.Title, prefs) },
		func() Cut { return cutByContract(p, prefs) },
		func() Cut { return cutByPlace(p, f, prefs) },
	} {
		if c := check(); c.Kind != "" {
			return c, false
		}
	}
	return Cut{}, len(areas) == 0
}

func said(kind, word, origin, what string) Cut {
	where := "O anúncio"
	if origin == OriginTitle {
		where = "O título"
	}
	return Cut{kind, word, fmt.Sprintf("%s diz '%s', %s que você não marcou", where, word, what)}
}

// option liga uma opção marcável às palavras que a dizem. re casa com o título sem acento,
// em minúsculas e sem pontuação.
type option struct {
	name string
	re   *regexp.Regexp
}

func words(name, alternatives string) option {
	return option{name, regexp.MustCompile(`\b(?:` + alternatives + `)\b`)}
}

// As palavras de cada área. Palavra genérica ("analista", "engenheiro", "banco") fica de
// fora: sem palavra conhecida o título fica em dúvida, nunca cortado.
var areaWords = []option{
	words("desenvolvimento", `desenvolvedor(?:es|a|as)?|desenvolvimento|developers?|dev|programador(?:a)?|programacao|`+
		`(?:engenheir[oa](?: a| o)?|engenharia) (?:de )?software|software (?:engineer(?:ing)?|developer)|product engineer|`+
		`back ?end|front ?end|full ?stack|mobile|android`),
	words("dados", `dados|data|analytics|bi|business intelligence|machine learning|dba`),
	words("testes", `qa|quality assurance|testes?|testers?|testing|sdet`),
	words("infraestrutura", `infraestrutura|infrastructure|infra|devops|sre|site reliability|cloud|redes|network(?:ing)?|sysadmin|platform engineer`),
	words("suporte", `suporte|support|help ?desk|service desk`),
	words("produto", `produtos?|product|design(?:er)?|ux|ui`),
}

// ignoredForArea são expressões que usam uma palavra de área para falar de outra coisa.
var ignoredForArea = regexp.MustCompile(`\b(?:desenvolvimento (?:de negocios|humano|organizacional|comercial)|business development|` +
	`(?:desenvolvedor(?:a)?|desenvolvimento) de (?:negocios|pessoas)|data ?center|redes sociais)\b`)

// As palavras de nível que o hub sempre leu no título (issue #106), por opção marcável.
var levelWords = []option{
	words("estagio", `estagio|estagiari[oa]|intern(?:ship)?|trainee`),
	words("junior", `junior|jr|entry level`),
	words("pleno", `plen[oa]|mid(?: ?level)?`),
	words("senior", `senior|staff|principal|especialista`),
	words("lideranca", `lead`),
}

// chosenLevelWords só valem depois que o usuário salva as escolhas: antes disso o hub corta
// exatamente o que cortava (criterios-de-corte).
var chosenLevelWords = []option{
	words("pleno", `pl`),
	words("senior", `sr`),
	words("lideranca", `lider|gerente`),
}

// "Gerente de Produto" é o nome de um cargo da área, não um nível de liderança.
var notLeader = regexp.MustCompile(`\bgerente (?:de )?(?:produtos?|projetos?|contas?)\b`)

func cutByLevel(title string, prefs store.Preferences) Cut {
	title = levelTitle(title)
	known, ignored := levelWords, (*regexp.Regexp)(nil)
	if prefs.Saved {
		known, ignored = slices.Concat(levelWords, chosenLevelWords), notLeader
	}
	found := slices.DeleteFunc(tokenize(title).find(known, ignored), func(m match) bool {
		return negated(title, m.start) || denied.MatchString(title[m.end:])
	})
	// um par fica se um dos dois estiver marcado
	if len(found) == 0 || slices.ContainsFunc(found, func(m match) bool { return slices.Contains(prefs.Levels, m.option) }) {
		return Cut{}
	}
	return said(CutLevel, found[0].word, OriginTitle, "nível")
}

// unchecked diz se tudo o que a origem afirma está desmarcado. Antes de o usuário salvar,
// duas opções no mesmo anúncio não cortam, como antes.
func unchecked(r reading, checked []string, saved bool) bool {
	if r.Value == "" || !saved && len(r.classes) > 1 {
		return false
	}
	for c := range r.classes {
		if slices.Contains(checked, c) {
			return false
		}
	}
	return true
}

func cutByContract(p Posting, prefs store.Preferences) Cut {
	r := speaker(contractReadings(p))
	// "autônomo" não tem caixa para marcar, então nunca corta
	if r.classes["autonomo"] || !unchecked(r, prefs.Contracts, prefs.Saved) {
		return Cut{}
	}
	return said(CutContract, r.Value, r.Origin, "contrato")
}

func cutByPlace(p Posting, f Facts, prefs store.Preferences) Cut {
	if country := abroad(p); country != "" {
		return Cut{CutPlace, country, fmt.Sprintf("A vaga é fora do Brasil: %q", country)}
	}
	r := speaker(workModeReadings(p))
	if unchecked(r, prefs.Modes, prefs.Saved) {
		return said(CutPlace, r.Value, r.Origin, "forma de trabalho")
	}
	// cidade só vale para híbrido e presencial; quem marcou remoto fica com a opção remota
	onSite := r.classes["hibrido"] || r.classes["presencial"]
	remote := r.classes[modeRemote] && slices.Contains(prefs.Modes, modeRemote)
	if !onSite || remote || len(prefs.Cities) == 0 {
		return Cut{}
	}
	places := p.Locations
	if len(places) == 0 && f.Location.Value != "" {
		places = []string{f.Location.Value}
	}
	if city := otherCity(places, prefs.Cities); city != "" {
		return said(CutPlace, city, OriginField, "lugar")
	}
	return Cut{}
}

var (
	knownCity = set("sao paulo", "rio de janeiro", "belo horizonte", "brasilia", "curitiba", "porto alegre", "florianopolis", "recife", "fortaleza",
		"salvador", "campinas", "goiania", "manaus", "belem", "vitoria", "natal", "joao pessoa", "maceio", "aracaju", "teresina", "sao luis", "cuiaba",
		"campo grande", "porto velho", "boa vista", "macapa", "palmas", "rio branco", "santos", "guarulhos", "osasco", "barueri", "sao bernardo do campo",
		"santo andre", "sao caetano do sul", "sorocaba", "ribeirao preto", "sao jose dos campos", "jundiai", "niteroi", "joinville", "blumenau",
		"londrina", "maringa", "caxias do sul", "uberlandia", "juiz de fora", "contagem", "olinda", "vila velha", "sao jose do rio preto",
		"piracicaba", "sao carlos", "chapeco", "itajai", "anapolis", "pelotas")
	// "Cidade, UF" também diz claramente uma cidade
	cityState = regexp.MustCompile(`^\s*([^,;|/()]+?)\s*(?:[,/(]|\s[-–—]\s|-)\s*(?:AC|AL|AP|AM|BA|CE|DF|ES|GO|MA|MT|MS|MG|PA|PB|PR|PE|PI|RJ|RN|RS|RO|RR|SC|SP|SE|TO)\b`)
	// o que aparece antes da UF e não é cidade: país, modalidade, estado e parte de uma cidade
	notCity = set("", "brasil", "brazil", "br", "remoto", "remote", "hibrido", "hybrid", "presencial", "on site", "onsite", "escritorio", "sede",
		"matriz", "a combinar", "interior", "litoral", "centro", "acre", "alagoas", "amapa", "amazonas", "bahia", "ceara", "distrito federal",
		"espirito santo", "goias", "maranhao", "mato grosso", "mato grosso do sul", "minas gerais", "para", "paraiba", "parana", "pernambuco", "piaui",
		"rio grande do norte", "rio grande do sul", "rondonia", "roraima", "santa catarina", "sergipe", "tocantins")
	district = regexp.MustCompile(`^(?:vila|jardim|bairro|zona|parque)\b`)
)

// cityIn devolve a cidade que o local diz, como está escrita, ou vazio se ele não diz uma.
func cityIn(place string) string {
	if m := cityState.FindStringSubmatch(place); m != nil && !notCity[norm.TitleKey(m[1])] && !district.MatchString(norm.TitleKey(m[1])) {
		return m[1]
	}
	for _, part := range placeDivision.Split(place, -1) {
		for _, piece := range strings.Split(part, "-") {
			if knownCity[strings.TrimPrefix(norm.TitleKey(piece), "grande ")] {
				return strings.TrimSpace(piece)
			}
		}
	}
	return ""
}

// otherCity devolve a cidade do anúncio quando todos os locais dizem uma cidade e nenhum
// cita uma das escolhidas. Na dúvida, devolve vazio.
func otherCity(places, chosen []string) (city string) {
	all := " " + norm.TitleKey(strings.Join(places, " ; ")) + " "
	for _, c := range chosen {
		// "São Paulo - SP" digitado pelo usuário vale como "São Paulo"
		if m := cityState.FindStringSubmatch(c); m != nil {
			c = m[1]
		}
		if key := norm.TitleKey(c); key != "" && strings.Contains(all, " "+key+" ") {
			return ""
		}
	}
	for _, place := range places {
		found := cityIn(place)
		if found == "" {
			return ""
		}
		if city == "" {
			city = found
		}
	}
	return city
}

// tokens é um texto partido em palavras: key é o texto sem acento, em minúsculas, com um
// espaço entre elas. begin e end levam uma posição de key à do original.
type tokens struct {
	text, key  string
	begin, end map[int]int
}

var token = regexp.MustCompile(`[\pL\pM\pN]+`)

func tokenize(text string) tokens {
	t := tokens{text: text, begin: map[int]int{}, end: map[int]int{}}
	for _, at := range token.FindAllStringIndex(text, -1) {
		k := norm.TitleKey(strings.Map(func(r rune) rune {
			if unicode.Is(unicode.Mn, r) { // acento digitado separado da letra
				return -1
			}
			return r
		}, text[at[0]:at[1]]))
		if t.key != "" {
			t.key += " "
		}
		t.begin[len(t.key)] = at[0]
		t.key += k
		t.end[len(t.key)] = at[1]
	}
	return t
}

type match struct {
	option, word string // word é o trecho literal
	start, end   int
}

// find devolve, na ordem do texto, as opções que as palavras dizem. O que casa com ignored
// não conta.
func (t tokens) find(opts []option, ignored *regexp.Regexp) (out []match) {
	key := t.key
	if ignored != nil {
		key = ignored.ReplaceAllStringFunc(key, func(s string) string { return strings.Repeat("_", len(s)) })
	}
	for _, o := range opts {
		for _, at := range o.re.FindAllStringIndex(key, -1) {
			start, first := t.begin[at[0]]
			end, last := t.end[at[1]]
			if !first || !last { // \b é só ASCII: letra de outra escrita colada não separa palavra
				continue
			}
			out = append(out, match{o.name, t.text[start:end], start, end})
		}
	}
	slices.SortStableFunc(out, func(a, b match) int { return a.start - b.start })
	return out
}

var (
	brazil = regexp.MustCompile(`(?i)\b(?:bra[sz]il|latam|am[eé]rica latina|latin america|am[eé]rica do sul|south america|` +
		`s[aã]o paulo|rio de janeiro|belo horizonte|bras[ií]lia|curitiba|porto alegre|florian[oó]polis|recife|fortaleza|salvador|campinas|goi[aâ]nia|manaus)\b`)
	everywhere    = regexp.MustCompile(`(?i)\b(?:anywhere|worldwide|global|americas|qualquer lugar|mundo todo)\b`)
	countryCode   = regexp.MustCompile(`^[A-Z]{2}$`)
	placeDivision = regexp.MustCompile(`[,;|/()]|\s[-–—]\s`)
	foreign       = set("estados unidos", "united states", "united states of america", "usa", "us", "eua", "reino unido", "united kingdom", "uk", "inglaterra", "england",
		"irlanda", "ireland", "portugal", "espanha", "spain", "frança", "france", "alemanha", "germany", "itália", "italy", "holanda", "países baixos", "netherlands", "the netherlands",
		"bélgica", "belgium", "suíça", "switzerland", "áustria", "austria", "polônia", "poland", "suécia", "sweden", "noruega", "norway", "dinamarca", "denmark", "finlândia", "finland",
		"romênia", "romania", "ucrânia", "ukraine", "canadá", "canada", "méxico", "mexico", "argentina", "chile", "colômbia", "colombia", "uruguai", "uruguay", "peru",
		"índia", "india", "china", "japão", "japan", "singapura", "singapore", "austrália", "australia", "nova zelândia", "new zealand", "israel", "filipinas", "philippines",
		"emirados árabes unidos", "united arab emirates", "áfrica do sul", "south africa")
)

func set(names ...string) map[string]bool {
	m := map[string]bool{}
	for _, n := range names {
		m[n] = true
	}
	return m
}

// abroad devolve o país quando a vaga é claramente fora do Brasil: todo local tem de citar
// outro país, e nada no anúncio pode citar o Brasil ou a América Latina.
func abroad(p Posting) string {
	places := strings.Join(append([]string{p.Title, p.Country}, p.Locations...), "\n")
	if brazil.MatchString(places) || everywhere.MatchString(places) || brazil.MatchString(p.Text) {
		return ""
	}
	country, rest := strings.TrimSpace(p.Country), p.Locations
	if country != "" {
		if country == "BR" || !(countryCode.MatchString(country) || foreign[strings.ToLower(country)]) {
			return ""
		}
		rest = rest[min(1, len(rest)):] // o país da plataforma é o do primeiro local
	}
	for _, l := range rest {
		found := ""
		for _, part := range placeDivision.Split(l, -1) {
			if part = strings.TrimSpace(part); foreign[strings.ToLower(part)] {
				found = part
			}
		}
		if found == "" {
			return ""
		}
		if country == "" {
			country = found
		}
	}
	return country
}
