package api

import (
	"sync/atomic"
	"testing"
	"time"

	"github.com/victor-lis-bronzo/professional-hub/internal/store"
)

func TestMinimosDesfazerEAbaAntigaPelaAPI(t *testing.T) {
	ts, st := srv(t, "dono")
	var tick atomic.Int64 // cada gravação em um instante diferente
	base := time.Now()
	st.SetClock(func() time.Time { return base.Add(time.Duration(tick.Add(1)) * time.Millisecond) })
	_, c := do(t, ts, "POST", "/api/criteria", `{"name":"Empresa boa","description":"x","role":"obrigatorio","minimums":{"hours":7,"benefits":6,"reputation":null},"activate":true}`)
	path := "/api/criteria/" + c["id"].(string)
	hours := func(c map[string]any) any { return c["minimums"].(map[string]any)["hours"] }
	if hours(c) != 7.0 || c["role"] != "obrigatorio" {
		t.Fatalf("criar: %v", c)
	}
	// aba antiga: o corpo não tem os campos novos
	code, old := do(t, ts, "PUT", path, `{"name":"Empresa boa","description":"y","params":{},"activate":false}`)
	if code != 200 || hours(old) != 7.0 || old["active"] != true {
		t.Errorf("aba antiga: %d %v", code, old)
	}
	if code, out := do(t, ts, "PUT", path, `{"name":"z","description":"z","seen":"`+c["updated_at"].(string)+`"}`); code != 422 {
		t.Errorf("versão velha: %d %v", code, out)
	}
	if code, out := do(t, ts, "PUT", path, `{"name":"z","description":"z","minimums":{"hours":11}}`); code != 422 {
		t.Errorf("mínimo 11: %d %v", code, out)
	}
	code, none := do(t, ts, "PUT", path, `{"name":"Empresa boa","description":"y","minimums":{"hours":null,"benefits":6,"reputation":null},"seen":"`+old["updated_at"].(string)+`"}`)
	if code != 200 || hours(none) != nil {
		t.Errorf("tirar o mínimo: %d %v", code, none)
	}
	_, h := do(t, ts, "GET", path+"/history", "")
	last := h["history"].([]any)[0].(map[string]any)
	if last["can_undo"] != true || last["actor"] != "usuario" {
		t.Errorf("histórico: %v", last)
	}
	undo := `{"change_id":"` + last["id"].(string) + `"}`
	if code, back := do(t, ts, "POST", path+"/undo", undo); code != 200 || hours(back) != 7.0 || back["active"] != true {
		t.Errorf("desfazer: %d %v", code, back)
	}
	if code, _ := do(t, ts, "POST", path+"/undo", undo); code != 422 {
		t.Errorf("desfazer duas vezes: %d", code)
	}

	// a vaga mostra o encaixe, e o usuário corrige uma nota e o tamanho
	res, err := st.ForOwner("dono").CreateJob(t.Context(), store.JobInput{Title: "Dev", URL: "https://vagas.example.com/1", CompanyName: "Ipê Software"})
	if err != nil {
		t.Fatal(err)
	}
	job := "/api/jobs/" + res.Job.ID
	if _, j := do(t, ts, "PUT", job+"/ratings/horario", `{"score":5,"note":"li na avaliação"}`); j["fit"].(map[string]any)["group"] != store.GroupBelow {
		t.Errorf("encaixe: %v", j)
	}
	if code, j := do(t, ts, "PATCH", job, `{"company_size":"outro"}`); code != 200 || j["job"].(map[string]any)["company_size"] != "outro" {
		t.Errorf("tamanho: %d %v", code, j)
	}
}
