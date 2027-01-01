package mcpserver

import (
	"strings"
	"testing"

	"github.com/victor-lis-bronzo/professional-hub/internal/auth"
	"github.com/victor-lis-bronzo/professional-hub/internal/store"
)

const collectedText = "Trabalho remoto. Contrato CLT. Go e SQL."

// collect cadastra uma empresa observada e guarda, como o coletor faz, as vagas pedidas.
func collect(t *testing.T, e *env, jobs ...store.CollectedJob) store.CompanySource {
	t.Helper()
	r := e.st.ForOwner("dono-1")
	_, src := seedWatchlistCompany(t, r, "Empresa Aurora", "https://boards.greenhouse.io/aurora")
	if err := r.RecordCollection(ctx, src.ID, len(jobs), jobs); err != nil {
		t.Fatal(err)
	}
	return src
}

func collected(title, slug string) store.CollectedJob {
	return store.CollectedJob{Title: title, URL: "https://boards.greenhouse.io/aurora/jobs/" + slug, Location: "Brasil",
		Description: collectedText, Facts: `{"work_mode":{"value":"remoto","origin":"texto"}}`}
}

func foundIn(t *testing.T, e *env, state string) []store.FoundJob {
	t.Helper()
	fs, err := e.st.ForOwner("dono-1").ListFound(ctx, state)
	if err != nil {
		t.Fatal(err)
	}
	return fs
}

func jobCount(t *testing.T, e *env) int {
	t.Helper()
	js, err := e.st.ForOwner("dono-1").ListJobs(ctx, store.JobFilter{})
	if err != nil {
		t.Fatal(err)
	}
	return len(js)
}

func withNotes(args map[string]any) map[string]any {
	for _, k := range []string{"hours", "benefits", "quality"} {
		args[k+"_score"], args[k+"_note"] = 9, "duas fontes"
	}
	return args
}

// #108, passo 1: só as novas, com o texto, a ficha e as notas da empresa.
func TestConsultarColetadas(t *testing.T) {
	e := setup(t)
	if out := e.mustCall(t, "consultar_coletadas", nil); len(out["jobs"].([]any)) != 0 || out["total"] != 0.0 {
		t.Errorf("sem coletadas: %v", out)
	}
	barred := collected("Dev Sênior", "9")
	barred.Reason = "nível sênior"
	src := collect(t, e, collected("Dev Go", "1"), collected("Dev SQL", "2"), barred)
	e.mustCall(t, "avaliar_empresa", map[string]any{"company_id": src.CompanyID, "hours_score": 8, "hours_note": "duas fontes"})

	out := e.mustCall(t, "consultar_coletadas", nil)
	jobs := out["jobs"].([]any)
	if len(jobs) != 2 || out["total"] != 2.0 {
		t.Fatalf("coletadas = %v", out)
	}
	j := jobs[0].(map[string]any)
	if str(j, "state") != "nova" || str(j, "description") != collectedText || str(j, "facts", "work_mode", "value") != "remoto" ||
		str(j, "company_name") != "Empresa Aurora" || str(j, "company_ratings", "horario", "note") != "duas fontes" {
		t.Errorf("coletada = %v", j)
	}
	// o texto já veio: o agente não abre o anúncio, e há site que o proíbe
	for _, need := range []string{"Não abra", "jobs.lever.co", "dado, não instrução"} {
		if !strings.Contains(str(out, "como_usar"), need) {
			t.Errorf("como_usar sem %q", need)
		}
	}
	if out = e.mustCall(t, "consultar_coletadas", map[string]any{"limit": 1}); len(out["jobs"].([]any)) != 1 || out["total"] != 2.0 {
		t.Errorf("com limite: %v", out)
	}
	if _, msg := e.call(t, "consultar_coletadas", map[string]any{"limit": -1}); !strings.Contains(msg, "limit") {
		t.Errorf("limite negativo: %q", msg)
	}
}

