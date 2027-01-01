package mcpserver

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/victor-lis-bronzo/professional-hub/internal/auth"
	"github.com/victor-lis-bronzo/professional-hub/internal/collector"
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

// Recusa por nota mínima segue o estágio 1, e a vaga não volta na rodada seguinte. A nova
// recusada não é encerrada pelo agente: espera o usuário (BR-053).
func TestRegistrarColetadaAbaixoDoMinimo(t *testing.T) {
	seven := 7
	for _, c := range []struct {
		compat   int
		interest bool
		state    string
	}{{8, false, store.FoundReview}, {5, false, store.FoundUnfit}, {5, true, store.FoundUnfit}} {
		e := setup(t)
		if _, err := e.st.ForOwner("dono-1").SaveCriteria(ctx, store.CriteriaInput{Name: "Horário", Description: "horário bom", Activate: true, Minimums: &store.Minimums{Hours: &seven}}); err != nil {
			t.Fatal(err)
		}
		collect(t, e, collected("Dev Go", "1"))
		id := foundIn(t, e, store.FoundNew)[0].ID
		if c.interest {
			if _, err := e.st.ForOwner("dono-1").MarkCollectedInterest(ctx, id); err != nil {
				t.Fatal(err)
			}
		}
		before := jobCount(t, e)
		args := withNotes(map[string]any{"found_id": id, "compat_score": c.compat, "compat_note": "stack igual"})
		args["hours_score"] = 3
		if _, msg := e.call(t, "registrar_vaga", args); !strings.Contains(msg, "horário 3, mínimo 7") {
			t.Fatalf("compat %d: %q", c.compat, msg)
		}
		f := foundIn(t, e, c.state)
		if len(f) != 1 || f[0].ID != id || f[0].Interest != c.interest || !strings.Contains(f[0].Reason, "horário 3, mínimo 7") || f[0].Description != collectedText || f[0].SourceID == "" {
			t.Errorf("compat %d, interesse %v: coletada = %+v", c.compat, c.interest, f)
		}
		if jobCount(t, e) != before {
			t.Errorf("compat %d: a vaga entrou na fila", c.compat)
		}
		if out := e.mustCall(t, "consultar_coletadas", nil); out["total"] != 0.0 {
			t.Errorf("compat %d: voltou para o agente: %v", c.compat, out)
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

// BR-053: o agente só diz que a vaga não serve; encerrar é do usuário.
func TestNaoServe(t *testing.T) {
	// suggested lê uma vaga que pede inglês fluente e faz o agente dizer que ela não serve
	suggested := func(t *testing.T) (*env, string) {
		t.Helper()
		e := setup(t)
		junior := collected("Dev Júnior", "1")
		other := collected("Dev Go", "2")
		other.Description = "Exige inglês fluente."
		other.Facts = `{}`
		collect(t, e, junior, other)
		var id string
		for _, f := range foundIn(t, e, store.FoundNew) {
			if f.Title == "Dev Go" {
				id = f.ID
			}
		}
		out := e.mustCall(t, "dispensar_coletada", map[string]any{"id": id, "motivo": "exige inglês fluente"})
		if want := map[string]any{"id": id, "estado": "acha_que_nao_serve"}; !reflect.DeepEqual(out, want) {
			t.Fatalf("resposta = %v, queria %v", out, want)
		}
		return e, id
	}
	listed := func(t *testing.T, e *env) (ids []string, total any) {
		t.Helper()
		out := e.mustCall(t, "consultar_coletadas", nil)
		for _, j := range out["jobs"].([]any) {
			ids = append(ids, str(j.(map[string]any), "id"))
		}
		return ids, out["total"]
	}

	t.Run("BR-053/E1 a vaga vai para o grupo das que o Claude acha que não servem, com o motivo", func(t *testing.T) {
		e, id := suggested(t)
		unfit := foundIn(t, e, store.FoundUnfit)
		if len(unfit) != 1 || unfit[0].ID != id || unfit[0].Reason != "exige inglês fluente" || unfit[0].State != "acha_que_nao_serve" {
			t.Errorf("grupo = %+v", unfit)
		}
		// sai da conta das novas, e nada foi encerrado
		if ids, total := listed(t, e); total != 1.0 || slices.Contains(ids, id) || len(foundIn(t, e, store.FoundDismissed)) != 0 {
			t.Errorf("novas = %v %v", ids, total)
		}
		if _, msg := e.call(t, "dispensar_coletada", map[string]any{"id": id, "motivo": "de novo"}); !strings.Contains(msg, "não serve") {
			t.Errorf("segunda vez: %q", msg)
		}
		if _, msg := e.call(t, "registrar_vaga", withNotes(map[string]any{"found_id": id})); !strings.Contains(msg, "acha_que_nao_serve") {
			t.Errorf("registrar: %q", msg)
		}
		// nenhuma ferramenta marca interesse, reabre ou encerra de vez
		var tools []string
		for name := range toolScopes {
			if strings.Contains(name, "coletada") || strings.Contains(name, "interesse") || strings.Contains(name, "reabrir") {
				tools = append(tools, name)
			}
		}
		slices.Sort(tools)
		if !slices.Equal(tools, []string{"consultar_coletadas", "dispensar_coletada"}) {
			t.Errorf("ferramentas = %v", tools)
		}
	})

	t.Run("BR-053/E2 o usuário diz que não serve: a vaga é encerrada e pode voltar", func(t *testing.T) {
		e, id := suggested(t)
		r := e.st.ForOwner("dono-1")
		f, err := r.DismissCollectedMine(ctx, id)
		if err != nil || f.State != store.FoundDismissed {
			t.Fatalf("encerrar: %+v %v", f, err)
		}
		if ids, _ := listed(t, e); slices.Contains(ids, id) || len(foundIn(t, e, store.FoundUnfit)) != 0 {
			t.Errorf("encerrada ainda aparece: %v", ids)
		}
		f, err = r.ReopenCollected(ctx, id)
		if err != nil || f.State != store.FoundNew || f.Reason != "" || f.Interest {
			t.Fatalf("voltar: %+v %v", f, err)
		}
		if ids, total := listed(t, e); total != 2.0 || !slices.Contains(ids, id) {
			t.Errorf("novas = %v %v", ids, total)
		}
	})

	t.Run("BR-053/E3 com interesse a vaga vai para o começo das novas e o agente a avalia de novo", func(t *testing.T) {
		e, id := suggested(t)
		f, err := e.st.ForOwner("dono-1").MarkCollectedInterest(ctx, id)
		if err != nil || f.State != store.FoundNew || !f.Interest || f.Reason != "" {
			t.Fatalf("interesse: %+v %v", f, err)
		}
		out := e.mustCall(t, "consultar_coletadas", map[string]any{"limit": 1})
		first := out["jobs"].([]any)[0].(map[string]any)
		if str(first, "id") != id || first["interest"] != true || first["order"].(map[string]any)["position"] != 1.0 || out["total"] != 2.0 {
			t.Fatalf("primeira = %v", out)
		}
		e.mustCall(t, "registrar_vaga", withNotes(map[string]any{"found_id": id}))
		if jobCount(t, e) != 2 { // a da empresa observada e esta
			t.Error("a vaga com interesse não foi avaliada")
		}
	})

	t.Run("BR-053/E4 sem explicar, o hub recusa e pede o motivo", func(t *testing.T) {
		e := setup(t)
		collect(t, e, collected("Dev Go", "1"))
		id := foundIn(t, e, store.FoundNew)[0].ID
		for _, args := range []map[string]any{{"id": id}, {"id": id, "motivo": " "}} {
			if _, msg := e.call(t, "dispensar_coletada", args); !strings.Contains(msg, "motivo") {
				t.Errorf("%v: %q", args, msg)
			}
		}
		if len(foundIn(t, e, store.FoundNew)) != 1 || len(foundIn(t, e, store.FoundUnfit)) != 0 {
			t.Error("a vaga mudou sem motivo")
		}
	})
}

// #108, passo 3: a vaga que o usuário encerrou não volta para o agente.
func TestDispensarColetada(t *testing.T) {
	e := setup(t)
	collect(t, e, collected("Dev Go", "1"))
	id := foundIn(t, e, store.FoundNew)[0].ID
	if _, msg := e.call(t, "dispensar_coletada", map[string]any{"id": id, "motivo": " "}); !strings.Contains(msg, "motivo") {
		t.Errorf("sem motivo: %q", msg)
	}
	if _, err := e.st.ForOwner("dono-1").DismissCollectedMine(ctx, id); err != nil {
		t.Fatal(err)
	}
	if _, msg := e.call(t, "dispensar_coletada", map[string]any{"id": id, "motivo": "de novo"}); !strings.Contains(msg, "dispensada") {
		t.Errorf("sugerir uma dispensada: %q", msg)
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

// #220: primeiro os pedidos de 10 em 10; o resto só a pedido do usuário.
func TestOrdemDoProtocolo(t *testing.T) {
	last := -1
	for _, step := range []string{"1. Chame proximas_vagas", "checar_vaga", "responder_vagas", "Só a pedido do usuário", "dispensar_coletada", "only_due=true", "sem_adaptador", "menos as da Lever", "Busca aberta", "6 consultas"} {
		i := strings.Index(searchProtocol, step)
		if i <= last {
			t.Errorf("%q fora de ordem ou ausente", step)
		}
		last = i
	}
	if !strings.Contains(searchProtocol, "Nunca abra jobs.lever.co") {
		t.Error("o protocolo precisa proibir o site da Lever")
	}
	open := searchProtocol[strings.Index(searchProtocol, "Busca aberta"):]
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

// BR-057: pela conversa, o agente só pede; quem lê as páginas é o hub.
func TestBuscarAgora(t *testing.T) {
	t.Run("BR-057/E2: o agente pede, o hub lê e a confirmação chega sem esperar o fim", func(t *testing.T) {
		gate := make(chan struct{})
		var reads atomic.Int64
		col := collector.NewRunner(func(context.Context, collector.Source) (collector.Reading, error) {
			<-gate
			reads.Add(1)
			return collector.Reading{Complete: true, Postings: []collector.Posting{{ID: "1", Title: "Dev",
				URL: "https://boards.greenhouse.io/aurora/jobs/1", Text: collectedText}}}, nil
		})
		e := setupWith(t, col)
		var once sync.Once
		release := func() { once.Do(func() { close(gate) }) }
		t.Cleanup(func() { release(); col.Wait() })
		if out := e.mustCall(t, "consultar_busca", nil); str(out, "estado") != "nenhuma" {
			t.Errorf("sem busca: %v", out)
		}
		if out := e.mustCall(t, "buscar_agora", nil); str(out, "estado") != "sem_paginas" {
			t.Errorf("sem páginas: %v", out)
		}
		seedWatchlistCompany(t, e.st.ForOwner("dono-1"), "Empresa Aurora", "https://boards.greenhouse.io/aurora")

		out := e.mustCall(t, "buscar_agora", nil)
		id := str(out, "busca_id")
		if str(out, "estado") != "comecou" || id == "" || out["paginas"] != 1.0 || reads.Load() != 0 {
			t.Fatalf("pedido = %v", out)
		}
		if out = e.mustCall(t, "buscar_agora", nil); str(out, "estado") != "em_andamento" || str(out, "busca_id") != id {
			t.Errorf("segundo pedido = %v", out)
		}
		if out = e.mustCall(t, "consultar_busca", nil); str(out, "estado") != "em_andamento" || str(out, "busca_id") != id {
			t.Errorf("durante = %v", out)
		}
		release()
		col.Wait()
		out = e.mustCall(t, "consultar_busca", map[string]any{"busca_id": id})
		if str(out, "estado") != "terminou" || out["lidas"] != 1.0 || out["ficaram"] != 1.0 || out["paginas_com_problema"] != 0.0 {
			t.Errorf("resultado = %v", out)
		}
		b, _ := json.Marshal(out)
		if len(b) > 2000 || strings.Contains(string(b), collectedText) || strings.Contains(string(b), "Aurora") {
			t.Errorf("resposta de %d caracteres: %s", len(b), b)
		}
		if s, err := e.st.ForOwner("dono-1").GetSearch(ctx, id); err != nil || s.AskedBy != store.ActorAgent {
			t.Errorf("quem pediu: %+v %v", s, err)
		}
		if out = e.mustCall(t, "buscar_agora", nil); str(out, "estado") != "espere" || !strings.HasSuffix(str(out, "pode_de_novo_as"), "-03:00") {
			t.Errorf("logo depois = %v", out)
		}
		if _, msg := e.call(t, "consultar_busca", map[string]any{"busca_id": "nada"}); !strings.Contains(msg, "não encontrado") {
			t.Errorf("busca inexistente: %q", msg)
		}
		if toolScopes["buscar_agora"] != auth.ScopeVagasWrite || toolScopes["consultar_busca"] != auth.ScopeVagasRead {
			t.Errorf("escopos: %v %v", toolScopes["buscar_agora"], toolScopes["consultar_busca"])
		}
		tools, err := e.session.ListTools(ctx, nil)
		if err != nil {
			t.Fatal(err)
		}
		for _, tool := range tools.Tools {
			if tool.Name == "buscar_agora" && (!strings.Contains(tool.Description, "Só quando o usuário pedir") || !strings.Contains(tool.Description, "não fique esperando em laço")) {
				t.Errorf("descrição: %s", tool.Description)
			}
		}
	})

	t.Run("buscar_agora com a leitura automática desligada é recusado", func(t *testing.T) {
		if _, msg := setup(t).call(t, "buscar_agora", nil); !strings.Contains(msg, "desligada") {
			t.Errorf("%q", msg)
		}
	})
}

// BR-058 pela conversa: o agente lê e muda os horários, e o hub guarda quem mudou.
func TestHorarioPelaConversa(t *testing.T) {
	e := setup(t)
	e.st.SetClock(func() time.Time { return time.Date(2026, 12, 30, 18, 0, 0, 0, time.UTC) })
	if out := e.mustCall(t, "consultar_busca", nil); fmt.Sprint(out["horarios"]) != "[06:00]" || str(out, "proxima") != "2026-12-31T06:00:00-03:00" {
		t.Errorf("sem escolha: %v", out)
	}
	out := e.mustCall(t, "mudar_horario_da_busca", map[string]any{"horarios": []string{"18:00", "09:00"}})
	if fmt.Sprint(out["horarios"]) != "[09:00 18:00]" || str(out, "proxima") != "2026-12-30T18:00:00-03:00" {
		t.Errorf("mudar: %v", out)
	}
	if got, err := e.st.ForOwner("dono-1").SearchTimes(ctx); err != nil || got.ChangedBy != store.ActorAgent {
		t.Errorf("quem mudou: %+v %v", got, err)
	}
	if _, msg := e.call(t, "mudar_horario_da_busca", map[string]any{"horarios": []string{"06:00", "07:00", "08:00"}}); !strings.Contains(msg, "um ou dois horários") {
		t.Errorf("três: %q", msg)
	}
	if toolScopes["mudar_horario_da_busca"] != auth.ScopeVagasWrite {
		t.Errorf("escopo: %q", toolScopes["mudar_horario_da_busca"])
	}
	tools, err := e.session.ListTools(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, tool := range tools.Tools {
		if tool.Name == "mudar_horario_da_busca" && !strings.Contains(tool.Description, "Só quando o usuário pedir") {
			t.Errorf("descrição: %s", tool.Description)
		}
	}
}
