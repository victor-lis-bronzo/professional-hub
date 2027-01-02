package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/victor-lis-bronzo/professional-hub/internal/norm"
)

// Company é uma empresa com a pesquisa guardada.
type Company struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	Website        string `json:"website,omitempty"`
	Notes          string `json:"notes,omitempty"`
	Size           string `json:"size,omitempty"`
	SizeOrigin     string `json:"size_origin,omitempty"`
	Watched        bool   `json:"watched"`
	WatchChangedBy string `json:"watch_changed_by,omitempty"` // vazio: desconhecido
	MyScore        *int   `json:"my_score,omitempty"`
	MyNote         string `json:"my_note,omitempty"`
	// Suggestion: "sugerida" ou "recusada"; vazio, nenhuma das duas.
	Suggestion string       `json:"suggestion,omitempty"`
	Links      []Link       `json:"links,omitempty"`
	Files      []Attachment `json:"files,omitempty"`
	CreatedAt  string       `json:"created_at"`
	UpdatedAt  string       `json:"updated_at"`
}

// Link é um link de pesquisa ou de divulgação de vagas da empresa.
type Link struct {
	ID      string `json:"id"`
	Label   string `json:"label"`
	URL     string `json:"url"`
	Purpose string `json:"purpose"` // pesquisa | divulgacao
	Origin  string `json:"origin"`  // agente | usuario | sistema
}

type companyRow struct {
	Company
	nameKey string
	domain  string
}

func (r *Repo) companyRows(ctx context.Context, q querier) ([]companyRow, error) {
	rows, err := q.QueryContext(ctx, `SELECT id, name, name_key, website, website_domain, notes, created_at, updated_at
		FROM companies WHERE owner_id = ? ORDER BY id`, r.owner)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []companyRow
	for rows.Next() {
		var c companyRow
		if err := rows.Scan(&c.ID, &c.Name, &c.nameKey, &c.Website, &c.domain, &c.Notes, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, err
		}
		// o site é a fonte: a coluna pode ter sido gravada com o domínio simples de antes,
		// que juntava empresas diferentes do mesmo LinkedIn ou Gupy
		c.domain = norm.CompanySite(c.Website)
		out = append(out, c)
	}
	return out, rows.Err()
}

func (r *Repo) getCompany(ctx context.Context, q querier, id string) (Company, error) {
	var c Company
	var watched int
	err := q.QueryRowContext(ctx, `SELECT id, name, website, notes, size, size_origin, watched, watch_changed_by, my_score, my_note, created_at, updated_at, `+suggestionField+`
		FROM companies WHERE owner_id = ? AND id = ?`, r.owner, id).
		Scan(&c.ID, &c.Name, &c.Website, &c.Notes, &c.Size, &c.SizeOrigin, &watched, &c.WatchChangedBy, &c.MyScore, &c.MyNote, &c.CreatedAt, &c.UpdatedAt, &c.Suggestion)
	if errors.Is(err, sql.ErrNoRows) {
		return Company{}, fmt.Errorf("%w: empresa %s", ErrNotFound, id)
	}
	if err != nil {
		return Company{}, err
	}
	c.Watched = watched == 1
	if c.Links, err = r.companyLinks(ctx, q, id); err != nil {
		return c, err
	}
	c.Files, err = r.attachments(ctx, q, "company_id", id, "arquivo")
	return c, err
}

