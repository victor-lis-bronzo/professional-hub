package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"

	"github.com/victor-lis-bronzo/professional-hub/internal/norm"
)

// O que aconteceu com cada item enviado pelo agente.
const (
	ProfileCreated   = "criado"
	ProfileUpdated   = "atualizado"
	ProfileUnchanged = "igual"
	ProfileAsked     = "duvida"        // espera a resposta do usuário
	ProfileAnswered  = "ja_respondida" // o usuário já decidiu sobre esta mesma proposta
	ProfileInTrash   = "na_lixeira"    // o usuário descartou o item; não volta sozinho
	ProfileFailed    = "erro"
)

// MaxProfileBatch é o máximo de itens por gravação do agente.
const MaxProfileBatch = 50

// ProfileAgentItem é um item enviado pelo agente. Ref (ou ID) diz qual item é;
// sem eles, vale o título dentro da categoria.
type ProfileAgentItem struct {
	ID       string `json:"id,omitempty"`
	Ref      string `json:"ref,omitempty"`
	Category string `json:"category,omitempty"` // slug ou nome
	Reason   string `json:"reason,omitempty"`   // por que a mudança, para mostrar na dúvida
	// Confirmed diz que o usuário aprovou esta mudança na conversa (exceção da BR-026).
	Confirmed bool            `json:"-"`
	Fields    ProfileItemEdit `json:"fields"`
}

// ProfileAgentResult é o que aconteceu com um item.
type ProfileAgentResult struct {
	Ref        string `json:"ref,omitempty"`
	ID         string `json:"id,omitempty"`
	Title      string `json:"title"`
	Result     string `json:"result"`
	QuestionID string `json:"question_id,omitempty"`
	Detail     string `json:"detail,omitempty"`
}

// ProfileImport é um conjunto de gravações do agente que o usuário pode desfazer.
type ProfileImport struct {
	ID        string `json:"id"`
	Label     string `json:"label"`
	Items     int    `json:"items"` // itens que ele criou ou mudou
	CreatedAt string `json:"created_at"`
}

// ProfileQuestion é uma mudança que o agente não faz sozinho.
type ProfileQuestion struct {
	ID          string               `json:"id"`
	Kind        string               `json:"kind"` // conflito | visibilidade | numero | categoria
	Question    string               `json:"question"`
	Reason      string               `json:"reason,omitempty"`
	AcceptLabel string               `json:"accept_label"`
	RejectLabel string               `json:"reject_label"`
	ItemID      string               `json:"item_id,omitempty"`
	Title       string               `json:"title,omitempty"`
	Changes     []ProfileFieldChange `json:"changes,omitempty"`
	NewItems    []string             `json:"new_items,omitempty"` // títulos que esperam a categoria
	CreatedAt   string               `json:"created_at"`
}

// ProfileFieldChange é um campo antes e depois da proposta.
type ProfileFieldChange struct {
	Field string `json:"field"`
	From  string `json:"from,omitempty"`
	To    string `json:"to"`
}

// profileProposal é o que fica guardado em uma dúvida.
type profileProposal struct {
	Item     *ProfileAgentItem  `json:"item,omitempty"`
	Category string             `json:"category,omitempty"`
	Items    []ProfileAgentItem `json:"items,omitempty"`
}

