package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strings"

	"github.com/victor-lis-bronzo/professional-hub/internal/norm"
)

// Situação de uma sugestão de empresa (BR-054 e BR-055). Vazio: não há sugestão.
const (
	suggestionOpen     = "sugerida"
	suggestionAccepted = "aceita"
	suggestionRefused  = "recusada"
)

var (
	ErrSuggestionRefused  = errors.New("o usuário já recusou esta empresa: não a sugira de novo")
	errSuggestionWatched  = errors.New("esta empresa já é acompanhada")
	errSuggestionRepeated = errors.New("esta empresa já está sugerida")
)

// suggestionField é o que a empresa mostra da sugestão: "sugerida", "recusada" ou vazio. Só
// enquanto vale um dos dois, o agente não liga a empresa sem o usuário ter citado o nome.
const suggestionField = `CASE WHEN suggestion = '` + suggestionOpen + `' THEN suggestion
	WHEN refused_at <> '' AND watched = 0 THEN '` + suggestionRefused + `' ELSE '' END`

// hiddenCompany são as empresas fora das listas (c é companies): a sugerida e a recusada que
// só existe por causa da sugestão.
const hiddenCompany = `(c.suggestion = '` + suggestionOpen + `' OR (c.refused_at <> '' AND c.suggestion_new = 1 AND c.watched = 0
	AND NOT EXISTS (SELECT 1 FROM jobs j WHERE j.owner_id = c.owner_id AND j.company_id = c.id AND j.deleted_at IS NULL)))`

// SuggestionInput é uma empresa que o agente sugere. Page é a página de vagas, opcional.
type SuggestionInput struct {
	Name, Website, Page, Reason string
	Ratings                     map[string]Rating
}

// SuggestedCompany é uma empresa à espera da escolha do usuário.
type SuggestedCompany struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Website string `json:"website,omitempty"`
	Size    string `json:"size,omitempty"`
	Reason  string `json:"reason"`
	JobPage string `json:"job_page"`
	// Daily: o hub consegue ler a página sozinho, todo dia.
	Daily       bool                     `json:"daily"`
	SuggestedAt string                   `json:"suggested_at"`
	Ratings     map[string]CompanyRating `json:"ratings"`
}

// SuggestionChoice é a escolha feita; desfazer pede o ChoiceID dela.
type SuggestionChoice struct {
	ChoiceID string  `json:"choice_id"`
	Company  Company `json:"company"`
}

// knownCompany é o que identifica uma empresa do dono (BR-005): nome, site e links.
type knownCompany struct {
	id, name, nameKey, domain, suggestion, refusedAt string
	watched                                          bool
	urls, addresses                                  map[string]bool
}

func (r *Repo) knownCompanies(ctx context.Context, q querier) ([]*knownCompany, error) {
	addresses, err := r.addresses(ctx, q)
	if err != nil {
		return nil, err
	}
	var out []*knownCompany
	byID := map[string]*knownCompany{}
	add := func(id, raw string) {
		k := byID[id]
		if k == nil || raw == "" {
			return
		}
		if key, e := norm.URLKey(raw); e == nil {
			k.urls[strings.ToLower(key)] = true
		}
		if a := norm.PublishAddress(raw); a != "" {
			k.addresses[a] = true
		}
	}
	rows, err := q.QueryContext(ctx, `SELECT id, name, name_key, website, suggestion, refused_at, watched, suggestion_page
		FROM companies WHERE owner_id = ? ORDER BY id`, r.owner)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		k := &knownCompany{urls: map[string]bool{}}
		var website, page string
		if err := rows.Scan(&k.id, &k.name, &k.nameKey, &website, &k.suggestion, &k.refusedAt, &k.watched, &page); err != nil {
			return nil, err
		}
		k.domain = norm.CompanySite(website)
		if k.addresses = addresses[k.id]; k.addresses == nil {
			k.addresses = map[string]bool{}
		}
		byID[k.id] = k
		out = append(out, k)
		add(k.id, page)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	links, err := q.QueryContext(ctx, `SELECT company_id, url FROM company_sources WHERE owner_id = ?1
		UNION ALL SELECT company_id, url FROM attachments
		WHERE owner_id = ?1 AND deleted_at IS NULL AND company_id IS NOT NULL AND kind = 'link' AND purpose = 'divulgacao'`, r.owner)
	if err != nil {
		return nil, err
	}
	defer links.Close()
	for links.Next() {
		var id, u string
		if err := links.Scan(&id, &u); err != nil {
			return nil, err
		}
		add(id, u)
	}
	return out, links.Err()
}

