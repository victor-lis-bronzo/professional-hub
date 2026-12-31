package collector

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

// Conditions são as condições dos critérios em uso que o anúncio pode contrariar.
type Conditions struct {
	Remote bool // só serve home office
	CLT    bool
}

// ConditionsFrom lê os params dos critérios obrigatórios em uso (store.Criteria.Params) e
// junta todos: basta um pedir (BR-022). O que não dá para ler não vira condição.
func ConditionsFrom(params ...json.RawMessage) (c Conditions) {
	for _, raw := range params {
		var m map[string]any
		if json.Unmarshal(raw, &m) != nil {
			continue
		}
		remote, _ := m["remoto"].(bool)
		contract, _ := m["contrato"].(string)
		c.Remote = c.Remote || remote
		c.CLT = c.CLT || strings.EqualFold(strings.TrimSpace(contract), "CLT")
	}
	return
}

// Filter diz por que a vaga não serve, em uma frase para o usuário. Vazio: ela passa. Só
// barra o que o anúncio afirma; fato vazio nunca barra.
func Filter(p Posting, f Facts, c Conditions) string {
	var why []string
	if f.Level.Origin == OriginTitle && level.classOf(f.Level.Value) == levelHigh {
		why = append(why, fmt.Sprintf("O título pede nível %q", f.Level.Value))
	}
	if c.Remote && f.WorkMode.Value != "" && workMode.classOf(f.WorkMode.Value) != modeRemote {
		why = append(why, fmt.Sprintf("O critério pede remoto; o anúncio diz %q", f.WorkMode.Value))
	}
	if c.CLT && contract.classOf(f.Contract.Value) == contractPJ {
		why = append(why, fmt.Sprintf("O critério pede CLT; o anúncio diz %q", f.Contract.Value))
	}
	if country := abroad(p); country != "" {
		why = append(why, fmt.Sprintf("A vaga é fora do Brasil: %q", country))
	}
	return strings.Join(why, ". ")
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
