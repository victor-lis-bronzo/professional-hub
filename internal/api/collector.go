package api

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/victor-lis-bronzo/professional-hub/internal/httpserver"
	"github.com/victor-lis-bronzo/professional-hub/internal/store"
)

// withCollector recusa a chamada quando o coletor está desligado (HUB_COLLECTOR=0).
func (a *API) withCollector(fn func(http.ResponseWriter, *http.Request, *store.Repo)) func(http.ResponseWriter, *http.Request, *store.Repo) {
	return func(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
		if a.collector == nil {
			httpserver.WriteError(w, http.StatusConflict, "o coletor está desligado neste hub")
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

func (a *API) testSource(w http.ResponseWriter, r *http.Request, _ *store.Repo) {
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
	platform, count, complete, err := a.collector.Test(r.Context(), url)
	if err != nil {
		// os erros do coletor já são textos para a tela, sem endereço nem detalhe interno
		httpserver.WriteError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	out := map[string]any{"platform": platform, "count": nil}
	if platform != store.SourcePlatformPage {
		out["count"], out["complete"] = count, complete // falso: a página tem mais (BR-051)
	}
	httpserver.WriteJSON(w, http.StatusOK, out)
}
