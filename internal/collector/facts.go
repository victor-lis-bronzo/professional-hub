package collector

import (
	"cmp"
	"regexp"
	"slices"
	"strings"
)

// Origens de um fato: campo da plataforma, título ou texto do anúncio.
const (
	OriginField = "campo"
	OriginTitle = "titulo"
	OriginText  = "texto"
)

// Fact é um fato do anúncio. O valor é sempre um trecho literal da origem, no idioma e na
// grafia de lá: nada é traduzido nem deduzido. Vazio = não informado ou contraditório.
type Fact struct {
	Value  string `json:"value"`
	Origin string `json:"origin"`
}

// Facts é a ficha do anúncio.
type Facts struct {
	WorkMode     Fact   `json:"work_mode,omitzero"`
	Contract     Fact   `json:"contract,omitzero"`
	Level        Fact   `json:"level,omitzero"`
	WeeklyHours  Fact   `json:"weekly_hours,omitzero"`
	Location     Fact   `json:"location,omitzero"` // vários locais vêm separados por "; "
	Salary       Fact   `json:"salary,omitzero"`
	PublishedAt  Fact   `json:"published_at,omitzero"`
	Technologies []Fact `json:"technologies,omitempty"`
}

// ExtractFacts monta a ficha. Para cada fato, a primeira origem que o informa decide, na
// ordem campo, título e texto; se ela se contradiz, o fato fica vazio.
func ExtractFacts(p Posting) Facts {
	f := Facts{
		WorkMode: first(workModeReadings(p)...),
		Contract: first(contractReadings(p)...),
		Level: first(
			level.read(OriginTitle, levelTitle(p.Title), level.anywhere),
			level.read(OriginText, p.Text, levelInText)),
		WeeklyHours: first(
			single(OriginTitle, p.Title, weeklyHours, onlyDigits),
			single(OriginText, p.Text, weeklyHours, onlyDigits)),
		Location: first(
			field(strings.Join(p.Locations, "; ")),
			field(p.Country),
			single(OriginText, p.Text, labelledPlace, strings.ToLower)),
		Salary: first(
			field(p.Salary),
			single(OriginTitle, p.Title, labelledSalary, strings.ToLower),
			single(OriginText, p.Text, labelledSalary, strings.ToLower)),
		PublishedAt: first(field(p.PublishedAt)),
	}
	// "Local de trabalho: Remoto" é modalidade, não lugar
	if f.Location.Origin == OriginText && workMode.only.MatchString(f.Location.Value) {
		f.Location = Fact{}
	}
	f.Technologies = technologies(p)
	return f
}

func workModeReadings(p Posting) []reading {
	return []reading{
		workMode.read(OriginField, p.WorkMode, workMode.anywhere),
		workMode.read(OriginField, strings.Join(p.Locations, "\n"), workMode.anywhere),
		workMode.read(OriginTitle, p.Title, modeInTitle),
		workMode.read(OriginText, p.Text, modeInText),
	}
}

// "FullTime" e "Part-time" não estão no vocabulário: não dizem se é CLT ou PJ
func contractReadings(p Posting) []reading {
	return []reading{
		contract.read(OriginField, p.Contract, contract.anywhere),
		contract.read(OriginTitle, p.Title, contractInTitle),
		contract.read(OriginText, p.Text, contractInText),
	}
}

// reading é o que uma origem diz sobre um fato. spoke com value vazio, ou com mais de uma
// classe, é contradição na ficha. O corte olha as classes: "CLT ou PJ" são duas opções.
type reading struct {
	Fact
	spoke   bool
	classes map[string]bool
}

// speaker é a primeira origem que informa o fato.
func speaker(readings []reading) reading {
	for _, r := range readings {
		if r.spoke {
			return r
		}
	}
	return reading{}
}

func first(readings ...reading) Fact {
	if r := speaker(readings); r.Value != "" && len(r.classes) <= 1 {
		return r.Fact
	}
	return Fact{}
}

func field(value string) reading {
	value = strings.TrimSpace(value)
	return reading{Fact: Fact{value, OriginField}, spoke: value != ""}
}

