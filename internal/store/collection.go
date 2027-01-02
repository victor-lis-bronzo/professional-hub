package store

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/victor-lis-bronzo/professional-hub/internal/norm"
)

// CollectedJob é uma vaga lida pelo coletor, com a ficha já em JSON. Reason diz por que
// ela foi cortada, e CutKind o tipo do corte; vazios, ela é nova. InDoubt: o título não diz
// a área (BR-048).
type CollectedJob struct {
	Title       string
	URL         string
	Location    string
	Description string
	Facts       string
	Summary     string // o resumo, em JSON
	Posting     string // o que a plataforma informou em campo próprio, em JSON
	Reason      string
	CutKind     string
	InDoubt     bool
}

// SourcesToCollect lista as fontes que o coletor deve ler agora, da leitura mais antiga para
// a mais nova: ativas, de empresa observada, com leitor e no horário escolhido. Só a leitura do
// coletor conta: a verificação registrada pelo agente não adia a dele.
func (r *Repo) SourcesToCollect(ctx context.Context) (out []CompanySource, err error) {
	all, err := r.ListWatchlist(ctx, false)
	if err != nil {
		return nil, err
	}
	sch, _, err := r.currentSchedule(ctx)
	if err != nil {
		return nil, err
	}
	now := r.s.now().UTC()
	for _, e := range all {
		if e.Platform != SourcePlatformPage && sch.due(e.CollectedAt, e.CollectFailed, now) {
			out = append(out, e.CompanySource)
		}
	}
	// o horário gravado tem largura fixa: a ordem do texto é a do tempo
	slices.SortStableFunc(out, func(a, b CompanySource) int { return strings.Compare(a.CollectedAt, b.CollectedAt) })
	return out, nil
}

