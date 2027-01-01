package norm

import (
	"cmp"
	"regexp"
	"slices"
	"strings"
)

// Place é o lugar de uma vaga, para saber se dois anúncios são da mesma (BR-052).
type Place struct {
	stated  workMode // dita em campo, no local ou no título
	said    workMode // dita só no texto do anúncio: só serve de dúvida
	where   string   // cidades ou regiões, sem o país nem a UF
	states  string   // a UF de cada uma; vazia quando não dita
	loose   string   // UFs ditas sem cidade
	brazil  bool     // o local cita o Brasil
	abroad  bool     // o local cita outro país ou uma região
	noPlace bool     // o que há em where não diz cidade
	foreign string   // o país informado pela plataforma, quando não é o Brasil
}

// workMode é o conjunto das formas de trabalho informadas.
type workMode uint8

const (
	modeRemote workMode = 1 << iota
	modeHybrid
	modeOffice
)

var (
	remoteMode = regexp.MustCompile(`\b(?:remot[oa]|remote(?:ly)?|home ?office|teletrabalho)\b`)
	hybridMode = regexp.MustCompile(`\b(?:hibrid[oa]|hybrid)\b`)
	officeMode = regexp.MustCompile(`\b(?:presencial|on ?site|in ?office|in ?person)\b`)
	country    = regexp.MustCompile(`\b(?:brasil|brazil|br)\b`)
	stateOnly  = regexp.MustCompile(`(?:^| )(ac|al|ap|am|ba|ce|df|es|go|ma|mt|ms|mg|pa|pb|pr|pe|pi|rj|rn|rs|ro|rr|sc|sp|se|to)$`)
	// palavras que, sozinhas, não dizem cidade: "Modelo híbrido", "3x por semana", "A combinar"
	vagueWords = regexp.MustCompile(`\b(?:\d+x?|x|a|e|ou|and|or|de|da|do|em|in|por|per|modelo|modalidade|regime|formato|trabalho|work|` +
		`model|vaga|local|localidades?|location|locations|dias?|days?|vezes|semana|week|combinar|definir|multiple|several|various|varios|varias|todo|toda|o|qualquer|lugar|mundo|nao|informado|informada)\b`)
	// estados por extenso, sem São Paulo e Rio de Janeiro, que também são cidades
	stateName = regexp.MustCompile(`^(?:estado .*|acre|alagoas|amapa|amazonas|bahia|ceara|distrito federal|espirito santo|goias|maranhao|` +
		`mato grosso|mato grosso do sul|minas gerais|para|paraiba|parana|pernambuco|piaui|rio grande do norte|rio grande do sul|` +
		`rondonia|roraima|santa catarina|sergipe|tocantins)$`)
	abroadName = regexp.MustCompile(`\b(?:` + foldedAlternatives(append([]string{"latam", "america latina", "latin america",
		"america do sul", "south america", "americas", "europa", "europe", "emea", "apac", "anywhere", "worldwide", "global",
		// países que só separam aqui: a lista do corte "fora do Brasil" é a ForeignCountries
		"paraguai", "paraguay", "bolivia", "equador", "ecuador", "venezuela", "panama", "costa rica", "guatemala", "honduras",
		"nicaragua", "el salvador", "republica dominicana", "cuba", "porto rico", "puerto rico", "angola", "mocambique"},
		ForeignCountries...)) + `)\b`)
)

// ForeignCountries são os nomes de outros países que o hub reconhece, em minúsculas.
var ForeignCountries = []string{"estados unidos", "united states", "united states of america", "usa", "us", "eua", "reino unido",
	"united kingdom", "uk", "inglaterra", "england", "irlanda", "ireland", "portugal", "espanha", "spain", "frança", "france", "alemanha",
	"germany", "itália", "italy", "holanda", "países baixos", "netherlands", "the netherlands", "bélgica", "belgium", "suíça",
	"switzerland", "áustria", "austria", "polônia", "poland", "suécia", "sweden", "noruega", "norway", "dinamarca", "denmark",
	"finlândia", "finland", "romênia", "romania", "ucrânia", "ukraine", "canadá", "canada", "méxico", "mexico", "argentina", "chile",
	"colômbia", "colombia", "uruguai", "uruguay", "peru", "índia", "india", "china", "japão", "japan", "singapura", "singapore",
	"austrália", "australia", "nova zelândia", "new zealand", "israel", "filipinas", "philippines", "emirados árabes unidos",
	"united arab emirates", "áfrica do sul", "south africa"}

func foldedAlternatives(names []string) string {
	out := make([]string, len(names))
	for i, n := range names {
		out[i] = fold(n)
	}
	// o nome mais longo primeiro
	slices.SortStableFunc(out, func(a, b string) int { return len(b) - len(a) })
	return strings.Join(out, "|")
}