// single lê o grupo 1 de res. Dois achados com chaves diferentes são uma contradição.
func single(origin, text string, res []*regexp.Regexp, key func(string) string) reading {
	out := reading{Fact: Fact{Origin: origin}}
	for _, re := range res {
		for _, m := range re.FindAllStringSubmatch(text, -1) {
			v := strings.TrimSpace(m[1])
			if out.spoke && key(v) != key(out.Value) {
				return reading{spoke: true}
			}
			if !out.spoke {
				out.Value, out.spoke = v, true
			}
		}
	}
	return out
}

func onlyDigits(s string) string { return strings.Join(digits.FindAllString(s, -1), "-") }

// class é um valor possível de um fato e as palavras que o dizem.
type class struct{ name, words string }

type vocabulary struct {
	classes  []class
	res      []*regexp.Regexp // uma por classe, a palavra inteira
	word     string           // qualquer palavra do vocabulário, sem grupo
	anywhere []*regexp.Regexp // a palavra solta já basta (campos da plataforma)
	only     *regexp.Regexp
	after    *regexp.Regexp // alternativa logo depois: "remoto ou híbrido", "CLT/PJ"
	before   *regexp.Regexp
	// rival, dito na mesma frase, desmente as outras classes: "presencial em Recife e remoto
	// para as demais cidades".
	rival *regexp.Regexp
}

const either = `(?:\s*/\s*|\s+(?:ou|or|e|and|a|to)\s+)`

func newVocabulary(classes ...class) *vocabulary {
	v := &vocabulary{classes: classes}
	var all []string
	for _, c := range classes {
		v.res = append(v.res, regexp.MustCompile(`(?i)^(?:`+c.words+`)$`))
		all = append(all, c.words)
	}
	v.word = `\b(?:` + strings.Join(all, "|") + `)\b`
	v.anywhere = v.in(`(@)`)
	v.only = regexp.MustCompile(`(?i)^` + v.word + `$`)
	v.after = regexp.MustCompile(`(?i)^(?:\s*\([^)\n]*\))?` + either + `(` + v.word + `)`)
	v.before = regexp.MustCompile(`(?i)(` + v.word + `)` + either + `$`)
	return v
}

func (v *vocabulary) withRival(words string) *vocabulary {
	v.rival = regexp.MustCompile(`(?i)\b` + words + `\b`)
	return v
}

// in compila os contextos em que uma palavra do vocabulário (@) vale como afirmação.
func (v *vocabulary) in(contexts ...string) (out []*regexp.Regexp) {
	for _, c := range contexts {
		out = append(out, regexp.MustCompile(`(?im)`+strings.ReplaceAll(c, "@", v.word)))
	}
	return
}

// WorkModeClass diz a modalidade de um valor da ficha: remoto, hibrido, presencial ou vazio.
func WorkModeClass(value string) string { return workMode.classOf(value) }

func (v *vocabulary) classOf(word string) string {
	for i, re := range v.res {
		if re.MatchString(word) {
			return v.classes[i].name
		}
	}
	return ""
}

// unsaid acha, na mesma oração, o que tira da palavra o valor de afirmação.
var unsaid = regexp.MustCompile(`(?i)(?:^|\s)(?:n[aã]o|nem|sem|nunca|not|without|never|isn't|possibilidade|possibility|eventual(?:mente)?|occasional(?:ly)?|opcional|optional|legisla[cç][aã]o|consolida[cç][aã]o)\s[^.;,:!?\n(|]*$`)

// "no" só nega antes de uma palavra em inglês: em português é "em o".
var (
	endsInNo = regexp.MustCompile(`(?i)(?:^|\s)no\s+$`)
	english  = regexp.MustCompile(`(?i)^(?:remote|hybrid|on[ -]?site|contract|intern|temporary|freelance)`)
)

func negated(text string, at int) bool {
	head := tail(text[:at])
	return unsaid.MatchString(head) || endsInNo.MatchString(head) && english.MatchString(text[at:])
}

// denied é a negação que vem depois: "contrato PJ não é aceito".
var denied = regexp.MustCompile(`(?i)^\s+(?:n[aã]o\s+(?:é|será|precisa|há|se)\s|is\s+not\s|isn't\s)`)

