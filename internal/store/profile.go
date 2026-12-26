package store

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/victor-lis-bronzo/professional-hub/internal/norm"
)

// Situação de um item do perfil.
const (
	ProfileConfirmed   = "confirmado"
	ProfileMeasured    = "medido"
	ProfileUnconfirmed = "falta_confirmar"
)

// Visibilidade de um item do perfil.
const (
	VisibilityPublic   = "publico"
	VisibilityResume   = "curriculo"
	VisibilityInternal = "interno"
)

// ProfileRules é a categoria das regras de publicação.
const ProfileRules = "regras"

const (
	maxProfileTitle = 300
	maxProfileBody  = 20000
	maxProfileProof = 2000
)

var visibilityRank = map[string]int{VisibilityInternal: 0, VisibilityResume: 1, VisibilityPublic: 2}

// defaultProfileCategories são as dez categorias prontas, na ordem da tela.
var defaultProfileCategories = []struct{ slug, name, description string }{
	{"quem-sou", "Quem sou", "Nome, cargo, cidade, idiomas, contatos e resumo."},
	{"pontos-de-vista", "Pontos de vista", "Como você trabalha e o que pensa sobre a profissão."},
	{"experiencia", "Experiência", "Onde trabalhou, o que fez e o que mudou por causa disso."},
	{"projetos", "Projetos", "O que você construiu, com o papel que teve e a tecnologia."},
	{"habilidades", "Habilidades", "O que você sabe fazer e quanto domina."},
	{"numeros", "Números", "Resultados que dá para medir, sempre com a origem."},
	{"formacao", "Formação", "Cursos, certificações e o que está estudando."},
	{"recomendacoes", "Recomendações", "O que outras pessoas disseram do seu trabalho."},
	{"textos", "Textos prontos", "Resumo, apresentação e respostas para reaproveitar."},
	{ProfileRules, "Regras de publicação", "O que pode e o que nunca pode sair do seu perfil."},
}

