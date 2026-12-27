package auditlog

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestExemplosDeProtecaoDosDados(t *testing.T) {
	ts, st, _ := setup(t)
	ctx := context.Background()
	t.Run("REQ-007/C1: sem autorização, o acesso é negado", func(t *testing.T) {
		resp, err := http.Get(ts.URL + "/api/applications")
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusUnauthorized {
			t.Errorf("status %d", resp.StatusCode)
		}
	})
	t.Run("REQ-007/C2: tentativa do agente de apagar é recusada e fica registrada", func(t *testing.T) {
		sess, err := mcp.NewClient(&mcp.Implementation{Name: "t", Version: "1"}, nil).Connect(ctx, &mcp.StreamableClientTransport{Endpoint: ts.URL + "/mcp",
			HTTPClient: &http.Client{Transport: bearer{}}, DisableStandaloneSSE: true}, nil)
		if err != nil {
			t.Fatal(err)
		}
		defer sess.Close()
		if res, err := sess.CallTool(ctx, &mcp.CallToolParams{Name: "apagar_criterio", Arguments: map[string]any{"id": "x"}}); err == nil && !res.IsError {
			t.Fatal("o agente conseguiu apagar")
		}
		es, err := st.ForOwner("dono").ListAudit(ctx, 50)
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range es {
			if strings.Contains(e.Action, "apagar_criterio") {
				return
			}
		}
		t.Errorf("a tentativa não foi registrada: %+v", es)
	})
}