// tail corta o fim de s para uma busca curta.
func tail(s string) string { return s[max(0, len(s)-80):] }

// read procura as palavras do vocabulário nos contextos aceitos. Duas classes diferentes
// são uma contradição; o valor é a primeira menção, como está escrita.
func (v *vocabulary) read(origin, text string, contexts []*regexp.Regexp) reading {
	value, at, classes := "", -1, map[string]bool{}
	for _, re := range contexts {
		for off := 0; off < len(text); {
			m := re.FindStringSubmatchIndex(text[off:])
			if m == nil {
				break
			}
			match, start, end := off+m[0], off+m[2], off+m[3]
			off = end // e não o fim do trecho: o separador pode servir à próxima palavra
			if negated(text, match) || denied.MatchString(text[end:]) {
				continue
			}
			classes[v.classOf(text[start:end])] = true
			if a := v.after.FindStringSubmatch(text[end:min(len(text), end+80)]); a != nil {
				classes[v.classOf(a[1])] = true
			}
			if b := v.before.FindStringSubmatch(tail(text[:start])); b != nil {
				classes[v.classOf(b[1])] = true
			}
			if v.rival != nil && origin == OriginText && v.rivalNear(text, start, end) {
				classes[v.classes[0].name] = true
			}
			if at < 0 || start < at {
				value, at = text[start:end], start
			}
		}
	}
	return reading{Fact: Fact{value, origin}, spoke: at >= 0, classes: classes}
}

// rivalWindow é o máximo da frase lido de cada lado da palavra.
const rivalWindow = 500

// rivalNear procura a primeira classe na frase que contém text[start:end]. Sem o limite, um
// texto sem pontuação seria relido a cada menção.
func (v *vocabulary) rivalNear(text string, start, end int) bool {
	low, high := max(0, start-rivalWindow), min(len(text), end+rivalWindow)
	from := low + strings.LastIndexAny(text[low:start], ".;!?\n") + 1
	to := high
	if i := strings.IndexAny(text[end:high], ".;!?\n"); i >= 0 {
		to = end + i
	}
	sentence := text[from:to]
	for _, m := range v.rival.FindAllStringIndex(sentence, -1) {
		if !negated(sentence, m[0]) {
			return true
		}
	}
	return false
}

// Trecho separado do resto: "Dev Júnior | Remoto", "Dev (PJ)". No texto a vírgula não conta,
// porque separa itens de lista.
const (
	inTitle = `(?:^|[|()\[\],•·–—]|\s-\s)\s*(?:100%\s+)?(@)(?:\s+(?:no |in )?bra[sz]il)?(?:\s*(?:$|[|()\[\],•·–—]|\s-\s)|` + either + `@)`
	inText  = `(?:^|[|•·])[\s*•-]*(?:100%\s+)?(@)(?:\s*\.?\s*(?:$|[|•·]|\s[-–—]\s)|` + either + `@)`
)

const (
	modeRemote  = "remoto"
	remoteWords = `(?:remot(?:o|a|ely|e)|home[ -]?office|teletrabalho)`
	contractPJ  = "pj"
	levelHigh   = "acima"
)

