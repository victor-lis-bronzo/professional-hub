package store

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/victor-lis-bronzo/professional-hub/internal/cv"
	"github.com/victor-lis-bronzo/professional-hub/internal/norm"
)

// Revisão de ATS (BR-029 a BR-031). O hub deriva a situação de cada critério do
// que foi achado: quem revisa nunca declara que "passou" um item com problema.

// Situações de um critério.
const (
	CritPass     = "passou"
	CritFix      = "corrigir"
	CritGap      = "lacuna"
	CritAccepted = "lacuna_aceita"
	CritWaiting  = "aguardando"
)

// Estados da revisão.
const (
	ReviewNone     = "sem_revisao" // falta o agente
	ReviewOutdated = "desatualizada"
	ReviewNoFile   = "falta_arquivo" // falta conferir o PDF
	ReviewFix      = "corrigir"
	ReviewGaps     = "lacunas"
	ReviewReady    = "apto"
)

// Critérios com lacuna, isto é, os que o usuário pode aceitar.
const (
	CritKeywords = "palavras_chave"
	CritKnockout = "exigencias"
)

// ErrNotApproved recusa o envio de um currículo sem revisão aprovada (BR-029).
var ErrNotApproved = errors.New("a revisão do currículo não está aprovada")

func notApproved(v *Review) error {
	why := "falta a revisão"
	if v != nil {
		why = map[string]string{
			ReviewNone:     "falta a revisão do Claude (revisar_curriculo_ats)",
			ReviewOutdated: "o currículo mudou depois da revisão; revise a versão atual",
			ReviewNoFile:   "falta conferir o PDF (ver_pdf_curriculo, ou o usuário abre a candidatura no hub)",
			ReviewFix:      fmt.Sprintf("há %d ponto(s) para corrigir", v.Fixes),
			ReviewGaps:     fmt.Sprintf("há %d ponto(s) em \"O que falta\" para o usuário aceitar na tela do hub", v.Gaps),
		}[v.State]
	}
	if v != nil && v.State == ReviewFix {
		var terms []string
		for _, c := range v.Criteria {
			if c.Status == CritFix && len(c.Fixes) == 0 {
				terms = append(terms, norm.Text(c.Detail))
			}
			for _, f := range c.Fixes {
				terms = append(terms, norm.Text(f.Term))
			}
		}
		if len(terms) > 0 {
			why += " (" + strings.Join(terms, "; ") + ")"
		}
	}
	return fmt.Errorf("%w: %s. Se o usuário já enviou mesmo assim, ele registra isso na tela do hub", ErrNotApproved, why)
}

// Finding é um termo ou ponto achado na revisão.
type Finding struct {
	Term     string `json:"term" jsonschema:"o termo, exigência ou afirmação"`
	Detail   string `json:"detail" jsonschema:"em correção: o que no perfil comprova ou o que consertar; em lacuna: a justificativa"`
	Accepted bool   `json:"accepted,omitempty" jsonschema:"não envie: só o usuário aceita lacuna"`
	Choice   string `json:"choice,omitempty" jsonschema:"não envie: só o usuário escolhe"`
}

// AgentReview é o que o agente achou ao comparar o currículo com a vaga e o perfil.
type AgentReview struct {
	Language struct {
		OK     bool   `json:"ok" jsonschema:"o currículo está no idioma que o anúncio pede"`
		Detail string `json:"detail" jsonschema:"qual idioma o anúncio pede e qual o currículo usa"`
	} `json:"language"`
	Keywords struct {
		Present []string  `json:"present" jsonschema:"termos do anúncio que já estão no currículo, curtos e escritos como no anúncio: a nota procura cada um no PDF"`
		Missing []Finding `json:"missing" jsonschema:"termos que o perfil comprova e o currículo não mostra: deveriam estar (correção)"`
		Could   []Finding `json:"could,omitempty" jsonschema:"termos que o usuário estuda ou conhece só em parte: poderiam estar, no nível real. Não bloqueia; o usuário escolhe"`
		Gaps    []Finding `json:"gaps" jsonschema:"termos que o usuário não tem (lacuna)"`
	} `json:"keywords"`
	Knockout struct {
		Detail   string    `json:"detail" jsonschema:"resumo de local, contrato, idioma, tempo de experiência e formação"`
		Problems []Finding `json:"problems" jsonschema:"o que o currículo atende mas não mostra direito (correção)"`
		Gaps     []Finding `json:"gaps" jsonschema:"exigências que o usuário não atende (lacuna)"`
	} `json:"knockout"`
	Faithful struct {
		Detail   string    `json:"detail" jsonschema:"o que foi conferido contra o perfil"`
		Problems []Finding `json:"problems" jsonschema:"afirmações sem base no perfil ou acima do nível real (correção)"`
	} `json:"faithful"`
}

