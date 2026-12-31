package db

import (
	"strings"
	"testing"
)

// A migração 0032 marca como liberadas só as vagas que o usuário liberou da lista para
// reavaliar; em banco vazio não há o que marcar.
func TestMigracaoDaVagaLiberada(t *testing.T) {
	job := func(id, origin, note string) string {
		return `INSERT INTO jobs (id, owner_id, company_id, title, title_key, url, url_key, origin, status, hours_score, hours_note, hours_origin, created_at, updated_at)
			VALUES ('` + id + `','u','e1','Dev','dev','https://example.com/` + id + `','example.com/` + id + `','` + origin + `','para_revisar',3,'` + note + `','usuario','t','t');`
	}
	// o motivo da recusa fica guardado na vaga barrada, e a liberação não o regrava
	found := func(id, state, reason string) string {
		return `INSERT INTO found_jobs (id, owner_id, company_id, title, url, url_key, state, reason, compat_score, job_id, created_at, updated_at)
			VALUES ('f` + id + `','u','e1','Dev','https://example.com/` + id + `','example.com/` + id + `','` + state + `','` + reason + `',8,'` + id + `','t','t');`
	}
	benefits := func(id, note string) string {
		return `UPDATE jobs SET benefits_score = 2, benefits_note = '` + note + `', benefits_origin = 'usuario' WHERE id = '` + id + `';`
	}
	born := func(id, actor string) string {
		return `INSERT INTO status_events (id, owner_id, entity_type, entity_id, kind, from_status, to_status, actor, note, created_at)
			VALUES ('s` + id + `','u','vaga','` + id + `','situacao','','para_revisar','` + actor + `','','t');`
	}
	for name, path := range map[string]string{
		"com dados": oldCopy(t, "0032",
			`INSERT INTO companies (id, owner_id, name, name_key, created_at, updated_at) VALUES ('e1','u','`+segredo+`','aurora','t','t');`+
				job("liberada", "agente", "conheço o time")+found("liberada", "virou_vaga", "horário 3, mínimo 7")+born("liberada", "usuario")+
				// liberada por horário; os benefícios 2 vieram depois, da mão do usuário
				job("depois", "agente", "conheço o time")+found("depois", "virou_vaga", "horário 3, mínimo 7")+born("depois", "usuario")+benefits("depois", "cortaram o plano")+
				// os dois barravam e foram liberados com o mesmo motivo
				job("dois", "agente", "vale a pena")+found("dois", "virou_vaga", "horário 3, mínimo 7; benefícios 2, mínimo 6")+born("dois", "usuario")+benefits("dois", "vale a pena")+
				// dois motivos diferentes: não dá para saber qual é o da liberação
				job("incerta", "agente", "um motivo")+found("incerta", "virou_vaga", "horário 3, mínimo 7; benefícios 2, mínimo 6")+born("incerta", "usuario")+benefits("incerta", "outro motivo")+
				job("comum", "agente", "só uma correção")+born("comum", "agente")),
		"vazio": oldCopy(t, "0001", `SELECT 1`),
	} {
		var out strings.Builder
		if err := Check(path, &out); err != nil || !strings.Contains(out.String(), "migração 0032_vaga_liberada: ok") {
			t.Fatalf("%s: %v\n%s", name, err, out.String())
		}
		d, err := connect(path)
		if err != nil {
			t.Fatal(err)
		}
		var marked string
		if err := d.QueryRow(`SELECT COALESCE(GROUP_CONCAT(id || ':' || release_reason || ':' || TRIM(released_points), ';' ORDER BY id), '') FROM jobs WHERE release_reason <> '' OR released_points <> ''`).Scan(&marked); err != nil {
			t.Fatal(err)
		}
		d.Close()
		if want := map[string]string{"com dados": "depois:conheço o time:horario;dois:vale a pena:horario beneficios;liberada:conheço o time:horario", "vazio": ""}[name]; marked != want {
			t.Errorf("%s: marcadas = %q", name, marked)
		}
	}
}
