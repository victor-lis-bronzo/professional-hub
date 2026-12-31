package mcpserver

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// O agente vê o PDF e o hub confere o arquivo, sem o usuário abrir a tela.
func TestAgenteVeOPDF(t *testing.T) {
	for _, bin := range []string{"typst", "pdftotext", "pdftoppm"} {
		if _, err := exec.LookPath(bin); err != nil {
			t.Skipf("%s não instalado", bin)
		}
	}
	e := setup(t)
	out := e.mustCall(t, "registrar_candidatura", e.comOrigens(t, map[string]any{"job_url": "https://careers.example.com/vaga/9",
		"job_title": "Dev", "curriculo": curriculo()}))
	id := str(out["application"].(map[string]any), "id")

	res, err := e.session.CallTool(ctx, &mcp.CallToolParams{Name: "ver_pdf_curriculo", Arguments: map[string]any{"id": id}})
	if err != nil || res.IsError {
		t.Fatalf("%v %+v", err, res)
	}
	var images int
	for _, c := range res.Content {
		if img, ok := c.(*mcp.ImageContent); ok && img.MIMEType == "image/png" && len(img.Data) > 0 {
			images++
		}
	}
	if tc, ok := res.Content[0].(*mcp.TextContent); !ok || images != 1 || !strings.Contains(tc.Text, `"pages":1`) {
		t.Errorf("conteúdo: %d imagens, primeiro item %T", images, res.Content[0])
	}
	review := e.mustCall(t, "consultar_candidatura", map[string]any{"id": id})["application"].(map[string]any)["ats_review"].(map[string]any)
	if review["has_file"] != true || review["fixes"] != float64(0) {
		t.Errorf("critérios do arquivo não gravados: %v", review)
	}

	if score, _ := review["score"].(map[string]any); score["max"] != float64(75) {
		t.Errorf("nota sem a revisão do agente: %v", review["score"])
	}

	if _, msg := e.call(t, "ver_pdf_curriculo", map[string]any{"id": "outra"}); !strings.Contains(msg, "não encontrad") {
		t.Errorf("candidatura desconhecida: %q", msg)
	}
}