// identity é o que se compara de uma empresa procurada.
type identity struct{ nameKey, site, urlKey, address string }

func identify(name, website, page string) identity {
	id := identity{nameKey: norm.NameKey(name)}
	if website != "" {
		id.site = norm.CompanySite(website)
	}
	if page != "" {
		if key, e := norm.URLKey(page); e == nil {
			id.urlKey = strings.ToLower(key)
		}
		id.address = norm.PublishAddress(page)
	}
	return id
}

// same diz se k é a empresa procurada (BR-005). Na recusada o nome basta, mesmo com outro
// site; fora dela, sites diferentes separam empresas de mesmo nome.
func (k *knownCompany) same(id identity) bool {
	// endereço "dominio/empresa" é só dela; domínio simples pode ser de um site que divulga várias
	strong := func(a string) bool { return strings.Contains(a, "/") && k.addresses[a] }
	named := id.nameKey != "" && k.nameKey == id.nameKey
	differ := id.site != "" && k.domain != "" && id.site != k.domain
	similar := norm.Similarity(id.nameKey, k.nameKey) >= norm.NameSimilarityThreshold
	return id.site != "" && k.domain == id.site ||
		id.urlKey != "" && k.urls[id.urlKey] ||
		strong(id.site) || strong(id.address) ||
		named && (k.refusedAt != "" || !differ) ||
		id.address != "" && k.addresses[id.address] && similar && !differ
}

// SuggestCompany guarda a sugestão do agente, que só o usuário aceita (BR-054). Recusa a que
// não tem motivo, a já acompanhada, a já sugerida e a que o usuário já recusou (BR-055).
func (r *Repo) SuggestCompany(ctx context.Context, in SuggestionInput) (c Company, warns []Warning, err error) {
	name, website, page := norm.Text(in.Name), norm.Text(in.Website), strings.TrimSpace(in.Page)
	reason := norm.Text(in.Reason)
	if norm.IsEmpty(name) {
		return c, nil, invalid("nome da empresa vazio")
	}
	if norm.IsEmpty(reason) {
		return c, nil, invalid("diga o motivo da sugestão")
	}
	if website != "" {
		if _, e := norm.ParseURL(website); e != nil {
			return c, nil, invalid("site da empresa: %v", e)
		}
	}
	if page != "" {
		u, e := url.Parse(page)
		if e != nil || u.Scheme != "https" || u.Hostname() == "" || !strings.Contains(u.Hostname(), ".") {
			return c, nil, invalid("endereço da página de vagas inválido: use um endereço https completo")
		}
	}
	id := identify(name, website, page)
	err = r.tx(ctx, func(q querier) error {
		known, e := r.knownCompanies(ctx, q)
		if e != nil {
			return e
		}
		var existing string
		var blocked error
		for _, k := range known {
			if !k.same(id) {
				continue
			}
			switch {
			case k.refusedAt != "":
				return fmt.Errorf("%w: %w (%s)", ErrTransition, ErrSuggestionRefused, k.name)
			case k.watched:
				blocked = fmt.Errorf("%w: %w (%s)", ErrTransition, errSuggestionWatched, k.name)
			case k.suggestion == suggestionOpen && blocked == nil:
				blocked = fmt.Errorf("%w: %w (%s)", ErrTransition, errSuggestionRepeated, k.name)
			case existing == "":
				existing = k.id
			}
		}
		if blocked != nil {
			return blocked
		}
		created := false
		if existing == "" {
			var company Company
			if company, created, warns, e = r.ensureCompany(ctx, q, name, website, ""); e != nil {
				return e
			}
			existing = company.ID
		}
		// a que só veio em e-mail nunca esteve nas listas: recusada, continua fora. Antes das
		// notas, que a tirariam dessa conta.
		emailOnly, e := r.emailOnlyCompanies(ctx, q)
		if e != nil {
			return e
		}
		created = created || emailOnly[existing]
		current, e := r.currentRatings(ctx, q, existing)
		if e != nil {
			return e
		}
		for _, kind := range []string{RatingHours, RatingBenefits, RatingQuality} {
			v := in.Ratings[kind]
			if v.Score == nil && norm.IsEmpty(v.Note) {
				if _, ok := current[existing][kind]; !ok {
					return invalid("falta a nota de %s: mande a nota com o texto, ou só o texto se não há dado", kind)
				}
				continue
			}
			w, e := r.rateCompany(ctx, q, existing, kind, v, ScopeUnknown, ActorAgent)
			if e != nil {
				return e
			}
			if w != nil {
				warns = append(warns, *w)
			}
		}
		if page != "" {
			if _, e = r.sourceByURL(ctx, q, existing, page); errors.Is(e, ErrNotFound) {
				platform, identifier := DetectSourcePlatform(page)
				_, e = q.ExecContext(ctx, `INSERT INTO company_sources
					(id, owner_id, company_id, url, platform, identifier, active, created_by, created_at)
					VALUES (?,?,?,?,?,?,0,?,?)`, r.newID(), r.owner, existing, page, platform, identifier, ActorAgent, r.ts())
			}
			if e != nil {
				return e
			}
		}
		if _, e = q.ExecContext(ctx, `UPDATE companies SET suggestion = ?, suggestion_reason = ?, suggestion_page = ?,
			suggested_at = ?, suggestion_new = ?, suggestion_choice = '', suggestion_source = '' WHERE owner_id = ? AND id = ?`,
			suggestionOpen, reason, page, r.ts(), created, r.owner, existing); e != nil {
			return e
		}
		if e = r.noteSweepCompany(ctx, q, existing); e != nil {
			return e
		}
		c, e = r.getCompany(ctx, q, existing)
		return e
	})
	return
}