// ProfileCategory agrupa itens do perfil.
type ProfileCategory struct {
	ID          string `json:"id"`
	Slug        string `json:"slug"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Builtin     bool   `json:"builtin"`
	Hidden      bool   `json:"hidden"`
	Items       int    `json:"items"`
}

// ProfileItem é um fato, ponto de vista ou regra do usuário.
type ProfileItem struct {
	ID         string `json:"id"`
	CategoryID string `json:"category_id"`
	Ref        string `json:"ref"`
	Title      string `json:"title"`
	Body       string `json:"body,omitempty"`
	Proof      string `json:"proof,omitempty"`
	Source     string `json:"source,omitempty"`
	Status     string `json:"status"`
	Visibility string `json:"visibility"`
	Origin     string `json:"origin"` // quem escreveu por último: agente | usuario
	CreatedAt  string `json:"created_at"`
	UpdatedAt  string `json:"updated_at"`

	deleted, undone, autoRef bool
}

// ProfileItemEdit cria ou altera um item; ponteiro nulo não muda o campo.
type ProfileItemEdit struct {
	CategoryID *string `json:"category_id"`
	Title      *string `json:"title"`
	Body       *string `json:"body"`
	Proof      *string `json:"proof"`
	Source     *string `json:"source"`
	Status     *string `json:"status"`
	Visibility *string `json:"visibility"`
}

// ProfileItemChange mostra como o item ficou depois de uma mudança.
type ProfileItemChange struct {
	ID         string `json:"id"`
	Action     string `json:"action"` // criado | editado | lixeira | restaurado | desfeito
	Actor      string `json:"actor"`
	CategoryID string `json:"category_id"`
	Title      string `json:"title"`
	Body       string `json:"body,omitempty"`
	Proof      string `json:"proof,omitempty"`
	Status     string `json:"status"`
	Visibility string `json:"visibility"`
	At         string `json:"at"`
}

// Profile é o perfil inteiro, como a tela o mostra.
type Profile struct {
	Categories []ProfileCategory `json:"categories"`
	Items      []ProfileItem     `json:"items"`
	Questions  []ProfileQuestion `json:"questions"`
	Imports    []ProfileImport   `json:"imports"`
}

// profileTx roda fn com as categorias prontas já criadas para o dono.
func (r *Repo) profileTx(ctx context.Context, fn func(q querier) error) error {
	return r.tx(ctx, func(q querier) error {
		var n int
		if err := q.QueryRowContext(ctx, `SELECT COUNT(*) FROM profile_categories WHERE owner_id = ?`, r.owner).Scan(&n); err != nil {
			return err
		}
		if n == 0 {
			now := r.ts()
			for i, c := range defaultProfileCategories {
				if _, err := q.ExecContext(ctx, `INSERT INTO profile_categories (id, owner_id, slug, name, description, builtin, position, created_at, updated_at)
					VALUES (?,?,?,?,?,1,?,?,?)`, r.newID(), r.owner, c.slug, c.name, c.description, i, now, now); err != nil {
					return err
				}
			}
		}
		return fn(q)
	})
}

// GetProfile devolve o perfil inteiro do dono.
func (r *Repo) GetProfile(ctx context.Context) (p Profile, err error) {
	err = r.profileTx(ctx, func(q querier) (e error) {
		if p.Categories, e = r.profileCategories(ctx, q); e != nil {
			return
		}
		if p.Items, e = r.profileItems(ctx, q); e != nil {
			return
		}
		if p.Questions, e = r.profileQuestions(ctx, q, p.Items); e != nil {
			return
		}
		p.Imports, e = r.profileImports(ctx, q)
		return
	})
	return
}

// ---------- categorias ----------

func (r *Repo) profileCategories(ctx context.Context, q querier) ([]ProfileCategory, error) {
	rows, err := q.QueryContext(ctx, `SELECT c.id, c.slug, c.name, c.description, c.builtin, c.hidden,
			(SELECT COUNT(*) FROM profile_items i WHERE i.owner_id = c.owner_id AND i.category_id = c.id AND i.deleted_at IS NULL)
		FROM profile_categories c WHERE c.owner_id = ? ORDER BY c.position, c.id`, r.owner)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ProfileCategory{}
	for rows.Next() {
		var c ProfileCategory
		var builtin, hidden int
		if err := rows.Scan(&c.ID, &c.Slug, &c.Name, &c.Description, &builtin, &hidden, &c.Items); err != nil {
			return nil, err
		}
		c.Builtin, c.Hidden = builtin == 1, hidden == 1
		out = append(out, c)
	}
	return out, rows.Err()
}

// findCategory acha a categoria pelo id, pelo slug ou pelo nome (atual ou de fábrica).
func findCategory(cs []ProfileCategory, s string) *ProfileCategory {
	key := norm.TitleKey(s)
	for i := range cs {
		if cs[i].ID == s || cs[i].Slug == s || norm.TitleKey(cs[i].Name) == key {
			return &cs[i]
		}
	}
	for i := range cs { // o nome com que foi criada, antes de renomear
		if key != "" && cs[i].Slug == slugOf(s) {
			return &cs[i]
		}
	}
	for _, d := range defaultProfileCategories {
		if norm.TitleKey(d.name) == key {
			return findCategory(cs, d.slug)
		}
	}
	return nil
}

func checkCategoryName(cs []ProfileCategory, id, name string) error {
	if norm.TitleKey(name) == "" {
		return invalid("a categoria precisa de um nome")
	}
	if utf8.RuneCountInString(name) > 60 {
		return invalid("o nome da categoria passa de 60 caracteres")
	}
	if c := findCategory(cs, name); c != nil && c.ID != id {
		return invalid("já existe a categoria %q", c.Name)
	}
	return nil
}

func (r *Repo) createCategory(ctx context.Context, q querier, name, description string) (ProfileCategory, error) {
	cs, err := r.profileCategories(ctx, q)
	if err != nil {
		return ProfileCategory{}, err
	}
	name, description = norm.Text(name), norm.Text(description)
	if err := checkCategoryName(cs, "", name); err != nil {
		return ProfileCategory{}, err
	}
	if utf8.RuneCountInString(description) > maxProfileTitle {
		return ProfileCategory{}, invalid("a descrição da categoria passa de %d caracteres", maxProfileTitle)
	}
	slug := slugOf(name)
	for _, c := range cs { // uma categoria renomeada guarda o slug antigo
		if c.Slug == slug {
			slug += "-" + strings.ToLower(r.newID())
			break
		}
	}
	c := ProfileCategory{ID: r.newID(), Slug: slug, Name: name, Description: description}
	now := r.ts()
	_, err = q.ExecContext(ctx, `INSERT INTO profile_categories (id, owner_id, slug, name, description, position, created_at, updated_at)
		SELECT ?, ?, ?, ?, ?, MAX(position) + 1, ?, ? FROM profile_categories WHERE owner_id = ?`,
		c.ID, r.owner, c.Slug, c.Name, c.Description, now, now, r.owner)
	return c, err
}

// CreateProfileCategory cria uma categoria do usuário (BR-028).
func (r *Repo) CreateProfileCategory(ctx context.Context, name, description string) (c ProfileCategory, err error) {
	err = r.profileTx(ctx, func(q querier) (e error) {
		c, e = r.createCategory(ctx, q, name, description)
		return
	})
	return
}

// ProfileCategoryEdit altera só os campos informados.
type ProfileCategoryEdit struct {
	Name        *string `json:"name"`
	Description *string `json:"description"`
	Hidden      *bool   `json:"hidden"`
}

// UpdateProfileCategory renomeia, descreve, esconde ou mostra uma categoria.
// Esconder só a tira da lista do usuário: os itens continuam valendo.
func (r *Repo) UpdateProfileCategory(ctx context.Context, id string, in ProfileCategoryEdit) (c ProfileCategory, err error) {
	err = r.profileTx(ctx, func(q querier) error {
		cs, e := r.profileCategories(ctx, q)
		if e != nil {
			return e
		}
		found := false
		for _, x := range cs {
			if x.ID == id {
				c, found = x, true
			}
		}
		if !found {
			return fmt.Errorf("%w: categoria %s", ErrNotFound, id)
		}
		if in.Name != nil {
			c.Name = norm.Text(*in.Name)
			if e := checkCategoryName(cs, id, c.Name); e != nil {
				return e
			}
		}
		if in.Description != nil {
			c.Description = norm.Text(*in.Description)
			if utf8.RuneCountInString(c.Description) > maxProfileTitle {
				return invalid("a descrição da categoria passa de %d caracteres", maxProfileTitle)
			}
		}
		if in.Hidden != nil {
			c.Hidden = *in.Hidden
		}
		hidden := 0
		if c.Hidden {
			hidden = 1
		}
		_, e = q.ExecContext(ctx, `UPDATE profile_categories SET name = ?, description = ?, hidden = ?, updated_at = ? WHERE owner_id = ? AND id = ?`,
			c.Name, c.Description, hidden, r.ts(), r.owner, id)
		return e
	})
	return
}

// DeleteProfileCategory apaga uma categoria criada pelo usuário que esteja vazia.
func (r *Repo) DeleteProfileCategory(ctx context.Context, id string) error {
	return r.profileTx(ctx, func(q querier) error {
		var builtin, live, trashed int
		err := q.QueryRowContext(ctx, `SELECT builtin,
				(SELECT COUNT(*) FROM profile_items WHERE owner_id = ?1 AND category_id = ?2 AND deleted_at IS NULL),
				(SELECT COUNT(*) FROM profile_items WHERE owner_id = ?1 AND category_id = ?2 AND deleted_at IS NOT NULL)
			FROM profile_categories WHERE owner_id = ?1 AND id = ?2`, r.owner, id).Scan(&builtin, &live, &trashed)
		switch {
		case errors.Is(err, sql.ErrNoRows):
			return fmt.Errorf("%w: categoria %s", ErrNotFound, id)
		case err != nil:
			return err
		case builtin == 1:
			return invalid("esta categoria já vem com o hub: dá para esconder, não para apagar")
		case live > 0:
			return invalid("a categoria ainda tem itens: mova-os antes de apagar")
		case trashed > 0:
			return invalid("a categoria ainda tem itens na lixeira: restaure-os e mova-os, ou espere a lixeira esvaziar")
		}
		qs, err := r.openQuestions(ctx, q, "")
		if err != nil {
			return err
		}
		for _, p := range qs { // uma proposta para esta categoria não teria mais onde entrar
			if i := p.proposal.Item; i != nil && i.Fields.CategoryID != nil && *i.Fields.CategoryID == id {
				if err := r.closeQuestions(ctx, q, "cancelada", `id = ?`, p.ID); err != nil {
					return err
				}
			}
		}
		_, err = q.ExecContext(ctx, `DELETE FROM profile_categories WHERE owner_id = ? AND id = ?`, r.owner, id)
		return err
	})
}

// FindProfileCategory acha uma categoria pelo id, pelo slug ou pelo nome.
func FindProfileCategory(cs []ProfileCategory, s string) *ProfileCategory { return findCategory(cs, s) }

// ---------- itens ----------

const profileItemCols = `id, category_id, ref, title, body, proof, source, status, visibility, origin, created_at, updated_at, deleted_at IS NOT NULL, undone, auto_ref`

func scanProfileItem(s rowScanner) (i ProfileItem, err error) {
	var deleted, undone, autoRef int
	err = s.Scan(&i.ID, &i.CategoryID, &i.Ref, &i.Title, &i.Body, &i.Proof, &i.Source, &i.Status, &i.Visibility, &i.Origin,
		&i.CreatedAt, &i.UpdatedAt, &deleted, &undone, &autoRef)
	i.deleted, i.undone, i.autoRef = deleted == 1, undone == 1, autoRef == 1
	return
}

func (r *Repo) profileItems(ctx context.Context, q querier) ([]ProfileItem, error) {
	rows, err := q.QueryContext(ctx, `SELECT `+profileItemCols+` FROM profile_items
		WHERE owner_id = ? AND deleted_at IS NULL ORDER BY id`, r.owner)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ProfileItem{}
	for rows.Next() {
		i, err := scanProfileItem(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, i)
	}
	return out, rows.Err()
}

// profileItem busca um item, inclusive na lixeira (o chamador confere deleted).
func (r *Repo) profileItem(ctx context.Context, q querier, column, value string) (ProfileItem, error) {
	i, err := scanProfileItem(q.QueryRowContext(ctx, `SELECT `+profileItemCols+` FROM profile_items
		WHERE owner_id = ? AND `+column+` = ?`, r.owner, value))
	if errors.Is(err, sql.ErrNoRows) {
		return ProfileItem{}, fmt.Errorf("%w: item do perfil %s", ErrNotFound, value)
	}
	return i, err
}

func (r *Repo) liveProfileItem(ctx context.Context, q querier, id string) (ProfileItem, error) {
	i, err := r.profileItem(ctx, q, "id", id)
	if err == nil && i.deleted {
		return ProfileItem{}, fmt.Errorf("%w: item do perfil %s (está na lixeira)", ErrNotFound, id)
	}
	return i, err
}

// apply devolve o item com os campos informados trocados, já normalizados.
func (e ProfileItemEdit) apply(i ProfileItem) ProfileItem {
	set := func(dst *string, v *string, clean func(string) string) {
		if v != nil {
			*dst = clean(*v)
		}
	}
	set(&i.CategoryID, e.CategoryID, strings.TrimSpace)
	set(&i.Title, e.Title, norm.Text)
	set(&i.Body, e.Body, cleanBlock)
	set(&i.Proof, e.Proof, cleanBlock)
	set(&i.Source, e.Source, norm.Text)
	set(&i.Status, e.Status, strings.TrimSpace)
	set(&i.Visibility, e.Visibility, strings.TrimSpace)
	return i
}

func cleanBlock(s string) string { return strings.TrimSpace(strings.ReplaceAll(s, "\r\n", "\n")) }

func checkProfileItem(i ProfileItem) error {
	if itemKey(i.Title) == "" {
		return invalid("o item precisa de um título")
	}
	for _, f := range []struct {
		name, value string
		max         int
	}{{"o título", i.Title, maxProfileTitle}, {"o texto", i.Body, maxProfileBody}, {"a prova", i.Proof, maxProfileProof},
		{"a origem", i.Source, maxProfileTitle}, {"a referência", i.Ref, maxProfileTitle}} {
		if utf8.RuneCountInString(f.value) > f.max {
			return invalid("%s passa de %d caracteres", f.name, f.max)
		}
	}
	switch i.Status {
	case ProfileConfirmed, ProfileMeasured, ProfileUnconfirmed:
	default:
		return invalid("situação %q desconhecida: use confirmado, medido ou falta_confirmar", i.Status)
	}
	if _, ok := visibilityRank[i.Visibility]; !ok {
		return invalid("visibilidade %q desconhecida: use publico, curriculo ou interno", i.Visibility)
	}
	return nil
}

func sameProfileContent(a, b ProfileItem) bool {
	return a.CategoryID == b.CategoryID && a.Title == b.Title && a.Body == b.Body && a.Proof == b.Proof &&
		a.Source == b.Source && a.Status == b.Status && a.Visibility == b.Visibility
}

// titleRef é a referência de um item que não trouxe a sua.
func titleRef(categorySlug, title string) string {
	slug := slugOf(title)
	if len(slug) > 120 {
		slug = slug[:100] + "-" + hashOf(slug)[:12]
	}
	return categorySlug + "/" + slug
}

// itemKey compara títulos sem juntar "C", "C++" e "C#", que só diferem no sinal.
func itemKey(s string) string {
	return norm.TitleKey(strings.NewReplacer("+", " plus ", "#", " sharp ").Replace(s))
}

func slugOf(s string) string { return strings.ReplaceAll(itemKey(s), " ", "-") }

func hashOf(parts ...string) string {
	h := sha256.Sum256([]byte(strings.Join(parts, "\x00")))
	return hex.EncodeToString(h[:])
}

// itemWrite grava um item (novo se ID vazio) e o histórico.
func (r *Repo) writeProfileItem(ctx context.Context, q querier, i ProfileItem, actor, importID, action string) (ProfileItem, error) {
	if err := checkProfileItem(i); err != nil {
		return i, err
	}
	var n int
	if err := q.QueryRowContext(ctx, `SELECT COUNT(*) FROM profile_categories WHERE owner_id = ? AND id = ?`, r.owner, i.CategoryID).Scan(&n); err != nil {
		return i, err
	}
	if n == 0 {
		return i, invalid("escolha uma categoria do perfil")
	}
	i.UpdatedAt = r.ts()
	autoRef := 0
	if i.autoRef {
		autoRef = 1
	}
	var err error
	if i.ID == "" {
		i.ID, i.CreatedAt = r.newID(), i.UpdatedAt
		_, err = q.ExecContext(ctx, `INSERT INTO profile_items (id, owner_id, category_id, ref, ref_hash, auto_ref, title, body, proof, source, status, visibility, origin, created_at, updated_at)
			VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`, i.ID, r.owner, i.CategoryID, i.Ref, hashOf(i.Ref), autoRef, i.Title, i.Body, i.Proof, i.Source,
			i.Status, i.Visibility, i.Origin, i.CreatedAt, i.UpdatedAt)
	} else {
		_, err = q.ExecContext(ctx, `UPDATE profile_items SET category_id = ?, title = ?, body = ?, proof = ?, source = ?, status = ?, visibility = ?,
			origin = ?, updated_at = ?, deleted_at = NULL, undone = 0 WHERE owner_id = ? AND id = ?`, i.CategoryID, i.Title, i.Body, i.Proof, i.Source,
			i.Status, i.Visibility, i.Origin, i.UpdatedAt, r.owner, i.ID)
	}
	if err != nil {
		return i, err
	}
	i.deleted, i.undone = false, false
	return i, r.profileHistory(ctx, q, i.ID, actor, importID, action)
}

func (r *Repo) profileHistory(ctx context.Context, q querier, itemID, actor, importID, action string) error {
	_, err := q.ExecContext(ctx, `INSERT INTO profile_item_history (id, owner_id, item_id, import_id, action, actor, category_id, title, body, proof, source, status, visibility, origin, created_at)
		SELECT ?, owner_id, id, ?, ?, ?, category_id, title, body, proof, source, status, visibility, origin, ?
		FROM profile_items WHERE owner_id = ? AND id = ?`, r.newID(), importID, action, actor, r.ts(), r.owner, itemID)
	return err
}

// freeRef devolve uma referência ainda não usada pelo dono, a partir da categoria e do título.
func (r *Repo) freeRef(ctx context.Context, q querier, categorySlug, title string) (string, error) {
	ref := titleRef(categorySlug, title)
	var n int
	if err := q.QueryRowContext(ctx, `SELECT (SELECT COUNT(*) FROM profile_items WHERE owner_id = ?1 AND ref = ?2)
		+ (SELECT COUNT(*) FROM profile_discarded WHERE owner_id = ?1 AND ref_hash = ?3)`, r.owner, ref, hashOf(ref)).Scan(&n); err != nil {
		return "", err
	}
	if n > 0 {
		ref += "-" + strings.ToLower(r.newID())
	}
	return ref, nil
}

// CreateProfileItem cria um item escrito pelo usuário.
func (r *Repo) CreateProfileItem(ctx context.Context, in ProfileItemEdit) (i ProfileItem, err error) {
	err = r.profileTx(ctx, func(q querier) error {
		n := in.apply(ProfileItem{Status: ProfileConfirmed, Visibility: VisibilityInternal, Origin: ActorUser})
		cs, e := r.profileCategories(ctx, q)
		if e != nil {
			return e
		}
		c := findCategory(cs, n.CategoryID)
		if c == nil || n.CategoryID == "" {
			return invalid("escolha uma categoria do perfil")
		}
		n.CategoryID = c.ID
		if n.Ref, e = r.freeRef(ctx, q, c.Slug, n.Title); e != nil {
			return e
		}
		n.autoRef = true
		if i, e = r.writeProfileItem(ctx, q, n, ActorUser, "", "criado"); e != nil {
			return e
		}
		// o agente esperava para criar este mesmo item: agora seria trocar o que o usuário escreveu
		return r.closeQuestions(ctx, q, "cancelada", `subject = ?`, n.Ref)
	})
	return
}

// UpdateProfileItem altera um item a pedido do usuário; dali em diante o agente
// pergunta antes de mexer nele (BR-026).
func (r *Repo) UpdateProfileItem(ctx context.Context, id string, in ProfileItemEdit) (i ProfileItem, err error) {
	err = r.profileTx(ctx, func(q querier) error {
		cur, e := r.liveProfileItem(ctx, q, id)
		if e != nil {
			return e
		}
		n := in.apply(cur)
		if sameProfileContent(cur, n) {
			i = cur
			return nil
		}
		n.Origin = ActorUser
		i, e = r.writeProfileItem(ctx, q, n, ActorUser, "", "editado")
		return e
	})
	return
}

// TrashProfileItem manda o item para a lixeira e cancela as dúvidas abertas sobre ele.
func (r *Repo) TrashProfileItem(ctx context.Context, id, actor string) (i ProfileItem, err error) {
	err = r.profileTx(ctx, func(q querier) (e error) {
		if i, e = r.liveProfileItem(ctx, q, id); e != nil {
			return
		}
		return r.trashProfileItem(ctx, q, id, actor, "lixeira")
	})
	return
}

func (r *Repo) trashProfileItem(ctx context.Context, q querier, id, actor, action string) error {
	undone := 0
	if action == "desfeito" {
		undone = 1
	}
	if _, err := q.ExecContext(ctx, `UPDATE profile_items SET deleted_at = ?, undone = ? WHERE owner_id = ? AND id = ?`, r.ts(), undone, r.owner, id); err != nil {
		return err
	}
	if err := r.closeQuestions(ctx, q, "cancelada", `item_id = ?`, id); err != nil {
		return err
	}
	return r.profileHistory(ctx, q, id, actor, "", action)
}

// ProfileItemHistory devolve as mudanças de um item, da mais recente à mais antiga.
func (r *Repo) ProfileItemHistory(ctx context.Context, id string) (out []ProfileItemChange, err error) {
	err = r.read(ctx, func(q querier) error {
		if _, e := r.liveProfileItem(ctx, q, id); e != nil {
			return e
		}
		rows, e := q.QueryContext(ctx, `SELECT id, action, actor, category_id, title, body, proof, status, visibility, created_at
			FROM profile_item_history WHERE owner_id = ? AND item_id = ? ORDER BY id DESC`, r.owner, id)
		if e != nil {
			return e
		}
		defer rows.Close()
		for rows.Next() {
			var c ProfileItemChange
			if e := rows.Scan(&c.ID, &c.Action, &c.Actor, &c.CategoryID, &c.Title, &c.Body, &c.Proof, &c.Status, &c.Visibility, &c.At); e != nil {
				return e
			}
			out = append(out, c)
		}
		return rows.Err()
	})
	return
}