// FileCheck é o resultado de um critério do arquivo.
type FileCheck struct {
	OK     bool   `json:"ok"`
	Detail string `json:"detail"`
}

// FileReview é o que saiu do PDF compilado, no navegador ou no servidor. O hub
// guarda o texto e confere a cada leitura: a nota depende também da revisão do agente.
type FileReview struct {
	Extracted string `json:"extracted"`
	Pages     int    `json:"pages"`
	Fit       int    `json:"fit"`
}

// Criterion é um dos oito critérios, já avaliado.
type Criterion struct {
	Key     string    `json:"key"`
	Status  string    `json:"status"`
	Detail  string    `json:"detail,omitempty"`
	Present []string  `json:"present,omitempty"`
	Fixes   []Finding `json:"fixes,omitempty"`
	Gaps    []Finding `json:"gaps,omitempty"`
	Could   []Finding `json:"could,omitempty"` // poderiam estar: o usuário escolhe
}

// Review é a revisão de ATS de uma candidatura.
type Review struct {
	State      string      `json:"state"`
	CVVersion  string      `json:"cv_version"`
	Fixes      int         `json:"fixes"`
	Gaps       int         `json:"gaps"` // lacunas ainda não aceitas
	Criteria   []Criterion `json:"criteria"`
	ReviewedAt string      `json:"reviewed_at,omitempty"`
	SameAuthor bool        `json:"same_author,omitempty"` // revisou quem montou o currículo
	HasFile    bool        `json:"has_file"`
	AcceptedAt string      `json:"accepted_at,omitempty"` // a decisão mais recente sobre o que falta
	Score      *cv.Score   `json:"score,omitempty"`       // leitura pelo ATS; não bloqueia o envio
}

// CVVersion identifica o currículo revisado: os dados e o modelo que os desenha.
func CVVersion(data []byte, templateVersion string) string {
	sum := sha256.Sum256(append([]byte(templateVersion+"\n"), data...))
	return hex.EncodeToString(sum[:])[:16]
}

type dateShape struct {
	name string
	re   *regexp.Regexp
}

var dateShapes = []dateShape{
	{"mês e ano por extenso", regexp.MustCompile(`^\p{L}{3,}\.?[ /]+(de )?\d{4}$`)},
	{"mês e ano em números", regexp.MustCompile(`^\d{1,2}[/.-]\d{4}$`)},
	{"só o ano", regexp.MustCompile(`^\d{4}$`)},
}

// ongoing é o fim de um cargo que continua: não tem formato a comparar.
var ongoing = regexp.MustCompile(`(?i)^(até o momento|o momento|atual(mente)?|presente?|current|now)$`)

// checkDates confere se as datas dos cargos seguem um formato só.
func checkDates(data []byte) FileCheck {
	var cvData struct {
		Experience []map[string]any `json:"experience"`
	}
	_ = json.Unmarshal(data, &cvData)
	shapes := map[string]string{} // formato -> exemplo
	var odd []string
	for _, e := range cvData.Experience {
		for _, k := range []string{"start", "end"} {
			v := strings.TrimSpace(fmt.Sprint(e[k]))
			if e[k] == nil || v == "" || (k == "end" && (e["current"] == true || ongoing.MatchString(v))) {
				continue
			}
			i := slices.IndexFunc(dateShapes, func(s dateShape) bool { return s.re.MatchString(v) })
			if i < 0 {
				odd = append(odd, v)
			} else if shapes[dateShapes[i].name] == "" {
				shapes[dateShapes[i].name] = v
			}
		}
	}
	switch {
	case len(odd) > 0:
		return FileCheck{Detail: fmt.Sprintf("Data fora do padrão: %q. Use mês e ano.", odd[0])}
	case len(shapes) > 1:
		var ex []string
		for _, s := range dateShapes {
			if v := shapes[s.name]; v != "" {
				ex = append(ex, fmt.Sprintf("%q (%s)", v, s.name))
			}
		}
		return FileCheck{Detail: "Os cargos misturam formatos de data: " + strings.Join(ex, " e ") + "."}
	}
	return FileCheck{OK: true, Detail: "Todas as datas dos cargos no mesmo formato."}
}

