package api

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/victor-lis-bronzo/professional-hub/internal/store"
)

func novaCandidatura(t *testing.T, r *store.Repo, n int) string {
	t.Helper()
	res, err := r.CreateApplication(t.Context(), store.ApplicationInput{JobURL: fmt.Sprintf("https://careers.example.com/v/%d", n), JobTitle: "Dev",
		CVData: json.RawMessage(`{"name":"Ana Silva","email":"ana@example.com","experience":[{"role":"Analista"}]}`), TemplateVersion: "v2", CompilerVersion: "c"})
	if err != nil {
		t.Fatal(err)
	}
	return res.Application.ID
}

func TestExemplosDeAcompanhamento(t *testing.T) {
	ts, st := srv(t, "dono")
	r := st.ForOwner("dono")
	move := func(t *testing.T, id, to string) {
		t.Helper()
		if code, out := do(t, ts, "POST", "/api/applications/"+id+"/status", `{"status":"`+to+`","note":"x"}`); code != 200 {
			t.Fatalf("-> %s: %d %v", to, code, out)
		}
	}
	paths := [][]string{{}, {"enviada"}, {"enviada", "entrevista"}, {"enviada", "entrevista", "oferta"}, {"enviada", "reprovada"}}
	ids := map[string][]string{}
	for i, p := range paths {
		id := novaCandidatura(t, r, i)
		ids[id] = append([]string{"pendente"}, p...)
		if len(p) > 0 {
			approve(t, st, "dono", id)
		}
		for _, to := range p {
			move(t, id, to)
		}
	}
	history := func(t *testing.T, id string) (tos []string) {
		t.Helper()
		_, det := do(t, ts, "GET", "/api/applications/"+id, "")
		for _, x := range det["events"].([]any) {
			ev := x.(map[string]any)
			if ev["at"] == "" {
				t.Errorf("mudança sem data: %v", ev)
			}
			tos = append(tos, ev["to"].(string))
		}
		return
	}
	t.Run("REQ-002/C1: cada candidatura mostra a situação e as datas das mudanças", func(t *testing.T) {
		_, out := do(t, ts, "GET", "/api/applications", "")
		apps := out["applications"].([]any)
		if len(apps) != 5 {
			t.Fatalf("%d candidaturas", len(apps))
		}
		for _, x := range apps {
			a := x.(map[string]any)
			want := ids[a["id"].(string)]
			if a["status"] != want[len(want)-1] {
				t.Errorf("situação %v, quer %v", a["status"], want)
			}
			if got := history(t, a["id"].(string)); strings.Join(got, ",") != strings.Join(want, ",") {
				t.Errorf("histórico %v, quer %v", got, want)
			}
		}
	})
	t.Run("REQ-002/C2: resposta negativa muda para reprovada, com a data", func(t *testing.T) {
		id := novaCandidatura(t, r, 9)
		approve(t, st, "dono", id)
		move(t, id, "enviada")
		move(t, id, "reprovada")
		if got := history(t, id); got[len(got)-1] != "reprovada" {
			t.Errorf("%v", got)
		}
	})
	t.Run("REQ-009: envio só com revisão", func(t *testing.T) {
		id := novaCandidatura(t, r, 10)
		d, _ := r.GetApplication(t.Context(), id)
		ver := d.Application.Review.CVVersion
		review := func(keywords string) {
			var in store.AgentReview
			json.Unmarshal([]byte(`{"language":{"ok":true,"detail":"pt"},"keywords":`+keywords+`,"knockout":{"detail":"ok"},"faithful":{"detail":"ok"}}`), &in)
			if _, err := r.SaveAgentReview(t.Context(), id, ver, "revisor", in); err != nil {
				t.Fatal(err)
			}
		}
		t.Run("REQ-009/C1: vê o que falta e não consegue marcar como enviada", func(t *testing.T) {
			review(`{"present":["Go"],"missing":[{"term":"Docker","detail":"o perfil comprova"}]}`)
			_, det := do(t, ts, "GET", "/api/applications/"+id, "")
			if !strings.Contains(toJSON(det), "Docker") {
				t.Errorf("não mostra o que falta: %v", det)
			}
			if code, _ := do(t, ts, "POST", "/api/applications/"+id+"/status", `{"status":"enviada"}`); code != 409 {
				t.Errorf("marcou como enviada: %d", code)
			}
		})
		t.Run("REQ-009/C2: com cada lacuna aceita, fica apta", func(t *testing.T) {
			if _, err := r.SaveFileReview(t.Context(), id, ver, store.FileReview{Pages: 1, Extracted: strings.Repeat("Ana Silva\nana@example.com\nExperiência Profissional\nAnalista\n", 5)}); err != nil {
				t.Fatal(err)
			}
			review(`{"present":["Go"],"gaps":[{"term":"Kubernetes","detail":"nunca usou"},{"term":"Rust","detail":"nunca usou"}]}`)
			state := ""
			for _, term := range []string{"Kubernetes", "Rust"} {
				if state == store.ReviewReady {
					t.Error("ficou apta com lacuna aberta")
				}
				_, out := do(t, ts, "PUT", "/api/applications/"+id+"/review/gaps", `{"criterion":"`+store.CritKeywords+`","term":"`+term+`","accepted":true,"detail":"nunca usou"}`)
				state, _ = out["state"].(string)
			}
			if state != store.ReviewReady {
				t.Errorf("situação %q", state)
			}
			move(t, id, "enviada")
		})
	})
	t.Run("BR-032/E2: enviada antes, abre no visual atual da versão dela, com os mesmos textos", func(t *testing.T) {
		id := novaCandidatura(t, r, 11)
		get := func() map[string]any {
			_, det := do(t, ts, "GET", "/api/applications/"+id, "")
			return det["application"].(map[string]any)
		}
		before := toJSON(get()["cv_data"])
		approve(t, st, "dono", id)
		move(t, id, "enviada")
		app := get()
		if toJSON(app["cv_data"]) != before {
			t.Errorf("textos mudaram: %v", app["cv_data"])
		}
		if _, ok := app["cv_source"]; ok { // o desenho não é copiado para a candidatura
			t.Error("a candidatura guarda uma cópia do visual")
		}
		if code, out := do(t, ts, "GET", "/api/cv-template?version="+app["cv_template_version"].(string), ""); code != 200 || out["source"] == "" {
			t.Errorf("o modelo dela não abre mais: %d", code)
		}
	})
}