func (r *Repo) companyLinks(ctx context.Context, q querier, companyID string) ([]Link, error) {
	rows, err := q.QueryContext(ctx, `SELECT id, label, url, purpose, origin FROM attachments
		WHERE owner_id = ? AND deleted_at IS NULL AND company_id = ? AND kind = 'link' ORDER BY id`, r.owner, companyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Link
	for rows.Next() {
		var l Link
		if err := rows.Scan(&l.ID, &l.Label, &l.URL, &l.Purpose, &l.Origin); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

// GetCompany devolve uma empresa do dono, com seus links.
func (r *Repo) GetCompany(ctx context.Context, id string) (c Company, err error) {
	err = r.read(ctx, func(q querier) (e error) { c, e = r.getCompany(ctx, q, id); return })
	return
}

// ListCompanies devolve as empresas do dono.
func (r *Repo) ListCompanies(ctx context.Context) (out []Company, err error) {
	err = r.read(ctx, func(q querier) error {
		hidden, e := r.emailOnlyCompanies(ctx, q)
		if e != nil {
			return e
		}
		rows, e := r.companyRows(ctx, q)
		for _, c := range rows {
			if hidden[c.ID] {
				continue
			}
			full, e2 := r.getCompany(ctx, q, c.ID)
			if e2 != nil {
				return e2
			}
			out = append(out, full)
		}
		return e
	})
	return
}

// CompanyMatch identifica uma empresa achada pelo nome.
type CompanyMatch struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Website string `json:"website"`
}

// MatchCompaniesByName procura a empresa pelo nome, para consulta (BR-005); não cria nem
// altera nada. Devolve as de nome igual, com exact verdadeiro. Sem nenhuma igual, devolve as
// parecidas: pela distância de edição ou porque um nome contém o outro em palavras inteiras
// ("Acme" e "Acme Brasil"). Essa segunda forma só vale na consulta, nunca para juntar.
func (r *Repo) MatchCompaniesByName(ctx context.Context, name string) (out []CompanyMatch, exact bool, err error) {
	key := norm.NameKey(name)
	if norm.IsEmpty(name) || key == "" {
		return nil, false, invalid("informe company_id ou company_name")
	}
	var same, similar []CompanyMatch
	err = r.read(ctx, func(q querier) error {
		rows, e := r.companyRows(ctx, q)
		for _, c := range rows {
			m := CompanyMatch{ID: c.ID, Name: c.Name, Website: c.Website}
			switch {
			case c.nameKey == key:
				same = append(same, m)
			case c.nameKey != "" && (hasWords(c.nameKey, key) || hasWords(key, c.nameKey) ||
				norm.Similarity(key, c.nameKey) >= norm.NameSimilarityThreshold):
				similar = append(similar, m)
			}
		}
		return e
	})
	if err != nil {
		return nil, false, err
	}
	if len(same) > 0 {
		return same, true, nil
	}
	if len(similar) == 0 {
		return nil, false, fmt.Errorf("%w: empresa %q", ErrNotFound, norm.Text(name))
	}
	return similar, false, nil
}

// hasWords diz se a chave de nome contém a outra em palavras inteiras e seguidas.
func hasWords(key, part string) bool {
	return strings.Contains(" "+key+" ", " "+part+" ")
}

// addresses reúne os endereços de divulgação conhecidos de cada empresa:
// o domínio do site, os links de divulgação e os endereços das suas vagas.
func (r *Repo) addresses(ctx context.Context, q querier) (map[string]map[string]bool, error) {
	out := map[string]map[string]bool{}
	add := func(id, addr string) {
		if addr == "" {
			return
		}
		if out[id] == nil {
			out[id] = map[string]bool{}
		}
		out[id][addr] = true
	}
	rows, err := q.QueryContext(ctx, `SELECT company_id, publish_address FROM jobs WHERE owner_id = ? AND publish_address <> ''`, r.owner)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var id, a string
		if err := rows.Scan(&id, &a); err != nil {
			rows.Close()
			return nil, err
		}
		add(id, a)
	}
	rows.Close()
	rows, err = q.QueryContext(ctx, `SELECT company_id, url FROM attachments
		WHERE owner_id = ? AND deleted_at IS NULL AND company_id IS NOT NULL AND kind = 'link' AND purpose = 'divulgacao'`, r.owner)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id, u string
		if err := rows.Scan(&id, &u); err != nil {
			return nil, err
		}
		add(id, norm.PublishAddress(u))
	}
	return out, rows.Err()
}