type reviewRow struct {
	author, agentVersion, agentData, agentBy, agentAt, fileVersion, fileData string
}

func (r *Repo) reviewRow(ctx context.Context, q querier, id string) (w reviewRow, err error) {
	rows, err := q.QueryContext(ctx, `SELECT author, agent_version, agent_data, agent_by, agent_at, file_version, file_data
		FROM ats_reviews WHERE owner_id = ? AND application_id = ?`, r.owner, id)
	if err != nil {
		return w, err
	}
	defer rows.Close()
	if rows.Next() {
		err = rows.Scan(&w.author, &w.agentVersion, &w.agentData, &w.agentBy, &w.agentAt, &w.fileVersion, &w.fileData)
		if err != nil {
			return w, err
		}
	}
	return w, rows.Err()
}

// acceptedGaps devolve quando cada lacuna foi aceita.
func (r *Repo) acceptedGaps(ctx context.Context, q querier, id string) (map[string]string, error) {
	rows, err := q.QueryContext(ctx, `SELECT criterion, term_key, accepted_at FROM ats_accepted_gaps WHERE owner_id = ? AND application_id = ?`, r.owner, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var c, k, at string
		if err := rows.Scan(&c, &k, &at); err != nil {
			return nil, err
		}
		out[c+"\x00"+k] = at
	}
	return out, rows.Err()
}

// review monta a revisão da versão atual do currículo de a.
func (r *Repo) review(ctx context.Context, q querier, a Application) (Review, error) {
	w, err := r.reviewRow(ctx, q, a.ID)
	if err != nil {
		return Review{}, err
	}
	accepted, err := r.acceptedGaps(ctx, q, a.ID)
	if err != nil {
		return Review{}, err
	}
	choices, err := r.termChoices(ctx, q, a.ID)
	if err != nil {
		return Review{}, err
	}
	return buildReview(a, w, accepted, choices), nil
}

func (r *Repo) termChoices(ctx context.Context, q querier, id string) (map[string]string, error) {
	rows, err := q.QueryContext(ctx, `SELECT term_key, choice FROM ats_term_choices WHERE owner_id = ? AND application_id = ?`, r.owner, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var k, c string
		if err := rows.Scan(&k, &c); err != nil {
			return nil, err
		}
		out[k] = c
	}
	return out, rows.Err()
}

