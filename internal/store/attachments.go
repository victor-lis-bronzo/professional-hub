package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/victor-lis-bronzo/professional-hub/internal/norm"
)

// Attachment é um arquivo guardado junto da empresa ou da candidatura.
type Attachment struct {
	ID         string `json:"id"`
	Label      string `json:"label"` // descrição
	Filename   string `json:"filename"`
	MimeType   string `json:"mime_type"`
	SizeBytes  int64  `json:"size_bytes"`
	Origin     string `json:"origin"` // agente | usuario | sistema
	CreatedAt  string `json:"created_at"`
	StorageKey string `json:"-"`
}

// FileInput descreve um arquivo já gravado no armazenamento, a registrar no banco.
type FileInput struct {
	CompanyID     string // exatamente um dos dois
	ApplicationID string
	Label         string
	Filename      string
	MimeType      string
	SizeBytes     int64
	StorageKey    string
	Origin        string
}

func (r *Repo) attachments(ctx context.Context, q querier, parentCol, parentID, kind string) ([]Attachment, error) {
	rows, err := q.QueryContext(ctx, `SELECT id, label, filename, mime_type, size_bytes, origin, created_at, storage_key
		FROM attachments WHERE owner_id = ? AND `+parentCol+` = ? AND kind = ? ORDER BY id`, r.owner, parentID, kind)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Attachment
	for rows.Next() {
		var a Attachment
		if err := rows.Scan(&a.ID, &a.Label, &a.Filename, &a.MimeType, &a.SizeBytes, &a.Origin, &a.CreatedAt, &a.StorageKey); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// AddFile registra no banco um arquivo da empresa ou da candidatura. O arquivo
// em si já deve estar no armazenamento (chave em StorageKey).
func (r *Repo) AddFile(ctx context.Context, in FileInput) (a Attachment, err error) {
	if (in.CompanyID == "") == (in.ApplicationID == "") {
		return Attachment{}, invalid("informe a empresa ou a candidatura (só uma)")
	}
	label := norm.Text(in.Label)
	if norm.IsEmpty(label) {
		label = in.Filename
	}
	origin := in.Origin
	if origin == "" {
		origin = ActorUser
	}
	err = r.tx(ctx, func(q querier) error {
		var e error
		if in.CompanyID != "" {
			_, e = r.getCompany(ctx, q, in.CompanyID)
		} else {
			_, e = r.getApplication(ctx, q, in.ApplicationID)
		}
		if e != nil {
			return e
		}
		a = Attachment{ID: r.newID(), Label: label, Filename: in.Filename, MimeType: in.MimeType, SizeBytes: in.SizeBytes,
			Origin: origin, CreatedAt: r.ts(), StorageKey: in.StorageKey}
		var company, app any
		if in.CompanyID != "" {
			company = in.CompanyID
		} else {
			app = in.ApplicationID
		}
		_, e = q.ExecContext(ctx, `INSERT INTO attachments
			(id, owner_id, company_id, application_id, kind, purpose, label, filename, mime_type, size_bytes, storage_key, origin, created_at)
			VALUES (?,?,?,?,'arquivo','pesquisa',?,?,?,?,?,?,?)`,
			a.ID, r.owner, company, app, a.Label, a.Filename, a.MimeType, a.SizeBytes, a.StorageKey, origin, a.CreatedAt)
		return e
	})
	return
}

// GetFile devolve os dados de um arquivo anexado (inclui StorageKey).
func (r *Repo) GetFile(ctx context.Context, id string) (a Attachment, err error) {
	err = r.read(ctx, func(q querier) error {
		e := q.QueryRowContext(ctx, `SELECT id, label, filename, mime_type, size_bytes, origin, created_at, storage_key
			FROM attachments WHERE owner_id = ? AND id = ? AND kind = 'arquivo'`, r.owner, id).
			Scan(&a.ID, &a.Label, &a.Filename, &a.MimeType, &a.SizeBytes, &a.Origin, &a.CreatedAt, &a.StorageKey)
		if errors.Is(e, sql.ErrNoRows) {
			return fmt.Errorf("%w: anexo %s", ErrNotFound, id)
		}
		return e
	})
	return
}

// DeleteAttachment apaga o registro de um anexo ou link (ação do usuário) e devolve
// a chave do arquivo no armazenamento, se houver, para o chamador apagá-lo.
func (r *Repo) DeleteAttachment(ctx context.Context, id string) (storageKey string, err error) {
	err = r.tx(ctx, func(q querier) error {
		e := q.QueryRowContext(ctx, `SELECT storage_key FROM attachments WHERE owner_id = ? AND id = ?`, r.owner, id).Scan(&storageKey)
		if errors.Is(e, sql.ErrNoRows) {
			return fmt.Errorf("%w: anexo %s", ErrNotFound, id)
		}
		if e != nil {
			return e
		}
		_, e = q.ExecContext(ctx, `DELETE FROM attachments WHERE owner_id = ? AND id = ?`, r.owner, id)
		return e
	})
	return
}