// ensureCompany implementa BR-005 e BR-006: reaproveita a empresa que já existe
// quando o site é o mesmo, os endereços de divulgação coincidem ou o nome
// normalizado é igual (com sites compatíveis). Nome parecido mas com site
// diferente não junta: cria a empresa e avisa da dúvida.
func (r *Repo) ensureCompany(ctx context.Context, q querier, name, website, publishAddr string) (c Company, created bool, warns []Warning, err error) {
	name, website = norm.Text(name), norm.Text(website)
	if norm.IsEmpty(name) {
		return Company{}, false, nil, invalid("nome da empresa vazio")
	}
	inKey, inDomain := norm.NameKey(name), ""
	if website != "" {
		if _, e := norm.ParseURL(website); e != nil {
			return Company{}, false, nil, invalid("site da empresa: %v", e)
		}
		inDomain = norm.CompanySite(website)
	}
	existing, err := r.companyRows(ctx, q)
	if err != nil {
		return Company{}, false, nil, err
	}
	addrs, err := r.addresses(ctx, q)
	if err != nil {
		return Company{}, false, nil, err
	}

	var same *companyRow
	var doubts, sharedOnly []companyRow
	bestRank := 0
	// Endereço "dominio/empresa" (dentro de um sistema de recrutamento) é só dela. Já um domínio
	// simples pode ser de um agregador que divulga vagas de várias empresas: só junta se o nome combina.
	strongAddr := strings.Contains(publishAddr, "/")
	for i := range existing {
		e := &existing[i]
		siteSame := inDomain != "" && e.domain == inDomain
		linkShared := publishAddr != "" && addrs[e.ID][publishAddr]
		sitesDiffer := inDomain != "" && e.domain != "" && inDomain != e.domain
		nameExact := inKey != "" && e.nameKey == inKey
		nameSimilar := !nameExact && norm.Similarity(inKey, e.nameKey) >= norm.NameSimilarityThreshold
		switch {
		case siteSame, linkShared && (strongAddr || (!sitesDiffer && (nameExact || nameSimilar))):
			if bestRank < 3 {
				same, bestRank = e, 3
			}
		case nameExact && !sitesDiffer:
			if bestRank < 2 {
				same, bestRank = e, 2
			}
		case linkShared:
			sharedOnly = append(sharedOnly, *e)
		case nameExact || nameSimilar:
			doubts = append(doubts, *e)
		}
	}
	if same != nil {
		c, err = r.getCompany(ctx, q, same.ID)
		if err != nil {
			return Company{}, false, nil, err
		}
		if c.Website == "" && website != "" { // aproveita para completar o site
			if _, err = q.ExecContext(ctx, `UPDATE companies SET website = ?, website_domain = ?, updated_at = ? WHERE owner_id = ? AND id = ?`,
				website, inDomain, r.ts(), r.owner, c.ID); err != nil {
				return Company{}, false, nil, err
			}
			c.Website = website
		}
		return c, false, nil, nil
	}
	now := r.ts()
	c = Company{ID: r.newID(), Name: name, Website: website, CreatedAt: now, UpdatedAt: now}
	if _, err = q.ExecContext(ctx, `INSERT INTO companies (id, owner_id, name, name_key, website, website_domain, notes, created_at, updated_at)
		VALUES (?,?,?,?,?,?,?,?,?)`, c.ID, r.owner, name, inKey, website, inDomain, "", now, now); err != nil {
		return Company{}, false, nil, err
	}
	for _, d := range doubts {
		warns = append(warns, Warning{
			Code:      "empresa_parecida",
			Message:   fmt.Sprintf("a empresa %q tem nome parecido com %q, mas o site não confirma que é a mesma; foram mantidas separadas", name, d.Name),
			RelatedID: d.ID,
		})
	}
	for _, d := range sharedOnly {
		warns = append(warns, Warning{
			Code:      "empresa_mesmo_endereco",
			Message:   fmt.Sprintf("a empresa %q divulga no mesmo endereço (%s) que %q, mas os nomes são diferentes; foram mantidas separadas (pode ser um site que divulga vagas de várias empresas)", name, publishAddr, d.Name),
			RelatedID: d.ID,
		})
	}
	return c, true, warns, nil
}

// CreateCompany cadastra uma empresa sem vaga, para o usuário poder observá-la. Se ela já
// existe (BR-005), devolve a que existe, com created falso.
func (r *Repo) CreateCompany(ctx context.Context, name, website string) (c Company, created bool, warns []Warning, err error) {
	err = r.tx(ctx, func(q querier) (e error) {
		if c, created, warns, e = r.ensureCompany(ctx, q, name, website, ""); e != nil || created {
			return e
		}
		_, e = r.keepListed(ctx, q, c.ID)
		return e
	})
	return
}