// UnknownURLs devolve, sem repetir, os endereços que ainda não estão no hub. Vaga na
// lixeira conta como conhecida: o usuário já a dispensou.
func (r *Repo) UnknownURLs(ctx context.Context, urls []string) (out []string, err error) {
	seen := map[string]bool{}
	err = r.read(ctx, func(q querier) error {
		for _, u := range urls {
			key, e := norm.URLKey(u)
			if e != nil {
				return invalid("a página trouxe uma vaga com endereço inválido")
			}
			if seen[key] {
				continue
			}
			seen[key] = true
			var known bool
			if e := q.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM jobs WHERE owner_id = ?1 AND url_key = ?2)
				OR EXISTS (SELECT 1 FROM found_jobs WHERE owner_id = ?1 AND url_key = ?2)`, r.owner, key).Scan(&known); e != nil {
				return e
			}
			if !known {
				out = append(out, u)
			}
		}
		return nil
	})
	return
}

// RecordCollection guarda, de uma vez só, as vagas novas de uma leitura e a situação da
// fonte. count é quantas vagas a fonte publicou, já conhecidas ou não. A mesma vaga em outro
// endereço não entra de novo (BR-052). A leitura entra na busca do dia (BR-049).
func (r *Repo) RecordCollection(ctx context.Context, sourceID string, count int, jobs []CollectedJob) error {
	return r.recordCollection(ctx, sourceID, count, jobs, "", func(q querier, src CompanySource) error {
		return r.saveSourceCheck(ctx, q, src, true, count, "")
	})
}

// RecordPartialCollection guarda uma leitura que não chegou ao fim da lista (BR-051): as
// vagas entram, a fonte fica marcada e o costume dela não muda. Ela não conta como leitura
// boa, e é tentada de novo como uma falha. announced zero é total desconhecido.
func (r *Repo) RecordPartialCollection(ctx context.Context, sourceID string, count, announced int, jobs []CollectedJob) error {
	return r.recordCollection(ctx, sourceID, count, jobs, ProblemPartial, func(q querier, src CompanySource) error {
		_, err := q.ExecContext(ctx, `UPDATE company_sources
			SET last_checked_at = ?, last_result = ?, last_count = ?, error_text = '', partial = 1, announced_count = ?
			WHERE owner_id = ? AND id = ?`, r.ts(), SourceResultOK, count, max(announced, 0), r.owner, src.ID)
		return err
	})
}

func (r *Repo) recordCollection(ctx context.Context, sourceID string, count int, jobs []CollectedJob, problem string, check func(querier, CompanySource) error) error {
	return r.tx(ctx, func(q querier) error {
		src, e := r.getCompanySource(ctx, q, sourceID)
		if e != nil {
			return e
		}
		read := pageReading{count: count, problem: problem}
		if read.inserted, e = r.insertRead(ctx, q, src, jobs, ""); e != nil {
			return e
		}
		if e := r.recordSearch(ctx, q, src, read); e != nil {
			return e
		}
		if e := check(q, src); e != nil {
			return e
		}
		return r.markCollected(ctx, q, src.ID, problem != "")
	})
}

// insertRead guarda as vagas de uma leitura que o hub ainda não tem e devolve os ids delas.
// foundBy diz quem leu: vazio, o hub; FoundByClaude, o agente na varrida.
func (r *Repo) insertRead(ctx context.Context, q querier, src CompanySource, jobs []CollectedJob, foundBy string) ([]string, error) {
	var e error
	now := r.ts()
	var inserted []string
	var known listings
	if len(jobs) > 0 {
		if known, e = r.companyListings(ctx, q, src); e != nil {
			return nil, e
		}
	}
	for _, j := range jobs {
		key, e := norm.URLKey(j.URL)
		if e != nil {
			return nil, invalid("endereço da vaga: %v", e)
		}
		// a mesma vaga em outro endereço não entra de novo: conta como já vista (BR-052)
		if same := known.match(j); same != nil {
			var taken bool
			if e := q.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM jobs WHERE owner_id = ?1 AND url_key = ?2)
				OR EXISTS (SELECT 1 FROM found_jobs WHERE owner_id = ?1 AND url_key = ?2)`, r.owner, key).Scan(&taken); e != nil {
				return nil, e
			}
			if !taken && norm.IsJobBoard(same.url) && !norm.IsJobBoard(j.URL) {
				if e := r.keepCompanyPage(ctx, q, src, same, j, key); e != nil {
					return nil, e
				}
			}
			continue
		}
		state := FoundNew
		if j.Reason != "" {
			state = FoundFiltered
		}
		// o agente pode ter registrado a mesma vaga durante a leitura
		id := r.newID()
		res, e := q.ExecContext(ctx, `INSERT INTO found_jobs
			(id, owner_id, company_id, title, url, url_key, location, description, state, reason, cut_kind, in_doubt, source_id, facts, summary, posting, found_by, created_at, updated_at)
			SELECT ?,?,?,?,?,?,?,?,?,?,?,?,NULLIF(?, ''),?,?,?,?,?,?
			WHERE NOT EXISTS (SELECT 1 FROM jobs WHERE owner_id = ? AND url_key = ?)
			ON CONFLICT (owner_id, url_key) DO NOTHING`,
			id, r.owner, src.CompanyID, norm.Text(j.Title), norm.Text(j.URL), key, j.Location, j.Description, state, j.Reason, j.CutKind, j.InDoubt, src.ID, j.Facts, j.Summary, j.Posting, foundBy, now, now,
			r.owner, key)
		if e != nil {
			return nil, e
		}
		if n, e := res.RowsAffected(); e != nil {
			return nil, e
		} else if n > 0 {
			inserted = append(inserted, id)
			known.add(j.Title, &listing{id: id, url: norm.Text(j.URL), place: vacancyPlace(j.Location, j.Facts, j.Posting, j.Reason)})
		}
	}
	return inserted, nil
}