// SaveProfileItems grava itens enviados pelo agente e diz o que houve com cada um.
// Um item recusado não impede os outros. importID vazio abre uma importação nova.
func (r *Repo) SaveProfileItems(ctx context.Context, importID, label string, items []ProfileAgentItem) (imp ProfileImport, out []ProfileAgentResult, err error) {
	if len(items) == 0 {
		return imp, nil, invalid("envie ao menos um item")
	}
	if len(items) > MaxProfileBatch {
		return imp, nil, invalid("envie até %d itens por vez e continue com o id da importação", MaxProfileBatch)
	}
	label = norm.Text(label)
	if label == "" {
		label = "Mudanças do agente"
	}
	if len([]rune(label)) > 200 {
		return imp, nil, invalid("o nome da importação passa de 200 caracteres")
	}
	err = r.profileTx(ctx, func(q querier) error {
		if importID != "" {
			var undone sql.NullString
			e := q.QueryRowContext(ctx, `SELECT id, label, created_at, undone_at FROM profile_imports WHERE owner_id = ? AND id = ?`, r.owner, importID).
				Scan(&imp.ID, &imp.Label, &imp.CreatedAt, &undone)
			if errors.Is(e, sql.ErrNoRows) {
				return fmt.Errorf("%w: importação %s", ErrNotFound, importID)
			}
			if e != nil {
				return e
			}
			if undone.Valid {
				return invalid("o usuário desfez esta importação; comece outra se ele pedir")
			}
		} else {
			imp = ProfileImport{ID: r.newID(), Label: label, CreatedAt: r.ts()}
			if _, e := q.ExecContext(ctx, `INSERT INTO profile_imports (id, owner_id, label, created_at) VALUES (?,?,?,?)`,
				imp.ID, r.owner, imp.Label, imp.CreatedAt); e != nil {
				return e
			}
		}
		for _, in := range items {
			res, e := r.saveAgentItem(ctx, q, imp.ID, in)
			if errors.Is(e, ErrInvalid) || errors.Is(e, ErrNotFound) {
				res.Result, res.Detail = ProfileFailed, e.Error()
			} else if e != nil {
				return e
			}
			if res.Title == "" && in.Fields.Title != nil {
				res.Title = norm.Text(*in.Fields.Title)
			}
			if res.Ref == "" {
				res.Ref = in.Ref
			}
			out = append(out, res)
		}
		return q.QueryRowContext(ctx, `SELECT COUNT(DISTINCT item_id) FROM profile_item_history WHERE owner_id = ? AND import_id = ?`, r.owner, imp.ID).Scan(&imp.Items)
	})
	if err != nil {
		return ProfileImport{}, nil, err
	}
	return
}

// saveAgentItem aplica a BR-026 e a BR-028 a um item. Só grava depois de validar,
// para um item inválido não deixar nada pela metade.
func (r *Repo) saveAgentItem(ctx context.Context, q querier, importID string, in ProfileAgentItem) (res ProfileAgentResult, err error) {
	in.Ref, in.Reason = norm.Text(in.Ref), cleanBlock(in.Reason)
	if len([]rune(in.Reason)) > 1000 {
		return res, invalid("o motivo passa de 1000 caracteres")
	}
	cs, err := r.profileCategories(ctx, q)
	if err != nil {
		return res, err
	}
	var cat *ProfileCategory
	if in.Category = norm.Text(in.Category); in.Category != "" {
		cat = findCategory(cs, in.Category)
	}

	cur, found, err := r.matchAgentItem(ctx, q, in, cat)
	if err != nil {
		return res, err
	}
	if found {
		res.ID, res.Ref, res.Title = cur.ID, cur.Ref, cur.Title
		if cur.deleted && !cur.undone {
			res.Result, res.Detail = ProfileInTrash, "o item está na lixeira do hub; só o usuário o restaura"
			return res, nil
		}
	} else {
		if in.Ref == "" && cat != nil && in.Fields.Title != nil {
			in.Ref = titleRef(cat.Slug, *in.Fields.Title)
		}
		var n int
		if err = q.QueryRowContext(ctx, `SELECT COUNT(*) FROM profile_discarded WHERE owner_id = ? AND ref_hash = ?`, r.owner, hashOf(in.Ref)).Scan(&n); err != nil {
			return res, err
		}
		if n > 0 {
			res.Result, res.Detail = ProfileInTrash, "o usuário já apagou este item"
			return res, nil
		}
	}

	base := cur
	if !found || cur.deleted { // novo, ou voltando de uma importação desfeita
		base = ProfileItem{ID: cur.ID, Ref: in.Ref, Status: ProfileUnconfirmed, Visibility: VisibilityInternal, CreatedAt: cur.CreatedAt}
		if found {
			base.Ref = cur.Ref
		}
	}
	fresh := base.Origin == ""

	if in.Category != "" && cat == nil {
		if e := checkCategoryName(cs, "", in.Category); e != nil {
			return res, e
		}
		probe := in.Fields.apply(base)
		if e := checkProfileItem(probe); e != nil {
			return res, e
		}
		return r.askCategory(ctx, q, importID, in, res)
	}
	if cat != nil {
		in.Fields.CategoryID = &cat.ID
	}
	next := in.Fields.apply(base)
	if next.Proof == "" { // o agente não apaga uma prova que já existe
		next.Proof = base.Proof
	}
	if next.CategoryID == "" {
		return res, invalid("informe a categoria do item")
	}
	if err = checkProfileItem(next); err != nil {
		return res, err
	}
	if !fresh && sameProfileContent(base, next) {
		res.Result = ProfileUnchanged
		return res, nil
	}
	res.Ref, res.Title = next.Ref, next.Title

	fp := hashOf("item", next.Ref, str(in.Fields.CategoryID), str(in.Fields.Title), str(in.Fields.Body), str(in.Fields.Proof),
		str(in.Fields.Status), str(in.Fields.Visibility))
	kind := ""
	if !in.Confirmed {
		slug := ""
		for _, c := range cs {
			if c.ID == next.CategoryID {
				slug = c.Slug
			}
		}
		switch {
		case !fresh && base.Origin == ActorUser:
			kind = "conflito"
		case !fresh && visibilityRank[next.Visibility] > visibilityRank[base.Visibility]:
			kind = "visibilidade"
		case slug != ProfileRules && next.Proof == "" && newNumbers(base, next):
			kind = "numero"
		}
	}
	if kind != "" {
		in.Category = ""
		in.Ref = next.Ref
		return r.ask(ctx, q, ask{kind: kind, subject: next.Ref, fingerprint: fp, itemID: liveID(base, fresh), importID: importID, reason: in.Reason,
			proposal: profileProposal{Item: &in}}, res)
	}
	return r.applyAgentItem(ctx, q, importID, next, fresh, res)
}