var (
	workMode = newVocabulary(
		class{modeRemote, remoteWords},
		class{"hibrido", `h[ií]brid[oa]|hybrid`},
		class{"presencial", `presencial|on[ -]?site|in[ -]office|in[ -]person`}).withRival(remoteWords)
	modeInTitle = workMode.in(inTitle, `\b(?:j[uú]nior|jr|plen[oa]|s[eê]nior|est[aá]gio)\.?\s+(@)`)
	modeInText  = workMode.in(inText,
		`\b(?:modelo|modalidade|regime|formato|trabalho|atua[cç][aã]o|vaga|posi[cç][aã]o|contrata[cç][aã]o|local|location|role|position|job|workplace(?: type)?|work (?:model|mode|type|arrangement))(?:\s+(?:de trabalho|de atua[cç][aã]o|é|será|em|is|totalmente|fully|100%))*\s*[:*–—-]*\s+(@)`,
		`\b(?:trabalhar|work)\s+(`+remoteWords+`)\b`, // "work in person twice a year" é só um encontro
		`\b(?:fully|totalmente|100%)\s+(@)`,
		`(@)\s+(?:role|position|job|opportunity|work(?:place)?\s+(?:model|mode|schedule|arrangement|environment))\b`)

	contract = newVocabulary(
		class{"clt", `clt`},
		class{contractPJ, `pj|pessoa jur[ií]dica`},
		class{"estagio", `est[aá]gio|intern(?:ship)?`},
		class{"temporario", `tempor[aá]ri[oa]|temporary`},
		class{"autonomo", `freelancer?|contract(?:or)?`})
	contractInTitle = contract.in(inTitle, `\b(clt)\b`)
	contractInText  = contract.in(inText, `\b(clt)\b`,
		`\b(?:contrato|contrata[cç][aã]o|regime|v[ií]nculo|vaga|modalidade|modelo)(?:\s+(?:de|contrata[cç][aã]o|trabalho|contrato|regime|é|como|via|no|em))*\s*[:*–—-]*\s+(@)`,
		`(@)\s+(?:role|position|basis)\b`)

	// Os níveis altos são uma classe só, para que "Senior Staff" não pareça contradição; o
	// corte os separa (filter.go).
	level = newVocabulary(
		class{levelHigh, `s[eê]nior|sr|staff|lead|principal|especialista`},
		class{"pleno", `plen[oa]|pl|mid(?:[ -]?level)?`},
		class{"junior", `j[uú]nior|jr|entry[ -]level`},
		class{"estagio", `est[aá]gio|estagi[aá]ri[oa]|intern(?:ship)?|trainee`})
	levelInText = level.in(inText,
		`\b(?:n[ií]vel|senioridade|vaga|posi[cç][aã]o|level|seniority)(?:\s+(?:de senioridade|da vaga|para|é|is))*\s*[:*–—-]*\s+(@)`,
		`(@)\s+(?:role|position)\b`)
	// falam de vendas e de banco de dados, não de nível
	notLevel = regexp.MustCompile(`(?i)\blead gen(?:eration)?\b|\bpl[ /-]?(?:pg)?sql\b`)

	digits      = regexp.MustCompile(`\d+`)
	weeklyHours = []*regexp.Regexp{
		regexp.MustCompile(`(?i)\b((?:\d{1,2}\s*(?:h|horas)?\s*(?:a|-|–|to|ou|or)\s*)?\d{1,2}\s*-?\s*(?:horas?|hours?|hrs?|hs?)\s*(?:de trabalho\s+)?(?:/|por\s|per\s|a\s)?\s*(?:semana(?:l|is)?|week(?:ly)?))\b`),
		regexp.MustCompile(`(?i)\b(?:jornada|carga hor[aá]ria)\s+semanal\s*(?:de|é de|:)?\s*(\d{1,2}\s*(?:horas?|hs?))\b`),
	}
	labelledPlace  = []*regexp.Regexp{regexp.MustCompile(`(?im)^[\s*•-]*(?:local(?: de trabalho)?|localiza[cç][aã]o|location)\s*:\s*(\S.{0,79})$`)}
	labelledSalary = []*regexp.Regexp{regexp.MustCompile(`(?i)\b(?:sal[aá]rio|salary|remunera[cç][aã]o|faixa salarial|pay range)(?:\s+(?:range|base|mensal|bruto|fixo|de|é|is|entre|between))*\s*:?\s*(` +
		money + `(?:\s*(?:a|-|–|to|e|and|até)\s*` + maybeMoney + `)?(?:\s*(?:por|per|/|ao)\s*(?:m[eê]s|ano|hora|month|year|hour))?)`)}
)

const (
	currency   = `(?:R\$|US\$|\$|€|£|BRL|USD|EUR)`
	amount     = `\d+(?:[.,]\d+)*(?:k\b|\s*mil\b)?`
	money      = currency + `\s?` + amount
	maybeMoney = currency + `?\s?` + amount
)

// levelTitle tira do título o que parece nível e não é.
func levelTitle(title string) string { return notLevel.ReplaceAllString(title, " ") }