// RecordCollectionError guarda a falha de uma leitura do coletor, na fonte e na busca do dia.
func (r *Repo) RecordCollectionError(ctx context.Context, sourceID, errText string) error {
	return r.tx(ctx, func(q querier) error {
		src, e := r.getCompanySource(ctx, q, sourceID)
		if e != nil {
			return e
		}
		if e := r.saveSourceCheck(ctx, q, src, false, 0, errText); e != nil {
			return e
		}
		if e := r.recordSearch(ctx, q, src, pageReading{problem: ProblemFailed, errText: norm.Text(errText)}); e != nil {
			return e
		}
		return r.markCollected(ctx, q, src.ID, true)
	})
}

// markCollected marca a leitura no agendamento da página; a busca a pedido não conta nele. Na
// rodada do horário, com o começo dela (ForRound).
func (r *Repo) markCollected(ctx context.Context, q querier, sourceID string, failed bool) error {
	if r.onDemand {
		return nil
	}
	_, err := q.ExecContext(ctx, `UPDATE company_sources SET collected_at = ?, collect_failed = ? WHERE owner_id = ? AND id = ?`,
		cmp.Or(r.round, r.ts()), failed, r.owner, sourceID)
	return err
}

// CollectedEntry é uma vaga coletada à espera de avaliação, com o que o hub já sabe da empresa.
type CollectedEntry struct {
	FoundJob
	CompanyRatings map[string]CompanyRating `json:"company_ratings"`
}

// Order é o lugar de uma vaga nova na lista: a posição, de 1 em diante, e o motivo dela.
type Order struct {
	Position int    `json:"position"`
	Reason   string `json:"reason"`
}

// Arrange completa o resumo e põe as vagas na ordem do hub. profile é o texto do Perfil, de
// onde saem as tecnologias. Vem de fora porque o coletor é quem depende desta camada.
type Arrange func(found []FoundJob, prefs Preferences, profile string, now time.Time)

// arrange lê as escolhas e o Perfil uma vez por pedido e ordena found.
func (r *Repo) arrange(ctx context.Context, found []FoundJob, do Arrange) error {
	return r.read(ctx, func(q querier) error {
		prefs, e := r.getPreferences(ctx, q)
		if e != nil {
			return e
		}
		// as regras de publicação dizem o que não citar: não são tecnologias do usuário
		rows, e := q.QueryContext(ctx, `SELECT i.title, i.body FROM profile_items i
			JOIN profile_categories c ON c.owner_id = i.owner_id AND c.id = i.category_id
			WHERE i.owner_id = ? AND i.deleted_at IS NULL AND c.slug <> ? ORDER BY i.id`, r.owner, ProfileRules)
		if e != nil {
			return e
		}
		defer rows.Close()
		var profile strings.Builder
		for rows.Next() {
			var title, body string
			if e := rows.Scan(&title, &body); e != nil {
				return e
			}
			profile.WriteString(title + "\n" + body + "\n")
		}
		if e := rows.Err(); e != nil {
			return e
		}
		do(found, prefs, profile.String(), r.s.now().UTC())
		return nil
	})
}

// ListCollected devolve até limit vagas coletadas por avaliar, na ordem do hub, e quantas
// são no total.
func (r *Repo) ListCollected(ctx context.Context, limit int, arrange Arrange) (out []CollectedEntry, total int, err error) {
	found, err := r.ListFound(ctx, FoundNew)
	if err != nil {
		return nil, 0, err
	}
	if err := r.arrange(ctx, found, arrange); err != nil {
		return nil, 0, err
	}
	total = len(found)
	out, err = r.withCompanyRatings(ctx, found[:min(limit, total)])
	return out, total, err
}

// GetCollectedEntry é uma só vaga da lista de avaliação.
func (r *Repo) GetCollectedEntry(ctx context.Context, id string) (CollectedEntry, error) {
	f, err := r.GetCollected(ctx, id)
	if err != nil {
		return CollectedEntry{}, err
	}
	if f.State != FoundNew {
		return CollectedEntry{}, fmt.Errorf("%w: a vaga coletada %s está %q e não espera avaliação", ErrTransition, id, f.State)
	}
	out, err := r.withCompanyRatings(ctx, []FoundJob{f})
	if err != nil {
		return CollectedEntry{}, err
	}
	return out[0], nil
}