func modesIn(s string) (m workMode) {
	for bit, re := range map[workMode]*regexp.Regexp{modeRemote: remoteMode, modeHybrid: hybridMode, modeOffice: officeMode} {
		if re.MatchString(s) {
			m |= bit
		}
	}
	return m
}

// PlaceOf lê o local do anúncio e a forma de trabalho, quando informados.
func PlaceOf(location, mode string) Place {
	var p Place
	var cities []city
	var loose []string
	all := fold(mode)
	for _, part := range strings.Split(location, ";") {
		part = fold(part)
		all += " " + part
		p.brazil = p.brazil || country.MatchString(part)
		p.abroad = p.abroad || abroadName.MatchString(part)
		for _, re := range []*regexp.Regexp{remoteMode, hybridMode, officeMode, country} {
			part = re.ReplaceAllString(part, " ")
		}
		part = Text(part)
		var ufs []string
		for m := stateOnly.FindStringSubmatch(part); m != nil; m = stateOnly.FindStringSubmatch(part) {
			part, ufs = Text(strings.TrimSuffix(part, m[1])), append(ufs, m[1])
		}
		// só a UF não diz a cidade, mas separa de outra UF
		switch {
		case part == "":
			loose = append(loose, ufs...)
		case len(ufs) == 0:
			cities = append(cities, city{name: part})
		default:
			cities = append(cities, city{part, ufs[0]})
			loose = append(loose, ufs[1:]...)
		}
	}
	p.stated = modesIn(all)
	slices.SortFunc(cities, func(a, b city) int { return cmp.Or(cmp.Compare(a.name, b.name), cmp.Compare(a.uf, b.uf)) })
	var where, states []string
	p.noPlace = true
	for _, c := range slices.Compact(cities) {
		where, states = append(where, c.name), append(states, c.uf)
		// sem acento, "França" é a cidade de Franca: com a UF, é a cidade
		rest := Text(vagueWords.ReplaceAllString(abroadName.ReplaceAllString(c.name, " "), " "))
		if c.name == "franca" && c.uf != "" || rest != "" && !stateName.MatchString(c.name) {
			p.noPlace = false
		}
	}
	p.where, p.states = strings.Join(where, ";"), strings.Join(states, ";")
	slices.Sort(loose)
	p.loose = strings.Join(slices.Compact(loose), ";")
	return p
}

// Said junta a forma de trabalho dita só no texto do anúncio. Ela nunca serve para afirmar
// que duas vagas são a mesma, só para separar das que dizem outra.
func (p Place) Said(mode string) Place {
	p.said = modesIn(fold(mode))
	return p
}

// From junta o país que a plataforma informa à parte do local. O Brasil é o mesmo que nada
// dito; outro país separa de quem não o diz igual.
func (p Place) From(name string) Place {
	p.foreign = Text(country.ReplaceAllString(fold(name), " "))
	return p
}

type city struct{ name, uf string }

// sameStates aceita a UF que um dos dois não diz; UFs diferentes são cidades diferentes.
func sameStates(a, b string) bool {
	x, y := strings.Split(a, ";"), strings.Split(b, ";")
	for i := range min(len(x), len(y)) {
		if x[i] != "" && y[i] != "" && x[i] != y[i] {
			return false
		}
	}
	return true
}

// SamePlace só afirma o que dá para saber: sem cidade, só duas vagas apenas remotas são do
// mesmo lugar.
// Remota e não remota, formas de trabalho diferentes (mesmo que ditas só no texto), UFs
// diferentes, o país da plataforma e o Brasil citado em um só ao lado de outro país separam.
func SamePlace(a, b Place) bool {
	remote := a.stated&modeRemote != 0
	x, y := a.stated|a.said, b.stated|b.said
	switch {
	case a.foreign != b.foreign, remote != (b.stated&modeRemote != 0), x != 0 && y != 0 && x != y:
		return false
	case a.where != b.where || !sameStates(a.states, b.states) || a.loose != "" && b.loose != "" && a.loose != b.loose:
		return false
	case a.abroad && a.brazil != b.brazil:
		return false
	case remote && x|y == modeRemote: // remota que também é híbrida ou presencial pede a cidade
		return true
	}
	return a.where != "" && !a.noPlace
}

// SameTitleKey é a chave do título para dizer que duas vagas são a mesma: como TitleKey, mas
// sem confundir "C++" com "C#".
func SameTitleKey(title string) string {
	return TitleKey(strings.NewReplacer("+", " plus ", "#", " sharp ").Replace(title))
}
