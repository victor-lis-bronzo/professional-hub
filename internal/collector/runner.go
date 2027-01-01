package collector

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"slices"
	"sync"
	"time"

	"github.com/victor-lis-bronzo/professional-hub/internal/store"
)

// Runner lê as fontes, uma de cada vez, e guarda o resultado na camada de dados.
type Runner struct {
	fetch func(context.Context, Source) (Reading, error)
	turn  chan struct{} // uma leitura por vez no processo: cada uma ocupa memória

	ctx    context.Context // vida das buscas a pedido; Stop a encerra
	cancel context.CancelFunc
	wg     sync.WaitGroup
	mu     sync.Mutex // protege current
	// current é a busca em andamento, do horário ou a pedido; nil, nenhuma
	current *search
}

// NewRunner recebe Client.Fetch; os testes passam outra função.
func NewRunner(fetch func(context.Context, Source) (Reading, error)) *Runner {
	ctx, cancel := context.WithCancel(context.Background())
	return &Runner{fetch: fetch, turn: make(chan struct{}, 1), ctx: ctx, cancel: cancel}
}

// Schedule lê as fontes no prazo ao iniciar e a cada intervalo, até o contexto acabar.
func (r *Runner) Schedule(ctx context.Context, repo *store.Repo, every time.Duration) {
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		r.RunDue(ctx, repo)
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// RunDue lê cada fonte no prazo, como uma busca: com outra em andamento, espera o fim dela.
// A falha de uma fonte não impede as outras.
func (r *Runner) RunDue(ctx context.Context, repo *store.Repo) {
	c, due, start, err := r.beginDue(ctx, repo)
	if err != nil && ctx.Err() == nil {
		log.Printf("coletor: abrir a busca do horário: %v", err)
	}
	if c == nil {
		return
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	defer context.AfterFunc(r.ctx, cancel)()
	r.readAll(ctx, repo.ForRound(c.ID, start), c, due)
}

// beginDue espera a vez e abre a busca do horário, se há fonte no prazo; c nil, não há o que ler.
// start é o instante em que o prazo foi conferido: o começo da rodada.
func (r *Runner) beginDue(ctx context.Context, repo *store.Repo) (c *search, due []store.CompanySource, start time.Time, err error) {
	for {
		// sem nada no prazo, não toma a vez: um pedido não pode ser recusado à toa
		start = repo.Now()
		if due, err = repo.SourcesToCollect(ctx); err != nil || len(due) == 0 {
			return nil, nil, start, err
		}
		r.mu.Lock()
		busy := r.current
		if busy == nil {
			break
		}
		r.mu.Unlock()
		select {
		case <-ctx.Done():
			return nil, nil, start, ctx.Err()
		case <-r.ctx.Done():
			return nil, nil, start, r.ctx.Err()
		case <-busy.ended:
		}
	}
	defer r.mu.Unlock()
	if err := r.ctx.Err(); err != nil {
		return nil, nil, start, err
	}
	id, err := repo.BeginDailySearch(ctx)
	if err != nil {
		return nil, nil, start, err
	}
	return r.begin(repo.Owner(), Progress{ID: id, Pages: len(due)}), due, start, nil
}

// Check lê uma fonte agora e devolve a situação dela. A falha da plataforma não é um erro
// de Check: fica registrada na fonte, à vista do usuário.
func (r *Runner) Check(ctx context.Context, repo *store.Repo, sourceID string) (store.WatchlistSource, error) {
	none := store.WatchlistSource{}
	src, err := repo.GetCompanySource(ctx, sourceID)
	switch {
	case err != nil:
		return none, err
	case src.Platform == store.SourcePlatformPage:
		return none, fmt.Errorf("%w: o hub não consegue ler este endereço; quem o olha é o Claude", store.ErrInvalid)
	case !src.Active:
		return none, fmt.Errorf("%w: ative a página de vagas antes de verificar", store.ErrInvalid)
	}
	reading, err := r.read(ctx, NewSource(src.Platform, src.Identifier, src.URL))
	if ctx.Err() != nil {
		return none, ctx.Err() // quem pediu desistiu; a fonte não tem culpa
	}
	if err == nil {
		err = r.save(ctx, repo, src.ID, reading)
		if err != nil && !errors.Is(err, store.ErrInvalid) {
			return none, err
		}
	}
	if err != nil {
		if err := repo.RecordCollectionError(ctx, src.ID, err.Error()); err != nil {
			return none, err
		}
	}
	return repo.GetWatchlistSource(ctx, src.ID)
}

// Resultados do teste de um endereço.
const (
	ResultOK         = "ok"
	ResultPartial    = "parcial"
	ResultNone       = "nenhuma"
	ResultUnreadable = "nao_le"
)

// testTimeout é quanto o teste insiste antes de desistir, contando a espera pela vez.
const testTimeout = 20 * time.Second

// maxExamples é quantas vagas o teste mostra.
const maxExamples = 3

// Example é uma vaga mostrada no teste; o que o anúncio não diz fica vazio.
type Example struct {
	Title    string `json:"title"`
	Mode     string `json:"mode"`
	Contract string `json:"contract"`
}

// TestResult é o que o hub achou em um endereço. Announced 0: a página não diz.
type TestResult struct {
	Result    string    `json:"result"`
	Reason    string    `json:"reason"`
	Count     int       `json:"count"`
	Announced int       `json:"announced"`
	Examples  []Example `json:"examples"`
}

// Test lê um endereço sem guardar nada. A falha da leitura é um resultado, com o motivo; o
// erro é só de quem pediu e desistiu.
func (r *Runner) Test(ctx context.Context, url string) (TestResult, error) {
	platform, identifier := store.DetectSourcePlatform(url)
	limited, cancel := context.WithTimeout(ctx, testTimeout)
	defer cancel()
	reading, err := r.read(limited, NewSource(platform, identifier, url))
	out := TestResult{Result: ResultUnreadable, Examples: []Example{}}
	switch {
	case ctx.Err() != nil:
		return out, ctx.Err()
	case errors.Is(err, context.DeadlineExceeded):
		out.Reason = errTestTimeout.Error()
	case err != nil:
		out.Reason = err.Error()
	case !reading.Complete:
		out.Result = ResultPartial
	case len(reading.Postings) == 0:
		out.Result = ResultNone
	default:
		out.Result = ResultOK
	}
	if err != nil {
		return out, nil
	}
	out.Reason, out.Count, out.Announced = reading.Reason, len(reading.Postings), reading.Announced
	for _, p := range reading.Postings[:min(maxExamples, len(reading.Postings))] {
		f := ExtractFacts(p)
		out.Examples = append(out.Examples, Example{p.Title, f.WorkMode.Value, f.Contract.Value})
	}
	return out, nil
}

func (r *Runner) read(ctx context.Context, s Source) (Reading, error) {
	select {
	case <-ctx.Done():
		return Reading{}, ctx.Err()
	case r.turn <- struct{}{}:
	}
	defer func() { <-r.turn }()
	return r.fetch(ctx, s)
}

// save guarda as vagas que o hub ainda não conhece. A ficha é montada só para elas, e fora
// da transação.
func (r *Runner) save(ctx context.Context, repo *store.Repo, sourceID string, reading Reading) error {
	postings := reading.Postings
	urls := make([]string, len(postings))
	for i, p := range postings {
		urls[i] = p.URL
	}
	unknown, err := repo.UnknownURLs(ctx, urls)
	if err != nil {
		return err
	}
	prefs, err := repo.Preferences(ctx)
	if err != nil {
		return err
	}
	fresh := set(unknown...)
	jobs, err := Prepare(slices.DeleteFunc(slices.Clone(postings), func(p Posting) bool { return !fresh[p.URL] }), prefs)
	if err != nil {
		return err
	}
	if !reading.Complete {
		log.Printf("coletor: fonte %s lida pela metade: %s", sourceID, reading.Reason)
		return repo.RecordPartialCollection(ctx, sourceID, len(postings), reading.Announced, jobs)
	}
	return repo.RecordCollection(ctx, sourceID, len(postings), jobs)
}

// Prepare monta a ficha e o resumo de cada vaga e passa nela o corte das escolhas. É o que a
// leitura diária e a varrida do agente guardam.
func Prepare(postings []Posting, prefs store.Preferences) ([]store.CollectedJob, error) {
	var jobs []store.CollectedJob
	for _, p := range postings {
		f := ExtractFacts(p)
		b, err := json.Marshal(f)
		if err != nil {
			return nil, err
		}
		summary, err := json.Marshal(Summarize(p, f))
		if err != nil {
			return nil, err
		}
		seen, err := json.Marshal(platformFields{p.Locations, p.Country, p.WorkMode, p.Contract})
		if err != nil {
			return nil, err
		}
		cut, inDoubt := Filter(p, f, prefs)
		jobs = append(jobs, store.CollectedJob{Title: p.Title, URL: p.URL, Location: f.Location.Value, Description: p.Text,
			Facts: string(b), Summary: string(summary), Posting: string(seen), Reason: cut.Reason, CutKind: cut.Kind, InDoubt: inDoubt})
	}
	return jobs, nil
}