func (r *Repo) withCompanyRatings(ctx context.Context, found []FoundJob) (out []CollectedEntry, err error) {
	companies := make([]string, len(found))
	for i, f := range found {
		companies[i] = f.CompanyID
	}
	err = r.read(ctx, func(q querier) error {
		ratings, e := r.currentRatings(ctx, q, companies...)
		if e != nil {
			return e
		}
		for _, f := range found {
			entry := CollectedEntry{FoundJob: f, CompanyRatings: ratings[f.CompanyID]}
			if entry.CompanyRatings == nil {
				entry.CompanyRatings = map[string]CompanyRating{}
			}
			out = append(out, entry)
		}
		return nil
	})
	return
}

// ListCollectedStates devolve as vagas lidas pelo coletor que ainda não viraram vaga: novas
// (com as que o agente acha que não servem), filtradas e dispensadas. As novas vêm primeiro, na ordem do hub; as outras, a mais
// recente primeiro. O texto do anúncio não vem.
func (r *Repo) ListCollectedStates(ctx context.Context, arrange Arrange) (out []FoundJob, err error) {
	// o texto só é lido para a vaga guardada antes de existir o resumo. A descartada abaixo do
	// mínimo também fica dispensada, mas vive em Decidir, e tem nota
	out, err = r.queryFound(ctx, strings.Replace(foundJobCols, "f.description", "CASE WHEN f.summary = '' THEN f.description ELSE '' END", 1),
		`f.state IN (?, ?, ?) AND f.facts <> '' AND NOT (f.state = ? AND f.compat_score IS NOT NULL)`,
		FoundNew, FoundFiltered, FoundDismissed, FoundDismissed)
	if err != nil {
		return nil, err
	}
	if err = r.arrange(ctx, out, arrange); err != nil {
		return nil, err
	}
	for i := range out {
		out[i].Description = ""
	}
	return out, nil
}

// GetCollected devolve uma vaga coletada, com o texto do anúncio.
func (r *Repo) GetCollected(ctx context.Context, id string) (out FoundJob, err error) {
	err = r.read(ctx, func(q querier) (e error) {
		out, e = r.getFoundJob(ctx, q, id)
		return e
	})
	return
}

// SuggestUnfit guarda que o agente acha que a vaga nova não serve, com o motivo. Ela sai da
// lista de avaliação e espera o usuário: o agente não encerra (BR-053).
func (r *Repo) SuggestUnfit(ctx context.Context, id, reason string) (FoundJob, error) {
	reason = norm.Text(reason)
	if norm.IsEmpty(reason) {
		return FoundJob{}, invalid("informe o motivo para dizer que a vaga não serve")
	}
	return r.moveCollected(ctx, id, ActorAgent, func(_ querier, cur FoundJob) (collectedMove, error) {
		if cur.State != FoundNew {
			return collectedMove{}, refusedMove(cur, "só uma nova pode ser marcada como \"não serve\"")
		}
		return collectedMove{state: FoundNew, reason: reason, interest: cur.Interest, unfit: true}, nil
	})
}

// MarkCollectedInterest põe a vaga na frente das novas, para o agente dar nota. Vale também
// para a que o agente acha que não serve. Só o usuário pode chamar: não tem ferramenta MCP.
func (r *Repo) MarkCollectedInterest(ctx context.Context, id string) (FoundJob, error) {
	return r.moveCollected(ctx, id, ActorUser, func(_ querier, cur FoundJob) (collectedMove, error) {
		if cur.State != FoundUnfit && (cur.State != FoundNew || cur.Interest) {
			return collectedMove{}, refusedMove(cur, "só uma nova sem interesse pode ser marcada")
		}
		return collectedMove{state: FoundNew, interest: true, broughtBack: cur.State == FoundUnfit}, nil
	})
}