func buildReview(a Application, w reviewRow, accepted map[string]string, choices map[string]string) Review {
	v := Review{CVVersion: CVVersion(a.CVData, a.TemplateVersion)}

	var file FileReview
	v.HasFile = w.fileVersion == v.CVVersion && json.Unmarshal([]byte(w.fileData), &file) == nil && file.Pages > 0
	text, page, contact := cv.CheckFile(file.Extracted, file.Pages, a.CVData)
	fileCrit := func(key string, c cv.Check) Criterion {
		switch {
		case !v.HasFile:
			return Criterion{Key: key, Status: CritWaiting}
		case c.OK:
			return Criterion{Key: key, Status: CritPass, Detail: c.Detail}
		}
		return Criterion{Key: key, Status: CritFix, Detail: c.Detail}
	}
	dates := checkDates(a.CVData)
	datesCrit := Criterion{Key: "secoes_datas", Status: CritPass, Detail: dates.Detail}
	if !dates.OK {
		datesCrit.Status = CritFix
	}
	v.Criteria = []Criterion{fileCrit("texto", text), fileCrit("pagina", page), fileCrit("contato", contact), datesCrit}

	var ag AgentReview
	live := w.agentVersion == v.CVVersion && json.Unmarshal([]byte(w.agentData), &ag) == nil
	agentCrit := func(key, detail string, fixes, gaps []Finding) Criterion {
		c := Criterion{Key: key, Status: CritPass, Detail: detail, Fixes: fixes}
		for _, g := range gaps {
			at := accepted[key+"\x00"+termKey(g.Term)]
			g.Accepted = at != ""
			v.AcceptedAt = max(v.AcceptedAt, at)
			c.Gaps = append(c.Gaps, g)
		}
		switch {
		case len(fixes) > 0:
			c.Status = CritFix
		case slices.ContainsFunc(c.Gaps, func(g Finding) bool { return !g.Accepted }):
			c.Status = CritGap
		case len(c.Gaps) > 0:
			c.Status = CritAccepted
		}
		return c
	}
	if live {
		v.ReviewedAt, v.SameAuthor = w.agentAt, w.author != "" && w.author == w.agentBy
		lang := agentCrit("idioma", ag.Language.Detail, nil, nil)
		if !ag.Language.OK {
			lang.Status = CritFix
		}
		kw := agentCrit(CritKeywords, "", ag.Keywords.Missing, ag.Keywords.Gaps)
		kw.Present = ag.Keywords.Present
		for _, f := range ag.Keywords.Could {
			f.Choice = choices[termKey(f.Term)]
			if f.Choice == ChoiceInclude {
				kw.Status = CritFix
			}
			kw.Could = append(kw.Could, f)
		}
		v.Criteria = append(v.Criteria, lang, kw,
			agentCrit(CritKnockout, ag.Knockout.Detail, ag.Knockout.Problems, ag.Knockout.Gaps),
			agentCrit("fiel", ag.Faithful.Detail, ag.Faithful.Problems, nil))
	} else {
		for _, k := range []string{"idioma", CritKeywords, CritKnockout, "fiel"} {
			v.Criteria = append(v.Criteria, Criterion{Key: k, Status: CritWaiting})
		}
	}

	for _, c := range v.Criteria {
		if c.Status == CritFix {
			n := len(c.Fixes)
			for _, f := range c.Could {
				if f.Choice == ChoiceInclude {
					n++
				}
			}
			v.Fixes += max(1, n)
		}
		for _, g := range c.Gaps {
			if !g.Accepted {
				v.Gaps++
			}
		}
	}
	if v.HasFile {
		s := cv.ScoreFile(cv.ScoreInput{Text: file.Extracted, Pages: file.Pages, Fit: file.Fit, Data: a.CVData,
			Dates: cv.Check(dates), Terms: ag.Keywords.Present, Reviewed: live})
		v.Score = &s
	}
	switch {
	case !live && w.agentVersion != "":
		v.State = ReviewOutdated
	case !live:
		v.State = ReviewNone
	case v.Fixes > 0:
		v.State = ReviewFix
	case v.Gaps > 0:
		v.State = ReviewGaps
	case !v.HasFile:
		v.State = ReviewNoFile
	default:
		v.State = ReviewReady
	}
	return v
}

// pendingCandidate devolve a candidatura que ainda aceita revisão, na versão pedida.
func (r *Repo) pendingCandidate(ctx context.Context, q querier, id, version string) (Application, error) {
	a, err := r.getApplication(ctx, q, id)
	if err != nil {
		return a, err
	}
	if a.SentAt != "" {
		return a, ErrFrozen
	}
	if version != CVVersion(a.CVData, a.TemplateVersion) {
		return a, invalid("o currículo mudou: a versão revisada (%s) não é mais a atual; leia a candidatura de novo e revise a versão atual", version)
	}
	return a, nil
}

func cleanFindings(name string, fs []Finding) ([]Finding, error) {
	if len(fs) > 60 {
		return nil, invalid("%s: no máximo 60 itens", name)
	}
	seen := map[string]bool{}
	var out []Finding
	for _, f := range fs {
		f.Term, f.Detail, f.Accepted, f.Choice = strings.TrimSpace(f.Term), strings.TrimSpace(f.Detail), false, ""
		if norm.IsEmpty(f.Term) || norm.IsEmpty(f.Detail) {
			return nil, invalid("%s: cada item precisa de term e detail", name)
		}
		if len(f.Term) > 200 || len(f.Detail) > 1000 {
			return nil, invalid("%s: term até 200 e detail até 1000 caracteres", name)
		}
		if k := termKey(f.Term); !seen[k] {
			seen[k] = true
			out = append(out, f)
		}
	}
	return out, nil
}