// tech é um nome que só pode ser a tecnologia. Os vizinhos separam Java de JavaScript e
// SQL de PostgreSQL.
func tech(names string) *regexp.Regexp {
	return regexp.MustCompile(`(?:^|[^\pL\pN_])(` + names + `)(?:$|[^\pL\pN_+#])`)
}

// word é um nome que também é palavra comum em inglês: exige o jeito de um item de lista
// ("Go, SQL", "Go e SQL") ou de um cargo ("Go Developer").
func word(names string) *regexp.Regexp {
	return regexp.MustCompile(`(?m)(?:^|[^\pL\pN_-])(` + names + `)(?:\s*(?:$|[,;.)/&|(])|\s+[-–—]\s|\s+\d|\s+(?:e|ou|and|or)\s+[\p{Lu}.]|\s+(?i:j[uú]nior|plen[oa]|s[eê]nior|developer|engineer|backend)\b)`)
}

// known é a lista fixa de tecnologias.
var known = []*regexp.Regexp{
	tech(`(?i:javascript)`), tech(`(?i:typescript)`), tech(`(?i:node\.?js)`), tech(`React(?:\.?(?:js|JS))?|(?i:react\.?js)`), tech(`(?i:react native)`),
	tech(`(?i:next\.?js)`), tech(`(?i:nest\.?js)`), tech(`(?i:express\.?js)`), tech(`(?i:vue(?:\.?js)?)`), tech(`(?i:angular(?:\.?js)?)`), tech(`(?i:svelte)`),
	tech(`(?i:html5?)`), tech(`(?i:css3?)`), tech(`(?i:tailwind(?: ?css)?)`), tech(`(?i:graphql)`),
	tech(`(?i:java)`), tech(`(?i:kotlin)`), tech(`(?i:spring boot)`), tech(`(?i:python)`), tech(`(?i:django)`), tech(`(?i:fastapi)`), word(`Flask`),
	tech(`(?i:php)`), tech(`(?i:laravel)`), word(`Ruby`), tech(`(?i:ruby on rails)`), tech(`(?i:c#)`), tech(`(?i:c\+\+)`), tech(`\.NET|\.Net`),
	regexp.MustCompile(word(`Go`).String() + `|(?:^|[^\pL\pN_])((?i:golang))(?:$|[^\pL\pN_])`),
	word(`Rust`), word(`Swift`), tech(`(?i:elixir)`), tech(`(?i:flutter)`), word(`Scala`),
	tech(`(?i:sql)`), tech(`(?i:postgres(?:ql)?)`), tech(`(?i:mysql)`), tech(`(?i:mongodb)`), tech(`(?i:redis)`), tech(`(?i:sqlite)`), tech(`(?i:elasticsearch)`),
	tech(`(?i:kafka)`), tech(`(?i:rabbitmq)`), tech(`(?i:docker)`), tech(`(?i:kubernetes)`), tech(`(?i:terraform)`), tech(`AWS`), tech(`(?i:azure)`), tech(`GCP|(?i:google cloud)`),
	tech(`(?i:linux)`), tech(`(?i:git)`),
}

// technologies junta as do título e as do texto, sem repetir. Aqui não há contradição: uma
// vaga pede várias.
func technologies(p Posting) (out []Fact) {
	seen := make([]bool, len(known))
	for _, src := range []struct{ origin, text string }{{OriginTitle, p.Title}, {OriginText, p.Text}} {
		type hit struct{ start, end int }
		var hits []hit
		for i, re := range known {
			if seen[i] {
				continue
			}
			m := re.FindStringSubmatchIndex(src.text)
			if m == nil {
				continue
			}
			seen[i] = true
			for g := 2; g < len(m); g += 2 { // Go tem dois jeitos de casar
				if m[g] >= 0 {
					hits = append(hits, hit{m[g], m[g+1]})
				}
			}
		}
		slices.SortFunc(hits, func(a, b hit) int { return cmp.Compare(a.start, b.start) })
		for _, h := range hits {
			out = append(out, Fact{src.text[h.start:h.end], src.origin})
		}
	}
	return
}
