package mcpserver

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/victor-lis-bronzo/professional-hub/internal/auth"
	"github.com/victor-lis-bronzo/professional-hub/internal/render"
	"github.com/victor-lis-bronzo/professional-hub/internal/store"
	cvtemplate "github.com/victor-lis-bronzo/professional-hub/templates/cv"
)

const pdfGuide = "A imagem é o PDF que o usuário baixa. Olhe: texto sobreposto ou encostado, linha cortada, título solto no fim da página, espaço sobrando. " +
	"Em text, confira a ordem de leitura, os títulos de seção e o contato. " +
	"ats_review.score é a nota de leitura, calculada pelo hub: mede o arquivo, não o candidato, e não bloqueia o envio. Diga ao usuário a nota, o que tirou pontos e o que você achou."

type pdfOut struct {
	ApplicationID   string        `json:"application_id"`
	CVVersion       string        `json:"cv_version"`
	TemplateVersion string        `json:"template_version"`
	Pages           int           `json:"pages"`
	Fit             int           `json:"fit"`
	Text            string        `json:"text"`
	Review          *store.Review `json:"ats_review,omitempty"`
	ComoAvaliar     string        `json:"como_avaliar"`
}

func addPDFTool(m *mcp.Server, s *Server) {
	mcp.AddTool(m, &mcp.Tool{Name: "ver_pdf_curriculo", Annotations: write("Ver o PDF do currículo"),
		Description: "Gera o PDF do currículo de uma candidatura e devolve a imagem das páginas, o texto extraído, o número de páginas e o passo de compactação (fit, 0 a 3). " +
			"Em candidatura pendente, confere texto, página e contato, calcula a nota de leitura por ATS (0 a 100) e grava em ats_review: o usuário não precisa abrir o hub para isso. Não muda o currículo."},
		func(ctx context.Context, _ *mcp.CallToolRequest, in candidaturaIDIn) (*mcp.CallToolResult, any, error) {
			owner, ok := auth.Owner(ctx)
			if !ok {
				return nil, nil, errors.New("não autenticado")
			}
			out, images, err := s.renderCV(ctx, s.store.ForOwner(owner), in.ID)
			if errors.Is(err, render.ErrUnavailable) || errors.Is(err, render.ErrBusy) {
				return nil, nil, err
			}
			if errors.Is(err, render.ErrFailed) {
				log.Printf("mcp: %v", err)
				return nil, nil, render.ErrFailed
			}
			if err != nil {
				return nil, nil, friendly(err)
			}
			b, err := json.Marshal(out)
			if err != nil {
				return nil, nil, friendly(err)
			}
			content := []mcp.Content{&mcp.TextContent{Text: string(b)}}
			for _, img := range images {
				content = append(content, &mcp.ImageContent{Data: img, MIMEType: "image/png"})
			}
			return &mcp.CallToolResult{Content: content}, out, nil
		})
}

func (s *Server) renderCV(ctx context.Context, r *store.Repo, id string) (out pdfOut, images [][]byte, err error) {
	d, err := r.GetApplication(ctx, id)
	if err != nil {
		return
	}
	a := d.Application
	source, ok := cvtemplate.Source(a.TemplateVersion)
	if !ok {
		return out, nil, fmt.Errorf("versão de template desconhecida: %s", a.TemplateVersion)
	}
	pdf, err := s.pdf.Render(ctx, source, a.CVData)
	if err != nil {
		return
	}
	out = pdfOut{ApplicationID: a.ID, CVVersion: store.CVVersion(a.CVData, a.TemplateVersion), TemplateVersion: a.TemplateVersion,
		Pages: pdf.Pages, Fit: pdf.Fit, Text: pdf.Text, ComoAvaliar: pdfGuide}
	if a.SentAt == "" {
		v, err := r.SaveFileReview(ctx, a.ID, out.CVVersion, store.FileReview{Extracted: pdf.Text, Pages: pdf.Pages, Fit: pdf.Fit})
		if err != nil {
			return out, nil, err
		}
		out.Review = &v
	}
	return out, pdf.Images, nil
}