// DismissCollectedMine encerra a vaga a pedido do usuário, que não precisa explicar.
func (r *Repo) DismissCollectedMine(ctx context.Context, id string) (FoundJob, error) {
	return r.moveCollected(ctx, id, ActorUser, func(_ querier, cur FoundJob) (collectedMove, error) {
		if cur.State != FoundNew && cur.State != FoundUnfit {
			return collectedMove{}, refusedMove(cur, "só uma nova pode ser dispensada")
		}
		return collectedMove{state: FoundDismissed}, nil
	})
}

// ReopenCollected desfaz a última escolha: a vaga volta a ser uma nova sem marca. Serve para
// a dispensada, a que o agente acha que não serve e a com interesse. Recusa a que já está nas
// vagas pelo mesmo endereço: apareceria duas vezes. Só o usuário pode chamar.
func (r *Repo) ReopenCollected(ctx context.Context, id string) (FoundJob, error) {
	return r.moveCollected(ctx, id, ActorUser, func(_ querier, cur FoundJob) (collectedMove, error) {
		switch {
		// com nota de compatibilidade é a descartada em Decidir, abaixo do mínimo: ela só volta para
		// aquele grupo, por RestoreBlocked, nunca para as novas (BR-038)
		case cur.State == FoundDismissed && cur.CompatScore == nil, cur.State == FoundUnfit:
			return collectedMove{state: FoundNew, broughtBack: true, unlessRegistered: true}, nil
		case cur.State == FoundNew && cur.Interest:
			return collectedMove{state: FoundNew, unlessRegistered: true}, nil
		}
		return collectedMove{}, refusedMove(cur, "não há o que desfazer nela")
	})
}

// UndoCollected desfaz o "Não serve" ou o "Tenho interesse" que o usuário acabou de dar: a
// vaga volta como estava, também com a marca e o motivo do agente, para o lugar de antes. Só
// o usuário pode chamar.
func (r *Repo) UndoCollected(ctx context.Context, id string) (FoundJob, error) {
	return r.moveCollected(ctx, id, ActorUser, func(q querier, cur FoundJob) (collectedMove, error) {
		refused := refusedMove(cur, "não há escolha sua para desfazer nela")
		if !(cur.State == FoundDismissed && cur.CompatScore == nil) && !(cur.State == FoundNew && cur.Interest) {
			return collectedMove{}, refused
		}
		var from string
		err := q.QueryRowContext(ctx, `SELECT from_state FROM found_job_events
			WHERE owner_id = ? AND found_id = ? AND to_state = ? AND actor = ? ORDER BY id DESC LIMIT 1`,
			r.owner, id, eventState(cur), ActorUser).Scan(&from)
		if errors.Is(err, sql.ErrNoRows) {
			return collectedMove{}, refused
		} else if err != nil {
			return collectedMove{}, err
		}
		// só o "Desfazer" tira uma vaga de dispensada para estas situações: não foi uma escolha
		if from == FoundDismissed {
			return collectedMove{}, refused
		}
		m := collectedMove{state: FoundNew, interest: from == "com_interesse", unlessRegistered: true}
		if from != FoundUnfit {
			return m, nil
		}
		// o registro da marca, que é do agente (o "Desfazer" também grava esta situação), diz o
		// motivo e se o usuário já tinha marcado interesse
		var before string
		err = q.QueryRowContext(ctx, `SELECT from_state, reason FROM found_job_events
			WHERE owner_id = ? AND found_id = ? AND to_state = ? AND actor = ? ORDER BY id DESC LIMIT 1`, r.owner, id, FoundUnfit, ActorAgent).Scan(&before, &m.reason)
		m.unfit, m.interest = true, before == "com_interesse"
		return m, err
	})
}

// RecoverCollected devolve às novas uma vaga filtrada. Só o usuário pode chamar: não tem
// ferramenta MCP.
func (r *Repo) RecoverCollected(ctx context.Context, id string) (FoundJob, error) {
	return r.moveCollected(ctx, id, ActorUser, recoverPlan)
}