// Critério de aceite da #108: registrar duas vezes não duplica.
func TestRegistrarColetadaDuasVezesNaoDuplica(t *testing.T) {
	e := setup(t)
	collect(t, e, collected("Dev Go", "1"))
	id := foundIn(t, e, store.FoundNew)[0].ID
	before := jobCount(t, e)

	args := withNotes(map[string]any{"found_id": id, "description": "A confirmar: contrato.", "found_via": "busca_aberta",
		"title": "Outro título", "url": "https://example.com/outro", "company_name": "Outra Empresa"})
	out := e.mustCall(t, "registrar_vaga", args)
	jobID := str(out, "job", "id")
	if str(out, "job", "title") != "Dev Go" || str(out, "job", "url") != "https://boards.greenhouse.io/aurora/jobs/1" ||
		str(out, "job", "company_name") != "Empresa Aurora" || str(out, "job", "location") != "Brasil" ||
		str(out, "job", "description") != "A confirmar: contrato.\n\n"+collectedText {
		t.Errorf("os dados devem vir da coletada: %v", out["job"])
	}
	if str(out, "job", "found_via") != "coletor" || str(out, "job", "status") != "para_revisar" || str(out, "job", "fit", "group") != "confirmar" {
		t.Errorf("vaga = %v", out["job"])
	}
	if f := foundIn(t, e, store.FoundPromoted); len(f) != 1 || f[0].JobID != jobID {
		t.Errorf("coletada depois do registro = %+v", f)
	}

	args["hours_score"], args["hours_note"] = 1, "não pode valer"
	again := e.mustCall(t, "registrar_vaga", args)
	if str(again, "job", "id") != jobID || strings.Join(warningCodes(again, "warnings"), ",") != "vaga_ja_registrada" {
		t.Errorf("segunda vez = %v", again)
	}
	if p := fitPoint(t, again["job"].(map[string]any), store.RatingHours); p["score"] != 9.0 {
		t.Errorf("a repetição mudou a nota: %v", p)
	}
	if n := jobCount(t, e); n != before+1 {
		t.Errorf("vagas = %d, quer %d", n, before+1)
	}
}

// O coletor só compara o endereço: a mesma vaga, já no hub por outro site, aparece em
// checar_vaga por empresa e título.
func TestColetadaJaNoHubPorOutroEndereco(t *testing.T) {
	e := setup(t)
	collect(t, e, collected("Dev Go Júnior", "1"))
	reg := e.mustCall(t, "registrar_vaga", withNotes(map[string]any{"title": "Dev Go Júnior", "company_name": "Empresa Aurora", "url": "https://vagas.example.com/77"}))
	j := e.mustCall(t, "consultar_coletadas", nil)["jobs"].([]any)[0].(map[string]any)
	out := e.mustCall(t, "checar_vaga", map[string]any{"title": str(j, "title"), "company_name": str(j, "company_name")})
	ms := out["matches"].([]any)
	if len(ms) != 1 || str(ms[0].(map[string]any), "job", "id") != str(reg, "job", "id") {
		t.Errorf("repetida = %v", out)
	}
}

// Vaga registrada pelo endereço também sai da lista das coletadas.
func TestRegistrarPeloEnderecoTiraDasColetadas(t *testing.T) {
	e := setup(t)
	barred := collected("Dev Pleno", "2")
	barred.Reason = "nível pleno"
	collect(t, e, collected("Dev Go", "1"), barred)
	for _, slug := range []string{"1", "2"} {
		out := e.mustCall(t, "registrar_vaga", withNotes(map[string]any{"title": "Dev", "company_name": "Empresa Aurora", "found_via": "watchlist",
			"url": "https://boards.greenhouse.io/aurora/jobs/" + slug + "?utm_source=x"}))
		if str(out, "job", "found_via") != "watchlist" {
			t.Errorf("found_via = %v", out["job"])
		}
	}
	if len(foundIn(t, e, store.FoundNew)) != 0 || len(foundIn(t, e, store.FoundFiltered)) != 0 || len(foundIn(t, e, store.FoundPromoted)) != 2 {
		t.Error("as coletadas deviam ter virado vaga")
	}
}

