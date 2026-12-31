package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"regexp"
	"strings"
	"unicode/utf8"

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
	Confirmed bool `json:"-"`
	// Fields.CategoryID é ignorado: a categoria vem em Category.
	Fields ProfileItemEdit `json:"fields"`

	ImportID string `json:"import_id,omitempty"` // só em proposta guardada
	AutoRef  bool   `json:"auto_ref,omitempty"`  // idem: a referência saiu do título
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
		label = unnamedImport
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
		seen := map[string]bool{}
		for _, in := range items {
			res, e := r.saveAgentItem(ctx, q, imp.ID, in, seen)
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
			seen[res.Ref] = true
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
// para um item inválido não deixar nada pela metade. seen são as referências já
// tratadas neste lote.
func (r *Repo) saveAgentItem(ctx context.Context, q querier, importID string, in ProfileAgentItem, seen map[string]bool) (res ProfileAgentResult, err error) {
	in.Ref, in.Reason, in.ImportID, in.AutoRef, in.Fields.CategoryID = norm.Text(in.Ref), cleanBlock(in.Reason), "", false, nil
	if utf8.RuneCountInString(in.Ref) > maxProfileTitle {
		return res, invalid("a referência passa de %d caracteres", maxProfileTitle)
	}
	if utf8.RuneCountInString(in.Reason) > 1000 {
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

	if in.ID != "" && in.Ref != "" { // exportado de outro hub: o id daqui não existe, a ref vale
		if _, e := r.profileItem(ctx, q, "id", in.ID); errors.Is(e, ErrNotFound) {
			in.ID = ""
		} else if e != nil {
			return res, e
		}
	}
	loose := in.ID == "" && in.Ref == "" // só o título diz qual item é
	cur, found, err := r.matchAgentItem(ctx, q, in, cat, importID, seen)
	if err != nil {
		return res, err
	}
	autoRef := cur.autoRef
	oldRef := ""
	if found && in.ID == "" && in.Ref != "" && in.Ref != cur.Ref { // achado pelo título: passa a ter esta ref
		oldRef, cur.Ref, cur.autoRef, autoRef = cur.Ref, in.Ref, false, false
	}
	if found {
		in.Ref = cur.Ref
		res.ID, res.Ref, res.Title = cur.ID, cur.Ref, cur.Title
		if cur.deleted && !cur.undone {
			res.Result, res.Detail = ProfileInTrash, "o item está na lixeira do hub; só o usuário o restaura"
			return res, nil
		}
	} else if cat != nil && in.Fields.Title != nil {
		// a referência sai do título: enviar de novo cai no mesmo item, mesmo recusado ou apagado
		derived := titleRef(cat.Slug, *in.Fields.Title)
		if autoRef = in.Ref == ""; autoRef {
			in.Ref = derived
		}
		var n int
		if err = q.QueryRowContext(ctx, `SELECT COUNT(*) FROM profile_discarded WHERE owner_id = ? AND ref_hash IN (?, ?)`,
			r.owner, hashOf(in.Ref), hashOf(derived)).Scan(&n); err != nil {
			return res, err
		}
		if n > 0 && !in.Confirmed {
			res.Result, res.Detail = ProfileInTrash, "o usuário já apagou este item; se ele quiser de volta, envie com confirmado_pelo_usuario"
			return res, nil
		}
	}

	base := cur
	fresh := !found || cur.deleted // novo, ou voltando de uma importação desfeita
	if fresh {
		base = ProfileItem{ID: cur.ID, Ref: in.Ref, Status: ProfileUnconfirmed, Visibility: VisibilityInternal, CreatedAt: cur.CreatedAt}
	}
	base.autoRef = autoRef

	if in.Category != "" && cat == nil {
		if e := checkCategoryName(cs, "", in.Category); e != nil {
			return res, e
		}
		if e := checkProfileItem(in.Fields.apply(base)); e != nil {
			return res, e
		}
		return r.askCategory(ctx, q, importID, in, res)
	}
	if cat != nil {
		in.Fields.CategoryID = &cat.ID
	}
	next := in.Fields.merge(base)
	if next.CategoryID == "" {
		return res, invalid("informe a categoria do item")
	}
	if err = checkProfileItem(next); err != nil {
		return res, err
	}
	// só agora, com o item validado, a ref nova é gravada
	if oldRef != "" {
		if err = r.adoptRef(ctx, q, cur.ID, oldRef, cur.Ref); err != nil {
			return res, err
		}
	}
	if !fresh && sameProfileContent(base, next) {
		res.Result = ProfileUnchanged
		return res, nil
	}
	res.Ref, res.Title = next.Ref, next.Title
	// duas entradas do lote não podem escrever no mesmo item: a segunda apagaria a primeira
	n := 0
	if loose {
		// sem ref, dois itens de mesmo título (ex.: o mesmo cargo em duas empresas) se atropelariam
		if err = q.QueryRowContext(ctx, `SELECT COUNT(*) FROM profile_item_history WHERE owner_id = ? AND item_id = ? AND import_id = ?`,
			r.owner, cur.ID, importID).Scan(&n); err != nil {
			return res, err
		}
	}
	if n > 0 || seen[next.Ref] {
		return res, invalid("esta importação já tem outro item com este título ou esta ref: dê uma ref diferente a cada um")
	}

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
		case slug != ProfileRules && in.Fields.unproven() && newNumbers(base, next):
			kind = "numero"
		}
	}
	if kind != "" {
		in.Category = ""
		in.Ref, in.AutoRef = next.Ref, next.autoRef
		itemID := ""
		if !fresh {
			itemID = base.ID
			in.Fields = in.Fields.changed(base) // o que o usuário editar enquanto isso não volta atrás
		}
		return r.ask(ctx, q, ask{kind: kind, subject: next.Ref, fingerprint: fp, itemID: itemID, importID: importID, reason: in.Reason,
			proposal: profileProposal{Item: &in}}, res)
	}
	return r.applyAgentItem(ctx, q, importID, next, fresh, res)
}