// FindCompanyByName devolve a empresa que já tem este nome, ou nil. Não cria nem altera
// nada: é o nome que CreateCompany, sem site, trataria como a mesma (BR-005). A sugerida, a
// recusada e a que só veio em e-mail não contam: adicioná-las é com AddCompanyByUser.
func (r *Repo) FindCompanyByName(ctx context.Context, name string) (out *Company, err error) {
	name = norm.Text(name)
	if norm.IsEmpty(name) {
		return nil, invalid("nome da empresa vazio")
	}
	key := norm.NameKey(name)
	err = r.read(ctx, func(q querier) error {
		hidden, e := r.emailOnlyCompanies(ctx, q)
		if e != nil {
			return e
		}
		rows, e := r.companyRows(ctx, q)
		if e != nil {
			return e
		}
		for _, row := range rows {
			if key != "" && row.nameKey == key && !hidden[row.ID] {
				c, e := r.getCompany(ctx, q, row.ID)
				if e != nil {
					return e
				}
				if c.Suggestion != "" {
					continue
				}
				out = &c
				return nil
			}
		}
		return nil
	})
	return
}

// AddCompanyLink guarda um link de pesquisa ou de divulgação da empresa.
// Repetir o mesmo endereço não duplica.
func (r *Repo) AddCompanyLink(ctx context.Context, companyID, label, rawURL, purpose, origin string) (l Link, err error) {
	if purpose == "" {
		purpose = "pesquisa"
	}
	if purpose != "pesquisa" && purpose != "divulgacao" {
		return Link{}, invalid("propósito do link deve ser pesquisa ou divulgacao")
	}
	key, e := norm.URLKey(rawURL)
	if e != nil {
		return Link{}, invalid("link: %v", e)
	}
	label = norm.Text(label)
	if norm.IsEmpty(label) {
		label = key
	}
	err = r.tx(ctx, func(q querier) error {
		if _, e := r.getCompany(ctx, q, companyID); e != nil {
			return e
		}
		return r.insertLink(ctx, q, companyID, label, rawURL, purpose, key, origin, &l)
	})
	return
}

func (r *Repo) insertLink(ctx context.Context, q querier, companyID, label, rawURL, purpose, key, origin string, out *Link) error {
	links, err := r.companyLinks(ctx, q, companyID)
	if err != nil {
		return err
	}
	for _, l := range links {
		if k, e := norm.URLKey(l.URL); e == nil && k == key && l.Purpose == purpose {
			*out = l
			return nil
		}
	}
	if origin == "" {
		origin = ActorUser
	}
	l := Link{ID: r.newID(), Label: label, URL: norm.Text(rawURL), Purpose: purpose, Origin: origin}
	if _, err := q.ExecContext(ctx, `INSERT INTO attachments (id, owner_id, company_id, kind, purpose, label, url, origin, created_at)
		VALUES (?,?,?,'link',?,?,?,?,?)`, l.ID, r.owner, companyID, purpose, label, l.URL, origin, r.ts()); err != nil {
		return err
	}
	*out = l
	return nil
}

// SetCompanyNotes grava as anotações de pesquisa da empresa.
func (r *Repo) SetCompanyNotes(ctx context.Context, companyID, notes string) error {
	return r.tx(ctx, func(q querier) error {
		res, err := q.ExecContext(ctx, `UPDATE companies SET notes = ?, updated_at = ? WHERE owner_id = ? AND id = ?`,
			notes, r.ts(), r.owner, companyID)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return fmt.Errorf("%w: empresa %s", ErrNotFound, companyID)
		}
		return nil
	})
}

