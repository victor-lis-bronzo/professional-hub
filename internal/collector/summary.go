package collector

import (
	"encoding/json"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/victor-lis-bronzo/professional-hub/internal/store"
)

// Limites do resumo (resumo-e-ordem-das-novas).
const (
	summaryMax   = 2000 // caracteres, somando os fatos e os itens
	summaryItems = 8    // por parte
	itemMax      = 400  // uma linha maior é partida em frases
	placeMax     = 300
)

// Summary é o resumo curto de uma vaga, só com palavras do anúncio. Split falso: o texto
// não tem partes reconhecíveis, e quem mostra usa o texto inteiro da vaga (description).
type Summary struct {
	Facts     Facts    `json:"facts"`
	Asks      []string `json:"asks"`      // o que a vaga pede
	Offers    []string `json:"offers"`    // o que a empresa oferece
	Missing   []string `json:"missing"`   // fatos que o anúncio não informa
	Split     bool     `json:"split"`     // separou as partes
	Shortened bool     `json:"shortened"` // algo ficou de fora do limite
}

// Summarize monta o resumo do anúncio com a ficha já extraída. Nada é reescrito.
func Summarize(p Posting, f Facts) Summary {
	s := Summary{Facts: f, Asks: []string{}, Offers: []string{}, Missing: []string{}}
	for _, m := range []struct {
		name string
		fact Fact
	}{
		{"modalidade", f.WorkMode}, {"contrato", f.Contract}, {"nivel", f.Level}, {"jornada", f.WeeklyHours},
		{"salario", f.Salary}, {"lugar", f.Location}, {"data", f.PublishedAt},
	} {
		if m.fact.Value == "" {
			s.Missing = append(s.Missing, m.name)
		}
	}
	// muitos locais: fica o começo, em locais inteiros quando der
	if place, cut := shorten(s.Facts.Location.Value, placeMax, ";"); cut {
		s.Facts.Location.Value, s.Shortened = place, true
	}

	asks, offers := parts(p.Text)
	s.Split = len(asks)+len(offers) > 0

	left := summaryMax
	for _, fact := range append([]Fact{s.Facts.WorkMode, s.Facts.Contract, s.Facts.Level, s.Facts.WeeklyHours,
		s.Facts.Salary, s.Facts.Location, s.Facts.PublishedAt}, s.Facts.Technologies...) {
		left -= utf8.RuneCountInString(fact.Value)
	}
	// um item de cada parte por vez, para as duas caberem
	full := [2]bool{}
	for i := 0; i < max(len(asks), len(offers)); i++ {
		for side, list := range []struct {
			from []string
			to   *[]string
		}{{asks, &s.Asks}, {offers, &s.Offers}} {
			if i >= len(list.from) {
				continue
			}
			item, cut := shorten(list.from[i], itemMax, " ")
			size := utf8.RuneCountInString(item)
			if full[side] || i >= summaryItems || size > left {
				full[side], s.Shortened = true, true
				continue
			}
			left -= size
			*list.to = append(*list.to, item)
			s.Shortened = s.Shortened || cut
		}
	}
	return s
}

// shorten corta value em limit caracteres, de preferência em um separador, e avisa.
func shorten(value string, limit int, sep string) (string, bool) {
	if utf8.RuneCountInString(value) <= limit {
		return value, false
	}
	head := string([]rune(value)[:limit-1])
	if i := strings.LastIndex(head, sep); i > 0 {
		head = head[:i]
	}
	return strings.TrimSpace(head) + "…", true
}

