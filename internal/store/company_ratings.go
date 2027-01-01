package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/victor-lis-bronzo/professional-hub/internal/norm"
)

// Escopo de uma avaliação da empresa. Crítica de outro setor não barra (conta como sem dado).
// ScopeThisJob é usado só no registro/avaliação de vaga para gravar exceção daquele time.
const (
	ScopeGeneral   = "geral"
	ScopeTI        = "ti"
	ScopeOtherDept = "outro_setor"
	ScopeUnknown   = "nao_se_sabe"
	ScopeThisJob   = "esta_vaga"
)

// CompanyDetail reúne o que o hub sabe sobre uma empresa: dados, notas atuais,
// histórico de notas, vagas passadas e candidaturas com status.
type CompanyDetail struct {
	Company       Company                  `json:"company"`
	Ratings       map[string]CompanyRating `json:"ratings"`
	RatingHistory []CompanyRating          `json:"rating_history"`
	Jobs          []Job                    `json:"jobs"`
	Applications  []Application            `json:"applications"`
}

// CompanySummary resume uma empresa para a listagem da interface.
type CompanySummary struct {
	Company
	Ratings          map[string]CompanyRating `json:"ratings"`
	JobCount         int                      `json:"job_count"`
	ApplicationCount int                      `json:"application_count"`
	ApprovedCount    int                      `json:"approved_count"`
	// ReviewCount são as vagas para decidir; a barrada pelo mínimo não está para decidir.
	ReviewCount int `json:"review_count"`
}

// Origem efetiva de um ponto no encaixe da vaga.
const (
	PointSourceJob     = "vaga"
	PointSourceCompany = "empresa"
)

// CompanyRating é uma nota de um ponto da empresa (horário, benefícios ou reputação).
type CompanyRating struct {
	ID        string `json:"id"`
	CompanyID string `json:"company_id"`
	Kind      string `json:"kind"` // horario | beneficios | qualidade
	Score     *int   `json:"score"`
	Note      string `json:"note"`
	Origin    string `json:"origin"` // agente | usuario
	Scope     string `json:"scope"`  // geral | ti | outro_setor | nao_se_sabe
	CreatedAt string `json:"created_at"`
}

func validCompanyRatingKind(kind string) bool {
	return kind == RatingHours || kind == RatingBenefits || kind == RatingQuality
}

func validRatingScope(scope string) bool {
	return scope == ScopeGeneral || scope == ScopeTI || scope == ScopeOtherDept || scope == ScopeUnknown
}