func liveID(base ProfileItem, fresh bool) string {
	if fresh {
		return ""
	}
	return base.ID
}

func (r *Repo) applyAgentItem(ctx context.Context, q querier, importID string, next ProfileItem, fresh bool, res ProfileAgentResult) (ProfileAgentResult, error) {
	action := "editado"
	res.Result = ProfileUpdated
	if fresh {
		action, res.Result, next.Origin = "criado", ProfileCreated, ActorAgent
	}
	saved, err := r.writeProfileItem(ctx, q, next, ActorAgent, importID, action)
	if err != nil {
		return res, err
	}
	res.ID = saved.ID
	// a dúvida aberta sobre o mesmo item perdeu o sentido
	_, err = q.ExecContext(ctx, `UPDATE profile_questions SET state = 'cancelada', answered_at = ? WHERE owner_id = ? AND subject = ? AND state = 'aberta'`,
		r.ts(), r.owner, next.Ref)
	return res, err
}

func str(p *string) string {
	if p == nil {
		return "\x01" // não informado, diferente de vazio
	}
	return norm.Text(*p)
}

// matchAgentItem acha o item de que o agente fala: por id, por referência ou pelo título na categoria.
func (r *Repo) matchAgentItem(ctx context.Context, q querier, in ProfileAgentItem, cat *ProfileCategory) (ProfileItem, bool, error) {
	if in.ID != "" {
		i, err := r.profileItem(ctx, q, "id", in.ID)
		return i, err == nil, err
	}
	if in.Ref != "" {
		i, err := r.profileItem(ctx, q, "ref", in.Ref)
		if err == nil || !errors.Is(err, ErrNotFound) {
			return i, err == nil, err
		}
	}
	if cat == nil || in.Fields.Title == nil {
		return ProfileItem{}, false, nil
	}
	key := norm.TitleKey(*in.Fields.Title)
	rows, err := q.QueryContext(ctx, `SELECT `+profileItemCols+` FROM profile_items WHERE owner_id = ? AND category_id = ?
		ORDER BY deleted_at IS NOT NULL, id`, r.owner, cat.ID)
	if err != nil {
		return ProfileItem{}, false, err
	}
	defer rows.Close()
	for rows.Next() {
		i, err := scanProfileItem(rows)
		if err != nil {
			return ProfileItem{}, false, err
		}
		if key != "" && norm.TitleKey(i.Title) == key {
			return i, true, nil
		}
	}
	if err := rows.Err(); err != nil || key == "" || in.Ref != "" {
		return ProfileItem{}, false, err
	}
	rows.Close()
	// o usuário pode ter trocado o título: a referência continua a mesma
	i, err := r.profileItem(ctx, q, "ref", titleRef(cat.Slug, *in.Fields.Title))
	if errors.Is(err, ErrNotFound) {
		return ProfileItem{}, false, nil
	}
	return i, err == nil, err
}

