package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/victor-lis-bronzo/professional-hub/internal/norm"
)

// Escopo de uma avaliação da empresa. Crítica de outro setor não barra (conta como sem dado).
const (
	ScopeGeneral   = "geral"
	ScopeTI        = "ti"
	ScopeOtherDept = "outro_setor"
	ScopeUnknown   = "nao_se_sabe"
)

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
			return nil, invalid("a nota de %s precisa de justificativa: diga em que se baseou (cite as fontes e o que viu nelas)", kind)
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
func (r *Repo) currentRatings(ctx context.Context, q querier, companyIDs ...string) (map[string]map[string]CompanyRating, error) {
	out := map[string]map[string]CompanyRating{}
	seen := make(map[string]bool, len(companyIDs))
	ids := make([]any, 0, len(companyIDs)+1)
	ids = append(ids, r.owner)
	placeholders := make([]string, 0, len(companyIDs))
	for _, id := range companyIDs {
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		ids = append(ids, id)
		placeholders = append(placeholders, "?")
	}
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