// SaveAgentReview grava o que o agente achou na versão atual do currículo.
// reviewer é a credencial de quem revisou.
func (r *Repo) SaveAgentReview(ctx context.Context, id, version, reviewer string, in AgentReview) (v Review, err error) {
	for _, f := range []struct {
		name string
		list *[]Finding
	}{
		{"keywords.missing", &in.Keywords.Missing}, {"keywords.gaps", &in.Keywords.Gaps}, {"keywords.could", &in.Keywords.Could},
		{"knockout.problems", &in.Knockout.Problems}, {"knockout.gaps", &in.Knockout.Gaps},
		{"faithful.problems", &in.Faithful.Problems},
	} {
		if *f.list, err = cleanFindings(f.name, *f.list); err != nil {
			return
		}
	}
	for _, d := range []string{in.Language.Detail, in.Knockout.Detail, in.Faithful.Detail} {
		if norm.IsEmpty(d) || len(d) > 1000 {
			return v, invalid("language.detail, knockout.detail e faithful.detail são obrigatórios (até 1000 caracteres): diga o que foi conferido")
		}
	}
	if len(in.Keywords.Present)+len(in.Keywords.Missing)+len(in.Keywords.Could)+len(in.Keywords.Gaps) == 0 {
		return v, invalid("keywords vazio: compare os termos do anúncio com o currículo antes de gravar a revisão")
	}
	if len(in.Keywords.Present) > 100 {
		return v, invalid("keywords.present: no máximo 100 termos")
	}
	present := in.Keywords.Present[:0:0]
	for _, t := range in.Keywords.Present {
		if t = norm.Text(t); len(t) > 200 {
			return v, invalid("keywords.present: cada termo até 200 caracteres")
		} else if t != "" && !slices.ContainsFunc(present, func(p string) bool { return termKey(p) == termKey(t) }) {
			present = append(present, t)
		}
	}
	in.Keywords.Present = present
	data, err := json.Marshal(in)
	if err != nil {
		return
	}
	err = r.tx(ctx, func(q querier) error {
		a, e := r.pendingCandidate(ctx, q, id, version)
		if e != nil {
			return e
		}
		if _, e = q.ExecContext(ctx, `INSERT INTO ats_reviews (owner_id, application_id, agent_version, agent_data, agent_by, agent_at)
			VALUES (?,?,?,?,?,?) ON CONFLICT (owner_id, application_id) DO UPDATE SET
			agent_version = excluded.agent_version, agent_data = excluded.agent_data, agent_by = excluded.agent_by, agent_at = excluded.agent_at`,
			r.owner, id, version, string(data), reviewer, r.ts()); e != nil {
			return e
		}
		v, e = r.review(ctx, q, a)
		return e
	})
	return
}

// SaveFileReview grava o texto extraído do PDF da versão atual.
func (r *Repo) SaveFileReview(ctx context.Context, id, version string, in FileReview) (v Review, err error) {
	if len(in.Extracted) > 200_000 || in.Pages < 1 || in.Pages > 100 || in.Fit < 0 || in.Fit > 3 {
		return v, invalid("leitura do PDF inválida: esperado o texto (até 200 mil caracteres), as páginas e o passo de compactação")
	}
	data, err := json.Marshal(in)
	if err != nil {
		return
	}
	err = r.tx(ctx, func(q querier) error {
		a, e := r.pendingCandidate(ctx, q, id, version)
		if e != nil {
			return e
		}
		if _, e = q.ExecContext(ctx, `INSERT INTO ats_reviews (owner_id, application_id, file_version, file_data, file_at)
			VALUES (?,?,?,?,?) ON CONFLICT (owner_id, application_id) DO UPDATE SET
			file_version = excluded.file_version, file_data = excluded.file_data, file_at = excluded.file_at`,
			r.owner, id, version, string(data), r.ts()); e != nil {
			return e
		}
		v, e = r.review(ctx, q, a)
		return e
	})
	return
}