// sourceByURL é a página da empresa com este endereço, comparado como em URLKey.
func (r *Repo) sourceByURL(ctx context.Context, q querier, companyID, page string) (CompanySource, error) {
	want := identify("", "", page).urlKey
	rows, err := q.QueryContext(ctx, `SELECT `+companySourceCols+` FROM company_sources
		WHERE owner_id = ? AND company_id = ? ORDER BY active DESC, id`, r.owner, companyID)
	if err != nil {
		return CompanySource{}, err
	}
	defer rows.Close()
	for rows.Next() {
		src, err := scanCompanySource(rows)
		if err != nil {
			return CompanySource{}, err
		}
		if want != "" && identify("", "", src.URL).urlKey == want {
			return src, nil
		}
	}
	if err := rows.Err(); err != nil {
		return CompanySource{}, err
	}
	return CompanySource{}, ErrNotFound
}

// SuggestedCompanies lista as sugeridas na ordem em que chegaram, que desfazer não muda.
func (r *Repo) SuggestedCompanies(ctx context.Context) (out []SuggestedCompany, err error) {
	out = []SuggestedCompany{}
	err = r.read(ctx, func(q querier) error {
		rows, e := q.QueryContext(ctx, `SELECT id, name, website, size, suggestion_reason, suggestion_page, suggested_at
			FROM companies WHERE owner_id = ? AND suggestion = ? ORDER BY suggested_at, id`, r.owner, suggestionOpen)
		if e != nil {
			return e
		}
		defer rows.Close()
		var ids []string
		for rows.Next() {
			var s SuggestedCompany
			if e := rows.Scan(&s.ID, &s.Name, &s.Website, &s.Size, &s.Reason, &s.JobPage, &s.SuggestedAt); e != nil {
				return e
			}
			out = append(out, s)
			ids = append(ids, s.ID)
		}
		if e := rows.Err(); e != nil {
			return e
		}
		ratings, e := r.currentRatings(ctx, q, ids...)
		if e != nil {
			return e
		}
		for i := range out {
			s := &out[i]
			if s.Ratings = ratings[s.ID]; s.Ratings == nil {
				s.Ratings = map[string]CompanyRating{}
			}
			// a página que o usuário removeu não é prometida nem ligada de novo
			src, e := r.sourceByURL(ctx, q, s.ID, s.JobPage)
			if errors.Is(e, ErrNotFound) {
				s.JobPage = ""
				continue
			}
			if e != nil {
				return e
			}
			s.JobPage, s.Daily = src.URL, src.Platform != SourcePlatformPage
		}
		return nil
	})
	return
}

type suggestionRow struct{ state, page, choice, source, refusedAt string }

func (r *Repo) suggestionRow(ctx context.Context, q querier, id string) (s suggestionRow, err error) {
	err = q.QueryRowContext(ctx, `SELECT suggestion, suggestion_page, suggestion_choice, suggestion_source, refused_at
		FROM companies WHERE owner_id = ? AND id = ?`, r.owner, id).Scan(&s.state, &s.page, &s.choice, &s.source, &s.refusedAt)
	if errors.Is(err, sql.ErrNoRows) {
		err = fmt.Errorf("%w: empresa %s", ErrNotFound, id)
	}
	return
}

