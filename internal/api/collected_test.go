package api

import (
	"errors"
	"testing"

	"github.com/victor-lis-bronzo/professional-hub/internal/store"
)

// #109: o que foi coletado, por estado; dispensar, recuperar e a ficha na tela da vaga.
func TestColetadas(t *testing.T) {
	ts, st := srv(t, "alice")
	r := st.ForOwner("alice")
	j, err := r.CreateJob(t.Context(), store.JobInput{Title: "Dev", URL: "https://aurora.example.com/1", CompanyName: "Empresa Aurora"})
	if err != nil {
		t.Fatal(err)
	}
	src, err := r.AddCompanySource(t.Context(), j.Company.ID, "https://boards.greenhouse.io/aurora", store.ActorUser)
	if err != nil {
		t.Fatal(err)
	}
	facts := `{"work_mode":{"value":"Home Office","origin":"texto"}}`
	read := []store.CollectedJob{
		{Title: "Dev Go", URL: "https://boards.greenhouse.io/aurora/jobs/1", Description: "Texto do anúncio", Facts: facts},
		{Title: "Dev Sênior", URL: "https://boards.greenhouse.io/aurora/jobs/2", Facts: `{}`, Reason: "O título pede nível \"Sênior\""},
	}
	if err := r.RecordCollection(t.Context(), src.ID, 2, read); err != nil {
		t.Fatal(err)
	}
	list := func() map[string]map[string]any {
		t.Helper()
		code, b := do(t, ts, "GET", "/api/collected", "")
		if code != 200 {
			t.Fatalf("GET /collected: %d %v", code, b)
		}
		out := map[string]map[string]any{}
		for _, i := range b["items"].([]any) {
			m := i.(map[string]any)
			out[m["title"].(string)] = m
		}
		return out
	}
	items := list()
	junior, senior := items["Dev Go"], items["Dev Sênior"]
	if len(items) != 2 || junior["state"] != "nova" || junior["work_mode"] != "remoto" || junior["platform"] != "greenhouse" || junior["description"] != nil {
		t.Errorf("nova = %v", junior)
	}
	if senior["state"] != "filtrada" || senior["reason"] != `O título pede nível "Sênior"` || senior["work_mode"] != nil {
		t.Errorf("filtrada = %v", senior)
	}
	id, barred := junior["id"].(string), senior["id"].(string)
	if code, b := do(t, ts, "GET", "/api/collected/"+id, ""); code != 200 || b["description"] != "Texto do anúncio" {
		t.Errorf("detalhe: %d %v", code, b)
	}
	if code, _ := do(t, ts, "GET", "/api/collected/nada", ""); code != 404 {
		t.Errorf("inexistente: %d", code)
	}

	// a recuperada volta às novas, sem o motivo
	if code, b := do(t, ts, "POST", "/api/collected/"+barred+"/recover", ""); code != 200 || b["state"] != "nova" || b["reason"] != nil {
		t.Errorf("recuperar: %d %v", code, b)
	}
	if code, _ := do(t, ts, "POST", "/api/collected/"+barred+"/recover", ""); code != 422 {
		t.Errorf("recuperar uma nova: %d", code)
	}
	// desfazer devolve ao corte, uma vez só
	if code, b := do(t, ts, "POST", "/api/collected/"+barred+"/recover/undo", ""); code != 200 || b["state"] != "filtrada" || b["reason"] != `O título pede nível "Sênior"` {
		t.Errorf("desfazer: %d %v", code, b)
	}
	if code, _ := do(t, ts, "POST", "/api/collected/"+barred+"/recover/undo", ""); code != 422 {
		t.Errorf("desfazer de novo: %d", code)
	}
	if code, _ := do(t, ts, "POST", "/api/collected/"+barred+"/recover", ""); code != 200 {
		t.Errorf("trazer outra vez: %d", code)
	}
	// a leitura seguinte traz o mesmo anúncio, com o mesmo motivo, e não desfaz a escolha
	again := func(want string) {
		t.Helper()
		if err := r.RecordCollection(t.Context(), src.ID, 2, read); err != nil {
			t.Fatal(err)
		}
		if got := list()["Dev Sênior"]; got["state"] != want || got["reason"] != nil {
			t.Errorf("depois de outra leitura = %v, queria %s", got, want)
		}
	}
	again("nova")
	// o usuário dispensa sem explicar
	if code, b := do(t, ts, "POST", "/api/collected/"+barred+"/dismiss", ""); code != 200 || b["state"] != "dispensada" {
		t.Errorf("dispensar: %d %v", code, b)
	}
	if code, _ := do(t, ts, "POST", "/api/collected/"+barred+"/dismiss", ""); code != 422 {
		t.Errorf("dispensar de novo: %d", code)
	}
	again("dispensada")

	// virou vaga: sai da lista e leva a ficha para a tela da vaga
	res, err := r.CreateJob(t.Context(), store.JobInput{FoundID: id})
	if err != nil {
		t.Fatal(err)
	}
	if items = list(); len(items) != 1 || items["Dev Sênior"]["state"] != "dispensada" {
		t.Errorf("depois: %v", items)
	}
	if code, b := do(t, ts, "GET", "/api/jobs/"+res.Job.ID, ""); code != 200 || b["facts"].(map[string]any)["work_mode"].(map[string]any)["value"] != "Home Office" {
		t.Errorf("ficha na vaga: %d %v", code, b["facts"])
	}
	if _, b := do(t, ts, "GET", "/api/jobs/"+j.Job.ID, ""); b["facts"] != nil {
		t.Errorf("vaga que não veio do coletor não tem ficha: %v", b["facts"])
	}
}

