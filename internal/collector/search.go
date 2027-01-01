package collector

import (
	"context"
	"log"
	"time"

	"github.com/victor-lis-bronzo/professional-hub/internal/store"
)

// Uma busca por vez no processo, do horário ou a pedido (BR-057). A trava vale para todos os
// donos; o andamento só é mostrado a quem é dono da busca.

// Progress é o andamento de uma busca. AskedBy vazio: a do horário.
type Progress struct {
	ID      string `json:"id"`
	Done    int    `json:"done"`
	Pages   int    `json:"pages"`
	AskedBy string `json:"asked_by"`
}

type search struct {
	Progress
	owner string
	ended chan struct{} // fechado quando a busca termina
}

// Respostas a um pedido de busca.
const (
	StartStarted = "started"
	StartRunning = "running"
	StartWait    = "wait"
	StartNoPages = "no_pages"
)

// StartResult é a resposta a um pedido: a busca que começou ou a que está em andamento, ou
// quando pedir de novo.
type StartResult struct {
	State   string
	ID      string
	Done    int
	Pages   int
	RetryAt time.Time
}

// Start começa em segundo plano uma busca em todas as páginas que o hub lê, e responde sem
// esperar a leitura. ctx vale só para o pedido: a leitura segue até o fim ou até Stop.
func (r *Runner) Start(ctx context.Context, repo *store.Repo, askedBy string) (StartResult, error) {
	// a trava cobre a decisão e a abertura da busca: dois pedidos juntos não começam duas
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.ctx.Err(); err != nil {
		return StartResult{}, err
	}
	if c := r.current; c != nil {
		if c.owner != repo.Owner() {
			// a busca é de outro dono: nada dela aparece
			return StartResult{State: StartWait, RetryAt: repo.Now().Add(store.SearchWait)}, nil
		}
		return StartResult{State: StartRunning, ID: c.ID, Done: c.Done, Pages: c.Pages}, nil
	}
	retry, err := repo.RetryAt(ctx)
	if err != nil {
		return StartResult{}, err
	}
	if retry != nil {
		return StartResult{State: StartWait, RetryAt: *retry}, nil
	}
	pages, err := repo.ReadablePages(ctx)
	if err != nil {
		return StartResult{}, err
	}
	if len(pages) == 0 {
		return StartResult{State: StartNoPages}, nil
	}
	id, err := repo.BeginSearch(ctx, askedBy)
	if err != nil {
		return StartResult{}, err
	}
	c := r.begin(repo.Owner(), Progress{ID: id, Pages: len(pages), AskedBy: askedBy})
	go r.readAll(r.ctx, repo.ForSearch(id, true), c, pages)
	return StartResult{State: StartStarted, ID: id, Pages: len(pages)}, nil
}

// Running é o andamento da busca em andamento deste dono; nil, não há.
func (r *Runner) Running(owner string) *Progress {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.current == nil || r.current.owner != owner {
		return nil
	}
	p := r.current.Progress
	return &p
}

// Wait espera a busca em andamento terminar.
func (r *Runner) Wait() { r.wg.Wait() }

// Stop encerra: a busca em andamento para no meio, grava o que leu, e nenhuma outra começa.
func (r *Runner) Stop() {
	r.mu.Lock()
	r.cancel()
	r.mu.Unlock()
	r.Wait()
}

// begin marca a busca em andamento; chamar com mu travada.
func (r *Runner) begin(owner string, p Progress) *search {
	r.current = &search{Progress: p, owner: owner, ended: make(chan struct{})}
	r.wg.Add(1)
	return r.current
}

// readAll lê as páginas da busca c, uma por vez, e a fecha.
func (r *Runner) readAll(ctx context.Context, repo *store.Repo, c *search, pages []store.CompanySource) {
	defer r.wg.Done()
	for _, src := range pages {
		if ctx.Err() != nil {
			break
		}
		// o erro da plataforma fica guardado na fonte; aqui só chega o que não deu para guardar
		if _, err := r.Check(ctx, repo, src.ID); err != nil && ctx.Err() == nil {
			log.Printf("coletor: fonte %s: %v", src.ID, err)
		}
		if ctx.Err() == nil {
			r.mu.Lock()
			c.Done++
			r.mu.Unlock()
		}
	}
	// o fim é gravado mesmo no desligamento, antes de liberar a próxima
	if err := repo.EndSearch(context.WithoutCancel(ctx), c.ID, c.Done < c.Pages); err != nil {
		log.Printf("coletor: fechar a busca %s: %v", c.ID, err)
	}
	r.mu.Lock()
	r.current = nil
	close(c.ended)
	r.mu.Unlock()
}