// watchWithPage liga a empresa e a página da sugestão, e devolve a página que ligou agora.
func (r *Repo) watchWithPage(ctx context.Context, q querier, companyID, page, actor string) (string, error) {
	if _, err := q.ExecContext(ctx, `UPDATE companies SET watched = 1, watch_changed_by = ?, updated_at = ?
		WHERE owner_id = ? AND id = ?`, actor, r.ts(), r.owner, companyID); err != nil {
		return "", err
	}
	src, err := r.sourceByURL(ctx, q, companyID, page)
	if errors.Is(err, ErrNotFound) || err == nil && src.Active {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	_, err = q.ExecContext(ctx, `UPDATE company_sources SET active = 1, active_changed_by = ? WHERE owner_id = ? AND id = ?`,
		actor, r.owner, src.ID)
	return src.ID, err
}

// choose é a escolha do usuário sobre uma sugestão. Repetir a mesma devolve a que já vale;
// outra situação é recusada, para não apagar o que foi escolhido em outra tela.
func (r *Repo) choose(ctx context.Context, id, to string) (out SuggestionChoice, err error) {
	err = r.tx(ctx, func(q querier) error {
		s, e := r.suggestionRow(ctx, q, id)
		if e != nil {
			return e
		}
		switch s.state {
		case to:
			out.ChoiceID = s.choice
		case suggestionOpen:
			out.ChoiceID = r.newID()
			source, refusedAt := "", ""
			if to == suggestionAccepted {
				if source, e = r.watchWithPage(ctx, q, id, s.page, ActorUser); e != nil {
					return e
				}
			} else {
				refusedAt = r.ts()
			}
			if _, e = q.ExecContext(ctx, `UPDATE companies SET suggestion = ?, suggestion_choice = ?, suggestion_source = ?,
				refused_at = ? WHERE owner_id = ? AND id = ?`, to, out.ChoiceID, source, refusedAt, r.owner, id); e != nil {
				return e
			}
		default:
			return fmt.Errorf("%w: esta empresa não está mais entre as sugeridas", ErrTransition)
		}
		out.Company, e = r.getCompany(ctx, q, id)
		return e
	})
	return
}

// AcceptSuggestion passa a acompanhar a sugerida, com a página dela. Só o usuário chama: não
// há ferramenta MCP (BR-054).
func (r *Repo) AcceptSuggestion(ctx context.Context, id string) (SuggestionChoice, error) {
	return r.choose(ctx, id, suggestionAccepted)
}

// RefuseSuggestion tira a sugerida da lista para sempre (BR-055). Só o usuário chama.
func (r *Repo) RefuseSuggestion(ctx context.Context, id string) (SuggestionChoice, error) {
	return r.choose(ctx, id, suggestionRefused)
}

// UndoSuggestion devolve a empresa às sugeridas, se a escolha choiceID ainda é a que vale.
func (r *Repo) UndoSuggestion(ctx context.Context, id, choiceID string) (c Company, err error) {
	err = r.tx(ctx, func(q querier) error {
		s, e := r.suggestionRow(ctx, q, id)
		if e != nil {
			return e
		}
		if choiceID == "" || s.choice != choiceID || s.state != suggestionAccepted && s.state != suggestionRefused {
			return fmt.Errorf("%w: a empresa mudou depois desta escolha, e não há o que desfazer", ErrTransition)
		}
		if s.state == suggestionAccepted {
			if _, e = q.ExecContext(ctx, `UPDATE companies SET watched = 0, watch_changed_by = '', updated_at = ?
				WHERE owner_id = ? AND id = ?`, r.ts(), r.owner, id); e != nil {
				return e
			}
			if _, e = q.ExecContext(ctx, `UPDATE company_sources SET active = 0, active_changed_by = '' WHERE owner_id = ? AND id = ?`,
				r.owner, s.source); e != nil {
				return e
			}
		}
		if _, e = q.ExecContext(ctx, `UPDATE companies SET suggestion = ?, suggestion_choice = '', suggestion_source = '',
			refused_at = '' WHERE owner_id = ? AND id = ?`, suggestionOpen, r.owner, id); e != nil {
			return e
		}
		c, e = r.getCompany(ctx, q, id)
		return e
	})
	return
}

// endSuggestion encerra a sugestão depois que a chave da empresa mudou por outro caminho: não
// há mais o que escolher nem desfazer. A recusa continua guardada, mas a empresa deixa de
// existir só por causa da sugestão, e não some das listas.
func (r *Repo) endSuggestion(ctx context.Context, q querier, id string) error {
	_, err := q.ExecContext(ctx, `UPDATE companies SET suggestion = '', suggestion_choice = '', suggestion_source = '', suggestion_new = 0
		WHERE owner_id = ? AND id = ?`, r.owner, id)
	return err
}

// protected diz se o agente precisa que o usuário tenha citado o nome para ligar a empresa ou
// a página: ela, ou outro cadastro da mesma, está sugerida ou recusada (BR-054 e BR-055).
func (r *Repo) protected(ctx context.Context, q querier, companyID, page string) error {
	known, err := r.knownCompanies(ctx, q)
	if err != nil {
		return err
	}
	var target *knownCompany
	for _, k := range known {
		if k.id == companyID {
			target = k
		}
	}
	if target == nil {
		return fmt.Errorf("%w: empresa %s", ErrNotFound, companyID)
	}
	// na empresa que o usuário já acompanha, só o endereço em comum importa: um homônimo não
	var ids []identity
	if !target.watched {
		ids = append(ids, identity{nameKey: target.nameKey, site: target.domain})
		for u := range target.urls {
			ids = append(ids, identity{urlKey: u})
		}
	}
	if page != "" {
		ids = append(ids, identify("", "", page))
	}
	for _, k := range known {
		if k.suggestion != suggestionOpen && (k.refusedAt == "" || k.watched) {
			continue
		}
		if k.id == target.id || slices.ContainsFunc(ids, k.same) {
			return fmt.Errorf("%w: a empresa %s está sugerida ou foi recusada, e só o usuário escolhe. Se ele citou o nome dela nesta conversa e pediu para acompanhar, use observar_empresa com nome_citado", ErrTransition, k.name)
		}
	}
	return nil
}

// WatchCitedCompany é a exceção da BR-054: o usuário citou o nome da empresa e pediu para o
// agente acompanhar. O nome precisa ser o dela. Liga também a página da sugestão.
func (r *Repo) WatchCitedCompany(ctx context.Context, companyID, cited string) (c Company, err error) {
	err = r.tx(ctx, func(q querier) error {
		cur, e := r.getCompany(ctx, q, companyID)
		if e != nil {
			return e
		}
		if key := norm.NameKey(cited); key == "" || key != norm.NameKey(cur.Name) {
			return invalid("nome_citado não é o nome desta empresa: só use quando o usuário a citar")
		}
		s, e := r.suggestionRow(ctx, q, companyID)
		if e != nil {
			return e
		}
		if _, e = r.watchWithPage(ctx, q, companyID, s.page, ActorAgent); e != nil {
			return e
		}
		if e = r.endSuggestion(ctx, q, companyID); e != nil {
			return e
		}
		c, e = r.getCompany(ctx, q, companyID)
		return e
	})
	return
}

// AddCompanyByUser é "Adicionar empresa" na tela. A sugerida ou recusada entra acompanhada,
// com a página da sugestão: adicionar vale como "Acompanhar" (BR-055/E2). entered diz que ela
// entrou agora, por ser nova ou por sair das sugeridas e recusadas; page é a página da
// sugestão, quando ficou ligada.
func (r *Repo) AddCompanyByUser(ctx context.Context, name, website string) (c Company, entered bool, page string, warns []Warning, err error) {
	err = r.tx(ctx, func(q querier) (e error) {
		if c, entered, warns, e = r.ensureCompany(ctx, q, name, website, ""); e != nil || entered {
			return e
		}
		// a que só veio em e-mail não estava na tela: para o usuário, ela entra agora
		if entered, e = r.keepListed(ctx, q, c.ID); e != nil || c.Suggestion == "" {
			return e
		}
		s, e := r.suggestionRow(ctx, q, c.ID)
		if e != nil {
			return e
		}
		if _, e = r.watchWithPage(ctx, q, c.ID, s.page, ActorUser); e != nil {
			return e
		}
		// também a que já estava ligada: a tela não a cadastra de novo
		switch src, e := r.sourceByURL(ctx, q, c.ID, s.page); {
		case e == nil && src.Active:
			page = src.URL
		case e != nil && !errors.Is(e, ErrNotFound):
			return e
		}
		if e = r.endSuggestion(ctx, q, c.ID); e != nil {
			return e
		}
		entered = true
		c, e = r.getCompany(ctx, q, c.ID)
		return e
	})
	return
}

// hiddenCompanies são os ids das empresas fora das listas.
func (r *Repo) hiddenCompanies(ctx context.Context, q querier) (map[string]bool, error) {
	rows, err := q.QueryContext(ctx, `SELECT c.id FROM companies c WHERE c.owner_id = ? AND `+hiddenCompany, r.owner)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]bool{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out[id] = true
	}
	return out, rows.Err()
}
