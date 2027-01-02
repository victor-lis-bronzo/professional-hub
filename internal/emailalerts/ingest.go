package emailalerts

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/victor-lis-bronzo/professional-hub/internal/auth"
	"github.com/victor-lis-bronzo/professional-hub/internal/collector"
	"github.com/victor-lis-bronzo/professional-hub/internal/httpserver"
	"github.com/victor-lis-bronzo/professional-hub/internal/norm"
	"github.com/victor-lis-bronzo/professional-hub/internal/store"
)

// Limites de um pedido do código; os de uma vaga ficam em job.go.
const (
	maxBody    = 256 << 10
	maxIDs     = 200
	storedTime = "2006-01-02T15:04:05.000Z"
)

type ingest struct{ store *store.Store }

// NewIngest devolve as rotas que o código do Apps Script chama, já sem o prefixo /ingest/email.
func NewIngest(s *store.Store) http.Handler {
	h := &ingest{s}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /run", handle(h, h.run))
	mux.HandleFunc("POST /check", handle(h, h.check))
	mux.HandleFunc("POST /messages", handle(h, h.message))
	mux.HandleFunc("POST /archived", handle(h, h.archived))
	return mux
}

// badRequest é um pedido fora dos limites de quantidade: 400.
type badRequest string

func (e badRequest) Error() string { return string(e) }

// handle lê o corpo, chama fn com os dados do dono da chave e escreve a resposta ou o erro.
func handle[In any](h *ingest, fn func(*http.Request, *store.Repo, In) (any, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		who, ok := auth.From(r.Context())
		if !ok {
			httpserver.WriteError(w, http.StatusUnauthorized, "não autenticado")
			return
		}
		var in In
		if err := decode(http.MaxBytesReader(w, r.Body, maxBody), &in); err != nil {
			var tooBig *http.MaxBytesError
			if errors.As(err, &tooBig) {
				httpserver.WriteError(w, http.StatusRequestEntityTooLarge, "o pedido é grande demais")
				return
			}
			httpserver.WriteError(w, http.StatusBadRequest, "corpo da requisição não é um JSON válido")
			return
		}
		out, err := fn(r, h.store.ForOwner(who.Owner), in)
		var bad badRequest
		switch {
		case err == nil:
			httpserver.WriteJSON(w, http.StatusOK, out)
		case errors.As(err, &bad):
			httpserver.WriteError(w, http.StatusBadRequest, err.Error())
		case errors.Is(err, store.ErrAlertOff):
			httpserver.WriteError(w, http.StatusConflict, err.Error())
		case errors.Is(err, store.ErrInvalid):
			httpserver.WriteError(w, http.StatusUnprocessableEntity, err.Error())
		default:
			log.Printf("alertas: erro interno: %v", err)
			httpserver.WriteError(w, http.StatusInternalServerError, "erro interno ao acessar o banco; nada foi alterado, tente novamente")
		}
	}
}

// decode lê o corpo inteiro, que é um JSON só: a sobra também conta no limite de tamanho.
func decode(body io.Reader, in any) error {
	d := json.NewDecoder(body)
	if err := d.Decode(in); err != nil {
		return err
	}
	switch _, err := d.Token(); err {
	case io.EOF:
		return nil
	case nil:
		return errors.New("sobra depois do JSON")
	default:
		return err
	}
}

type runIn struct {
	Version int `json:"version"`
}

func (h *ingest) run(r *http.Request, repo *store.Repo, in runIn) (any, error) {
	alerts, err := repo.StartEmailRun(r.Context(), in.Version)
	return map[string]any{"alerts": alerts}, err
}

type checkIn struct {
	Version    int      `json:"version"`
	AlertID    string   `json:"alert_id"`
	MessageIDs []string `json:"message_ids"`
}

func (h *ingest) check(r *http.Request, repo *store.Repo, in checkIn) (any, error) {
	if err := checkIDs(in.MessageIDs); err != nil {
		return nil, err
	}
	read, archive, err := repo.CheckEmails(r.Context(), in.Version, in.AlertID, in.MessageIDs)
	return map[string]any{"read": read, "archive": archive}, err
}

func (h *ingest) archived(r *http.Request, repo *store.Repo, in struct {
	MessageIDs []string `json:"message_ids"`
}) (any, error) {
	if err := checkIDs(in.MessageIDs); err != nil {
		return nil, err
	}
	return map[string]bool{"ok": true}, repo.MarkEmailsArchived(r.Context(), in.MessageIDs)
}

func checkIDs(ids []string) error {
	if len(ids) == 0 || len(ids) > maxIDs {
		return badRequest(fmt.Sprintf("envie de 1 a %d mensagens por vez", maxIDs))
	}
	return nil
}

type messageIn struct {
	Version    int    `json:"version"`
	AlertID    string `json:"alert_id"`
	MessageID  string `json:"message_id"`
	ReceivedAt string `json:"received_at"`
	Outcome    string `json:"outcome"`
	Error      string `json:"error"`
	Jobs       []Job  `json:"jobs"`
}

func (h *ingest) message(r *http.Request, repo *store.Repo, in messageIn) (any, error) {
	at, err := time.Parse(time.RFC3339, in.ReceivedAt)
	if err != nil {
		return nil, fmt.Errorf("%w: received_at precisa ser uma data com hora", store.ErrInvalid)
	}
	if in.MessageID == "" || len(in.MessageID) > MaxField {
		return nil, fmt.Errorf("%w: falta o id da mensagem", store.ErrInvalid)
	}
	m := store.EmailMessage{ID: in.MessageID, AlertID: in.AlertID, Version: in.Version, Outcome: in.Outcome,
		ReceivedAt: at.UTC().Format(storedTime), Error: cutText(norm.Text(in.Error), 200)}
	switch in.Outcome {
	case store.MailJobs:
		// uma vaga ruim derruba o e-mail inteiro: nada entra pela metade
		if problem := CheckJobs(in.Jobs); problem != "" {
			m.Outcome, m.Error = store.MailFailed, problem
			break
		}
		prefs, err := repo.Preferences(r.Context())
		if err != nil {
			return nil, err
		}
		if m.Jobs, err = prepare(in.Jobs, prefs); err != nil {
			return nil, err
		}
	case store.MailNoJobs, store.MailFailed:
	default:
		return nil, fmt.Errorf("%w: outcome deve ser com_vagas, sem_vagas ou nao_leu", store.ErrInvalid)
	}
	return repo.RecordEmailMessage(r.Context(), m)
}

// prepare monta a ficha de cada vaga e passa nela os cortes de sempre. O que o e-mail não diz
// continua vazio.
func prepare(in []Job, prefs store.Preferences) ([]store.EmailJob, error) {
	postings := make([]collector.Posting, len(in))
	for i, j := range in {
		p := collector.Posting{Title: norm.Text(j.Title), URL: strings.TrimSpace(j.URL), WorkMode: norm.Text(j.WorkMode),
			Contract: norm.Text(j.Contract), Salary: norm.Text(j.Salary), PublishedAt: norm.Text(j.PublishedAt)}
		if place := norm.Text(j.Location); place != "" {
			p.Locations = []string{place}
		}
		postings[i] = p
	}
	ready, err := collector.Prepare(postings, prefs)
	if err != nil {
		return nil, err
	}
	out := make([]store.EmailJob, len(ready))
	for i, j := range ready {
		out[i] = store.EmailJob{Company: norm.Text(in[i].Company), WorkMode: postings[i].WorkMode, CollectedJob: j}
	}
	return out, nil
}

func cutText(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n])
	}
	return s
}
