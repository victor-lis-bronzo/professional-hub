package db

import "testing"

// A migração 0026 passa a observar as empresas que eram alvo, sem mudar as outras.
func TestMigracaoAlvoViraObservada(t *testing.T) {
	d := openBefore(t, "0026")
	type watch struct {
		target, watched int
		priority, by    string
	}
	before := map[string]watch{
		"alvo":            {1, 0, "normal", ""},
		"alvo-alta":       {1, 0, "alta", "agente"},
		"alvo-observada":  {1, 1, "alta", "agente"},
		"comum":           {0, 0, "normal", ""},
		"comum-observada": {0, 1, "normal", "agente"},
	}
	for id, w := range before {
		seedCompany(t, d, id, "u1", "Empresa "+id)
		if _, err := d.Exec(`UPDATE companies SET is_target = ?, watched = ?, watch_priority = ?, watch_changed_by = ? WHERE id = ?`,
			w.target, w.watched, w.priority, w.by, id); err != nil {
			t.Fatal(err)
		}
	}
	if err := Migrate(d); err != nil {
		t.Fatal(err)
	}
	want := before
	want["alvo"] = watch{1, 1, "normal", "usuario"}
	want["alvo-alta"] = watch{1, 1, "alta", "usuario"}
	for id, w := range want {
		var got watch
		if err := d.QueryRow(`SELECT is_target, watched, watch_priority, watch_changed_by FROM companies WHERE id = ?`, id).
			Scan(&got.target, &got.watched, &got.priority, &got.by); err != nil {
			t.Fatal(err)
		}
		if got != w {
			t.Errorf("%s = %+v, quero %+v", id, got, w)
		}
	}
}
