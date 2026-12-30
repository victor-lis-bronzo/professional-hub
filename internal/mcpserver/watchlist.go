package mcpserver

import (
	"context"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/victor-lis-bronzo/professional-hub/internal/store"
)

type consultarWatchlistIn struct {
	OnlyDue bool `json:"only_due,omitempty" jsonschema:"se true, devolve apenas fontes vencidas, com erro ou vazias suspeitas"`
}

type registrarVerificacaoIn struct {
	SourceID  string `json:"source_id" jsonschema:"id da fonte"`
	Result    string `json:"result" jsonschema:"resultado da verificação: ok ou erro"`
	Count     int    `json:"count,omitempty" jsonschema:"quantidade de vagas encontradas"`
	ErrorText string `json:"error_text,omitempty" jsonschema:"motivo do erro, quando result=erro"`
}

type sugerirFonteIn struct {
	CompanyID string `json:"company_id" jsonschema:"id da empresa"`
	URL       string `json:"url" jsonschema:"endereço https da fonte de vagas"`
}

func addWatchlistTools(m *mcp.Server, s *Server) {
	mcp.AddTool(m, &mcp.Tool{Name: "consultar_watchlist", Annotations: ro("Consultar watchlist"),
		Description: "Lista as fontes ativas da watchlist, ordenadas por prioridade (alta primeiro) e pela verificação mais antiga, com a situação de cada fonte (em_dia, vencida, com_erro, vazia_suspeita, sem_adaptador). Use only_due para ver só as fontes que precisam de verificação."},
		handle(s, func(ctx context.Context, r *store.Repo, in consultarWatchlistIn) (any, error) {
			sources, err := r.ListWatchlist(ctx, in.OnlyDue)
			if err != nil {
				return nil, err
			}
			return map[string]any{"sources": nonNil(sources)}, nil
		}))

	mcp.AddTool(m, &mcp.Tool{Name: "registrar_verificacao_fonte", Annotations: write("Registrar verificação de fonte"),
		Description: "Registra o resultado da verificação de uma fonte da watchlist (ok ou erro), com a contagem de vagas e, em erro, o texto do erro."},
		handle(s, func(ctx context.Context, r *store.Repo, in registrarVerificacaoIn) (any, error) {
			if in.Result != store.SourceResultOK && in.Result != store.SourceResultError {
				return nil, fmt.Errorf("%w: result %q inválido (use ok ou erro)", store.ErrInvalid, in.Result)
			}
			return r.RecordSourceCheck(ctx, in.SourceID, in.Result == store.SourceResultOK, in.Count, in.ErrorText)
		}))

	mcp.AddTool(m, &mcp.Tool{Name: "sugerir_fonte", Annotations: write("Sugerir fonte de vagas"),
		Description: "Sugere uma nova fonte de vagas (apenas https) para uma empresa. A fonte entra inativa com created_by=agente e só aparece na watchlist depois que o usuário ativá-la."},
		handle(s, func(ctx context.Context, r *store.Repo, in sugerirFonteIn) (any, error) {
			return r.SuggestCompanySource(ctx, in.CompanyID, in.URL)
		}))
}