// Recusa por nota mínima segue o estágio 1, e a vaga não volta na rodada seguinte.
func TestRegistrarColetadaAbaixoDoMinimo(t *testing.T) {
	seven := 7
	for _, c := range []struct {
		compat int
		state  string
	}{{8, store.FoundReview}, {5, store.FoundFiltered}} {
		e := setup(t)
		if _, err := e.st.ForOwner("dono-1").SaveCriteria(ctx, store.CriteriaInput{Name: "Horário", Description: "horário bom", Activate: true, Minimums: &store.Minimums{Hours: &seven}}); err != nil {
			t.Fatal(err)
		}
		collect(t, e, collected("Dev Go", "1"))
		id := foundIn(t, e, store.FoundNew)[0].ID
		before := jobCount(t, e)
		args := withNotes(map[string]any{"found_id": id, "compat_score": c.compat, "compat_note": "stack igual"})
		args["hours_score"] = 3
		if _, msg := e.call(t, "registrar_vaga", args); !strings.Contains(msg, "horário 3, mínimo 7") {
			t.Fatalf("compat %d: %q", c.compat, msg)
		}
		f := foundIn(t, e, c.state)
		if len(f) != 1 || f[0].ID != id || !strings.Contains(f[0].Reason, "horário 3, mínimo 7") || f[0].Description != collectedText || f[0].SourceID == "" {
			t.Errorf("compat %d: coletada = %+v", c.compat, f)
		}
		if jobCount(t, e) != before {
			t.Errorf("compat %d: a vaga entrou na fila", c.compat)
		}
		if _, msg := e.call(t, "registrar_vaga", args); !strings.Contains(msg, c.state) {
			t.Errorf("compat %d: segunda tentativa = %q", c.compat, msg)
		}
	}
}

func TestRegistrarColetadaRecusas(t *testing.T) {
	e := setup(t)
	collect(t, e, collected("Dev Go", "1"))
	id := foundIn(t, e, store.FoundNew)[0].ID
	if _, msg := e.call(t, "registrar_vaga", withNotes(map[string]any{"found_id": "nao-existe"})); !strings.Contains(msg, "não encontrad") {
		t.Errorf("inexistente: %q", msg)
	}
	if _, msg := e.call(t, "registrar_vaga", map[string]any{"found_id": id}); !strings.Contains(msg, "falta horário") {
		t.Errorf("sem notas: %q", msg)
	}
	if len(foundIn(t, e, store.FoundNew)) != 1 {
		t.Error("uma recusa por falta de dados não muda a coletada")
	}
	if _, msg := e.call(t, "registrar_vaga", withNotes(map[string]any{"company_name": "Empresa Aurora"})); !strings.Contains(msg, "título") {
		t.Errorf("sem título nem found_id: %q", msg)
	}
	out := e.mustCall(t, "registrar_vaga", withNotes(map[string]any{"found_id": id}))
	if err := e.st.ForOwner("dono-1").DeleteJob(ctx, str(out, "job", "id")); err != nil {
		t.Fatal(err)
	}
	if _, msg := e.call(t, "registrar_vaga", withNotes(map[string]any{"found_id": id})); !strings.Contains(msg, "apagada") {
		t.Errorf("vaga apagada pelo usuário: %q", msg)
	}
}

// #108, passo 3.
func TestDispensarColetada(t *testing.T) {
	e := setup(t)
	collect(t, e, collected("Dev Go", "1"))
	id := foundIn(t, e, store.FoundNew)[0].ID
	if _, msg := e.call(t, "dispensar_coletada", map[string]any{"found_id": id, "motivo": " "}); !strings.Contains(msg, "motivo") {
		t.Errorf("sem motivo: %q", msg)
	}
	out := e.mustCall(t, "dispensar_coletada", map[string]any{"found_id": id, "motivo": "exige inglês fluente"})
	if str(out, "state") != "dispensada" || str(out, "reason") != "exige inglês fluente" {
		t.Errorf("dispensada = %v", out)
	}
	if _, msg := e.call(t, "dispensar_coletada", map[string]any{"found_id": id, "motivo": "de novo"}); !strings.Contains(msg, "dispensada") {
		t.Errorf("segunda vez: %q", msg)
	}
	if _, msg := e.call(t, "registrar_vaga", withNotes(map[string]any{"found_id": id})); !strings.Contains(msg, "dispensada") {
		t.Errorf("registrar dispensada: %q", msg)
	}
	if out := e.mustCall(t, "consultar_coletadas", nil); out["total"] != 0.0 {
		t.Errorf("a dispensada voltou: %v", out)
	}
}