func TestExemplosDeAcesso(t *testing.T) {
	e := authSetup(t)
	ses := e.login(t)
	t.Run("BR-020/E2: o usuário apaga depois de confirmar de forma reforçada", func(t *testing.T) {
		j, err := e.st.ForOwner("dono").CreateJob(t.Context(), store.JobInput{URL: "https://careers.example.com/1", Title: "Dev", CompanyName: "Empresa Exemplo"})
		if err != nil {
			t.Fatal(err)
		}
		if code, out := e.req(t, ses, "DELETE", "/api/jobs/"+j.Job.ID, ""); code >= 300 {
			t.Fatalf("%d %v", code, out)
		}
		if code, _ := e.req(t, ses, "GET", "/api/jobs/"+j.Job.ID, ""); code != 404 {
			t.Errorf("ainda aparece: %d", code)
		}
	})
	t.Run("BR-021/E1: agente autorizado consulta as vagas", func(t *testing.T) {
		_, out := e.req(t, ses, "POST", "/api/tokens", `{"name":"Claude","scopes":["vagas:ler"],"days":1}`)
		tok, _ := out["secret"].(string)
		if denied, err := e.mcpCall(t, tok, "consultar_vagas", nil); denied || err != nil {
			t.Errorf("%v %v", denied, err)
		}
	})
	t.Run("BR-021/E2: sem autorização, o acesso é negado", func(t *testing.T) {
		for _, tok := range []string{"", "inventado"} {
			if code, _ := e.req(t, tok, "GET", "/api/jobs", ""); code != 401 {
				t.Errorf("API com %q: %d", tok, code)
			}
			if _, err := e.mcpCall(t, tok, "consultar_vagas", nil); err == nil {
				t.Errorf("MCP aceitou %q", tok)
			}
		}
	})
}

func TestContencaoDeDano(t *testing.T) {
	e := authSetup(t)
	ses := e.login(t)
	_, out := e.req(t, ses, "POST", "/api/tokens", `{"name":"Claude","scopes":["vagas:ler"],"days":1}`)
	tok, _ := out["secret"].(string)
	t.Run("contencao-de-dano/T1: credencial de leitura não escreve", func(t *testing.T) {
		if denied, err := e.mcpCall(t, tok, "registrar_vaga", map[string]any{"title": "Dev", "url": "https://careers.example.com/1"}); err != nil || !denied {
			t.Errorf("denied=%v err=%v", denied, err)
		}
	})
	t.Run("integracoes-e-mcp/T1: sem credencial válida, a chamada é recusada sem dados", func(t *testing.T) {
		code, out := e.req(t, "inventado", "POST", "/mcp", `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`)
		if code != 401 || out["result"] != nil {
			t.Errorf("%d %v", code, out)
		}
	})
	t.Run("contencao-de-dano/T2: o interruptor derruba a credencial na hora", func(t *testing.T) {
		if denied, err := e.mcpCall(t, tok, "consultar_vagas", nil); denied || err != nil {
			t.Fatalf("antes: %v %v", denied, err)
		}
		e.req(t, ses, "POST", "/api/tokens/revoke-all", "")
		if _, err := e.mcpCall(t, tok, "consultar_vagas", nil); err == nil {
			t.Error("a credencial continua valendo")
		}
	})
	t.Run("contencao-de-dano/T3: apagar sem confirmação recente é recusado", func(t *testing.T) {
		e.st.SetClock(func() time.Time { return time.Now().Add(-11 * time.Minute) })
		old := e.login(t)
		e.st.SetClock(time.Now)
		j, err := e.st.ForOwner("dono").CreateJob(context.Background(), store.JobInput{URL: "https://careers.example.com/2", Title: "Dev", CompanyName: "Empresa Exemplo"})
		if err != nil {
			t.Fatal(err)
		}
		if code, _ := e.req(t, old, "DELETE", "/api/jobs/"+j.Job.ID, ""); code != 403 {
			t.Errorf("%d", code)
		}
	})
}
