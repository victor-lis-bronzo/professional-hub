package api

import (
	"slices"
	"testing"
	"time"
)

func TestPreferenciasPelaAPI(t *testing.T) {
	ts, st := srv(t, "dono")
	tick := 0
	st.SetClock(func() time.Time { tick++; return time.Date(2026, 1, 1, 0, 0, tick, 0, time.UTC) })
	keys := func(m map[string]any) (out []string) {
		for k := range m {
			out = append(out, k)
		}
		slices.Sort(out)
		return
	}
	want := []string{"areas", "cities", "contracts", "levels", "modes", "saved", "updated_at", "updated_by"}

	code, p := do(t, ts, "GET", "/api/preferences", "")
	if code != 200 || !slices.Equal(keys(p), want) || p["saved"] != false || p["cities"] == nil {
		t.Fatalf("GET: %d %v", code, p)
	}
	body := `{"areas":["dados"],"levels":["junior"],"contracts":["clt"],"modes":["remoto"],"cities":[],"saved":false}`
	code, p = do(t, ts, "PUT", "/api/preferences", body)
	if code != 200 || !slices.Equal(keys(p), want) || p["saved"] != true || p["updated_by"] != "usuario" || p["updated_at"] == "" {
		t.Errorf("PUT: %d %v", code, p)
	}
	if code, out := do(t, ts, "PUT", "/api/preferences", `{"areas":["dados"]}`); code != 422 {
		t.Errorf("PUT sem grupo: %d %v", code, out)
	}
	if code, _ := do(t, ts, "PUT", "/api/preferences", `{`); code != 400 {
		t.Errorf("JSON ruim: %d", code)
	}
	code, p = do(t, ts, "POST", "/api/preferences/undo", "")
	if code != 200 || !slices.Equal(keys(p), want) || p["saved"] != false || len(p["areas"].([]any)) != 6 {
		t.Errorf("desfazer: %d %v", code, p)
	}
}