// rateCompany grava uma nova linha no histórico append-only company_ratings.
// Quando o agente tenta sobrescrever uma nota atual do usuário, nada é gravado e
// o aviso nota_do_usuario é devolvido. Para o usuário, score nulo e nota vazia
// significam "limpar": notas anteriores do usuário são ignoradas e as do agente
// voltam a valer.
func (r *Repo) rateCompany(ctx context.Context, q querier, companyID, kind string, v Rating, scope, actor string) (*Warning, error) {
	if !validCompanyRatingKind(kind) {
		return nil, invalid("tipo de nota da empresa %q desconhecido (use %q, %q ou %q)", kind, RatingHours, RatingBenefits, RatingQuality)
	}
	if scope == "" {
		scope = ScopeUnknown
	}
	if !validRatingScope(scope) {
		return nil, invalid("escopo de nota %q desconhecido (use %q, %q, %q ou %q)", scope, ScopeGeneral, ScopeTI, ScopeOtherDept, ScopeUnknown)
	}
	if actor != ActorAgent && actor != ActorUser {
		return nil, invalid("ator %q inválido para nota da empresa (use %q ou %q)", actor, ActorAgent, ActorUser)
	}
	note := strings.TrimSpace(norm.Text(v.Note))
	if v.Score != nil {
		if *v.Score < 0 || *v.Score > 10 {
			return nil, invalid("a nota vai de 0 a 10 (recebi %d)", *v.Score)
		}
		if note == "" {
			return nil, invalid("a nota de %s precisa de justificativa: diga em que se baseou (cite onde viu e o que viu)", kind)
		}
	}

	var exists int
	if err := q.QueryRowContext(ctx, `SELECT 1 FROM companies WHERE owner_id = ? AND id = ?`, r.owner, companyID).Scan(&exists); errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("%w: empresa %s", ErrNotFound, companyID)
	} else if err != nil {
		return nil, err
	}

	if actor == ActorAgent {
		cur, err := r.currentRatings(ctx, q, companyID)
		if err != nil {
			return nil, err
		}
		if existing, ok := cur[companyID][kind]; ok && existing.Origin == ActorUser {
			return &Warning{
				Code:    "nota_do_usuario",
				Message: "a nota de " + kind + " foi corrigida pelo usuário e continua valendo",
			}, nil
		}
	}

	_, err := q.ExecContext(ctx, `INSERT INTO company_ratings
		(id, owner_id, company_id, kind, score, note, origin, scope, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		r.newID(), r.owner, companyID, kind, v.Score, note, actor, scope, r.ts())
	return nil, err
}

// currentRatings carrega, em uma única consulta, a nota atual de cada ponto para
// as empresas informadas. Regra por (empresa, ponto):
//  1. última linha de origem usuario; se for score nulo e nota vazia ("limpa"),
//     ignora as linhas anteriores do usuário e deixa valer o agente;
//  2. senão, última linha de origem agente cujo escopo não seja outro_setor;
//  3. senão, sem dado (ausente do mapa).
func uniqueIDArgs(owner string, companyIDs []string) ([]any, []string) {
	seen := make(map[string]bool, len(companyIDs))
	ids := make([]any, 0, len(companyIDs)+1)
	ids = append(ids, owner)
	placeholders := make([]string, 0, len(companyIDs))
	for _, id := range companyIDs {
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		ids = append(ids, id)
		placeholders = append(placeholders, "?")
	}
	return ids, placeholders
}

func (r *Repo) currentRatings(ctx context.Context, q querier, companyIDs ...string) (map[string]map[string]CompanyRating, error) {
	out := map[string]map[string]CompanyRating{}
	ids, placeholders := uniqueIDArgs(r.owner, companyIDs)
	if len(placeholders) == 0 {
		return out, nil
	}

	rows, err := q.QueryContext(ctx, `SELECT id, company_id, kind, score, note, origin, scope, created_at
		FROM company_ratings
		WHERE owner_id = ? AND company_id IN (`+strings.Join(placeholders, ",")+`)
		ORDER BY created_at DESC, id DESC`, ids...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	type key struct{ companyID, kind string }
	type resolved struct {
		userDecided bool
		user        *CompanyRating
		agent       *CompanyRating
	}
	state := map[key]*resolved{}

	for rows.Next() {
		var cr CompanyRating
		if err := rows.Scan(&cr.ID, &cr.CompanyID, &cr.Kind, &cr.Score, &cr.Note, &cr.Origin, &cr.Scope, &cr.CreatedAt); err != nil {
			return nil, err
		}
		k := key{cr.CompanyID, cr.Kind}
		st := state[k]
		if st == nil {
			st = &resolved{}
			state[k] = st
		}
		if cr.Origin == ActorUser {
			if !st.userDecided {
				st.userDecided = true
				if cr.Score != nil || strings.TrimSpace(cr.Note) != "" {
					cp := cr
					st.user = &cp
				}
			}
			continue
		}
		if cr.Origin == ActorAgent && cr.Scope != ScopeOtherDept && st.agent == nil {
			cp := cr
			st.agent = &cp
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	for k, st := range state {
		var pick *CompanyRating
		if st.user != nil {
			pick = st.user
		} else if st.agent != nil {
			pick = st.agent
		}
		if pick == nil {
			continue
		}
		if out[k.companyID] == nil {
			out[k.companyID] = map[string]CompanyRating{}
		}
		out[k.companyID][k.kind] = *pick
	}
	return out, nil
}

func scopeOrDefault(scopes map[string]string, kind string) string {
	if scopes == nil || scopes[kind] == "" {
		return ScopeUnknown
	}
	return scopes[kind]
}

// GetCompanyDetail devolve os dados da empresa, notas atuais (com escopo, origem e data),
// vagas passadas e candidaturas com status. Busca por company_id ou company_name.
func (r *Repo) GetCompanyDetail(ctx context.Context, id, name string) (d CompanyDetail, err error) {
	err = r.read(ctx, func(q querier) error {
		var companyID string
		switch {
		case strings.TrimSpace(id) != "":
			companyID = strings.TrimSpace(id)
		case !norm.IsEmpty(name):
			key := norm.NameKey(name)
			err := q.QueryRowContext(ctx, `SELECT id FROM companies WHERE owner_id = ? AND name_key = ? ORDER BY id LIMIT 1`,
				r.owner, key).Scan(&companyID)
			if errors.Is(err, sql.ErrNoRows) {
				return fmt.Errorf("%w: empresa %q", ErrNotFound, norm.Text(name))
			}
			if err != nil {
				return err
			}
		default:
			return invalid("informe company_id ou company_name")
		}
		return r.loadCompanyDetail(ctx, q, companyID, &d)
	})
	return
}

func (r *Repo) loadCompanyDetail(ctx context.Context, q querier, companyID string, d *CompanyDetail) error {
	var err error
	if d.Company, err = r.getCompany(ctx, q, companyID); err != nil {
		return err
	}
	byCompany, err := r.currentRatings(ctx, q, companyID)
	if err != nil {
		return err
	}
	d.Ratings = byCompany[companyID]
	if d.Ratings == nil {
		d.Ratings = map[string]CompanyRating{}
	}
	if d.RatingHistory, err = r.companyRatingHistory(ctx, q, companyID); err != nil {
		return err
	}
	d.Jobs, err = r.queryJobs(ctx, q, `AND j.company_id = ? ORDER BY j.id DESC`, companyID)
	if err != nil {
		return err
	}
	if d.Jobs == nil {
		d.Jobs = []Job{}
	}
	ps := make([]*Job, len(d.Jobs))
	for i := range d.Jobs {
		ps[i] = &d.Jobs[i]
	}
	if err = r.withFit(ctx, q, ps...); err != nil {
		return err
	}
	d.Applications, err = r.queryApplications(ctx, q, false, `AND j.company_id = ? ORDER BY a.id DESC`, companyID)
	if err != nil {
		return err
	}
	if d.Applications == nil {
		d.Applications = []Application{}
	}
	return nil
}

// setCompanySizeOnCompany grava o tamanho diretamente na empresa (companies.size).
// O agente não sobrescreve um tamanho corrigido pelo usuário.
func (r *Repo) setCompanySizeOnCompany(ctx context.Context, q querier, companyID, size, actor string) (kept bool, err error) {
	if size != "" && size != SizeOther {
		c, err := r.getCriteria(ctx, q, `AND id = ?`, size)
		if err != nil && !errors.Is(err, ErrNotFound) {
			return false, err
		}
		if err != nil || c.Role != RoleSize {
			return false, invalid("tamanho da empresa %q desconhecido: use o id de um critério de tamanho, %q ou vazio", size, SizeOther)
		}
	}
	var cur, origin string
	if err = q.QueryRowContext(ctx, `SELECT size, size_origin FROM companies WHERE owner_id = ? AND id = ?`, r.owner, companyID).Scan(&cur, &origin); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, fmt.Errorf("%w: empresa %s", ErrNotFound, companyID)
		}
		return false, err
	}
	if cur == size {
		return false, nil
	}
	if actor == ActorAgent && origin == ActorUser {
		return true, nil
	}
	if size == "" {
		actor = ""
	}
	_, err = q.ExecContext(ctx, `UPDATE companies SET size = ?, size_origin = ?, updated_at = ? WHERE owner_id = ? AND id = ?`,
		size, actor, r.ts(), r.owner, companyID)
	return false, err
}

// RateCompanyMany grava notas da empresa (com escopo) e/ou tamanho da empresa.
// Salva mesmo abaixo do mínimo. O agente não sobrescreve nota ou tamanho corrigido pelo usuário.
func (r *Repo) RateCompanyMany(ctx context.Context, companyID string, ratings map[string]Rating, scopes map[string]string, size *string, actor string) (d CompanyDetail, warns []Warning, err error) {
	if len(ratings) == 0 && size == nil {
		return CompanyDetail{}, nil, invalid("envie ao menos uma nota (0 a 10) com a justificativa, o texto de um ponto sem dado ou o tamanho da empresa")
	}
	err = r.tx(ctx, func(q querier) error {
		if _, e := r.getCompany(ctx, q, companyID); e != nil {
			return e
		}
		for kind, v := range ratings {
			w, e := r.rateCompany(ctx, q, companyID, kind, v, scopeOrDefault(scopes, kind), actor)
			if e != nil {
				return e
			}
			if w != nil {
				warns = append(warns, *w)
			}
		}
		if size != nil {
			kept, e := r.setCompanySizeOnCompany(ctx, q, companyID, *size, actor)
			if e != nil {
				return e
			}
			if kept {
				warns = append(warns, Warning{Code: "tamanho_do_usuario", Message: "o tamanho da empresa foi corrigido pelo usuário e continua valendo"})
			}
		}
		return r.loadCompanyDetail(ctx, q, companyID, &d)
	})
	return
}

func (r *Repo) companyRatingHistory(ctx context.Context, q querier, companyID string) ([]CompanyRating, error) {
	rows, err := q.QueryContext(ctx, `SELECT id, company_id, kind, score, note, origin, scope, created_at
		FROM company_ratings
		WHERE owner_id = ? AND company_id = ?
		ORDER BY created_at DESC, id DESC`, r.owner, companyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []CompanyRating{}
	for rows.Next() {
		var cr CompanyRating
		if err := rows.Scan(&cr.ID, &cr.CompanyID, &cr.Kind, &cr.Score, &cr.Note, &cr.Origin, &cr.Scope, &cr.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, cr)
	}
	return out, rows.Err()
}

func (r *Repo) companyJobCounts(ctx context.Context, q querier, companyIDs ...string) (map[string]int, error) {
	out := map[string]int{}
	ids, placeholders := uniqueIDArgs(r.owner, companyIDs)
	if len(placeholders) == 0 {
		return out, nil
	}
	rows, err := q.QueryContext(ctx, `SELECT company_id, COUNT(*)
		FROM jobs
		WHERE owner_id = ? AND deleted_at IS NULL AND company_id IN (`+strings.Join(placeholders, ",")+`)
		GROUP BY company_id`, ids...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		var n int
		if err := rows.Scan(&id, &n); err != nil {
			return nil, err
		}
		out[id] = n
	}
	return out, rows.Err()
}

func (r *Repo) companyAppCounts(ctx context.Context, q querier, companyIDs ...string) (map[string]int, error) {
	out := map[string]int{}
	ids, placeholders := uniqueIDArgs(r.owner, companyIDs)
	if len(placeholders) == 0 {
		return out, nil
	}
	rows, err := q.QueryContext(ctx, `SELECT j.company_id, COUNT(*)
		FROM applications a
		JOIN jobs j ON j.owner_id = a.owner_id AND j.id = a.job_id
		WHERE a.owner_id = ? AND j.deleted_at IS NULL AND j.company_id IN (`+strings.Join(placeholders, ",")+`)
		GROUP BY j.company_id`, ids...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		var n int
		if err := rows.Scan(&id, &n); err != nil {
			return nil, err
		}
		out[id] = n
	}
	return out, rows.Err()
}

// ListCompanySummaries devolve as empresas do dono com notas atuais, tamanho,
// nota pessoal e contagens de vagas e candidaturas.
func (r *Repo) ListCompanySummaries(ctx context.Context) (out []CompanySummary, err error) {
	out = []CompanySummary{}
	err = r.read(ctx, func(q querier) error {
		rows, e := r.companyRows(ctx, q)
		if e != nil {
			return e
		}
		hidden, e := r.hiddenCompanies(ctx, q)
		if e != nil {
			return e
		}
		rows = slices.DeleteFunc(rows, func(c companyRow) bool { return hidden[c.ID] })
		if len(rows) == 0 {
			return nil
		}
		ids := make([]string, len(rows))
		for i, c := range rows {
			ids[i] = c.ID
		}
		ratingsByCompany, e := r.currentRatings(ctx, q, ids...)
		if e != nil {
			return e
		}
		jobCounts, e := r.companyJobCounts(ctx, q, ids...)
		if e != nil {
			return e
		}
		appCounts, e := r.companyAppCounts(ctx, q, ids...)
		if e != nil {
			return e
		}
		open, e := r.queryJobs(ctx, q, `AND j.status IN (?, ?)`, JobApproved, JobToReview)
		if e != nil {
			return e
		}
		ru, e := r.loadRules(ctx, q)
		if e != nil {
			return e
		}
		approved, review := map[string]int{}, map[string]int{}
		for _, j := range open {
			switch {
			case j.Status == JobApproved:
				approved[j.CompanyID]++
			case ru.fit(j, ratingsByCompany[j.CompanyID]).Group != GroupBelow:
				review[j.CompanyID]++
			}
		}
		for _, row := range rows {
			full, e2 := r.getCompany(ctx, q, row.ID)
			if e2 != nil {
				return e2
			}
			ratings := ratingsByCompany[row.ID]
			if ratings == nil {
				ratings = map[string]CompanyRating{}
			}
			out = append(out, CompanySummary{
				Company:          full,
				Ratings:          ratings,
				JobCount:         jobCounts[row.ID],
				ApplicationCount: appCounts[row.ID],
				ApprovedCount:    approved[row.ID],
				ReviewCount:      review[row.ID],
			})
		}
		return nil
	})
	return
}

// RateCompanyMine grava (ou, com score nulo, limpa) a nota pessoal do usuário na empresa.
func (r *Repo) RateCompanyMine(ctx context.Context, companyID string, score *int, note string) (d CompanyDetail, err error) {
	note = strings.TrimSpace(norm.Text(note))
	if score != nil {
		if *score < 0 || *score > 10 {
			return CompanyDetail{}, invalid("a nota vai de 0 a 10 (recebi %d)", *score)
		}
	} else {
		note = ""
	}
	err = r.tx(ctx, func(q querier) error {
		res, e := q.ExecContext(ctx, `UPDATE companies SET my_score = ?, my_note = ?, updated_at = ? WHERE owner_id = ? AND id = ?`,
			score, note, r.ts(), r.owner, companyID)
		if e != nil {
			return e
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return fmt.Errorf("%w: empresa %s", ErrNotFound, companyID)
		}
		return r.loadCompanyDetail(ctx, q, companyID, &d)
	})
	return
}
