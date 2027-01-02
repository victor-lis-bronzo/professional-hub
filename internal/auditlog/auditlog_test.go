package auditlog

import (
	"bytes"
	"context"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/victor-lis-bronzo/professional-hub/internal/api"
	"github.com/victor-lis-bronzo/professional-hub/internal/db"
	"github.com/victor-lis-bronzo/professional-hub/internal/emailalerts"
	"github.com/victor-lis-bronzo/professional-hub/internal/httpserver"
	"github.com/victor-lis-bronzo/professional-hub/internal/mcpserver"
	"github.com/victor-lis-bronzo/professional-hub/internal/store"
)

type bearer struct{}

func (bearer) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.Header.Set("Authorization", "Bearer segredo-do-teste")
	return http.DefaultTransport.RoundTrip(r)
}

func setup(t *testing.T) (*httptest.Server, *store.Store, *Recorder) {
	t.Helper()
	d, _ := db.Open(":memory:")
	t.Cleanup(func() { d.Close() })
	st := store.New(d)
	aud := New(st)
	ts := httptest.NewServer(httpserver.New(httpserver.Options{
		APIToken: "segredo-do-teste", OwnerID: "dono", MCP: mcpserver.New("t", st, nil, nil, aud, nil), API: api.New(st, nil, nil, emailalerts.NewScript("https://hub.example.com")), Audit: aud,
		Static: fstest.MapFS{"index.html": {Data: []byte("x")}},
	}))
	t.Cleanup(ts.Close)
	return ts, st, aud
}

func TestAuditaMCPeMudancasSemSegredos(t *testing.T) {
	ts, st, _ := setup(t)
	ctx := context.Background()
	c := mcp.NewClient(&mcp.Implementation{Name: "t", Version: "1"}, nil)
	sess, err := c.Connect(ctx, &mcp.StreamableClientTransport{Endpoint: ts.URL + "/mcp",
		HTTPClient: &http.Client{Transport: bearer{}}, DisableStandaloneSSE: true}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer sess.Close()
	if _, err := sess.CallTool(ctx, &mcp.CallToolParams{Name: "registrar_vaga",
		Arguments: map[string]any{"hours_note": "sem dado", "benefits_note": "sem dado", "quality_note": "sem dado", "url": "https://x.exemplo.com/j/1", "title": "TÍTULO-CONFIDENCIAL", "description": "DESCRIÇÃO-CONFIDENCIAL"}}); err != nil {
		t.Fatal(err)
	}
	req, _ := http.NewRequest("POST", ts.URL+"/api/criteria", strings.NewReader(`{"name":"CRITÉRIO-CONFIDENCIAL","description":"d"}`))
	req.Header.Set("Authorization", "Bearer segredo-do-teste")
	resp, _ := http.DefaultClient.Do(req)
	resp.Body.Close()
	get, _ := http.NewRequest("GET", ts.URL+"/api/criteria", nil)
	get.Header.Set("Authorization", "Bearer segredo-do-teste")
	resp, _ = http.DefaultClient.Do(get)
	resp.Body.Close()

	es, err := st.ForOwner("dono").ListAudit(ctx, 50)
	if err != nil {
		t.Fatal(err)
	}
	var tool, change, reads int
	for _, e := range es {
		if e.Origin == "mcp" && e.Action == "registrar_vaga" && e.Outcome == "ok" {
			tool++
		}
		if e.Origin == "api" && e.Action == "POST /api/criteria" && e.Outcome == "ok" && e.Remote != "" {
			change++
		}
		if e.Action == "GET /api/criteria" {
			reads++
		}
		for _, bad := range []string{"CONFIDENCIAL", "segredo-do-teste", "exemplo.com"} {
			if strings.Contains(e.Action+e.Remote, bad) {
				t.Errorf("auditoria vazou %q: %+v", bad, e)
			}
		}
	}
	if tool != 1 || change != 1 || reads != 0 {
		t.Errorf("tool=%d mudança=%d leituras=%d; entradas: %+v", tool, change, reads, es)
	}
	if other, _ := st.ForOwner("outro").ListAudit(ctx, 50); len(other) != 0 {
		t.Errorf("outro dono vê a auditoria: %v", other)
	}
}

func TestFalhasDeLoginRepetidasDisparamAlerta(t *testing.T) {
	ts, st, _ := setup(t)
	var buf bytes.Buffer
	log.SetOutput(&buf)
	defer log.SetOutput(nil)
	for i := 0; i < AlertThreshold; i++ {
		req, _ := http.NewRequest("GET", ts.URL+"/api/criteria", nil)
		req.Header.Set("Authorization", "Bearer errado-"+string(rune('a'+i)))
		resp, _ := http.DefaultClient.Do(req)
		resp.Body.Close()
		if resp.StatusCode != 401 {
			t.Fatalf("status %d", resp.StatusCode)
		}
		if i < AlertThreshold-1 && strings.Contains(buf.String(), "ALERTA") {
			t.Fatalf("alerta cedo demais, na tentativa %d", i+1)
		}
	}
	if !strings.Contains(buf.String(), "ALERTA") {
		t.Errorf("sem alerta depois de %d falhas: %q", AlertThreshold, buf.String())
	}
	if strings.Contains(buf.String(), "errado-") {
		t.Error("o alerta vazou o token tentado")
	}
	if n, _ := st.AuditLoginFailure(context.Background(), "x", time.Now().Add(-time.Hour)); n != AlertThreshold+1 {
		t.Errorf("falhas contadas = %d", n)
	}
}

func TestRetencaoApagaSoOQueVenceu(t *testing.T) {
	_, st, _ := setup(t)
	ctx := context.Background()
	now := time.Now()
	st.SetClock(func() time.Time { return now.Add(-100 * 24 * time.Hour) })
	st.ForOwner("dono").Audit(ctx, "api", "POST /antigo", "ok", "")
	st.SetClock(func() time.Time { return now })
	st.ForOwner("dono").Audit(ctx, "api", "POST /novo", "ok", "")
	n, err := st.PurgeAudit(ctx, now.Add(-90*24*time.Hour))
	es, _ := st.ForOwner("dono").ListAudit(ctx, 10)
	if err != nil || n != 1 || len(es) != 1 || es[0].Action != "POST /novo" {
		t.Errorf("n=%d err=%v es=%+v", n, err, es)
	}
}

func TestEnxurradaSemCredencialNaoEncheAAuditoria(t *testing.T) {
	_, st, aud := setup(t)
	log.SetOutput(&bytes.Buffer{})
	defer log.SetOutput(nil)
	for i := 0; i < 500; i++ {
		r := httptest.NewRequest("GET", "/api/criteria", nil)
		r.RemoteAddr = "192.0.2.9:5000"
		aud.LoginFailed(r)
	}
	n, err := st.AuditLoginFailure(context.Background(), "x", time.Now().Add(-time.Hour))
	if err != nil || n != failuresPerAddress+1 {
		t.Errorf("registros = %d, err = %v", n, err)
	}
}
