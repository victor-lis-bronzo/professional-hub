package store

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"slices"
)

// ReadJob é o que o hub guardou de uma vaga lida, para o filtro ler de novo. Description
// vazia: o anúncio não tinha texto, ou ele já foi apagado. CutLater: passou pela leitura e só
// saiu depois, por uma mudança nas escolhas.
type ReadJob struct {
	Title, Description, Facts, Posting, CutKind, Reason string
	CutLater                                            bool
}

// Verdict é o que o filtro diz hoje de uma vaga já lida; CutKind vazio, ela passa.
type Verdict struct {
	CutKind, Reason string
	InDoubt         bool
}

// Judge é o filtro da coleta. Vem de fora porque o coletor é quem depende desta camada.
type Judge func(ReadJob, Preferences) (Verdict, error)

// Effect é o que aplicar as escolhas faz com as vagas já lidas: quantas cortadas voltam às
// novas e quantas novas saem. Token vale só para esse dono, essas escolhas e essas vagas.
type Effect struct {
	Back  int    `json:"back"`
	Leave int    `json:"leave"`
	Token string `json:"token"`
}

// StaleEffect recusa uma aplicação cuja prévia não vale mais, e leva os números de agora.
type StaleEffect struct{ Effect }

func (*StaleEffect) Error() string {
	return "a prévia não vale mais: confira os números e confirme de novo"
}

// transition é a mudança de uma vaga lida.
type transition struct {
	ID, State, CutKind, Reason string
	InDoubt                    bool
}

// PreviewPreferences conta o que mudaria nas vagas já lidas, sem mudar nada.
func (r *Repo) PreviewPreferences(ctx context.Context, in PreferencesInput) (out Effect, err error) {
	err = r.read(ctx, func(q querier) error {
		before, e := r.getPreferences(ctx, q)
		if e != nil {
			return e
		}
		after, e := choose(before, in)
		if e != nil {
			return e
		}
		out, _, e = r.effect(ctx, q, before, after, in.Judge)
		return e
	})
	return
}

// cutGroupChanged diz se as opções do grupo que fez o corte mudaram.
func cutGroupChanged(kind string, a, b Preferences) bool {
	switch kind {
	case "area":
		return !slices.Equal(a.Areas, b.Areas)
	case "nivel":
		return !slices.Equal(a.Levels, b.Levels)
	case "contrato":
		return !slices.Equal(a.Contracts, b.Contracts)
	}
	return !slices.Equal(a.Modes, b.Modes) || !slices.Equal(a.Cities, b.Cities)
}

// effect lê de novo, com as escolhas de after, as vagas em que ninguém mexeu (BR-050): as
// cortadas pelo hub e as novas que o usuário não trouxe de volta, sem interesse, sem o "não
// serve" do agente, sem nota e ainda não registradas. Qualquer outro estado fica fora.
func (r *Repo) effect(ctx context.Context, q querier, before, after Preferences, judge Judge) (out Effect, changes []transition, err error) {
	rows, err := q.QueryContext(ctx, `SELECT f.id, f.state, f.title, f.description, f.facts, f.posting, f.cut_kind, f.reason, f.cut_at <> '', f.in_doubt
		FROM found_jobs f
		WHERE f.owner_id = ? AND (f.state = ? AND f.cut_kind <> '' OR f.state = ? AND f.cut_kind = '')
		  AND f.facts <> '' AND f.brought_back_at = '' AND f.compat_score IS NULL
		  AND f.interest_at = '' AND f.unfit_at = ''
		  AND NOT EXISTS (SELECT 1 FROM jobs j WHERE j.owner_id = f.owner_id AND j.url_key = f.url_key)
		ORDER BY f.id`, r.owner, FoundFiltered, FoundNew)
	if err != nil {
		return out, nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var t transition
		var j ReadJob
		if err := rows.Scan(&t.ID, &t.State, &j.Title, &j.Description, &j.Facts, &j.Posting, &j.CutKind, &j.Reason, &j.CutLater, &t.InDoubt); err != nil {
			return out, nil, err
		}
		v, err := judge(j, after)
		if err != nil {
			return out, nil, err
		}
		switch {
		case t.State == FoundFiltered && v.CutKind == "":
			// sem o texto, ou sem os campos que o contrato e o lugar leem, só o critério que
			// cortou pode devolver a vaga
			partial := j.Description == "" || j.Posting == "" && (j.CutKind == "contrato" || j.CutKind == "lugar")
			if partial && !cutGroupChanged(j.CutKind, before, after) {
				continue
			}
			t.State = FoundNew
			out.Back++
		case t.State == FoundFiltered:
			if v.CutKind == j.CutKind && v.Reason == j.Reason {
				continue
			}
		case v.CutKind != "":
			t.State = FoundFiltered
			out.Leave++
		case v.InDoubt == t.InDoubt:
			continue
		}
		t.CutKind, t.Reason, t.InDoubt = v.CutKind, v.Reason, v.InDoubt
		changes = append(changes, t)
	}
	if err := rows.Err(); err != nil {
		return out, nil, err
	}
	after.UpdatedAt, after.UpdatedBy = "", ""
	b, err := json.Marshal([]any{r.owner, before, after, changes})
	if err != nil {
		return out, nil, err
	}
	sum := sha256.Sum256(b)
	out.Token = hex.EncodeToString(sum[:])
	return out, changes, nil
}

// applyChanges grava as mudanças. As buscas passadas não mudam: "trazida de volta" é só a
// ação do usuário (BR-049).
func (r *Repo) applyChanges(ctx context.Context, q querier, changes []transition) error {
	now := r.ts()
	for _, t := range changes {
		// à direita do "=", state ainda é o de antes
		if _, err := q.ExecContext(ctx, `UPDATE found_jobs SET state = ?1, cut_kind = ?2, reason = ?3, in_doubt = ?4,
			cut_at = CASE WHEN ?1 = 'nova' THEN '' WHEN state = 'nova' THEN ?5 ELSE cut_at END,
			updated_at = CASE WHEN state <> ?1 THEN ?5 ELSE updated_at END
			WHERE owner_id = ?6 AND id = ?7`, t.State, t.CutKind, t.Reason, t.InDoubt, now, r.owner, t.ID); err != nil {
			return err
		}
	}
	return nil
}
