package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/victor-lis-bronzo/professional-hub/internal/blob"
	"github.com/victor-lis-bronzo/professional-hub/internal/collector"
	"github.com/victor-lis-bronzo/professional-hub/internal/db"
	"github.com/victor-lis-bronzo/professional-hub/internal/emailalerts"
	"github.com/victor-lis-bronzo/professional-hub/internal/httpserver"
	"github.com/victor-lis-bronzo/professional-hub/internal/store"
)

func srv(t *testing.T, owner string) (*httptest.Server, *store.Store) {
	t.Helper()
	return srvWith(t, owner, nil)
}

func srvWith(t *testing.T, owner string, col *collector.Runner) (*httptest.Server, *store.Store) {
	t.Helper()
	d, _ := db.Open(":memory:")
	t.Cleanup(func() { d.Close() })
	st := store.New(d)
	files, _ := blob.NewFS(t.TempDir())
	ts := httptest.NewServer(httpserver.New(httpserver.Options{APIToken: "t", OwnerID: owner, API: New(st, files, col, emailalerts.NewScript("https://hub.example.com")),
		Static: fstest.MapFS{"index.html": {Data: []byte("x")}}}))
	t.Cleanup(ts.Close)
	return ts, st
}

func do(t *testing.T, ts *httptest.Server, method, path, body string) (int, map[string]any) {
	t.Helper()
	req, _ := http.NewRequest(method, ts.URL+path, strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer t")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var out map[string]any
	json.NewDecoder(resp.Body).Decode(&out)
	return resp.StatusCode, out
}

func TestCriterioCadastroEdicaoAtivacaoEHistorico(t *testing.T) {
	ts, st := srv(t, "dono")
	code, c1 := do(t, ts, "POST", "/api/criteria", `{"name":"Fase 1","description":"CLT, remoto, júnior","params":{"contrato":"CLT","remoto":true,"nivel":"junior","stack":["Go"]},"activate":true}`)
	if code != 201 || c1["active"] != true {
		t.Fatalf("criar: %d %v", code, c1)
	}
	id := c1["id"].(string)
	// REQ-003: mudar o critério ativo vale para a próxima leitura (a mesma que o MCP faz)
	if code, _ = do(t, ts, "PUT", "/api/criteria/"+id, `{"name":"Fase 1","description":"CLT, remoto, pleno","params":{"nivel":"pleno"}}`); code != 200 {
		t.Fatalf("editar: %d", code)
	}
	act, err := st.ForOwner("dono").ActiveCriteria(t.Context())
	if err != nil || len(act) != 1 || !strings.Contains(act[0].Description, "pleno") {
		t.Errorf("critério ativo = %+v %v", act, err)
	}
	// ativar o segundo NÃO desativa o primeiro: vários ficam em uso
	_, c2 := do(t, ts, "POST", "/api/criteria", `{"name":"Fase 2","description":"PJ"}`)
	if code, _ = do(t, ts, "POST", "/api/criteria/"+c2["id"].(string)+"/activate", ``); code != 200 {
		t.Fatalf("ativar: %d", code)
	}
	_, list := do(t, ts, "GET", "/api/criteria", "")
	active := 0
	for _, c := range list["criteria"].([]any) {
		if c.(map[string]any)["active"] == true {
			active++
		}
	}
	if active != 2 {
		t.Errorf("em uso = %d", active)
	}
	// ocultar um critério o tira da leitura dos agentes
	if code, out := do(t, ts, "POST", "/api/criteria/"+id+"/deactivate", ``); code != 200 || out["active"] != false {
		t.Errorf("ocultar: %d %v", code, out)
	}
	if act, _ := st.ForOwner("dono").ActiveCriteria(t.Context()); len(act) != 1 {
		t.Errorf("em uso depois de ocultar = %d", len(act))
	}
	_, h := do(t, ts, "GET", "/api/criteria/"+id+"/history", "")
	var actions []string
	for _, e := range h["history"].([]any) {
		actions = append(actions, e.(map[string]any)["action"].(string))
	}
	if strings.Join(actions, ",") != "ocultado,editado,ativado,criado" && strings.Join(actions, ",") != "ocultado,editado,criado,ativado" {
		t.Errorf("histórico = %v", actions)
	}
}

func TestErrosEIsolamento(t *testing.T) {
	ts, st := srv(t, "alice")
	if code, out := do(t, ts, "POST", "/api/criteria", `{"name":"x","description":" "}`); code != 422 || out["error"] == nil {
		t.Errorf("inválido: %d %v", code, out)
	}
	if code, _ := do(t, ts, "POST", "/api/criteria", `não é json`); code != 400 {
		t.Errorf("json ruim: %d", code)
	}
	if code, _ := do(t, ts, "POST", "/api/criteria/nao-existe/activate", ``); code != 404 {
		t.Errorf("inexistente: %d", code)
	}
	// critério de outro dono é invisível
	other, _ := st.ForOwner("bob").SaveCriteria(t.Context(), store.CriteriaInput{Name: "b", Description: "b"})
	if code, _ := do(t, ts, "PUT", "/api/criteria/"+other.ID, `{"name":"x","description":"y"}`); code != 404 {
		t.Errorf("alheio: %d", code)
	}
	if code, _ := do(t, ts, "GET", "/api/criteria/"+other.ID+"/history", ""); code != 404 {
		t.Errorf("histórico alheio: %d", code)
	}
	_, list := do(t, ts, "GET", "/api/criteria", "")
	if len(list["criteria"].([]any)) != 0 {
		t.Error("alice vê critério do bob")
	}
	// sem token
	resp, _ := http.Get(ts.URL + "/api/criteria")
	if resp.StatusCode != 401 {
		t.Errorf("sem token: %d", resp.StatusCode)
	}
}

func TestRevisaoDeVagas(t *testing.T) {
	ts, st := srv(t, "dono")
	r := st.ForOwner("dono")
	a, _ := r.CreateJob(t.Context(), store.JobInput{Title: "Dev", URL: "https://careers.exemplo.com/v/1", CompanyName: "Exemplo",
		ResearchLinks: []store.LinkInput{{Label: "Glassdoor", URL: "https://glassdoor.com.br/exemplo"}}})
	b, _ := r.CreateJob(t.Context(), store.JobInput{Title: "Dev", URL: "https://careers.exemplo.com/v/1", CompanyName: "Exemplo"})
	id := a.Job.ID

	_, list := do(t, ts, "GET", "/api/jobs?status=para_revisar", "")
	if len(list["jobs"].([]any)) != 2 {
		t.Fatalf("lista: %v", list)
	}
	_, det := do(t, ts, "GET", "/api/jobs/"+id, "")
	if len(det["duplicates"].([]any)) != 1 || det["duplicates"].([]any)[0].(map[string]any)["id"] != b.Job.ID {
		t.Errorf("duplicata não sinalizada: %v", det["duplicates"])
	}
	if len(det["company"].(map[string]any)["links"].([]any)) != 1 {
		t.Error("detalhe sem a pesquisa da empresa")
	}

	// fila de descartes sugeridos pelo agente: confirmar e recusar
	r.SuggestDiscard(t.Context(), id, "exige presença no escritório")
	r.SuggestDiscard(t.Context(), b.Job.ID, "salário baixo")
	_, q := do(t, ts, "GET", "/api/jobs?suggested_discard=1", "")
	if len(q["jobs"].([]any)) != 2 {
		t.Fatalf("fila: %v", q)
	}
	if code, j := do(t, ts, "POST", "/api/jobs/"+id+"/discard/confirm", ""); code != 200 || j["status"] != "descartada" {
		t.Errorf("confirmar: %d %v", code, j)
	}
	if code, j := do(t, ts, "POST", "/api/jobs/"+b.Job.ID+"/discard/reject", ""); code != 200 || j["status"] != "para_revisar" {
		t.Errorf("recusar: %d %v", code, j)
	}
	_, q = do(t, ts, "GET", "/api/jobs?suggested_discard=1", "")
	if len(q["jobs"].([]any)) != 0 {
		t.Error("fila deveria esvaziar")
	}

	// aprovar, descartar com motivo, restaurar
	if code, j := do(t, ts, "POST", "/api/jobs/"+b.Job.ID+"/approve", ""); code != 200 || j["status"] != "aprovada" {
		t.Errorf("aprovar: %d %v", code, j)
	}
	if code, j := do(t, ts, "POST", "/api/jobs/"+b.Job.ID+"/discard", `{"reason":"não gostei"}`); code != 200 || j["discard_reason"] != "não gostei" {
		t.Errorf("descartar: %d %v", code, j)
	}
	if code, _ := do(t, ts, "POST", "/api/jobs/"+b.Job.ID+"/approve", ""); code != 422 {
		t.Errorf("transição inválida: %d", code)
	}
	if code, _ := do(t, ts, "POST", "/api/jobs/"+b.Job.ID+"/restore", ""); code != 200 {
		t.Errorf("restaurar: %d", code)
	}

	// apagar: some de vez; vaga com candidatura não
	if code, _ := do(t, ts, "DELETE", "/api/jobs/"+b.Job.ID, ""); code != 204 {
		t.Errorf("apagar: %d", code)
	}
	if code, _ := do(t, ts, "GET", "/api/jobs/"+b.Job.ID, ""); code != 404 {
		t.Errorf("depois de apagar: %d", code)
	}
	r.CreateApplication(t.Context(), store.ApplicationInput{JobID: id, CVData: json.RawMessage(`{"name":"A","email":"a@b.co","experience":[{"role":"x"}]}`), TemplateVersion: "v1", CompilerVersion: "c"})
	if code, out := do(t, ts, "DELETE", "/api/jobs/"+id, ""); code != 422 || !strings.Contains(out["error"].(string), "candidatura") {
		t.Errorf("apagar com candidatura: %d %v", code, out)
	}
	// outro dono não alcança
	if code, _ := do(t, ts, "DELETE", "/api/jobs/nao-existe", ""); code != 404 {
		t.Errorf("inexistente: %d", code)
	}
}

func TestAcompanhamentoDeCandidaturas(t *testing.T) {
	ts, st := srv(t, "dono")
	r := st.ForOwner("dono")
	cvj := json.RawMessage(`{"name":"A","email":"a@b.co","experience":[{"role":"x"}]}`)
	res, err := r.CreateApplication(t.Context(), store.ApplicationInput{JobURL: "https://careers.exemplo.com/v/1", JobTitle: "Dev", CVData: cvj, TemplateVersion: "v1", CompilerVersion: "c"})
	if err != nil {
		t.Fatal(err)
	}
	id := res.Application.ID
	_, list := do(t, ts, "GET", "/api/applications?status=pendente", "")
	apps := list["applications"].([]any)
	if len(apps) != 1 || apps[0].(map[string]any)["cv_data"] != nil {
		t.Errorf("lista (sem dados do CV): %v", list)
	}
	if code, _ := do(t, ts, "POST", "/api/applications/"+id+"/status", `{"status":"entrevista"}`); code != 422 {
		t.Errorf("pendente -> entrevista: %d", code)
	}
	approve(t, st, "dono", id)
	for _, s := range []string{"enviada", "reprovada"} {
		if code, out := do(t, ts, "POST", "/api/applications/"+id+"/status", `{"status":"`+s+`","note":"resposta da empresa"}`); code != 200 || out["status"] != s {
			t.Fatalf("-> %s: %d %v", s, code, out)
		}
	}
	_, det := do(t, ts, "GET", "/api/applications/"+id, "")
	evs := det["events"].([]any)
	last := evs[len(evs)-1].(map[string]any)
	app := det["application"].(map[string]any)
	if len(evs) != 3 || last["to"] != "reprovada" || last["at"] == "" || last["note"] != "resposta da empresa" || app["cv_hash"] == "" || app["cv_data"] == nil {
		t.Errorf("detalhe: %v", det)
	}
	if code, out := do(t, ts, "GET", "/api/cv-template?version=v1", ""); code != 200 || !strings.Contains(out["source"].(string), "data.json") || out["compiler"] == "" {
		t.Errorf("template: %d", code)
	}
	if code, _ := do(t, ts, "GET", "/api/cv-template?version=v99", ""); code != 404 {
		t.Errorf("versão desconhecida: %d", code)
	}
	if code, _ := do(t, ts, "GET", "/api/applications/nao-existe", ""); code != 404 {
		t.Errorf("inexistente: %d", code)
	}
}

func upload(t *testing.T, ts *httptest.Server, path, name, label string, content []byte) (int, map[string]any) {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, _ := mw.CreateFormFile("file", name)
	fw.Write(content)
	mw.WriteField("label", label)
	mw.Close()
	req, _ := http.NewRequest("POST", ts.URL+path, &buf)
	req.Header.Set("Authorization", "Bearer t")
	req.Header.Set("Content-Type", mw.FormDataContentType())
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var out map[string]any
	json.NewDecoder(resp.Body).Decode(&out)
	return resp.StatusCode, out
}

func TestAnexosELinks(t *testing.T) {
	ts, st := srv(t, "dono")
	r := st.ForOwner("dono")
	res, err := r.CreateApplication(t.Context(), store.ApplicationInput{JobURL: "https://careers.exemplo.com/v/1", JobTitle: "Dev",
		CVData: json.RawMessage(`{"name":"A","email":"a@b.co","experience":[{"role":"x"}]}`), TemplateVersion: "v1", CompilerVersion: "c"})
	if err != nil {
		t.Fatal(err)
	}
	j, _ := r.GetJob(t.Context(), res.Application.JobID)
	cid := j.Job.CompanyID
	// link da empresa, com descrição e origem
	code, l := do(t, ts, "POST", "/api/companies/"+cid+"/links", `{"label":"Glassdoor","url":"https://glassdoor.com/x"}`)
	if code != 201 || l["origin"] != "usuario" {
		t.Fatalf("link: %d %v", code, l)
	}
	if code, _ = do(t, ts, "POST", "/api/companies/"+cid+"/links", `{"label":"x","url":"não é url"}`); code != 422 {
		t.Errorf("url inválida: %d", code)
	}
	// arquivo da empresa: envio, listagem e download
	pdf := []byte("%PDF-1.7\nconteudo")
	code, f := upload(t, ts, "/api/companies/"+cid+"/files", "../../pesquisa.pdf", "Resumo da pesquisa", pdf)
	if code != 201 || f["filename"] != "pesquisa.pdf" || f["origin"] != "usuario" || f["label"] != "Resumo da pesquisa" {
		t.Fatalf("upload: %d %v", code, f)
	}
	_, c := do(t, ts, "GET", "/api/companies/"+cid, "")
	if fs, _ := c["files"].([]any); len(fs) != 1 || len(c["links"].([]any)) != 1 {
		t.Errorf("empresa: %v", c)
	}
	req, _ := http.NewRequest("GET", ts.URL+"/api/files/"+f["id"].(string), nil)
	req.Header.Set("Authorization", "Bearer t")
	resp, _ := http.DefaultClient.Do(req)
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 200 || !bytes.Equal(body, pdf) || resp.Header.Get("Content-Type") != "application/pdf" ||
		!strings.HasPrefix(resp.Header.Get("Content-Disposition"), "attachment") || resp.Header.Get("X-Content-Type-Options") != "nosniff" {
		t.Errorf("download: %d %v", resp.StatusCode, resp.Header)
	}
	// regras: tipo, conteúdo que não bate, vazio, tamanho
	if code, _ = upload(t, ts, "/api/companies/"+cid+"/files", "x.exe", "", []byte("MZ")); code != 415 {
		t.Errorf("tipo proibido: %d", code)
	}
	if code, _ = upload(t, ts, "/api/companies/"+cid+"/files", "fake.pdf", "", []byte("<html>")); code != 415 {
		t.Errorf("conteúdo não bate: %d", code)
	}
	if code, _ = upload(t, ts, "/api/companies/"+cid+"/files", "v.txt", "", nil); code != 422 {
		t.Errorf("vazio: %d", code)
	}
	if code, out := upload(t, ts, "/api/companies/"+cid+"/files", "g.txt", "", bytes.Repeat([]byte("a"), MaxFileSize+1)); code != 413 {
		t.Errorf("grande: %d %v", code, out)
	}
	if code, _ = upload(t, ts, "/api/companies/nao-existe/files", "a.txt", "", []byte("oi")); code != 404 {
		t.Errorf("empresa inexistente: %d", code)
	}
	// candidatura
	if code, _ = upload(t, ts, "/api/applications/"+res.Application.ID+"/files", "carta.txt", "", []byte("oi")); code != 201 {
		t.Errorf("anexo da candidatura: %d", code)
	}
	_, det := do(t, ts, "GET", "/api/applications/"+res.Application.ID, "")
	if fs, _ := det["files"].([]any); len(fs) != 1 {
		t.Errorf("detalhe sem arquivo: %v", det)
	}
	// isolamento: outro dono não enxerga o arquivo (R6)
	other := st.ForOwner("outro")
	if _, err := other.GetFile(t.Context(), f["id"].(string)); err == nil {
		t.Error("outro dono acessou o arquivo")
	}
	// remoção apaga também o arquivo do armazenamento
	if code, _ = do(t, ts, "DELETE", "/api/attachments/"+f["id"].(string), ""); code != 204 {
		t.Errorf("apagar: %d", code)
	}
	if code, _ = do(t, ts, "GET", "/api/files/"+f["id"].(string), ""); code != 404 {
		t.Errorf("depois de apagar: %d", code)
	}
}

func TestNotasDaVagaEEdicaoDoCurriculoPelaAPI(t *testing.T) {
	ts, st := srv(t, "dono")
	r := st.ForOwner("dono")
	cvj := json.RawMessage(`{"name":"A","email":"a@b.co","experience":[{"role":"x"}]}`)
	res, err := r.CreateApplication(t.Context(), store.ApplicationInput{JobURL: "https://careers.exemplo.com/v/9", JobTitle: "Dev", CVData: cvj, TemplateVersion: "v1", CompilerVersion: "c"})
	if err != nil {
		t.Fatal(err)
	}
	jobID, appID := res.Application.JobID, res.Application.ID

	// notas: exigem justificativa e vão de 0 a 10
	if code, _ := do(t, ts, "PUT", "/api/jobs/"+jobID+"/ratings/compatibilidade", `{"score":8,"note":""}`); code != 422 {
		t.Errorf("sem justificativa: %d", code)
	}
	if code, _ := do(t, ts, "PUT", "/api/jobs/"+jobID+"/ratings/compatibilidade", `{"score":11,"note":"x"}`); code != 422 {
		t.Errorf("fora da faixa: %d", code)
	}
	code, out := do(t, ts, "PUT", "/api/jobs/"+jobID+"/ratings/qualidade", `{"score":7,"note":"Glassdoor 3,9/5"}`)
	if code != 200 || out["quality_score"].(float64) != 7 || out["quality_origin"] != "usuario" {
		t.Errorf("gravar nota: %d %v", code, out)
	}
	if code, out = do(t, ts, "DELETE", "/api/jobs/"+jobID+"/ratings/qualidade", ""); code != 200 || out["quality_score"] != nil {
		t.Errorf("apagar nota: %d %v", code, out)
	}
	if code, out = do(t, ts, "PUT", "/api/jobs/"+jobID+"/my-rating", `{"score":9}`); code != 200 || out["my_score"].(float64) != 9 {
		t.Errorf("minha nota: %d %v", code, out)
	}
	if code, out = do(t, ts, "DELETE", "/api/jobs/"+jobID+"/my-rating", ""); code != 200 || out["my_score"] != nil {
		t.Errorf("apagar minha nota: %d %v", code, out)
	}

	// currículo: troca enquanto pendente, congela depois do envio
	newCV := `{"curriculo":{"name":"A","email":"a@b.co","summary":"Resumo novo","experience":[{"role":"x"}]}}`
	if code, out = do(t, ts, "PATCH", "/api/applications/"+appID, newCV); code != 200 {
		t.Fatalf("editar currículo: %d %v", code, out)
	}
	if code, out = do(t, ts, "PATCH", "/api/applications/"+appID, `{"curriculo":{"name":"A"}}`); code != 422 {
		t.Errorf("currículo inválido: %d %v", code, out)
	}
	if code, _ = do(t, ts, "POST", "/api/applications/"+appID+"/status", `{"status":"enviada"}`); code != 409 {
		t.Errorf("enviar sem revisão: %d", code)
	}
	approve(t, st, "dono", appID)
	if code, _ = do(t, ts, "POST", "/api/applications/"+appID+"/status", `{"status":"enviada"}`); code != 200 {
		t.Fatalf("enviar: %d", code)
	}
	if code, out = do(t, ts, "PATCH", "/api/applications/"+appID, newCV); code != 409 && code != 422 {
		t.Errorf("enviada deveria recusar: %d %v", code, out)
	}
}

// approve registra uma revisão sem pendências da versão atual (BR-029).
func approve(t *testing.T, st *store.Store, owner, id string) {
	t.Helper()
	r := st.ForOwner(owner)
	d, err := r.GetApplication(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	var in store.AgentReview
	json.Unmarshal([]byte(`{"language":{"ok":true,"detail":"pt"},"keywords":{"present":["Go"]},"knockout":{"detail":"ok"},"faithful":{"detail":"ok"}}`), &in)
	ver := d.Application.Review.CVVersion
	if _, err = r.SaveAgentReview(context.Background(), id, ver, "revisor", in); err != nil {
		t.Fatal(err)
	}
	var text strings.Builder // repetido: o JSON gravado não segue a ordem do PDF
	for range 5 {
		writeStrings(&text, d.Application.CVData)
	}
	if _, err = r.SaveFileReview(context.Background(), id, ver, store.FileReview{Extracted: text.String(), Pages: 1}); err != nil {
		t.Fatal(err)
	}
}

// writeStrings escreve os valores de texto do JSON na ordem do arquivo.
func writeStrings(b *strings.Builder, data []byte) {
	dec := json.NewDecoder(bytes.NewReader(data))
	for tok, err := dec.Token(); err == nil; tok, err = dec.Token() {
		if s, ok := tok.(string); ok {
			b.WriteString(s + "\n")
		}
	}
}

// #193: a tela recebe só as aprovadas sem currículo do próprio dono.
func TestAprovadasSemCurriculoNaAPI(t *testing.T) {
	ts, st := srv(t, "alice")
	code, b := do(t, ts, "GET", "/api/applications/waiting-resume", "")
	if items, ok := b["items"].([]any); code != 200 || !ok || len(items) != 0 {
		t.Fatalf("vazio: %d %v", code, b)
	}
	var id string
	for _, owner := range []string{"alice", "bob"} {
		r := st.ForOwner(owner)
		res, err := r.CreateJob(context.Background(), store.JobInput{Title: "Dev " + owner, URL: "https://example.com/vaga/" + owner, CompanyName: "Empresa Aurora"})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := r.TransitionJob(context.Background(), res.Job.ID, store.JobApproved, store.ActorUser, ""); err != nil {
			t.Fatal(err)
		}
		if owner == "alice" {
			id = res.Job.ID
		}
	}
	code, b = do(t, ts, "GET", "/api/applications/waiting-resume", "")
	items, _ := b["items"].([]any)
	if code != 200 || len(items) != 1 {
		t.Fatalf("lista: %d %v", code, b)
	}
	it := items[0].(map[string]any)
	if p, ok := it["progress"]; len(it) != 5 || !ok || p != nil || it["job_id"] != id || it["title"] != "Dev alice" || it["company_name"] != "Empresa Aurora" || it["approved_at"] == "" {
		t.Errorf("item: %v", it)
	}

	// #194: a tela recebe o andamento, inclusive o do anúncio fora do ar
	if _, err := st.ForOwner("alice").SetResumeProgress(context.Background(), id, store.ProgressGone, ""); err != nil {
		t.Fatal(err)
	}
	_, b = do(t, ts, "GET", "/api/applications/waiting-resume", "")
	items, _ = b["items"].([]any)
	if len(items) != 1 {
		t.Fatalf("fora do ar sumiu da tela: %v", b)
	}
	p, _ := items[0].(map[string]any)["progress"].(map[string]any)
	if len(p) != 3 || p["state"] != "anuncio_fora_do_ar" || p["reason"] != "" || p["started_at"] == "" {
		t.Errorf("progress: %v", p)
	}
}

// BR-044: o aceite de tudo o que falta só vale para o que o usuário viu.
func TestSeguirSemTudoOQueFalta(t *testing.T) {
	ts, st := srv(t, "dono")
	r := st.ForOwner("dono")
	k8s := `{"criterion":"palavras_chave","term":"Kubernetes","detail":"nunca usou"}`
	msg := `{"criterion":"exigencias","term":"mensageria","detail":"sem experiência"}`
	seen := "[" + k8s + "," + msg + "]"
	// setup: candidatura da Oficina Exemplo com os dois itens e o PDF conferido
	setup := func(t *testing.T, n int) (id string, review func(extraGap string)) {
		t.Helper()
		id = novaCandidatura(t, r, n)
		d, err := r.GetApplication(t.Context(), id)
		if err != nil {
			t.Fatal(err)
		}
		ver := d.Application.Review.CVVersion
		review = func(extra string) {
			t.Helper()
			var in store.AgentReview
			if err := json.Unmarshal([]byte(`{"language":{"ok":true,"detail":"pt"},"keywords":{"present":["Go"],"gaps":[{"term":"Kubernetes","detail":"nunca usou"}`+extra+`]},"knockout":{"detail":"ok","gaps":[{"term":"mensageria","detail":"sem experiência"}]},"faithful":{"detail":"ok"}}`), &in); err != nil {
				t.Fatal(err)
			}
			if _, err := r.SaveAgentReview(t.Context(), id, ver, "revisor", in); err != nil {
				t.Fatal(err)
			}
		}
		review("")
		if _, err := r.SaveFileReview(t.Context(), id, ver, store.FileReview{Pages: 1, Extracted: strings.Repeat("Ana Silva\nana@example.com\nExperiência Profissional\nAnalista\n", 5)}); err != nil {
			t.Fatal(err)
		}
		return
	}
	all := func(t *testing.T, id string, accepted bool, seen string) (int, map[string]any) {
		t.Helper()
		return do(t, ts, "PUT", "/api/applications/"+id+"/review/gaps/all", fmt.Sprintf(`{"accepted":%v,"seen":%s}`, accepted, seen))
	}
	send := func(t *testing.T, id string) int {
		t.Helper()
		code, _ := do(t, ts, "POST", "/api/applications/"+id+"/status", `{"status":"enviada"}`)
		return code
	}

	t.Run("BR-044/E1 aceita os 2 itens vistos e a candidatura pode ser enviada", func(t *testing.T) {
		id, _ := setup(t, 1)
		code, out := all(t, id, true, seen)
		if code != 200 || out["state"] != store.ReviewReady || out["gaps"] != float64(0) {
			t.Fatalf("aceitar: %d %v", code, out)
		}
		if code := send(t, id); code != 200 {
			t.Errorf("enviar: %d", code)
		}
		if code, _ := all(t, id, false, seen); code != 409 {
			t.Errorf("desfazer depois de enviada: %d", code)
		}
	})
	t.Run("BR-044/E2 item novo: nada é aceito e vem a lista atual com os 3", func(t *testing.T) {
		id, review := setup(t, 2)
		review(`,{"term":"Rust","detail":"nunca usou"}`)
		code, out := all(t, id, true, seen)
		if code != 409 || out["error"] == nil {
			t.Fatalf("esperava 409: %d %v", code, out)
		}
		cur, _ := out["review"].(map[string]any)
		if cur["gaps"] != float64(3) || !strings.Contains(toJSON(cur), `"Rust"`) {
			t.Errorf("revisão atual: %v", cur)
		}
		if d, _ := r.GetApplication(t.Context(), id); d.Application.Review.Gaps != 3 {
			t.Errorf("algo foi aceito: %+v", d.Application.Review)
		}
	})
	t.Run("BR-044/E3 desfazer devolve os 2 itens à espera de decisão", func(t *testing.T) {
		id, _ := setup(t, 3)
		if code, out := all(t, id, true, seen); code != 200 {
			t.Fatalf("aceitar: %d %v", code, out)
		}
		code, out := all(t, id, false, seen)
		if code != 200 || out["state"] != store.ReviewGaps || out["gaps"] != float64(2) {
			t.Fatalf("desfazer: %d %v", code, out)
		}
		if code := send(t, id); code != 409 {
			t.Errorf("enviou sem decidir: %d", code)
		}
	})
	t.Run("corpo inválido e candidatura de outro dono", func(t *testing.T) {
		id, _ := setup(t, 4)
		if code, _ := do(t, ts, "PUT", "/api/applications/"+id+"/review/gaps/all", `não é json`); code != 400 {
			t.Errorf("json ruim: %d", code)
		}
		other := novaCandidatura(t, st.ForOwner("outro"), 5)
		if code, out := all(t, other, true, "[]"); code != 404 || out["review"] != nil {
			t.Errorf("alheia: %d %v", code, out)
		}
	})
}

// Encerradas pede só as desistências: o filtro vale antes do corte de 100 vagas, e por dono.
func TestDesistenciaAntigaContinuaNaLista(t *testing.T) {
	ts, st := srv(t, "dono-1")
	r := st.ForOwner("dono-1")
	discard := func(repo *store.Repo, n int, reason string) string {
		j, err := repo.CreateJob(t.Context(), store.JobInput{URL: fmt.Sprintf("https://vagas.example.com/%d", n), Title: fmt.Sprintf("Dev %d", n), CompanyName: "Empresa Aurora"})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := repo.TransitionJob(t.Context(), j.Job.ID, store.JobDiscarded, store.ActorUser, reason); err != nil {
			t.Fatal(err)
		}
		return j.Job.ID
	}
	old := discard(r, 0, "Desisti desta vaga")
	discard(st.ForOwner("dono-2"), 1000, "Desisti desta vaga")
	for i := range 101 {
		discard(r, i+1, "Salário")
	}

	t.Run("tela-candidaturas/T4 a desistência antiga continua em Encerradas", func(t *testing.T) {
		code, b := do(t, ts, "GET", "/api/jobs?status=descartada&discard_reason=Desisti+desta+vaga", "")
		jobs, _ := b["jobs"].([]any)
		if code != 200 || len(jobs) != 1 || jobs[0].(map[string]any)["id"] != old {
			t.Errorf("%d: %d vagas, quero só a antiga do dono", code, len(jobs))
		}
	})
}