var (
	urlPattern    = regexp.MustCompile(`https?://\S+`)
	datePattern   = regexp.MustCompile(`\b(\d{1,2}/)?\d{1,2}/(19|20)\d{2}\b|\b(19|20)\d{2}(-\d{2}){0,2}\b`)
	numberPattern = regexp.MustCompile(`(^|[^\p{L}\p{N}])(\p{N}+([.,]\p{N}+)*)`)
)

func numbersIn(i ProfileItem) map[string]bool {
	text := datePattern.ReplaceAllString(urlPattern.ReplaceAllString(i.Title+"\n"+i.Body, " "), " ")
	out := map[string]bool{}
	for _, m := range numberPattern.FindAllStringSubmatch(text, -1) {
		out[m[2]] = true
	}
	return out
}

// newNumbers diz se a proposta traz um número que o item não tinha. Datas,
// endereços e nomes com número (EC2, v2) não contam.
func newNumbers(cur, next ProfileItem) bool {
	old := numbersIn(cur)
	for n := range numbersIn(next) {
		if !old[n] {
			return true
		}
	}
	return false
}

// ---------- dúvidas ----------

type ask struct {
	kind, subject, fingerprint, itemID, importID, reason string
	proposal                                             profileProposal
}

// ask guarda a dúvida. A mesma proposta já respondida não volta; uma proposta
// diferente sobre o mesmo item troca a que estava aberta.
func (r *Repo) ask(ctx context.Context, q querier, a ask, res ProfileAgentResult) (ProfileAgentResult, error) {
	var id, state string
	err := q.QueryRowContext(ctx, `SELECT id, state FROM profile_questions WHERE owner_id = ? AND fingerprint = ? AND state <> 'cancelada'
		ORDER BY id DESC LIMIT 1`, r.owner, a.fingerprint).Scan(&id, &state)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return res, err
	}
	if state == "aceita" || state == "recusada" {
		res.Result, res.QuestionID, res.Detail = ProfileAnswered, id, "o usuário já respondeu a esta proposta ("+state+"); não insista"
		return res, nil
	}
	res.Result = ProfileAsked
	res.Detail = map[string]string{
		"conflito":     "o usuário escreveu este item: ele decide se troca",
		"visibilidade": "tornar o item mais visível depende do usuário",
		"numero":       "há número sem prova: diga em \"prova\" de onde ele vem, ou espere o usuário confirmar",
		"categoria":    "a categoria não existe: só o usuário cria",
	}[a.kind]
	if state == "aberta" && a.kind != "categoria" {
		res.QuestionID = id
		return res, nil
	}
	raw, err := json.Marshal(a.proposal)
	if err != nil {
		return res, err
	}
	if _, err := q.ExecContext(ctx, `UPDATE profile_questions SET state = 'cancelada', answered_at = ? WHERE owner_id = ? AND subject = ? AND state = 'aberta'`,
		r.ts(), r.owner, a.subject); err != nil {
		return res, err
	}
	res.QuestionID = r.newID()
	_, err = q.ExecContext(ctx, `INSERT INTO profile_questions (id, owner_id, kind, subject, fingerprint, item_id, import_id, reason, proposal, state, created_at)
		VALUES (?,?,?,?,?,?,?,?,?,'aberta',?)`, res.QuestionID, r.owner, a.kind, a.subject, a.fingerprint,
		sql.NullString{String: a.itemID, Valid: a.itemID != ""}, a.importID, a.reason, string(raw), r.ts())
	return res, err
}