// Vaga abaixo do mínimo descartada também fica "dispensada", mas não veio do coletor.
func TestMantidaBarradaNaoEColetada(t *testing.T) {
	ts, st := srv(t, "alice")
	r := st.ForOwner("alice")
	seven, three, eight := 7, 3, 8
	if _, err := r.SaveCriteria(t.Context(), store.CriteriaInput{Name: "Horário", Description: "bom", Activate: true, Minimums: &store.Minimums{Hours: &seven}}); err != nil {
		t.Fatal(err)
	}
	r.CreateJob(t.Context(), store.JobInput{Title: "Dev", URL: "https://aurora.example.com/1", CompanyName: "Empresa Aurora", Ratings: map[string]store.Rating{
		store.RatingHours: {Score: &three, Note: "x"}, store.RatingBenefits: {Note: "x"}, store.RatingQuality: {Note: "x"}, store.RatingCompat: {Score: &eight, Note: "x"}}})
	review, err := r.ListReview(t.Context())
	if err != nil || len(review) != 1 {
		t.Fatal(review, err)
	}
	if _, err := r.DiscardBlocked(t.Context(), review[0].ID); err != nil {
		t.Fatal(err)
	}
	if _, b := do(t, ts, "GET", "/api/collected", ""); len(b["items"].([]any)) != 0 {
		t.Errorf("coletadas = %v", b)
	}
}

