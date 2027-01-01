package api

import (
	"context"
	"encoding/json"
	"io"
	"net/http"

	"github.com/victor-lis-bronzo/professional-hub/internal/collector"
	"github.com/victor-lis-bronzo/professional-hub/internal/httpserver"
	"github.com/victor-lis-bronzo/professional-hub/internal/norm"
	"github.com/victor-lis-bronzo/professional-hub/internal/store"
)

// withCollector recusa a chamada quando o coletor está desligado (HUB_COLLECTOR=0).
func (a *API) withCollector(fn func(http.ResponseWriter, *http.Request, *store.Repo)) func(http.ResponseWriter, *http.Request, *store.Repo) {
	return func(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
		if a.collector == nil {
			httpserver.WriteError(w, http.StatusConflict, "a leitura automática está desligada neste hub")
			return
		}
		fn(w, r, repo)
	}
}

func (a *API) checkSource(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	src, err := a.collector.Check(r.Context(), repo, r.PathValue("id"))
	if err != nil {
		fail(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, src)
}

// testSource diz o que o hub acha em um endereço, sem guardar nada. Endereço que o dono já
// tem não é aberto: a resposta diz em que empresa ele está.
func (a *API) testSource(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	var b struct {
		URL string `json:"url"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 16<<10)).Decode(&b); err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "corpo da requisição não é um JSON válido")
		return
	}
	url, ok := sourceURL(w, b.URL)
	if !ok {
		return
	}
	company, err := companyWithPage(r.Context(), repo, url)
	if err != nil {
		fail(w, err)
		return
	}
	if company != "" {
		httpserver.WriteJSON(w, http.StatusOK, map[string]string{"result": "repetida", "company_name": company})
		return
	}
	result, err := a.collector.Test(r.Context(), url)
	if err != nil {
		return // quem pediu desistiu
	}
	// daily: só destas o hub faz a leitura diária; as outras ficam com o Claude
	platform, _ := store.DetectSourcePlatform(url)
	httpserver.WriteJSON(w, http.StatusOK, struct {
		collector.TestResult
		Daily bool `json:"daily"`
	}{result, platform != store.SourcePlatformPage})
}

// companyWithPage é o nome da empresa do dono que já tem o endereço; vazio, nenhuma. A sugerida
// e a recusada não contam, como em FindCompanyByName: o usuário ainda pode adicioná-las.
func companyWithPage(ctx context.Context, repo *store.Repo, url string) (string, error) {
	key, err := norm.URLKey(url)
	if err != nil {
		return "", nil // o leitor recusa o endereço, com o motivo
	}
	watch, err := repo.GetWatchlist(ctx)
	if err != nil {
		return "", err
	}
	for _, c := range watch.Companies {
		for _, s := range c.Sources {
			if other, err := norm.URLKey(s.URL); err == nil && other == key {
				company, err := repo.GetCompany(ctx, c.ID)
				if err != nil {
					return "", err
				}
				if company.Suggestion == "" {
					return c.Name, nil
				}
			}
		}
	}
	return "", nil
}
