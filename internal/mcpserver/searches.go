package mcpserver

import (
	"context"
	"fmt"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/victor-lis-bronzo/professional-hub/internal/collector"
	"github.com/victor-lis-bronzo/professional-hub/internal/store"
)

// A busca do hub pela conversa (BR-057): quem lê as páginas é o hub; o agente só pede e consulta.

type consultarBuscaIn struct {
	BuscaID string `json:"busca_id,omitempty" jsonschema:"id da busca; vazio, a última"`
}

// startStates são os estados de collector.StartResult nas palavras de buscar_agora.
var startStates = map[string]string{collector.StartStarted: "comecou", collector.StartRunning: "em_andamento",
	collector.StartWait: "espere", collector.StartNoPages: "sem_paginas"}

type buscaAgora struct {
	BuscaID      string `json:"busca_id"`
	Estado       string `json:"estado"`
	Paginas      int    `json:"paginas"`
	PodeDeNovoAs string `json:"pode_de_novo_as,omitempty"`
}

func addSearchTools(m *mcp.Server, s *Server) {
	mcp.AddTool(m, &mcp.Tool{Name: "buscar_agora", Annotations: write("Buscar vagas agora"),
		Description: "Pede ao hub que leia agora todas as páginas de vagas (\"roda o hub agora\"). Só quando o usuário pedir. Quem lê é o hub, em segundo plano: responda que começou e não fique esperando em laço; o resultado sai em consultar_busca quando o usuário perguntar. espere: só dá para pedir de novo em pode_de_novo_as."},
		handle(s, func(ctx context.Context, r *store.Repo, _ noInput) (any, error) {
			if s.col == nil {
				return nil, fmt.Errorf("%w: a leitura automática está desligada neste hub", store.ErrTransition)
			}
			res, err := s.col.Start(ctx, r, store.ActorAgent)
			if err != nil {
				return nil, err
			}
			out := buscaAgora{BuscaID: res.ID, Estado: startStates[res.State], Paginas: res.Pages}
			if res.State == collector.StartWait {
				out.PodeDeNovoAs = res.RetryAt.Format(time.RFC3339)
			}
			return out, nil
		}))

	mcp.AddTool(m, &mcp.Tool{Name: "consultar_busca", Annotations: ro("Resultado de uma busca do hub"),
		Description: "Resultado de uma busca do hub, ou da última: situação, vagas lidas, quantas ficaram, cortes por motivo e páginas com problema. Traz também os horários da busca e a próxima. Só quando o usuário pedir; em andamento, não fique esperando em laço."},
		handle(s, func(ctx context.Context, r *store.Repo, in consultarBuscaIn) (any, error) {
			return searchResult(ctx, r, in.BuscaID)
		}))
}

// withTimes junta à resposta os horários e a próxima busca.
func withTimes(ctx context.Context, r *store.Repo, out map[string]any) (map[string]any, error) {
	t, err := r.SearchTimes(ctx)
	out["horarios"], out["proxima"] = t.Times, t.NextAt
	return out, err
}

// searchResult é a resposta curta de consultar_busca: só números, nunca texto de anúncio.
func searchResult(ctx context.Context, r *store.Repo, id string) (map[string]any, error) {
	if id == "" {
		last, err := r.LastSearchID(ctx)
		if err != nil || last == "" {
			if err != nil {
				return nil, err
			}
			return withTimes(ctx, r, map[string]any{"estado": "nenhuma"})
		}
		id = last
	}
	s, err := r.GetSearch(ctx, id)
	if err != nil {
		return nil, err
	}
	state := "terminou"
	switch {
	case s.Running:
		state = "em_andamento"
	case s.Stopped:
		state = "parou_no_meio"
	}
	return withTimes(ctx, r, map[string]any{"busca_id": s.ID, "estado": state, "lidas": s.Read, "ficaram": s.Kept, "cortes": s.Cuts,
		"paginas_com_problema": len(s.PagesWithProblem)})
}