// SetGapAccepted aceita ou desfaz uma lacuna apontada na revisão atual. Só a
// interface chama: o agente justifica, quem aceita é o usuário (BR-030).
func (r *Repo) SetGapAccepted(ctx context.Context, id, criterion, term string, accept bool, seen ...string) (v Review, err error) {
	err = r.tx(ctx, func(q querier) error {
		a, e := r.getApplication(ctx, q, id)
		if e != nil {
			return e
		}
		if a.SentAt != "" {
			return ErrFrozen
		}
		cur, e := r.review(ctx, q, a)
		if e != nil {
			return e
		}
		key := termKey(term)
		found := slices.ContainsFunc(cur.Criteria, func(c Criterion) bool {
			return c.Key == criterion && slices.ContainsFunc(c.Gaps, func(g Finding) bool { return termKey(g.Term) == key })
		})
		if !found {
			return fmt.Errorf("%w: %q não está entre o que falta na revisão atual", ErrNotFound, term)
		}
		// a justificativa que estava na tela precisa ser a de agora
		if accept && len(seen) > 0 && !slices.ContainsFunc(cur.Criteria, func(c Criterion) bool {
			return c.Key == criterion && slices.ContainsFunc(c.Gaps, func(g Finding) bool { return termKey(g.Term) == key && g.Detail == seen[0] })
		}) {
			return invalid("a revisão mudou: leia de novo o que falta antes de aceitar")
		}
		if accept {
			_, e = q.ExecContext(ctx, `INSERT OR IGNORE INTO ats_accepted_gaps (owner_id, application_id, criterion, term_key, accepted_at)
				VALUES (?,?,?,?,?)`, r.owner, id, criterion, key, r.ts())
		} else {
			_, e = q.ExecContext(ctx, `DELETE FROM ats_accepted_gaps WHERE owner_id = ? AND application_id = ? AND criterion = ? AND term_key = ?`,
				r.owner, id, criterion, key)
		}
		if e != nil {
			return e
		}
		v, e = r.review(ctx, q, a)
		return e
	})
	return
}

// ErrReviewChanged recusa uma decisão em lote sobre uma lista que não é mais a atual.
var ErrReviewChanged = errors.New("a revisão mudou: leia a lista atual antes de decidir")

// SeenGap é uma lacuna como estava na tela do usuário.
type SeenGap struct {
	Criterion string `json:"criterion"`
	Term      string `json:"term"`
	Detail    string `json:"detail"`
}

// SetAllGapsAccepted aceita ou desfaz, de uma vez, as lacunas da revisão atual
// (BR-044). seen precisa conter toda lacuna que vai mudar e nada que não exista
// mais; senão nada muda e volta a revisão atual com ErrReviewChanged.
// Como em SetGapAccepted, só a interface chama (BR-030).
func (r *Repo) SetAllGapsAccepted(ctx context.Context, id string, accept bool, seen []SeenGap) (v Review, err error) {
	err = r.tx(ctx, func(q querier) error {
		a, e := r.getApplication(ctx, q, id)
		if e != nil {
			return e
		}
		if a.SentAt != "" {
			return ErrFrozen
		}
		cur, e := r.review(ctx, q, a)
		if e != nil {
			return e
		}
		unmatched := map[SeenGap]bool{}
		for _, s := range seen {
			unmatched[SeenGap{s.Criterion, termKey(s.Term), s.Detail}] = true
		}
		var change []SeenGap
		missing := false
		for _, c := range cur.Criteria {
			for _, g := range c.Gaps {
				k := SeenGap{c.Key, termKey(g.Term), g.Detail}
				if g.Accepted != accept {
					change = append(change, k)
					missing = missing || !unmatched[k]
				}
				delete(unmatched, k)
			}
		}
		if missing || len(unmatched) > 0 {
			v = cur
			return ErrReviewChanged
		}
		for _, k := range change {
			if accept {
				_, e = q.ExecContext(ctx, `INSERT OR IGNORE INTO ats_accepted_gaps (owner_id, application_id, criterion, term_key, accepted_at)
					VALUES (?,?,?,?,?)`, r.owner, id, k.Criterion, k.Term, r.ts())
			} else {
				_, e = q.ExecContext(ctx, `DELETE FROM ats_accepted_gaps WHERE owner_id = ? AND application_id = ? AND criterion = ? AND term_key = ?`,
					r.owner, id, k.Criterion, k.Term)
			}
			if e != nil {
				return e
			}
		}
		v, e = r.review(ctx, q, a)
		return e
	})
	return
}

