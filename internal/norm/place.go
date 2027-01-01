package norm

import (
	"cmp"
	"regexp"
	"slices"
	"strings"
)

// Place é o lugar de uma vaga, para saber se dois anúncios são da mesma (BR-052).
type Place struct {
	remote bool
	onSite string // "hibrido", "presencial" ou os dois; vazio: não se sabe
	where  string // cidades ou regiões, sem o país nem a UF
	states string // a UF de cada uma; vazia quando não dita
}

var (
	remoteMode = regexp.MustCompile(`\b(?:remot[oa]|remote(?:ly)?|home ?office|teletrabalho)\b`)
	hybridMode = regexp.MustCompile(`\b(?:hibrid[oa]|hybrid)\b`)
	officeMode = regexp.MustCompile(`\b(?:presencial|on ?site|in ?office|in ?person)\b`)
	country    = regexp.MustCompile(`\b(?:brasil|brazil|br)\b`)
	stateOnly  = regexp.MustCompile(`(?:^| )(ac|al|ap|am|ba|ce|df|es|go|ma|mt|ms|mg|pa|pb|pr|pe|pi|rj|rn|rs|ro|rr|sc|sp|se|to)$`)
)

// PlaceOf lê o local do anúncio e a forma de trabalho, quando informados.
func PlaceOf(location, mode string) Place {
	var p Place
	var cities []city
	all := fold(mode)
	for _, part := range strings.Split(location, ";") {
		part = fold(part)
		all += " " + part
		for _, re := range []*regexp.Regexp{remoteMode, hybridMode, officeMode, country} {
			part = re.ReplaceAllString(part, " ")
		}
		part = Text(part)
		uf := ""
		if m := stateOnly.FindStringSubmatch(part); m != nil {
			part, uf = Text(strings.TrimSuffix(part, m[1])), m[1]
		}
		// só a UF não diz a cidade
		if part != "" {
			cities = append(cities, city{part, uf})
		}
	}
	p.remote = remoteMode.MatchString(all)
	if hybridMode.MatchString(all) {
		p.onSite = "hibrido"
	}
	if officeMode.MatchString(all) {
		p.onSite += " presencial"
	}
	slices.SortFunc(cities, func(a, b city) int { return cmp.Or(cmp.Compare(a.name, b.name), cmp.Compare(a.uf, b.uf)) })
	var where, states []string
	for _, c := range slices.Compact(cities) {
		where, states = append(where, c.name), append(states, c.uf)
	}
	p.where, p.states = strings.Join(where, ";"), strings.Join(states, ";")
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

// SamePlace só afirma o que dá para saber: sem cidade, só duas remotas são do mesmo lugar;
// remota e não remota, ou híbrida e presencial, são vagas diferentes.
func SamePlace(a, b Place) bool {
	if a.remote != b.remote || a.where != b.where || !sameStates(a.states, b.states) || a.onSite != "" && b.onSite != "" && a.onSite != b.onSite {
		return false
	}
	return a.where != "" || a.remote && a.onSite == "" && b.onSite == ""
}

// SameTitleKey é a chave do título para dizer que duas vagas são a mesma: como TitleKey, mas
// sem confundir "C++" com "C#".
func SameTitleKey(title string) string {
	return TitleKey(strings.NewReplacer("+", " plus ", "#", " sharp ").Replace(title))
}