// Títulos das partes, comparados sem acento, em minúsculas e sem pontuação (tokenize).
var (
	asksTitle = regexp.MustCompile(`^(?:(?:pre )?requisitos(?: obrigatorios| tecnicos| e qualificacoes| da vaga)?|qualificacoes|` +
		`o que a vaga pede|o que (?:voce )?(?:precisa(?: ter)?|precisamos|esperamos|buscamos|procuramos)(?: (?:de|em) voce)?|` +
		`(?:job )?requirements|(?:minimum |required |basic )?qualifications|must have|who you are|` +
		`what (?:you need|you ll need|you bring|we re looking for|we are looking for))$`)
	offersTitle = regexp.MustCompile(`^(?:(?:nossos )?beneficios(?: e vantagens)?|vantagens|` +
		`o que (?:a empresa |a gente |nos )?(?:oferece|oferecemos)|(?:our )?benefits(?: and perks)?|perks(?: and benefits)?|` +
		`what we offer|what you ll get|what you get)$`)
	// outra parte do anúncio: o que vem depois não é pedido nem oferta
	otherTitle = regexp.MustCompile(`^(?:(?:suas |principais )?(?:responsabilidades(?: e atribuicoes)?|atribuicoes|atividades)|` +
		`o que voce (?:vai|ira) fazer|sobre (?:a |o )?(?:vaga|empresa|nos|time|voce)|about (?:us|the role|the company|you|the team)|` +
		`(?:requisitos )?(?:diferenciais|desejaveis|desejavel)|nice to have|preferred qualifications|responsibilities|` +
		`what you (?:ll |will )?(?:do|be doing)|(?:como e o )?processo seletivo|como e o processo|etapas(?: do processo)?|` +
		`informacoes adicionais|additional information|descricao(?: da vaga)?)$`)
	bullet = regexp.MustCompile(`^(?:(?:[-*•·▪◦‣–—]|\d{1,2}[.)])\s+|#+\s*)`)
	// marcador de item de lista; "#" é título, não item
	listItem = regexp.MustCompile(`^(?:[-*•·▪◦‣–—]|\d{1,2}[.)])\s+`)
	// palavras que apresentam um requisito ("Experiência com:") e as que o dizem desejável,
	// comparadas como os títulos
	requirementWord = regexp.MustCompile(`\b(?:experiencia|conhecimentos?|dominio|vivencia|familiaridade|proficiencia|nocoes|` +
		`experience|knowledge|familiarity|proficiency)\b`)
	optionalWord = regexp.MustCompile(`\b(?:desejave(?:l|is)|diferencia(?:l|is)|nice to have|preferred|plus)\b`)
	// o fim de uma frase, para partir uma linha longa
	sentenceEnd = regexp.MustCompile(`[.!?;]\s+`)
)

// titled diz de que parte é o título; nil, a linha não é um título conhecido.
func titled(line string) (kind *regexp.Regexp) {
	if utf8.RuneCountInString(line) > 60 {
		return nil
	}
	key := tokenize(line).key
	for _, re := range []*regexp.Regexp{asksTitle, offersTitle, otherTitle} {
		if re.MatchString(key) {
			return re
		}
	}
	return nil
}

// introduces diz se a linha terminada em ":" apresenta requisitos, e não outra parte.
func introduces(line string) bool {
	key := tokenize(line).key
	return requirementWord.MatchString(key) && !optionalWord.MatchString(key)
}

// parts separa as frases do anúncio que estão sob um título de pedido ou de oferta.
func parts(text string) (asks, offers []string) {
	var at *[]string
	add := func(line string) {
		line = strings.TrimSpace(bullet.ReplaceAllString(line, ""))
		if at == nil || line == "" {
			return
		}
		from := 0
		if utf8.RuneCountInString(line) > itemMax {
			for _, m := range sentenceEnd.FindAllStringIndex(line, -1) {
				if v := strings.TrimSpace(line[from:m[1]]); !slices.Contains(*at, v) {
					*at = append(*at, v)
				}
				from = m[1]
			}
		}
		if v := strings.TrimSpace(line[from:]); v != "" && !slices.Contains(*at, v) {
			*at = append(*at, v)
		}
	}
	section := func(kind *regexp.Regexp) {
		switch kind {
		case asksTitle:
			at = &asks
		case offersTitle:
			at = &offers
		default:
			at = nil
		}
	}
	for line := range strings.SplitSeq(text, "\n") {
		line = strings.TrimSpace(line)
		item := listItem.MatchString(line)
		line = strings.Trim(bullet.ReplaceAllString(line, ""), "* ")
		if kind := titled(line); kind != nil {
			section(kind)
			continue
		}
		// "Requisitos: Go e SQL" em uma linha só
		if head, rest, ok := strings.Cut(line, ":"); ok {
			if kind := titled(head); kind != nil {
				section(kind)
				add(rest)
				continue
			}
		}
		// um título que o hub não conhece também encerra a parte; um item de lista ou a
		// apresentação de um requisito, não (o texto de <li> chega sem o marcador)
		if strings.HasSuffix(line, ":") && utf8.RuneCountInString(line) <= 60 && !item && !introduces(line) {
			at = nil
			continue
		}
		add(line)
	}
	return asks, offers
}

// FillSummary monta o resumo da vaga lida antes de o hub guardá-lo.
func FillSummary(j *store.FoundJob) {
	if len(j.Summary) > 0 || len(j.Facts) == 0 {
		return
	}
	var f Facts
	_ = json.Unmarshal(j.Facts, &f) // ficha ilegível: nada informado
	j.Summary, _ = json.Marshal(Summarize(Posting{Title: j.Title, Text: j.Description}, f))
}