// MergeCompanies une duas empresas do mesmo dono em uma única transação: move
// vagas, anexos/links, notas, found_jobs e fontes de dropID para keepID, mantém
// a observação se qualquer uma for observada, e apaga dropID.
func (r *Repo) MergeCompanies(ctx context.Context, keepID, dropID string) (d CompanyDetail, err error) {
	keepID, dropID = strings.TrimSpace(keepID), strings.TrimSpace(dropID)
	if keepID == "" || dropID == "" {
		return CompanyDetail{}, invalid("informe keep_id e other_id")
	}
	if keepID == dropID {
		return CompanyDetail{}, invalid("não é possível unir uma empresa com ela mesma")
	}
	err = r.tx(ctx, func(q querier) error {
		keep, e := r.getCompany(ctx, q, keepID)
		if e != nil {
			return e
		}
		drop, e := r.getCompany(ctx, q, dropID)
		if e != nil {
			return e
		}
		stmts := []string{
			`UPDATE jobs SET company_id = ? WHERE owner_id = ? AND company_id = ?`,
			`UPDATE attachments SET company_id = ? WHERE owner_id = ? AND company_id = ?`,
			`UPDATE company_ratings SET company_id = ? WHERE owner_id = ? AND company_id = ?`,
			`UPDATE found_jobs SET company_id = ? WHERE owner_id = ? AND company_id = ?`,
		}
		// se uma das duas não veio só de e-mail, a que fica também não
		stmts = append(stmts, `UPDATE companies SET from_email = min(from_email,
			(SELECT d.from_email FROM companies d WHERE d.owner_id = companies.owner_id AND d.id = ?3)) WHERE id = ?1 AND owner_id = ?2`)
		for _, stmt := range stmts {
			if _, e = q.ExecContext(ctx, stmt, keepID, r.owner, dropID); e != nil {
				return e
			}
		}
		// Evita violar UNIQUE (owner_id, company_id, url) quando ambas têm a mesma fonte.
		if _, e = q.ExecContext(ctx, `DELETE FROM company_sources
			WHERE owner_id = ? AND company_id = ?
			  AND url IN (SELECT url FROM company_sources WHERE owner_id = ? AND company_id = ?)`,
			r.owner, dropID, r.owner, keepID); e != nil {
			return e
		}
		if _, e = q.ExecContext(ctx, `UPDATE company_sources SET company_id = ? WHERE owner_id = ? AND company_id = ?`,
			keepID, r.owner, dropID); e != nil {
			return e
		}
		// A recusa vale para a empresa que fica, e a sugestão em aberto passa para ela (BR-055).
		if _, e = q.ExecContext(ctx, `UPDATE companies SET (suggestion, suggestion_reason, suggestion_page, suggested_at, refused_at) =
			(SELECT CASE WHEN d.refused_at <> '' OR companies.refused_at <> '' THEN '' ELSE d.suggestion END, d.suggestion_reason,
				d.suggestion_page, d.suggested_at, CASE WHEN companies.refused_at <> '' THEN companies.refused_at ELSE d.refused_at END
				FROM companies d WHERE d.owner_id = ?1 AND d.id = ?2)
			WHERE owner_id = ?1 AND id = ?3 AND suggestion = ''`, r.owner, dropID, keepID); e != nil {
			return e
		}
		if _, e = q.ExecContext(ctx, `UPDATE companies SET
			refused_at = CASE WHEN refused_at <> '' THEN refused_at ELSE (SELECT refused_at FROM companies WHERE owner_id = ?1 AND id = ?2) END
			WHERE owner_id = ?1 AND id = ?3`, r.owner, dropID, keepID); e != nil {
			return e
		}
		if _, e = q.ExecContext(ctx, `UPDATE companies SET suggestion = '' WHERE owner_id = ? AND id = ? AND suggestion = ? AND refused_at <> ''`,
			r.owner, keepID, suggestionOpen); e != nil {
			return e
		}
		// Observada se qualquer uma for.
		watch := keep
		if drop.Watched && !keep.Watched {
			watch = drop
		}
		if _, e = q.ExecContext(ctx, `UPDATE companies SET watched = ?, watch_changed_by = ?, updated_at = ?
			WHERE owner_id = ? AND id = ?`, watch.Watched, watch.WatchChangedBy, r.ts(), r.owner, keepID); e != nil {
			return e
		}
		if watch.Watched {
			if e = r.endSuggestion(ctx, q, keepID); e != nil {
				return e
			}
		}
		if _, e = q.ExecContext(ctx, `DELETE FROM companies WHERE owner_id = ? AND id = ?`, r.owner, dropID); e != nil {
			return e
		}
		return r.loadCompanyDetail(ctx, q, keepID, &d)
	})
	return
}