// merge aplica a proposta do agente, que não apaga uma prova que já existe.
func (e ProfileItemEdit) merge(base ProfileItem) ProfileItem {
	next := e.apply(base)
	if next.Proof == "" {
		next.Proof = base.Proof
	}
	return next
}

// changed deixa na proposta só os campos que mudam o item.
func (e ProfileItemEdit) changed(base ProfileItem) ProfileItemEdit {
	next := e.merge(base)
	pick := func(v *string, from, to string) *string {
		if from == to {
			return nil
		}
		return v
	}
	return ProfileItemEdit{CategoryID: pick(e.CategoryID, base.CategoryID, next.CategoryID), Title: pick(e.Title, base.Title, next.Title),
		Body: pick(e.Body, base.Body, next.Body), Proof: pick(e.Proof, base.Proof, next.Proof), Source: pick(e.Source, base.Source, next.Source),
		Status: pick(e.Status, base.Status, next.Status), Visibility: pick(e.Visibility, base.Visibility, next.Visibility)}
}

const confirmedByUser = "Confirmado por você em "

// unproven diz se a proposta não traz prova própria. A confirmação de um número
// anterior não prova um número novo.
func (e ProfileItemEdit) unproven() bool {
	return e.Proof == nil || cleanBlock(*e.Proof) == "" || strings.HasPrefix(cleanBlock(*e.Proof), confirmedByUser)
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
	return res, r.closeQuestions(ctx, q, "cancelada", `subject = ?`, next.Ref) // a dúvida aberta perdeu o sentido
}

func str(p *string) string {
	if p == nil {
		return "\x01" // não informado, diferente de vazio
	}
	return norm.Text(*p)
}

// matchAgentItem acha o item de que o agente fala: por id, por referência ou pelo
// título na categoria. Com uma ref nova, o título só vale para um item que ainda
// não tem ref própria e que esta importação não tocou.
func (r *Repo) matchAgentItem(ctx context.Context, q querier, in ProfileAgentItem, cat *ProfileCategory, importID string, seen map[string]bool) (none ProfileItem, found bool, err error) {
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
	if cat == nil || in.Fields.Title == nil || itemKey(*in.Fields.Title) == "" {
		return none, false, nil
	}
	derived := titleRef(cat.Slug, *in.Fields.Title)
	same, err := r.sameTitle(ctx, q, cat.ID, itemKey(*in.Fields.Title), in.Ref != "")
	if err != nil {
		return none, false, err
	}
	if len(same) == 0 {
		// o usuário pode ter trocado o título: a referência tirada dele continua a mesma
		i, err := r.profileItem(ctx, q, "ref", derived)
		if errors.Is(err, ErrNotFound) || err == nil && in.Ref != "" && !i.autoRef {
			return none, false, nil
		}
		if err != nil {
			return none, false, err
		}
		same = []ProfileItem{i}
	}
	if in.Ref != "" {
		free := same[:0]
		for _, i := range same {
			var n int
			if err := q.QueryRowContext(ctx, `SELECT COUNT(*) FROM profile_item_history WHERE owner_id = ? AND item_id = ? AND import_id = ?`,
				r.owner, i.ID, importID).Scan(&n); err != nil {
				return none, false, err
			}
			if n == 0 && !seen[i.Ref] {
				free = append(free, i)
			}
		}
		same = free
	}
	if len(same) == 0 {
		return none, false, nil
	}
	if len(same) > 1 && !same[1].deleted {
		if in.Ref != "" { // não dá para saber qual é: vira um item novo
			return none, false, nil
		}
		for _, i := range same {
			if i.Ref == derived {
				return i, true, nil
			}
		}
		return none, false, invalid("há mais de um item com este título: informe a ref ou o id")
	}
	return same[0], true, nil
}