// A tela recebe as novas na ordem do hub, com o resumo, a posição e o motivo.
func TestColetadasNaOrdemDoHub(t *testing.T) {
	ts, st := srv(t, "alice")
	r := st.ForOwner("alice")
	j, err := r.CreateJob(t.Context(), store.JobInput{Title: "Outra", URL: "https://aurora.example.com/1", CompanyName: "Empresa Aurora"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.SetCompanyWatch(t.Context(), j.Job.CompanyID, true, store.ActorUser); err != nil {
		t.Fatal(err)
	}
	src, err := r.AddCompanySource(t.Context(), j.Job.CompanyID, "https://boards.greenhouse.io/aurora", store.ActorUser)
	if err != nil {
		t.Fatal(err)
	}
	job := func(title, slug, facts string) store.CollectedJob {
		return store.CollectedJob{Title: title, URL: "https://boards.greenhouse.io/aurora/jobs/" + slug,
			Description: "Requisitos\nGo", Facts: facts}
	}
	if err := r.RecordCollection(t.Context(), src.ID, 2, []store.CollectedJob{
		job("Dev Júnior", "1", `{}`), job("Dev", "2", `{}`),
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := r.SavePreferences(t.Context(), store.PreferencesInput{Areas: []string{"desenvolvimento"}, Levels: []string{"junior"},
		Contracts: []string{"clt"}, Modes: []string{"remoto"}}); err != nil {
		t.Fatal(err)
	}
	_, b := do(t, ts, "GET", "/api/collected", "")
	first := b["items"].([]any)[0].(map[string]any)
	order, summary := first["order"].(map[string]any), first["summary"].(map[string]any)
	if first["title"] != "Dev Júnior" || order["position"] != 1.0 || order["reason"] != "Júnior" {
		t.Errorf("primeira = %v", first)
	}
	// a vaga guardada sem resumo ganha um ao ser lida, e o texto continua fora da lista
	if summary["split"] != true || summary["asks"].([]any)[0] != "Go" || first["description"] != nil {
		t.Errorf("resumo = %v, texto = %v", summary, first["description"])
	}
	_, one := do(t, ts, "GET", "/api/collected/"+first["id"].(string), "")
	if one["description"] != "Requisitos\nGo" || one["summary"].(map[string]any)["split"] != true {
		t.Errorf("detalhe = %v", one)
	}
}

// #219: o "Desfazer" da tela Novas devolve a vaga como estava antes da escolha, também a que o
// agente achava que não servia, com o motivo.
func TestDesfazerEscolhaNaVagaNova(t *testing.T) {
	ts, st := srv(t, "alice")
	r := st.ForOwner("alice")
	j, err := r.CreateJob(t.Context(), store.JobInput{Title: "Outra", URL: "https://aurora.example.com/1", CompanyName: "Empresa Aurora"})
	if err != nil {
		t.Fatal(err)
	}
	src, err := r.AddCompanySource(t.Context(), j.Job.CompanyID, "https://boards.greenhouse.io/aurora", store.ActorUser)
	if err != nil {
		t.Fatal(err)
	}
	if err := r.RecordCollection(t.Context(), src.ID, 1, []store.CollectedJob{{Title: "Dev Go", URL: "https://boards.greenhouse.io/aurora/jobs/1", Facts: `{}`}}); err != nil {
		t.Fatal(err)
	}
	found, err := r.ListFound(t.Context(), store.FoundNew)
	if err != nil || len(found) != 1 {
		t.Fatal(found, err)
	}
	id := found[0].ID
	post := func(action string, code int) map[string]any {
		t.Helper()
		got, b := do(t, ts, "POST", "/api/collected/"+id+"/"+action, "")
		if got != code {
			t.Fatalf("%s: %d %v, queria %d", action, got, b, code)
		}
		return b
	}
	is := func(b map[string]any, state, reason string, interest bool) {
		t.Helper()
		got, _ := b["reason"].(string)
		marked, _ := b["interest"].(bool)
		if b["state"] != state || got != reason || marked != interest {
			t.Errorf("vaga = %v %q %v, queria %s %q %v", b["state"], got, marked, state, reason, interest)
		}
	}

	post("undo", 422) // nada escolhido
	post("dismiss", 200)
	if _, err := st.ForOwner("bob").UndoCollected(t.Context(), id); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("desfazer de outro dono: %v", err)
	}
	post("undo", 200)
	for _, choice := range []string{"dismiss", "interest"} {
		post(choice, 200)
		is(post("undo", 200), "nova", "", false)
		post("undo", 422) // uma volta só
	}
	if _, err := r.SuggestUnfit(t.Context(), id, "exige inglês fluente"); err != nil {
		t.Fatal(err)
	}
	post("undo", 422) // a marca do agente não é escolha do usuário
	for _, choice := range []string{"dismiss", "interest"} {
		post(choice, 200)
		is(post("undo", 200), "acha_que_nao_serve", "exige inglês fluente", false)
	}
	// a com interesse que o agente recusa volta com as duas marcas
	post("interest", 200)
	if _, err := r.SuggestUnfit(t.Context(), id, "exige inglês fluente"); err != nil {
		t.Fatal(err)
	}
	post("dismiss", 200)
	is(post("undo", 200), "acha_que_nao_serve", "exige inglês fluente", true)

	// o que o próprio "Desfazer" grava não conta como escolha: a segunda volta é recusada
	post("reopen", 200)
	post("interest", 200)
	post("dismiss", 200)
	is(post("undo", 200), "nova", "", true)
	post("undo", 422)
	// nem como a marca do agente: a com interesse que ele recusa segue com o interesse
	if _, err := r.SuggestUnfit(t.Context(), id, "exige inglês fluente"); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		post("dismiss", 200)
		is(post("undo", 200), "acha_que_nao_serve", "exige inglês fluente", true)
	}
}