// recoverPlan é a regra da volta, a mesma no "Trazer de volta" e no "Foi errado" da conferência.
func recoverPlan(_ querier, cur FoundJob) (collectedMove, error) {
	if cur.State != FoundFiltered {
		return collectedMove{}, refusedMove(cur, "só uma cortada pode voltar às novas")
	}
	// o histórico guarda o motivo do corte, para o "Desfazer" o devolver
	return collectedMove{state: FoundNew, broughtBack: true, note: cur.Reason}, nil
}

// UndoRecoverCollected desfaz o "Trazer de volta": a vaga volta a ser cortada, com o motivo, e
// o corte deixa de contar como errado. Só vale se a volta é a última mudança dela: repetido, ou
// depois de outra escolha, é recusado. Só o usuário pode chamar.
func (r *Repo) UndoRecoverCollected(ctx context.Context, id string) (FoundJob, error) {
	return r.moveCollected(ctx, id, ActorUser, func(q querier, cur FoundJob) (collectedMove, error) {
		refused := refusedMove(cur, "não há volta sua para desfazer nela")
		if cur.State != FoundNew || cur.Interest {
			return collectedMove{}, refused
		}
		var from, to, actor, reason string
		err := q.QueryRowContext(ctx, `SELECT from_state, to_state, actor, reason FROM found_job_events
			WHERE owner_id = ? AND found_id = ? ORDER BY id DESC LIMIT 1`, r.owner, id).Scan(&from, &to, &actor, &reason)
		if errors.Is(err, sql.ErrNoRows) || err == nil && (from != FoundFiltered || to != FoundNew || actor != ActorUser) {
			return collectedMove{}, refused
		}
		return collectedMove{state: FoundFiltered, reason: reason, unlessRegistered: true, undoRecover: true}, err
	})
}

// stateName é a situação de uma vaga lida como o usuário a lê.
func stateName(s string) string {
	switch s {
	case FoundNew:
		return "nova"
	case FoundUnfit:
		return "marcada pelo Claude como \"não serve\""
	case FoundFiltered:
		return "cortada"
	case FoundDismissed:
		return "dispensada"
	}
	return "já registrada"
}

func refusedMove(cur FoundJob, rule string) error {
	name := stateName(cur.State)
	if cur.State == FoundNew && cur.Interest {
		name = "com interesse"
	}
	return fmt.Errorf("%w: a vaga %s está %s, e %s", ErrTransition, cur.ID, name, rule)
}

// collectedMove é a situação em que a vaga fica. state é o valor gravado; broughtBack: o
// usuário a devolveu às novas, e ela não é cortada de novo (BR-050).
type collectedMove struct {
	state, reason                string
	interest, unfit, broughtBack bool
	unlessRegistered             bool   // recusa se jobs já tem o endereço
	undoRecover                  bool   // tira a marca de "trazida de volta"
	note                         string // o que o histórico guarda no lugar de reason
}

// eventState é o nome da situação no histórico, onde o interesse também conta.
func eventState(f FoundJob) string {
	if f.State == FoundNew && f.Interest {
		return "com_interesse"
	}
	return f.State
}

func (r *Repo) moveCollected(ctx context.Context, id, actor string, plan func(querier, FoundJob) (collectedMove, error)) (out FoundJob, err error) {
	err = r.tx(ctx, func(q querier) (e error) {
		out, e = r.moveCollectedIn(ctx, q, id, actor, plan)
		return e
	})
	return
}