// Escolhas para um termo que poderia estar no currículo.
const (
	ChoiceInclude = "incluir"
	ChoiceOut     = "fora"
)

// SetTermChoice guarda se o usuário quer incluir ou deixar fora um termo que a
// revisão atual diz que poderia estar no currículo; vazio desfaz. Como em
// SetGapAccepted, só a interface chama, com a justificativa que estava na tela.
func (r *Repo) SetTermChoice(ctx context.Context, id, term, choice, seen string) (v Review, err error) {
	if choice != "" && choice != ChoiceInclude && choice != ChoiceOut {
		return v, invalid("escolha desconhecida: %q", choice)
	}
	err = r.tx(ctx, func(q querier) error {
		a, e := r.getApplication(ctx, q, id)
		if e != nil {
			return e
		}
		if a.SentAt != "" {
			return ErrFrozen
		}
		cur, e := r.review(ctx, q, a)
		if e != nil {
			return e
		}
		key := termKey(term)
		var found *Finding
		for _, c := range cur.Criteria {
			if i := slices.IndexFunc(c.Could, func(f Finding) bool { return termKey(f.Term) == key }); i >= 0 {
				found = &c.Could[i]
			}
		}
		if found == nil {
			return fmt.Errorf("%w: termo %q na revisão atual", ErrNotFound, term)
		}
		if choice != "" && found.Detail != seen {
			return invalid("a revisão mudou: leia o termo de novo antes de escolher")
		}
		if choice == "" {
			_, e = q.ExecContext(ctx, `DELETE FROM ats_term_choices WHERE owner_id = ? AND application_id = ? AND term_key = ?`, r.owner, id, key)
		} else {
			_, e = q.ExecContext(ctx, `INSERT INTO ats_term_choices (owner_id, application_id, term_key, choice, chosen_at) VALUES (?,?,?,?,?)
				ON CONFLICT (owner_id, application_id, term_key) DO UPDATE SET choice = excluded.choice, chosen_at = excluded.chosen_at`,
				r.owner, id, key, choice, r.ts())
		}
		if e != nil {
			return e
		}
		v, e = r.review(ctx, q, a)
		return e
	})
	return
}

// SetCVAuthor guarda a credencial que gravou o currículo atual, para avisar
// quando quem revisa é quem montou.
func (r *Repo) SetCVAuthor(ctx context.Context, id, author string) error {
	return r.tx(ctx, func(q querier) error {
		if _, e := r.getApplication(ctx, q, id); e != nil {
			return e
		}
		_, e := q.ExecContext(ctx, `INSERT INTO ats_reviews (owner_id, application_id, author) VALUES (?,?,?)
			ON CONFLICT (owner_id, application_id) DO UPDATE SET author = excluded.author`, r.owner, id, author)
		return e
	})
}

// termKey compara termos sem diferenciar maiúsculas, mantendo os símbolos ("C", "C++" e "C#" são três).
func termKey(s string) string { return strings.ToLower(norm.Text(s)) }

// ReviewerKey identifica quem chamou de um jeito estável: no OAuth o id do token
// muda a cada renovação, então vale a autorização que o emitiu.
func (r *Repo) ReviewerKey(ctx context.Context, tokenID string) (key string, err error) {
	key = tokenID
	err = r.read(ctx, func(q querier) error {
		rows, e := q.QueryContext(ctx, `SELECT grant_id FROM oauth_tokens WHERE owner_id = ? AND id = ?`, r.owner, tokenID)
		if e != nil {
			return e
		}
		defer rows.Close()
		if rows.Next() {
			if e := rows.Scan(&key); e != nil {
				return e
			}
		}
		return rows.Err()
	})
	return
}
