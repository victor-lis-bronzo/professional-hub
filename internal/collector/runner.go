package collector

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/victor-lis-bronzo/professional-hub/internal/store"
)

// Runner lê as fontes, uma de cada vez, e guarda o resultado na camada de dados.
type Runner struct {
	fetch func(context.Context, Source) (Reading, error)
	turn  chan struct{} // uma leitura por vez no processo: cada uma ocupa memória
}

// NewRunner recebe Client.Fetch; os testes passam outra função.
func NewRunner(fetch func(context.Context, Source) (Reading, error)) *Runner {
	return &Runner{fetch: fetch, turn: make(chan struct{}, 1)}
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

// RunDue lê cada fonte no prazo. A falha de uma não impede as outras.
func (r *Runner) RunDue(ctx context.Context, repo *store.Repo) {
	due, err := repo.SourcesToCollect(ctx)
	if err != nil {
		log.Printf("coletor: listar fontes: %v", err)
		return
	}
	for _, src := range due {
		if ctx.Err() != nil {
			return
		}
		// o erro da plataforma fica guardado na fonte; aqui só chega o que não deu para guardar
		if _, err := r.Check(ctx, repo, src.ID); err != nil && ctx.Err() == nil {
			log.Printf("coletor: fonte %s: %v", src.ID, err)
		}
	}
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
		return none, fmt.Errorf("%w: o coletor não lê este endereço; quem o verifica é o agente", store.ErrInvalid)
	case !src.Active:
		return none, fmt.Errorf("%w: ative a fonte antes de verificar", store.ErrInvalid)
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

// Test diz a plataforma de um endereço, quantas vagas foram lidas e se a lista veio inteira,
// sem guardar nada. Na página própria não há o que contar.
func (r *Runner) Test(ctx context.Context, url string) (platform string, count int, complete bool, err error) {
	platform, identifier := store.DetectSourcePlatform(url)
	if platform == store.SourcePlatformPage {
		return platform, 0, false, nil
	}
	reading, err := r.read(ctx, NewSource(platform, identifier, url))
	return platform, len(reading.Postings), reading.Complete, err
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
	conditions, err := activeConditions(ctx, repo)
	if err != nil {
		return err
	}
	fresh := set(unknown...)
	var jobs []store.CollectedJob
	for _, p := range postings {
		if !fresh[p.URL] {
			continue
		}
		f := ExtractFacts(p)
		b, err := json.Marshal(f)
		if err != nil {
			return err
		}
		jobs = append(jobs, store.CollectedJob{Title: p.Title, URL: p.URL, Location: f.Location.Value, Description: p.Text,
			Facts: string(b), Reason: Filter(p, f, conditions)})
	}
	if !reading.Complete {
		log.Printf("coletor: fonte %s lida pela metade: %s", sourceID, reading.Reason)
		return repo.RecordPartialCollection(ctx, sourceID, len(postings), reading.Announced, jobs)
	}
	return repo.RecordCollection(ctx, sourceID, len(postings), jobs)
}

// activeConditions junta os critérios obrigatórios em uso; o de tamanho não barra (BR-034).
func activeConditions(ctx context.Context, repo *store.Repo) (Conditions, error) {
	criteria, err := repo.ActiveCriteria(ctx)
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		return Conditions{}, err
	}
	var params []json.RawMessage
	for _, c := range criteria {
		if c.Role == store.RoleRequired {
			params = append(params, c.Params)
		}
	}
	return ConditionsFrom(params...), nil
}