// moveCollectedIn é a mudança dentro de uma transação já aberta.
func (r *Repo) moveCollectedIn(ctx context.Context, q querier, id, actor string, plan func(querier, FoundJob) (collectedMove, error)) (out FoundJob, err error) {
	cur, e := r.getFoundJob(ctx, q, id)
	if e != nil {
		return out, e
	}
	m, e := plan(q, cur)
	if e != nil {
		return out, e
	}
	if m.unlessRegistered {
		var registered bool
		if e = q.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM found_jobs f JOIN jobs j ON j.owner_id = f.owner_id AND j.url_key = f.url_key
			WHERE f.owner_id = ? AND f.id = ?)`, r.owner, id).Scan(&registered); e != nil {
			return out, e
		}
		if registered {
			return out, fmt.Errorf("%w: a vaga %s já está nas vagas do hub, com este mesmo endereço", ErrTransition, id)
		}
	}
	if _, e = q.ExecContext(ctx, `UPDATE found_jobs SET state = ?1, reason = ?2, updated_at = ?3,
		interest_at = CASE WHEN ?4 THEN COALESCE(NULLIF(interest_at, ''), ?3) ELSE '' END,
		unfit_at = CASE WHEN ?5 THEN ?3 ELSE '' END,
		brought_back_at = CASE WHEN ?6 THEN ?3 WHEN ?9 THEN '' ELSE brought_back_at END WHERE owner_id = ?7 AND id = ?8`,
		m.state, m.reason, r.ts(), m.interest, m.unfit, m.broughtBack, r.owner, id, m.undoRecover); e != nil {
		return out, e
	}
	// a busca continua contando o corte; a volta é contada à parte (BR-049)
	if cur.State == FoundFiltered || m.undoRecover {
		back := r.ts()
		if m.undoRecover {
			back = ""
		}
		if _, e = q.ExecContext(ctx, `UPDATE search_jobs SET brought_back_at = ? WHERE owner_id = ? AND found_id = ? AND cut_kind <> ''`,
			back, r.owner, id); e != nil {
			return out, e
		}
	}
	if out, e = r.getFoundJob(ctx, q, id); e != nil {
		return out, e
	}
	return out, r.addFoundEvent(ctx, q, id, eventState(cur), eventState(out), actor, cmp.Or(m.note, m.reason))
}

// fromCollected completa in com os dados da vaga coletada in.FoundID: eles valem mais que
// os enviados. A descrição enviada entra antes do texto do anúncio, porque "A confirmar:"
// só conta na primeira linha. Se ela já virou vaga, devolve a vaga.
func (r *Repo) fromCollected(ctx context.Context, q querier, in *JobInput) (*Job, error) {
	f, err := r.getFoundJob(ctx, q, in.FoundID)
	if err != nil {
		return nil, err
	}
	switch f.State {
	case FoundNew:
	case FoundPromoted:
		j, err := r.getJob(ctx, q, f.JobID)
		if errors.Is(err, ErrNotFound) {
			return nil, fmt.Errorf("%w: a vaga coletada %s já tinha virado vaga e foi apagada pelo usuário; não a registre de novo", ErrTransition, f.ID)
		}
		return &j, err
	default:
		return nil, fmt.Errorf("%w: a vaga coletada %s está %q e não pode ser registrada", ErrTransition, f.ID, f.State)
	}
	in.Title, in.URL, in.CompanyID, in.FoundVia = f.Title, f.URL, f.CompanyID, foundVia(f)
	if f.Location != "" {
		in.Location = f.Location
	}
	if norm.IsEmpty(in.Description) {
		in.Description = f.Description
	} else if f.Description != "" {
		in.Description = strings.TrimSpace(in.Description) + "\n\n" + f.Description
	}
	return nil, nil
}

// GetWatchlistSource devolve uma fonte com a situação dela.
func (r *Repo) GetWatchlistSource(ctx context.Context, id string) (out WatchlistSource, err error) {
	err = r.read(ctx, func(q querier) error {
		src, e := r.getCompanySource(ctx, q, id)
		if e != nil {
			return e
		}
		sch, _, e := r.schedule(ctx, q)
		if e != nil {
			return e
		}
		out = WatchlistSource{CompanySource: src, Status: sourceStatus(src, r.s.now().UTC(), sch)}
		return nil
	})
	return
}

// checkExpired diz se a última verificação passou do prazo.
func checkExpired(last string, now time.Time, sch schedule, read bool) bool {
	checkedAt, err := time.Parse(time.RFC3339Nano, last)
	return err != nil || sch.expired(checkedAt, now, read)
}