// askCategory junta em uma dúvida só todos os itens que esperam a mesma categoria.
func (r *Repo) askCategory(ctx context.Context, q querier, importID string, in ProfileAgentItem, res ProfileAgentResult) (ProfileAgentResult, error) {
	key := norm.TitleKey(in.Category)
	p := profileProposal{Category: in.Category}
	var raw string
	err := q.QueryRowContext(ctx, `SELECT proposal, import_id FROM profile_questions WHERE owner_id = ? AND subject = ? AND state = 'aberta'`,
		r.owner, "categoria:"+key).Scan(&raw, &importID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return res, err
	}
	if err == nil {
		if err := json.Unmarshal([]byte(raw), &p); err != nil {
			return res, err
		}
	}
	same := func(a ProfileAgentItem) bool {
		return a.ID == in.ID && a.Ref == in.Ref && (in.ID != "" || in.Ref != "" || norm.TitleKey(str(a.Fields.Title)) == norm.TitleKey(str(in.Fields.Title)))
	}
	kept := p.Items[:0]
	for _, i := range p.Items {
		if !same(i) {
			kept = append(kept, i)
		}
	}
	p.Items = append(kept, in)
	if len(p.Items) > 4*MaxProfileBatch {
		return res, invalid("há itens demais esperando a categoria %q: aguarde a resposta do usuário", in.Category)
	}
	return r.ask(ctx, q, ask{kind: "categoria", subject: "categoria:" + key, fingerprint: hashOf("categoria", key), importID: importID,
		reason: in.Reason, proposal: p}, res)
}

type profileQuestionRow struct {
	ProfileQuestion
	importID string
	proposal profileProposal
}

