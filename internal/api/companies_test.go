package api

import (
	"encoding/json"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/victor-lis-bronzo/professional-hub/internal/store"
)

func intPtr(v int) *int { return &v }

func doNoAuth(t *testing.T, tsURL, method, path, body string) int {
	t.Helper()
	req, _ := http.NewRequest(method, tsURL+path, strings.NewReader(body))
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	return resp.StatusCode
}

func TestEmpresasListaDetalheENotas(t *testing.T) {
	ts, st := srv(t, "alice")
	var tick atomic.Int64
	base := time.Now()
	st.SetClock(func() time.Time { return base.Add(time.Duration(tick.Add(1)) * time.Millisecond) })
	r := st.ForOwner("alice")

	// Critério com mínimos para validar fit source/scope/rated_at e reavaliar.
	if _, err := r.SaveCriteria(t.Context(), store.CriteriaInput{
		Name:        "Empresa boa",
		Description: "mínimos",
		Role:        store.RoleRequired,
		Minimums:    &store.Minimums{Hours: intPtr(7), Benefits: intPtr(6), Reputation: intPtr(6)},
		Activate:    true,
	}); err != nil {
		t.Fatal(err)
	}

	// Cria vaga com notas na empresa (origem agente).
	res, err := r.CreateJob(t.Context(), store.JobInput{
		Title:       "Engenheiro Backend",
		URL:         "https://aurora.example.com/vagas/1",
		CompanyName: "Empresa Aurora",
		ResearchLinks: []store.LinkInput{
			{Label: "Pesquisa", URL: "https://avaliacoes.example.com/aurora"},
		},
		Ratings: map[string]store.Rating{
			store.RatingCompat:   {Score: intPtr(8), Note: "aderente ao stack"},
			store.RatingHours:    {Score: intPtr(8), Note: "relatos positivos de horário"},
			store.RatingBenefits: {Score: intPtr(7), Note: "VR e plano de saúde"},
			store.RatingQuality:  {Score: intPtr(7), Note: "boa reputação"},
		},
		RatingScopes: map[string]string{
			store.RatingHours:    store.ScopeTI,
			store.RatingBenefits: store.ScopeGeneral,
			store.RatingQuality:  store.ScopeTI,
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	cid := res.Company.ID
	jobID := res.Job.ID

	// Cria candidatura para validar contagens.
	if _, err := r.TransitionJob(t.Context(), jobID, store.JobApproved, store.ActorUser, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := r.CreateApplication(t.Context(), store.ApplicationInput{
		JobID:           jobID,
		CVData:          json.RawMessage(`{"name":"Maria Exemplo","email":"maria@example.com","experience":[{"role":"Dev"}]}`),
		TemplateVersion: "v1",
		CompilerVersion: "c",
	}); err != nil {
		t.Fatal(err)
	}

	// PUT /companies/{id}/ratings/{kind} sem score -> 400.
	if code, _ := do(t, ts, "PUT", "/api/companies/"+cid+"/ratings/horario", `{"note":"sem nota"}`); code != 400 {
		t.Errorf("rating sem score: %d", code)
	}
	// PUT /companies/{id}/ratings/{kind} grava com origem usuario.
	code, det := do(t, ts, "PUT", "/api/companies/"+cid+"/ratings/horario", `{"score":9,"note":"confirmado na entrevista","scope":"ti"}`)
	if code != 200 {
		t.Fatalf("PUT rating: %d %v", code, det)
	}
	hr := det["ratings"].(map[string]any)["horario"].(map[string]any)
	if hr["score"] != 9.0 || hr["origin"] != store.ActorUser || hr["scope"] != store.ScopeTI {
		t.Errorf("rating horario: %v", hr)
	}

	// PUT /companies/{id}/my-rating sem score -> 400; válido -> salva.
	if code, _ := do(t, ts, "PUT", "/api/companies/"+cid+"/my-rating", `{"note":"sem nota"}`); code != 400 {
		t.Errorf("my-rating sem score: %d", code)
	}
	code, det = do(t, ts, "PUT", "/api/companies/"+cid+"/my-rating", `{"score":10,"note":"primeira opção"}`)
	if code != 200 || det["my_score"] != 10.0 || det["my_note"] != "primeira opção" {
		t.Errorf("PUT my-rating: %d %v", code, det)
	}

	// GET /companies inclui notas atuais, tamanho, my_score, job_count, application_count.
	code, list := do(t, ts, "GET", "/api/companies", "")
	if code != 200 {
		t.Fatalf("GET /companies: %d %v", code, list)
	}
	cs := list["companies"].([]any)
	if len(cs) != 1 {
		t.Fatalf("esperava 1 empresa, veio %d", len(cs))
	}
	c0 := cs[0].(map[string]any)
	if c0["my_score"] != 10.0 || c0["job_count"] != 1.0 || c0["application_count"] != 1.0 {
		t.Errorf("resumo da empresa: %v", c0)
	}
	if c0["ratings"].(map[string]any)["horario"].(map[string]any)["score"] != 9.0 {
		t.Errorf("rating na lista: %v", c0["ratings"])
	}

	// GET /companies/{id} inclui rating_history, jobs, applications, links.
	code, full := do(t, ts, "GET", "/api/companies/"+cid, "")
	if code != 200 {
		t.Fatalf("GET /companies/{id}: %d %v", code, full)
	}
	if len(full["rating_history"].([]any)) != 4 { // 3 do agente + 1 do usuário
		t.Errorf("rating_history: %v", full["rating_history"])
	}
	if len(full["jobs"].([]any)) != 1 || len(full["applications"].([]any)) != 1 || len(full["links"].([]any)) != 1 {
		t.Errorf("detalhe da empresa incompleto: %v", full)
	}

	// GET /jobs e GET /jobs/{id} incluem origem/escopo/data do ponto e company_applications.
	code, jList := do(t, ts, "GET", "/api/jobs", "")
	if code != 200 {
		t.Fatalf("GET /jobs: %d %v", code, jList)
	}
	j0 := jList["jobs"].([]any)[0].(map[string]any)
	if j0["company_applications"] != 1.0 {
		t.Errorf("company_applications em /jobs: %v", j0["company_applications"])
	}
	checkPointMeta := func(job map[string]any) {
		pts := job["fit"].(map[string]any)["points"].([]any)
		for _, raw := range pts {
			p := raw.(map[string]any)
			if p["key"] == "horario" {
				if p["source"] != store.PointSourceCompany || p["scope"] != store.ScopeTI || p["rated_at"] == "" {
					t.Errorf("ponto horario sem metadados: %v", p)
				}
			}
		}
	}
	checkPointMeta(j0)

	code, jDet := do(t, ts, "GET", "/api/jobs/"+jobID, "")
	if code != 200 {
		t.Fatalf("GET /jobs/{id}: %d %v", code, jDet)
	}
	jMap := jDet["job"].(map[string]any)
	if jMap["company_applications"] != 1.0 {
		t.Errorf("company_applications em /jobs/{id}: %v", jMap["company_applications"])
	}
	checkPointMeta(jMap)

	// DELETE /companies/{id}/ratings/{kind} limpa nota do usuário e volta a valer a do agente.
	code, det = do(t, ts, "DELETE", "/api/companies/"+cid+"/ratings/horario", "")
	if code != 200 {
		t.Fatalf("DELETE rating: %d %v", code, det)
	}
	hr = det["ratings"].(map[string]any)["horario"].(map[string]any)
	if hr["score"] != 8.0 || hr["origin"] != store.ActorAgent {
		t.Errorf("rating após delete: %v", hr)
	}
	// Verifica que o limpar ficou registrado com origem usuario no histórico.
	hist := det["rating_history"].([]any)
	if hist[0].(map[string]any)["origin"] != store.ActorUser || hist[0].(map[string]any)["score"] != nil {
		t.Errorf("histórico após limpar: %v", hist[0])
	}

	// DELETE /companies/{id}/my-rating limpa my_score e my_note.
	code, det = do(t, ts, "DELETE", "/api/companies/"+cid+"/my-rating", "")
	if code != 200 || det["my_score"] != nil || det["my_note"] != nil {
		t.Errorf("DELETE my-rating: %d %v", code, det)
	}
}

func TestAbaixoDoMinimoListaLiberarEDescartar(t *testing.T) {
	ts, st := srv(t, "alice")
	r := st.ForOwner("alice")

	if _, err := r.SaveCriteria(t.Context(), store.CriteriaInput{
		Name:        "Empresa boa",
		Description: "mínimos",
		Role:        store.RoleRequired,
		Minimums:    &store.Minimums{Hours: intPtr(7), Benefits: intPtr(6), Reputation: intPtr(6)},
		Activate:    true,
	}); err != nil {
		t.Fatal(err)
	}

	// Duas vagas barradas pela nota da empresa, com compatibilidade >= 7.
	_, _ = r.CreateJob(t.Context(), store.JobInput{
		Title:       "Desenvolvedora Go",
		URL:         "https://boreal.example.com/vagas/1",
		CompanyName: "Empresa Boreal",
		Ratings: map[string]store.Rating{
			store.RatingCompat:   {Score: intPtr(8), Note: "ótima aderência"},
			store.RatingHours:    {Score: intPtr(4), Note: "relatos de hora extra"},
			store.RatingBenefits: {Score: intPtr(7), Note: "bons benefícios"},
			store.RatingQuality:  {Score: intPtr(7), Note: "boa reputação"},
		},
	})
	_, _ = r.CreateJob(t.Context(), store.JobInput{
		Title:       "Desenvolvedora SRE",
		URL:         "https://boreal.example.com/vagas/2",
		CompanyName: "Empresa Boreal",
		Ratings: map[string]store.Rating{
			store.RatingCompat:   {Score: intPtr(9), Note: "perfeito para o perfil"},
			store.RatingHours:    {Score: intPtr(4), Note: "relatos de hora extra"},
			store.RatingBenefits: {Score: intPtr(7), Note: "bons benefícios"},
			store.RatingQuality:  {Score: intPtr(7), Note: "boa reputação"},
		},
	})

	// GET /review lista as duas vagas barradas.
	code, rev := do(t, ts, "GET", "/api/review", "")
	if code != 200 {
		t.Fatalf("GET /review: %d %v", code, rev)
	}
	items := rev["items"].([]any)
	if len(items) != 2 {
		t.Fatalf("esperava 2 itens em /review, veio %d", len(items))
	}
	id1 := items[0].(map[string]any)["id"].(string)
	id2 := items[1].(map[string]any)["id"].(string)

	// POST /review/{id}/release sem motivo -> 400.
	if code, _ := do(t, ts, "POST", "/api/review/"+id1+"/release", `{}`); code != 400 {
		t.Errorf("release sem reason: %d", code)
	}
	if code, _ := do(t, ts, "POST", "/api/review/"+id1+"/release", `{"reason":"   "}`); code != 400 {
		t.Errorf("release com reason vazio: %d", code)
	}

	// POST /review/{id}/release com motivo -> cria vaga com exceção de origem usuario.
	code, job := do(t, ts, "POST", "/api/review/"+id1+"/release", `{"reason":"quero conversar com o time"}`)
	if code != 200 {
		t.Fatalf("POST release: %d %v", code, job)
	}
	if job["status"] != store.JobToReview || job["hours_origin"] != store.ActorUser || job["hours_note"] != "quero conversar com o time" {
		t.Errorf("vaga liberada: %v", job)
	}

	// POST /review/{id}/discard marca como dispensada.
	code, kept := do(t, ts, "POST", "/api/review/"+id2+"/discard", ``)
	if code != 200 || kept["state"] != store.FoundDismissed {
		t.Errorf("POST discard: %d %v", code, kept)
	}

	// GET /review agora está vazio.
	code, rev = do(t, ts, "GET", "/api/review", "")
	if code != 200 || len(rev["items"].([]any)) != 0 {
		t.Errorf("review após decisões: %d %v", code, rev)
	}
	if len(rev["discarded"].([]any)) != 1 {
		t.Errorf("descartadas: %v", rev["discarded"])
	}

	// restore devolve ao grupo abaixo do mínimo, com o encaixe de hoje.
	if code, back := do(t, ts, "POST", "/api/review/"+id2+"/restore", ``); code != 200 || back["state"] != store.FoundReview {
		t.Errorf("POST restore: %d %v", code, back)
	}
	_, rev = do(t, ts, "GET", "/api/review", "")
	if fit := rev["items"].([]any)[0].(map[string]any)["fit"].(map[string]any); fit["group"] != store.GroupBelow {
		t.Errorf("encaixe: %v", fit)
	}

	// Vaga da fila que não está abaixo do mínimo não se libera; sem motivo, também não.
	jobID := job["id"].(string)
	if code, _ := do(t, ts, "POST", "/api/jobs/"+jobID+"/release", `{}`); code != 400 {
		t.Errorf("liberar sem motivo: %d", code)
	}
	if code, out := do(t, ts, "POST", "/api/jobs/"+jobID+"/release", `{"reason":"de novo"}`); code < 400 || code >= 500 {
		t.Errorf("liberar o que já está na fila: %d %v", code, out)
	}
}

func TestEmpresasEReavaliarAuthEIsolamento(t *testing.T) {
	ts, st := srv(t, "alice")
	bob := st.ForOwner("bob")

	if _, err := bob.SaveCriteria(t.Context(), store.CriteriaInput{
		Name:        "Empresa boa",
		Description: "mínimos",
		Role:        store.RoleRequired,
		Minimums:    &store.Minimums{Hours: intPtr(7), Benefits: intPtr(6), Reputation: intPtr(6)},
		Activate:    true,
	}); err != nil {
		t.Fatal(err)
	}
	res, err := bob.CreateJob(t.Context(), store.JobInput{
		Title:       "Backend",
		URL:         "https://cerulean.example.com/1",
		CompanyName: "Empresa Cerulean",
	})
	if err != nil {
		t.Fatal(err)
	}
	_, _ = bob.CreateJob(t.Context(), store.JobInput{
		Title:       "Infra",
		URL:         "https://cerulean.example.com/2",
		CompanyName: "Empresa Cerulean",
		Ratings: map[string]store.Rating{
			store.RatingCompat:   {Score: intPtr(8), Note: "compatível"},
			store.RatingHours:    {Score: intPtr(3), Note: "abaixo do mínimo"},
			store.RatingBenefits: {Score: intPtr(7), Note: "ok"},
			store.RatingQuality:  {Score: intPtr(7), Note: "ok"},
		},
	})
	bobReviews, err := bob.ListReview(t.Context())
	if err != nil || len(bobReviews) != 1 {
		t.Fatalf("bob review setup: %v %v", bobReviews, err)
	}
	cid := res.Company.ID
	rid := bobReviews[0].ID

	// 401 sem sessão em todas as rotas.
	cases := []struct{ method, path, body string }{
		{"GET", "/api/companies", ""},
		{"GET", "/api/companies/" + cid, ""},
		{"PUT", "/api/companies/" + cid + "/ratings/horario", `{"score":8,"note":"ok"}`},
		{"DELETE", "/api/companies/" + cid + "/ratings/horario", ""},
		{"PUT", "/api/companies/" + cid + "/my-rating", `{"score":8}`},
		{"DELETE", "/api/companies/" + cid + "/my-rating", ""},
		{"GET", "/api/review", ""},
		{"POST", "/api/review/" + rid + "/release", `{"reason":"ok"}`},
		{"POST", "/api/review/" + rid + "/discard", ""},
		{"POST", "/api/review/" + rid + "/restore", ""},
		{"POST", "/api/jobs/" + res.Job.ID + "/release", `{"reason":"ok"}`},
		{"GET", "/api/jobs", ""},
		{"GET", "/api/jobs/" + res.Job.ID, ""},
	}
	for _, tc := range cases {
		if code := doNoAuth(t, ts.URL, tc.method, tc.path, tc.body); code != 401 {
			t.Errorf("sem sessão %s %s: esperava 401, veio %d", tc.method, tc.path, code)
		}
	}

	// Isolamento por dono: alice não vê nem altera dados de bob.
	if code, out := do(t, ts, "GET", "/api/companies", ""); code != 200 || len(out["companies"].([]any)) != 0 {
		t.Errorf("alice viu empresas de bob: %d %v", code, out)
	}
	if code, out := do(t, ts, "GET", "/api/review", ""); code != 200 || len(out["items"].([]any)) != 0 {
		t.Errorf("alice viu review de bob: %d %v", code, out)
	}
	isolated := []struct{ method, path, body string }{
		{"GET", "/api/companies/" + cid, ""},
		{"PUT", "/api/companies/" + cid + "/ratings/horario", `{"score":8,"note":"ok"}`},
		{"DELETE", "/api/companies/" + cid + "/ratings/horario", ""},
		{"PUT", "/api/companies/" + cid + "/my-rating", `{"score":8}`},
		{"DELETE", "/api/companies/" + cid + "/my-rating", ""},
		{"POST", "/api/review/" + rid + "/release", `{"reason":"tentativa"}`},
		{"POST", "/api/review/" + rid + "/discard", ""},
		{"POST", "/api/review/" + rid + "/restore", ""},
		{"POST", "/api/jobs/" + res.Job.ID + "/release", `{"reason":"tentativa"}`},
		{"GET", "/api/jobs/" + res.Job.ID, ""},
	}
	for _, tc := range isolated {
		if code, _ := do(t, ts, tc.method, tc.path, tc.body); code != 404 {
			t.Errorf("isolamento %s %s: esperava 404, veio %d", tc.method, tc.path, code)
		}
	}
}

func TestMergeCompaniesAPI(t *testing.T) {
	ts, st := srv(t, "alice")
	alice := st.ForOwner("alice")
	bob := st.ForOwner("bob")

	keepCo, err := alice.CreateJob(t.Context(), store.JobInput{
		Title:          "Backend Go",
		URL:            "https://aurora.example.com/1",
		CompanyName:    "Empresa Aurora",
		CompanyWebsite: "https://aurora.example.com",
	})
	if err != nil {
		t.Fatal(err)
	}
	dropCo, err := alice.CreateJob(t.Context(), store.JobInput{
		Title:          "Frontend TS",
		URL:            "https://horizonte.example.org/2",
		CompanyName:    "Consultoria Horizonte",
		CompanyWebsite: "https://horizonte.example.org",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := alice.SetCompanyWatch(t.Context(), dropCo.Company.ID, true, store.ActorUser); err != nil {
		t.Fatal(err)
	}
	bobCo, err := bob.CreateJob(t.Context(), store.JobInput{
		Title:          "SRE",
		URL:            "https://boreal.example.com/1",
		CompanyName:    "Empresa Boreal",
		CompanyWebsite: "https://boreal.example.com",
	})
	if err != nil {
		t.Fatal(err)
	}

	// 401 sem sessão.
	if code := doNoAuth(t, ts.URL, "POST", "/api/companies/"+keepCo.Company.ID+"/merge", `{"other_id":"`+dropCo.Company.ID+`"}`); code != 401 {
		t.Errorf("sem sessão merge: esperava 401, veio %d", code)
	}
	// 400 sem other_id.
	if code, _ := do(t, ts, "POST", "/api/companies/"+keepCo.Company.ID+"/merge", `{}`); code != 400 {
		t.Errorf("merge sem other_id: esperava 400, veio %d", code)
	}
	// 422 consigo mesma.
	if code, _ := do(t, ts, "POST", "/api/companies/"+keepCo.Company.ID+"/merge", `{"other_id":"`+keepCo.Company.ID+`"}`); code != 422 {
		t.Errorf("merge consigo mesma: esperava 422, veio %d", code)
	}
	// 404 com empresa de outro dono ou inexistente.
	if code, _ := do(t, ts, "POST", "/api/companies/"+keepCo.Company.ID+"/merge", `{"other_id":"`+bobCo.Company.ID+`"}`); code != 404 {
		t.Errorf("merge outro dono: esperava 404, veio %d", code)
	}
	if code, _ := do(t, ts, "POST", "/api/companies/"+keepCo.Company.ID+"/merge", `{"other_id":"nao-existe"}`); code != 404 {
		t.Errorf("merge inexistente: esperava 404, veio %d", code)
	}

	// 200 caminho feliz.
	code, merged := do(t, ts, "POST", "/api/companies/"+keepCo.Company.ID+"/merge", `{"other_id":"`+dropCo.Company.ID+`"}`)
	if code != 200 {
		t.Fatalf("merge válido: %d %v", code, merged)
	}
	if merged["id"] != keepCo.Company.ID || merged["watched"] != true || len(merged["jobs"].([]any)) != 2 {
		t.Errorf("empresa unida inesperada: %v", merged)
	}
	if code, _ := do(t, ts, "GET", "/api/companies/"+dropCo.Company.ID, ""); code != 404 {
		t.Errorf("empresa removida deveria retornar 404, veio %d", code)
	}
}

func TestMergeCompaniesRequiresRecentMFA(t *testing.T) {
	e := authSetup(t)
	e.st.SetClock(func() time.Time { return time.Now().Add(-11 * time.Minute) })
	ses := e.login(t)
	e.st.SetClock(time.Now)
	r := e.st.ForOwner("dono")

	c1, err := r.CreateJob(t.Context(), store.JobInput{
		Title: "Backend", URL: "https://aurora.example.com/1", CompanyName: "Empresa Aurora", CompanyWebsite: "https://aurora.example.com",
	})
	if err != nil {
		t.Fatal(err)
	}
	c2, err := r.CreateJob(t.Context(), store.JobInput{
		Title: "Frontend", URL: "https://horizonte.example.org/2", CompanyName: "Consultoria Horizonte", CompanyWebsite: "https://horizonte.example.org",
	})
	if err != nil {
		t.Fatal(err)
	}

	code, out := e.req(t, ses, "POST", "/api/companies/"+c1.Company.ID+"/merge", `{"other_id":"`+c2.Company.ID+`"}`)
	if code != 403 || out["code"] != "mfa_recente" {
		t.Fatalf("merge sem MFA recente: %d %v", code, out)
	}

	ses = e.login(t)
	code, out = e.req(t, ses, "POST", "/api/companies/"+c1.Company.ID+"/merge", `{"other_id":"`+c2.Company.ID+`"}`)
	if code != 200 {
		t.Fatalf("merge com MFA recente: %d %v", code, out)
	}
}

// #102: a empresa entra sem vaga, pode ser observada na hora e não se repete (BR-005).
func TestAdicionarEmpresaSemVaga(t *testing.T) {
	ts, st := srv(t, "alice")
	add := func(body string) (int, map[string]any) { t.Helper(); return do(t, ts, "POST", "/api/companies", body) }
	code, b := add(`{"name":"Empresa Aurora","website":"https://aurora.example.com"}`)
	company, _ := b["company"].(map[string]any)
	if code != 201 || b["created"] != true || company["name"] != "Empresa Aurora" || len(b["warnings"].([]any)) != 0 {
		t.Fatalf("criar: %d %v", code, b)
	}
	id := company["id"].(string)

	// aparece na lista e aceita observação e fonte, sem nenhuma vaga
	if _, l := do(t, ts, "GET", "/api/companies", ""); len(l["companies"].([]any)) != 1 {
		t.Errorf("lista = %v", l)
	}
	if code, b := do(t, ts, "PUT", "/api/companies/"+id+"/watch", `{"watched":true,"priority":"alta"}`); code != 200 {
		t.Errorf("observar: %d %v", code, b)
	}
	if code, b := do(t, ts, "POST", "/api/companies/"+id+"/sources", `{"url":"https://jobs.lever.co/aurora"}`); code != 201 {
		t.Errorf("fonte: %d %v", code, b)
	}
	if due, err := st.ForOwner("alice").SourcesToCollect(t.Context()); err != nil || len(due) != 1 {
		t.Errorf("o coletor deveria ler a fonte: %v %v", due, err)
	}

	if code, b := add(`{"name":" empresa AURORA "}`); code != 200 || b["created"] != false || b["company"].(map[string]any)["id"] != id {
		t.Errorf("repetida: %d %v", code, b)
	}
	if code, b := add(`{"name":"Empresa Aurora","website":"https://outra.example.org"}`); code != 201 || len(b["warnings"].([]any)) != 1 {
		t.Errorf("mesmo nome e outro site avisa: %d %v", code, b)
	}
	count := func() int {
		t.Helper()
		_, l := do(t, ts, "GET", "/api/companies", "")
		return len(l["companies"].([]any))
	}
	before := count()
	for _, body := range []string{`{"name":"  "}`, `{"name":"X","website":"javascript:alert(1)"}`} {
		if code, b := add(body); code != 422 {
			t.Errorf("%s: %d %v", body, code, b)
		}
	}
	if n := count(); n != before {
		t.Errorf("recusa não cria nada: %d empresas, eram %d", n, before)
	}
	if code, _ := add("x"); code != 400 {
		t.Errorf("corpo inválido: %d", code)
	}
	if other, err := st.ForOwner("bob").ListCompanySummaries(t.Context()); err != nil || len(other) != 0 {
		t.Errorf("outro dono vê %v %v", other, err)
	}
	// o mesmo nome e site, em outro dono, é uma empresa nova e sem aviso
	bob, bobCreated, bobWarns, err := st.ForOwner("bob").CreateCompany(t.Context(), "Empresa Aurora", "https://aurora.example.com")
	if err != nil || !bobCreated || bob.ID == id || len(bobWarns) != 0 {
		t.Errorf("outro dono: %+v %v %v %v", bob, bobCreated, bobWarns, err)
	}
}

// #180: as anotações e os links de pesquisa mudam na página da empresa, sem nenhuma vaga.
func TestPesquisaDaEmpresaSemVaga(t *testing.T) {
	ts, st := srv(t, "alice")
	_, b := do(t, ts, "POST", "/api/companies", `{"name":"Empresa Aurora"}`)
	id := b["company"].(map[string]any)["id"].(string)
	detail := func() map[string]any { t.Helper(); _, d := do(t, ts, "GET", "/api/companies/"+id, ""); return d }

	if code, r := do(t, ts, "PUT", "/api/companies/"+id+"/notes", `{"notes":"  boa cultura  "}`); code != 200 || r["notes"] != "boa cultura" {
		t.Fatalf("notas: %d %v", code, r)
	}
	if detail()["notes"] != "boa cultura" {
		t.Errorf("a ficha não traz as notas: %v", detail())
	}
	if code, _ := do(t, ts, "PUT", "/api/companies/"+id+"/notes", `{"notes":""}`); code != 200 || detail()["notes"] == "boa cultura" {
		t.Errorf("texto vazio devia apagar: %v", detail()["notes"])
	}
	if code, _ := do(t, ts, "PUT", "/api/companies/"+id+"/notes", `{}`); code != 400 {
		t.Errorf("sem notes: %d", code)
	}
	if code, _ := do(t, ts, "PUT", "/api/companies/nao-existe/notes", `{"notes":"x"}`); code != 404 {
		t.Errorf("empresa que não existe: %d", code)
	}
	if err := st.ForOwner("bob").SetCompanyNotes(t.Context(), id, "x"); err == nil {
		t.Error("outro dono não muda as notas")
	}

	code, l := do(t, ts, "POST", "/api/companies/"+id+"/links", `{"label":"Avaliações","url":"https://reviews.example.com/aurora"}`)
	if code != 201 {
		t.Fatalf("link: %d %v", code, l)
	}
	if links, _ := detail()["links"].([]any); len(links) != 1 {
		t.Fatalf("links = %v", detail()["links"])
	}
	if code, _ := do(t, ts, "DELETE", "/api/attachments/"+l["id"].(string), ""); code != 204 {
		t.Errorf("remover link: %d", code)
	}
	if links, _ := detail()["links"].([]any); len(links) != 0 {
		t.Errorf("o link devia sair: %v", links)
	}
	if code, _ := do(t, ts, "POST", "/api/companies/"+id+"/links", `{"label":"x","url":"javascript:alert(1)"}`); code != 422 {
		t.Errorf("link inválido: %d", code)
	}
}

// POST /companies/match diz se o nome já é de uma empresa, sem criar nada (tela-acompanhadas/T5).
func TestEmpresasMatchPeloNome(t *testing.T) {
	ts, st := srv(t, "alice")
	c, _, _, err := st.ForOwner("alice").CreateCompany(t.Context(), "Empresa Aurora", "")
	if err != nil {
		t.Fatal(err)
	}
	code, b := do(t, ts, "POST", "/api/companies/match", `{"name":"empresa aurora"}`)
	if got, _ := b["company"].(map[string]any); code != 200 || got["id"] != c.ID {
		t.Fatalf("achada: %d %v", code, b)
	}
	code, b = do(t, ts, "POST", "/api/companies/match", `{"name":"Porto Névoa"}`)
	if v, ok := b["company"]; code != 200 || !ok || v != nil {
		t.Fatalf("não achada: %d %v", code, b)
	}
	if code, _ = do(t, ts, "POST", "/api/companies/match", `{"name":" "}`); code != 422 {
		t.Errorf("nome vazio: %d", code)
	}
	if code, _ = do(t, ts, "POST", "/api/companies/match", `x`); code != 400 {
		t.Errorf("corpo inválido: %d", code)
	}
	if code := doNoAuth(t, ts.URL, "POST", "/api/companies/match", `{"name":"Empresa Aurora"}`); code != 401 {
		t.Errorf("sem acesso: %d", code)
	}
	if cs, err := st.ForOwner("alice").ListCompanySummaries(t.Context()); err != nil || len(cs) != 1 {
		t.Errorf("a consulta criou empresa: %v %v", cs, err)
	}
}