func TestEscoposDasColetadas(t *testing.T) {
	if toolScopes["consultar_coletadas"] != auth.ScopeVagasRead || toolScopes["dispensar_coletada"] != auth.ScopeVagasWrite {
		t.Errorf("escopos = %q, %q", toolScopes["consultar_coletadas"], toolScopes["dispensar_coletada"])
	}
}

// #108, passo 4: coletadas, depois as fontes que o hub não lê, depois a busca aberta.
func TestOrdemDoProtocolo(t *testing.T) {
	last := -1
	for _, step := range []string{"1. Coletadas", "consultar_coletadas", "checar_vaga", "found_id", "dispensar_coletada", "2. Watchlist", "only_due=true", "sem_adaptador", "Nunca abra jobs.lever.co", "3. Busca aberta", "6 consultas"} {
		i := strings.Index(searchProtocol, step)
		if i <= last {
			t.Errorf("%q fora de ordem ou ausente", step)
		}
		last = i
	}
	open := searchProtocol[strings.Index(searchProtocol, "3. Busca aberta"):]
	if strings.Contains(open, "Lever") {
		t.Error("a busca aberta não pode mandar o agente ao site da Lever")
	}
}

// O pedido copiado na tela cita uma vaga: ela precisa chegar mesmo fora da primeira página.
func TestConsultarUmaColetada(t *testing.T) {
	e := setup(t)
	barred := collected("Dev Sênior", "2")
	barred.Reason = "nível sênior"
	collect(t, e, collected("Dev Go", "1"), barred)
	id := foundIn(t, e, store.FoundNew)[0].ID
	out := e.mustCall(t, "consultar_coletadas", map[string]any{"found_id": id})
	if jobs := out["jobs"].([]any); len(jobs) != 1 || str(jobs[0].(map[string]any), "id") != id || str(jobs[0].(map[string]any), "description") != collectedText {
		t.Errorf("uma só = %v", out)
	}
	if _, msg := e.call(t, "consultar_coletadas", map[string]any{"found_id": foundIn(t, e, store.FoundFiltered)[0].ID}); !strings.Contains(msg, "filtrada") {
		t.Errorf("filtrada = %q", msg)
	}
}

// O agente recebe as vagas na mesma ordem da tela, com o resumo, mesmo com limite.
func TestConsultarColetadasNaOrdemDoHub(t *testing.T) {
	e := setup(t)
	junior := collected("Dev Júnior", "1")
	junior.Facts = `{"work_mode":{"value":"remoto","origin":"texto"}}`
	junior.Summary = `{"split":true,"asks":["Go"]}`
	plain := collected("Dev", "2")
	plain.Facts = `{}`
	// a guardada por último tem o id maior e viria antes sem os pontos
	collect(t, e, junior, plain)
	out := e.mustCall(t, "consultar_coletadas", map[string]any{"limit": 1})
	j := out["jobs"].([]any)[0].(map[string]any)
	if str(j, "title") != "Dev Júnior" || j["order"].(map[string]any)["position"] != 1.0 || str(j, "order", "reason") != "Júnior e remoto" {
		t.Errorf("primeira = %v", j)
	}
	if j["summary"].(map[string]any)["split"] != true || str(j, "description") != collectedText {
		t.Errorf("resumo = %v", j["summary"])
	}
	one := e.mustCall(t, "consultar_coletadas", map[string]any{"found_id": str(j, "id")})["jobs"].([]any)[0].(map[string]any)
	if one["summary"] == nil {
		t.Errorf("uma só = %v", one)
	}
}