func (r *Repo) openQuestions(ctx context.Context, q querier, where string, args ...any) ([]profileQuestionRow, error) {
	rows, err := q.QueryContext(ctx, `SELECT id, kind, reason, item_id, import_id, proposal, created_at FROM profile_questions
		WHERE owner_id = ? AND state = 'aberta' `+where+` ORDER BY id`, append([]any{r.owner}, args...)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []profileQuestionRow
	for rows.Next() {
		var p profileQuestionRow
		var item sql.NullString
		var raw string
		if err := rows.Scan(&p.ID, &p.Kind, &p.Reason, &item, &p.importID, &raw, &p.CreatedAt); err != nil {
			return nil, err
		}
		p.ItemID = item.String
		if err := json.Unmarshal([]byte(raw), &p.proposal); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// profileQuestions devolve as dúvidas abertas, prontas para mostrar.
func (r *Repo) profileQuestions(ctx context.Context, q querier, items []ProfileItem) ([]ProfileQuestion, error) {
	rows, err := r.openQuestions(ctx, q, "")
	if err != nil {
		return nil, err
	}
	byID := map[string]ProfileItem{}
	for _, i := range items {
		byID[i.ID] = i
	}
	cs, err := r.profileCategories(ctx, q)
	if err != nil {
		return nil, err
	}
	out := []ProfileQuestion{}
	for _, row := range rows {
		p := row.ProfileQuestion
		if p.Kind == "categoria" {
			p.Question = fmt.Sprintf("Criar a categoria “%s”?", row.proposal.Category)
			p.AcceptLabel, p.RejectLabel = "Criar categoria", "Não criar"
			for _, i := range row.proposal.Items {
				if i.Fields.Title != nil {
					p.NewItems = append(p.NewItems, norm.Text(*i.Fields.Title))
				}
			}
			out = append(out, p)
			continue
		}
		cur := byID[p.ItemID]
		next := row.proposal.Item.Fields.apply(cur)
		p.Title = next.Title
		p.Changes = fieldChanges(cur, next, cs)
		switch p.Kind {
		case "conflito":
			p.Question = fmt.Sprintf("Trocar o que você escreveu em “%s”?", cur.Title)
			p.AcceptLabel, p.RejectLabel = "Trocar", "Manter o meu"
		case "visibilidade":
			p.Question = fmt.Sprintf("Liberar “%s” para currículos?", cur.Title)
			if next.Visibility == VisibilityPublic {
				p.Question = fmt.Sprintf("Tornar “%s” público?", cur.Title)
			}
			p.AcceptLabel, p.RejectLabel = "Pode liberar", "Deixar como está"
		case "numero":
			p.Question = fmt.Sprintf("O número em “%s” está certo?", next.Title)
			p.AcceptLabel, p.RejectLabel = "Está certo", "Deixar de fora"
		}
		out = append(out, p)
	}
	return out, nil
}

func fieldChanges(cur, next ProfileItem, cs []ProfileCategory) (out []ProfileFieldChange) {
	name := func(id string) string {
		if c := findCategory(cs, id); id != "" && c != nil {
			return c.Name
		}
		return ""
	}
	for _, f := range []ProfileFieldChange{{"title", cur.Title, next.Title}, {"body", cur.Body, next.Body}, {"proof", cur.Proof, next.Proof},
		{"category", name(cur.CategoryID), name(next.CategoryID)}, {"status", cur.Status, next.Status}, {"visibility", cur.Visibility, next.Visibility}} {
		if f.From != f.To && f.To != "" {
			out = append(out, f)
		}
	}
	return
}

// AnswerProfileQuestion aplica ou recusa uma proposta do agente. A decisão é do
// usuário, tomada na tela ou dita ao agente na conversa.
func (r *Repo) AnswerProfileQuestion(ctx context.Context, id string, accept bool) (out []ProfileAgentResult, err error) {
	err = r.profileTx(ctx, func(q querier) error {
		rows, e := r.openQuestions(ctx, q, `AND id = ?`, id)
		if e != nil {
			return e
		}
		if len(rows) == 0 {
			return fmt.Errorf("%w: dúvida %s (pode já ter sido respondida)", ErrNotFound, id)
		}
		p := rows[0]
		state := "recusada"
		if accept {
			state = "aceita"
		}
		if _, e := q.ExecContext(ctx, `UPDATE profile_questions SET state = ?, answered_at = ? WHERE owner_id = ? AND id = ?`, state, r.ts(), r.owner, id); e != nil {
			return e
		}
		if !accept {
			return nil
		}
		if p.Kind == "categoria" {
			cs, e := r.profileCategories(ctx, q)
			if e != nil {
				return e
			}
			c := findCategory(cs, p.proposal.Category) // o usuário pode já tê-la criado
			if c == nil {
				n, e := r.createCategory(ctx, q, p.proposal.Category, "")
				if e != nil {
					return e
				}
				c = &n
			}
			for _, in := range p.proposal.Items {
				in.Category = c.ID
				res, e := r.saveAgentItem(ctx, q, p.importID, in) // o resto das regras continua valendo
				if errors.Is(e, ErrInvalid) || errors.Is(e, ErrNotFound) {
					res.Result, res.Detail = ProfileFailed, e.Error()
				} else if e != nil {
					return e
				}
				out = append(out, res)
			}
			return nil
		}
		res, e := r.acceptProposal(ctx, q, p)
		if e != nil {
			return e
		}
		out = append(out, res)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return
}

func (r *Repo) acceptProposal(ctx context.Context, q querier, p profileQuestionRow) (res ProfileAgentResult, err error) {
	in := p.proposal.Item
	base := ProfileItem{Ref: in.Ref, Status: ProfileUnconfirmed, Visibility: VisibilityInternal, Origin: ActorAgent}
	action, result := "criado", ProfileCreated
	cur, err := r.profileItem(ctx, q, "ref", in.Ref)
	switch {
	case err == nil && cur.deleted && !cur.undone:
		return res, invalid("o item está na lixeira: restaure-o antes")
	case err == nil && cur.deleted: // de uma importação desfeita: volta com a proposta
		base.ID, base.CreatedAt = cur.ID, cur.CreatedAt
	case err == nil:
		base, action, result = cur, "editado", ProfileUpdated
	case !errors.Is(err, ErrNotFound):
		return res, err
	}
	next := in.Fields.apply(base)
	if next.Proof == "" {
		next.Proof = base.Proof
	}
	if p.Kind == "numero" && next.Proof == "" { // o usuário é a origem
		next.Proof = "Confirmado por você em " + r.s.now().Format("02/01/2006") + "."
		if next.Status == ProfileUnconfirmed {
			next.Status = ProfileConfirmed
		}
	}
	saved, err := r.writeProfileItem(ctx, q, next, ActorUser, "", action)
	return ProfileAgentResult{ID: saved.ID, Ref: saved.Ref, Title: saved.Title, Result: result}, err
}

// ---------- importações ----------

// profileImports lista as importações que ainda dá para desfazer, a mais recente primeiro.
func (r *Repo) profileImports(ctx context.Context, q querier) ([]ProfileImport, error) {
	rows, err := q.QueryContext(ctx, `SELECT m.id, m.label, m.created_at, COUNT(DISTINCT h.item_id) FROM profile_imports m
		JOIN profile_item_history h ON h.owner_id = m.owner_id AND h.import_id = m.id
		WHERE m.owner_id = ? AND m.undone_at IS NULL GROUP BY m.id, m.label, m.created_at ORDER BY m.id DESC LIMIT 10`, r.owner)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ProfileImport{}
	for rows.Next() {
		var i ProfileImport
		if err := rows.Scan(&i.ID, &i.Label, &i.CreatedAt, &i.Items); err != nil {
			return nil, err
		}
		out = append(out, i)
	}
	return out, rows.Err()
}

// ProfileUndo resume o que mudou ao desfazer uma importação.
type ProfileUndo struct {
	Removed  int `json:"removed"`  // criados por ela: foram para a lixeira
	Reverted int `json:"reverted"` // mudados por ela: voltaram a como estavam
	Kept     int `json:"kept"`     // mudaram depois: ficaram como estão
}

// UndoProfileImport desfaz uma importação inteira, sem mexer no que mudou depois dela.
func (r *Repo) UndoProfileImport(ctx context.Context, id string) (u ProfileUndo, err error) {
	err = r.profileTx(ctx, func(q querier) error {
		res, e := q.ExecContext(ctx, `UPDATE profile_imports SET undone_at = ? WHERE owner_id = ? AND id = ? AND undone_at IS NULL`, r.ts(), r.owner, id)
		if e != nil {
			return e
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return fmt.Errorf("%w: importação %s (pode já ter sido desfeita)", ErrNotFound, id)
		}
		if _, e := q.ExecContext(ctx, `UPDATE profile_questions SET state = 'cancelada', answered_at = ? WHERE owner_id = ? AND import_id = ? AND state = 'aberta'`,
			r.ts(), r.owner, id); e != nil {
			return e
		}
		// por item: o primeiro registro da importação e o último de todos
		rows, e := q.QueryContext(ctx, `SELECT h.item_id, MIN(h.id),
				(SELECT l.import_id FROM profile_item_history l WHERE l.owner_id = h.owner_id AND l.item_id = h.item_id ORDER BY l.id DESC LIMIT 1),
				(SELECT f.action FROM profile_item_history f WHERE f.owner_id = h.owner_id AND f.item_id = h.item_id AND f.import_id = h.import_id ORDER BY f.id LIMIT 1)
			FROM profile_item_history h WHERE h.owner_id = ? AND h.import_id = ? GROUP BY h.owner_id, h.item_id, h.import_id`, r.owner, id)
		if e != nil {
			return e
		}
		type touched struct{ item, first, last, action string }
		var all []touched
		for rows.Next() {
			var t touched
			if e := rows.Scan(&t.item, &t.first, &t.last, &t.action); e != nil {
				rows.Close()
				return e
			}
			all = append(all, t)
		}
		rows.Close()
		if e := rows.Err(); e != nil {
			return e
		}
		for _, t := range all {
			if t.last != id {
				u.Kept++
				continue
			}
			cur, e := r.profileItem(ctx, q, "id", t.item)
			if e != nil {
				return e
			}
			e = q.QueryRowContext(ctx, `SELECT category_id, title, body, proof, source, status, visibility, origin FROM profile_item_history
				WHERE owner_id = ? AND item_id = ? AND id < ? ORDER BY id DESC LIMIT 1`, r.owner, t.item, t.first).
				Scan(&cur.CategoryID, &cur.Title, &cur.Body, &cur.Proof, &cur.Source, &cur.Status, &cur.Visibility, &cur.Origin)
			if created := t.action == "criado"; !created && e != nil {
				return e
			} else if created {
				if e := r.trashProfileItem(ctx, q, t.item, ActorUser, "desfeito"); e != nil {
					return e
				}
				u.Removed++
				continue
			}
			if _, e := r.writeProfileItem(ctx, q, cur, ActorUser, "", "desfeito"); e != nil {
				return e
			}
			u.Reverted++
		}
		return nil
	})
	if err != nil {
		return ProfileUndo{}, err
	}
	return
}
