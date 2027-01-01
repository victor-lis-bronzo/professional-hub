// Package store é a camada de dados única do hub (schema R6): todo acesso passa
// por um Repo restrito a um dono, e toda consulta filtra por owner_id. A
// identidade do dono vem da credencial, nunca do corpo da requisição.
package store

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"math/big"
	"sync"
	"time"
)

// Erros de negócio, para o MCP e a API traduzirem em mensagens claras.
var (
	ErrNotFound        = errors.New("não encontrado")
	ErrInvalid         = errors.New("dados inválidos")
	ErrTransition      = errors.New("mudança de situação não permitida")
	ErrStale           = errors.New("a mudança não foi feita")
	ErrFrozen          = errors.New("currículo congelado: a candidatura já foi enviada")
	ErrCompanyRequired = errors.New("não foi possível deduzir a empresa a partir do endereço da vaga; informe o nome da empresa")
)

// Atores que registram eventos.
const (
	ActorAgent  = "agente"
	ActorUser   = "usuario"
	ActorSystem = "sistema"
)

// Warning é um aviso que não impede o registro (BR-006).
type Warning struct {
	Code      string `json:"code"`
	Message   string `json:"message"`
	RelatedID string `json:"related_id,omitempty"`
}

// Store guarda o banco; use ForOwner para acessar dados.
type Store struct {
	db  *sql.DB
	now func() time.Time
	ids idGen
}

// New cria o Store sobre um banco já migrado.
func New(db *sql.DB) *Store { return &Store{db: db, now: time.Now} }

// SetClock troca o relógio (testes).
func (s *Store) SetClock(now func() time.Time) { s.now = now }

// Now é o relógio do hub.
func (s *Store) Now() time.Time { return s.now() }

// Repo é o acesso aos dados de um único dono.
type Repo struct {
	s     *Store
	owner string
	// preenchidos por ForSearch: em que busca as leituras entram
	search   string
	onDemand bool
	round    string // começo da rodada do horário; vazio, leitura avulsa
}

// ForOwner devolve o Repo de um dono. Dono vazio é recusado em toda operação.
func (s *Store) ForOwner(ownerID string) *Repo { return &Repo{s: s, owner: ownerID} }

type querier interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// tx roda fn em uma transação: erro desfaz tudo, sem deixar dado pela metade.
func (r *Repo) tx(ctx context.Context, fn func(q querier) error) error {
	if r.owner == "" {
		return fmt.Errorf("%w: dono não identificado", ErrInvalid)
	}
	t, err := r.s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("banco indisponível: %w", err)
	}
	if err := fn(t); err != nil {
		t.Rollback()
		return err
	}
	if err := t.Commit(); err != nil {
		return fmt.Errorf("banco: confirmar alterações: %w", err)
	}
	return nil
}

// read roda uma leitura com o dono validado.
func (r *Repo) read(ctx context.Context, fn func(q querier) error) error {
	if r.owner == "" {
		return fmt.Errorf("%w: dono não identificado", ErrInvalid)
	}
	return fn(r.s.db)
}

func (r *Repo) ts() string { return r.s.now().UTC().Format("2006-01-02T15:04:05.000Z") }

func invalid(format string, a ...any) error {
	return fmt.Errorf("%w: %s", ErrInvalid, fmt.Sprintf(format, a...))
}

// ---------- ids (ULID monotônico: ordenam por criação) ----------

type idGen struct {
	mu      sync.Mutex
	lastMS  int64
	lastRnd [10]byte
}

const crockford = "0123456789ABCDEFGHJKMNPQRSTVWXYZ"

func (g *idGen) New(t time.Time) string {
	g.mu.Lock()
	defer g.mu.Unlock()
	ms := t.UnixMilli()
	if ms <= g.lastMS {
		ms = g.lastMS
		for i := len(g.lastRnd) - 1; i >= 0; i-- { // incrementa o aleatório
			g.lastRnd[i]++
			if g.lastRnd[i] != 0 {
				break
			}
		}
	} else {
		g.lastMS = ms
		rand.Read(g.lastRnd[:])
		g.lastRnd[0] &= 0x7f // folga para o incremento
	}
	var raw [16]byte
	raw[0], raw[1], raw[2] = byte(ms>>40), byte(ms>>32), byte(ms>>24)
	raw[3], raw[4], raw[5] = byte(ms>>16), byte(ms>>8), byte(ms)
	copy(raw[6:], g.lastRnd[:])
	n := new(big.Int).SetBytes(raw[:])
	out := make([]byte, 26)
	mod, base := new(big.Int), big.NewInt(32)
	for i := 25; i >= 0; i-- {
		n.DivMod(n, base, mod)
		out[i] = crockford[mod.Int64()]
	}
	return string(out)
}

func (r *Repo) newID() string { return r.s.ids.New(r.s.now()) }

// NewStorageKey gera a chave com que um arquivo é guardado no armazenamento.
func (r *Repo) NewStorageKey() string { return r.newID() }

// ---------- eventos de situação ----------

// Event é um registro datado de mudança de situação.
type Event struct {
	ID         string `json:"id"`
	EntityType string `json:"entity_type"`
	EntityID   string `json:"entity_id"`
	Kind       string `json:"kind"`
	From       string `json:"from,omitempty"`
	To         string `json:"to"`
	Actor      string `json:"actor"`
	Note       string `json:"note,omitempty"`
	At         string `json:"at"`
}

func (r *Repo) addEvent(ctx context.Context, q querier, entityType, entityID, kind, from, to, actor, note string) error {
	_, err := q.ExecContext(ctx, `INSERT INTO status_events
		(id, owner_id, entity_type, entity_id, kind, from_status, to_status, actor, note, created_at)
		VALUES (?,?,?,?,?,?,?,?,?,?)`,
		r.newID(), r.owner, entityType, entityID, kind, from, to, actor, note, r.ts())
	return err
}

func (r *Repo) events(ctx context.Context, q querier, entityType, entityID string) ([]Event, error) {
	rows, err := q.QueryContext(ctx, `SELECT id, entity_type, entity_id, kind, from_status, to_status, actor, note, created_at
		FROM status_events WHERE owner_id = ? AND entity_type = ? AND entity_id = ? ORDER BY id`,
		r.owner, entityType, entityID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Event
	for rows.Next() {
		var e Event
		if err := rows.Scan(&e.ID, &e.EntityType, &e.EntityID, &e.Kind, &e.From, &e.To, &e.Actor, &e.Note, &e.At); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}