// adoptRef troca a referência de um item achado pelo título.
func (r *Repo) adoptRef(ctx context.Context, q querier, id, old, ref string) error {
	if _, err := q.ExecContext(ctx, `UPDATE profile_items SET ref = ?, ref_hash = ?, auto_ref = 0 WHERE owner_id = ? AND id = ?`,
		ref, hashOf(ref), r.owner, id); err != nil {
		return err
	}
	_, err := q.ExecContext(ctx, `UPDATE profile_questions SET subject = ? WHERE owner_id = ? AND subject = ? AND state = 'aberta'`,
		ref, r.owner, old)
	return err
}

// sameTitle devolve os itens da categoria com o mesmo título, os da lixeira por último.
func (r *Repo) sameTitle(ctx context.Context, q querier, categoryID, key string, onlyAuto bool) (out []ProfileItem, err error) {
	rows, err := q.QueryContext(ctx, `SELECT `+profileItemCols+` FROM profile_items WHERE owner_id = ? AND category_id = ?
		ORDER BY deleted_at IS NOT NULL, id`, r.owner, categoryID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		i, err := scanProfileItem(rows)
		if err != nil {
			return nil, err
		}
		if itemKey(i.Title) == key && (i.autoRef || !onlyAuto) {
			out = append(out, i)
		}
	}
	return out, rows.Err()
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

// closeQuestions encerra dúvidas abertas e apaga o conteúdo delas; fica só a
// marca (fingerprint) que impede a mesma proposta de voltar.
func (r *Repo) closeQuestions(ctx context.Context, q querier, state, where string, args ...any) error {
	_, err := q.ExecContext(ctx, `UPDATE profile_questions SET state = ?, answered_at = ?, subject = '', reason = '', proposal = ''
		WHERE owner_id = ? AND state = 'aberta' AND `+where, append([]any{state, r.ts(), r.owner}, args...)...)
	return err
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
	if state == "recusada" || state == "aceita" && a.kind != "categoria" { // uma categoria aceita pode ter sido apagada depois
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
	raw, err := json.Marshal(a.proposal)
	if err != nil {
		return res, err
	}
	if state == "aberta" {
		res.QuestionID = id
		if a.kind == "categoria" { // junta o item novo aos que já esperavam
			_, err = q.ExecContext(ctx, `UPDATE profile_questions SET proposal = ? WHERE owner_id = ? AND id = ?`, string(raw), r.owner, id)
		}
		return res, err
	}
	if err := r.closeQuestions(ctx, q, "cancelada", `subject = ?`, a.subject); err != nil {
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
	in.ImportID = importID
	var raw string
	err := q.QueryRowContext(ctx, `SELECT proposal FROM profile_questions WHERE owner_id = ? AND subject = ? AND state = 'aberta'`,
		r.owner, "categoria:"+key).Scan(&raw)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return res, err
	}
	if err == nil {
		if err := json.Unmarshal([]byte(raw), &p); err != nil {
			return res, err
		}
	}
	same := func(a ProfileAgentItem) bool {
		return a.ID == in.ID && a.Ref == in.Ref && (in.ID != "" || in.Ref != "" || itemKey(str(a.Fields.Title)) == itemKey(str(in.Fields.Title)))
	}
	kept := p.Items[:0]
	for _, i := range p.Items {
		if in.ID == "" && in.Ref == "" && same(i) && i.ImportID == importID && !reflect.DeepEqual(i.Fields, in.Fields) {
			return res, invalid("esta importação já tem outro item com este título: dê uma ref diferente a cada um")
		}
		if !same(i) {
			kept = append(kept, i)
		}
	}
	p.Items = append(kept, in)
	if len(p.Items) > 4*MaxProfileBatch {
		return res, invalid("há itens demais esperando a categoria %q: aguarde a resposta do usuário", in.Category)
	}
	return r.ask(ctx, q, ask{kind: "categoria", subject: "categoria:" + key, fingerprint: hashOf("categoria", key),
		reason: in.Reason, proposal: p}, res)
}

type profileQuestionRow struct {
	ProfileQuestion
	proposal profileProposal
}

func (r *Repo) openQuestions(ctx context.Context, q querier, where string, args ...any) ([]profileQuestionRow, error) {
	rows, err := q.QueryContext(ctx, `SELECT id, kind, reason, item_id, proposal, created_at FROM profile_questions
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
		if err := rows.Scan(&p.ID, &p.Kind, &p.Reason, &item, &raw, &p.CreatedAt); err != nil {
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
		if p.ItemID == "" {
			cur.Status, cur.Visibility = ProfileUnconfirmed, VisibilityInternal
		}
		next := row.proposal.Item.Fields.merge(cur)
		p.Title = next.Title
		p.Changes = fieldChanges(cur, next, cs, p.ItemID == "")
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

// fieldChanges mostra o que muda; em item novo, tudo o que ele traz.
func fieldChanges(cur, next ProfileItem, cs []ProfileCategory, fresh bool) (out []ProfileFieldChange) {
	name := func(id string) string {
		if c := findCategory(cs, id); id != "" && c != nil {
			return c.Name
		}
		return ""
	}
	for _, f := range []ProfileFieldChange{{"title", cur.Title, next.Title}, {"body", cur.Body, next.Body}, {"proof", cur.Proof, next.Proof}, {"source", cur.Source, next.Source},
		{"category", name(cur.CategoryID), name(next.CategoryID)}, {"status", cur.Status, next.Status}, {"visibility", cur.Visibility, next.Visibility}} {
		if fresh {
			f.From = ""
		}
		if f.From != f.To {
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
		if e := r.closeQuestions(ctx, q, state, `id = ?`, id); e != nil {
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
			seen := map[string]bool{}
			for _, in := range p.proposal.Items {
				in.Category = c.ID
				res, e := r.saveAgentItem(ctx, q, in.ImportID, in, seen) // o resto das regras continua valendo
				if errors.Is(e, ErrInvalid) || errors.Is(e, ErrNotFound) {
					res.Result, res.Detail = ProfileFailed, e.Error()
				} else if e != nil {
					return e
				}
				seen[res.Ref] = true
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
	var cur ProfileItem
	if p.ItemID != "" {
		cur, err = r.profileItem(ctx, q, "id", p.ItemID)
	} else {
		cur, err = r.profileItem(ctx, q, "ref", in.Ref)
	}
	switch {
	case err == nil && cur.deleted && !cur.undone:
		return res, invalid("o item está na lixeira: restaure-o antes")
	case err == nil && cur.deleted: // de uma importação desfeita: volta com a proposta
		base.ID, base.CreatedAt = cur.ID, cur.CreatedAt
	case err == nil && p.ItemID == "":
		return res, invalid("este item já existe no perfil: peça ao Claude para comparar de novo")
	case err == nil:
		base, action, result = cur, "editado", ProfileUpdated
	case !errors.Is(err, ErrNotFound):
		return res, err
	}
	if action == "criado" {
		base.autoRef = in.AutoRef
	}
	next := in.Fields.merge(base)
	if p.Kind == "numero" && in.Fields.unproven() { // o usuário é a origem
		next.Proof = confirmedByUser + r.s.now().Format("02/01/2006") + "."
		if next.Status == ProfileUnconfirmed {
			next.Status = ProfileConfirmed
		}
	}
	saved, err := r.writeProfileItem(ctx, q, next, ActorUser, "", action)
	return ProfileAgentResult{ID: saved.ID, Ref: saved.Ref, Title: saved.Title, Result: result}, err
}

// ---------- importações ----------

// unnamedImport é o nome das mudanças soltas do agente; só as últimas são listadas,
// para não empurrarem para fora da lista as importações com nome.
const unnamedImport = "Mudanças do agente"

// profileImports lista as importações que ainda dá para desfazer, a mais recente primeiro.
func (r *Repo) profileImports(ctx context.Context, q querier) ([]ProfileImport, error) {
	rows, err := q.QueryContext(ctx, `SELECT m.id, m.label, m.created_at, COUNT(DISTINCT h.item_id) FROM profile_imports m
		JOIN profile_item_history h ON h.owner_id = m.owner_id AND h.import_id = m.id
		WHERE m.owner_id = ? AND m.undone_at IS NULL AND (m.label <> ? OR m.id IN (
			SELECT id FROM profile_imports WHERE owner_id = ? AND label = ? AND undone_at IS NULL ORDER BY id DESC LIMIT 10))
		GROUP BY m.id, m.label, m.created_at ORDER BY m.id DESC LIMIT 100`, r.owner, unnamedImport, r.owner, unnamedImport)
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
		if i.Label == unnamedImport {
			i.Label = "Mudanças do Claude" // o nome gravado continua: é por ele que o limite acima as acha
		}
		out = append(out, i)
	}
	return out, rows.Err()
}

// ProfileUndo resume o que mudou ao desfazer uma importação.
type ProfileUndo struct {
	Removed  int `json:"removed"`  // só existiam por causa dela: foram para a lixeira
	Reverted int `json:"reverted"` // voltaram a como estavam
	Kept     int `json:"kept"`     // mudaram depois: ficaram como estão
}

// UndoProfileImport desfaz uma importação inteira. Cada item volta à última
// versão que não veio de uma importação desfeita: a edição do usuário e a de
// outra importação ficam.
func (r *Repo) UndoProfileImport(ctx context.Context, id string) (u ProfileUndo, err error) {
	err = r.profileTx(ctx, func(q querier) error {
		res, e := q.ExecContext(ctx, `UPDATE profile_imports SET undone_at = ? WHERE owner_id = ? AND id = ? AND undone_at IS NULL`, r.ts(), r.owner, id)
		if e != nil {
			return e
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return fmt.Errorf("%w: importação %s (pode já ter sido desfeita)", ErrNotFound, id)
		}
		if e := r.dropImportQuestions(ctx, q, id); e != nil {
			return e
		}
		cs, e := r.profileCategories(ctx, q)
		if e != nil {
			return e
		}
		items, e := r.importedItems(ctx, q, id)
		if e != nil {
			return e
		}
		for _, itemID := range items {
			cur, e := r.profileItem(ctx, q, "id", itemID)
			if e != nil {
				return e
			}
			old := cur
			e = q.QueryRowContext(ctx, `SELECT category_id, title, body, proof, source, status, visibility, origin FROM profile_item_history h
				WHERE owner_id = ? AND item_id = ? AND action <> 'desfeito'
					AND NOT EXISTS (SELECT 1 FROM profile_imports m WHERE m.owner_id = h.owner_id AND m.id = h.import_id AND m.undone_at IS NOT NULL)
				ORDER BY id DESC LIMIT 1`, r.owner, itemID).
				Scan(&old.CategoryID, &old.Title, &old.Body, &old.Proof, &old.Source, &old.Status, &old.Visibility, &old.Origin)
			switch {
			case errors.Is(e, sql.ErrNoRows) && cur.deleted:
				u.Kept++
			case errors.Is(e, sql.ErrNoRows):
				if e := r.trashProfileItem(ctx, q, itemID, ActorUser, "desfeito"); e != nil {
					return e
				}
				u.Removed++
			case e != nil:
				return e
			default:
				if findCategory(cs, old.CategoryID) == nil { // o usuário apagou a categoria antiga
					old.CategoryID = cur.CategoryID
				}
				if cur.deleted || sameProfileContent(cur, old) {
					u.Kept++
					continue
				}
				if _, e := r.writeProfileItem(ctx, q, old, ActorUser, "", "desfeito"); e != nil {
					return e
				}
				u.Reverted++
			}
		}
		return nil
	})
	if err != nil {
		return ProfileUndo{}, err
	}
	return
}

func (r *Repo) importedItems(ctx context.Context, q querier, importID string) (out []string, err error) {
	rows, err := q.QueryContext(ctx, `SELECT DISTINCT item_id FROM profile_item_history WHERE owner_id = ? AND import_id = ? ORDER BY item_id`, r.owner, importID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

// dropImportQuestions tira as propostas da importação, inclusive as que esperam
// uma categoria junto com as de outra.
func (r *Repo) dropImportQuestions(ctx context.Context, q querier, importID string) error {
	if err := r.closeQuestions(ctx, q, "cancelada", `import_id = ?`, importID); err != nil {
		return err
	}
	qs, err := r.openQuestions(ctx, q, `AND kind = 'categoria'`)
	if err != nil {
		return err
	}
	for _, p := range qs {
		all := len(p.proposal.Items)
		kept := p.proposal.Items[:0]
		for _, i := range p.proposal.Items {
			if i.ImportID != importID {
				kept = append(kept, i)
			}
		}
		if len(kept) == all {
			continue
		}
		if len(kept) == 0 {
			if err := r.closeQuestions(ctx, q, "cancelada", `id = ?`, p.ID); err != nil {
				return err
			}
			continue
		}
		p.proposal.Items = kept
		raw, err := json.Marshal(p.proposal)
		if err != nil {
			return err
		}
		if _, err := q.ExecContext(ctx, `UPDATE profile_questions SET proposal = ? WHERE owner_id = ? AND id = ?`, string(raw), r.owner, p.ID); err != nil {
			return err
		}
	}
	return nil
}
