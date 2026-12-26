package store

import (
	"context"
	"fmt"
	"strings"
)

var profileLabels = map[string]string{
	ProfileConfirmed: "confirmado", ProfileMeasured: "medido", ProfileUnconfirmed: "falta confirmar",
	VisibilityPublic: "público", VisibilityResume: "só em currículo", VisibilityInternal: "interno",
}

// ExportProfile devolve o perfil inteiro em Markdown, com os itens internos.
func (r *Repo) ExportProfile(ctx context.Context) (string, error) {
	p, err := r.GetProfile(ctx)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "# Meu perfil profissional\n\nExportado do Professional Hub em %s. Inclui itens internos: não publique este arquivo.\n", r.s.now().UTC().Format("02/01/2006"))
	for _, c := range p.Categories {
		if c.Items == 0 {
			continue
		}
		fmt.Fprintf(&b, "\n## %s\n", c.Name)
		for _, i := range p.Items {
			if i.CategoryID != c.ID {
				continue
			}
			fmt.Fprintf(&b, "\n### %s\n\n", i.Title)
			if i.Body != "" {
				b.WriteString(i.Body + "\n\n")
			}
			if i.Proof != "" {
				b.WriteString("- Prova: " + strings.ReplaceAll(i.Proof, "\n", "\n  ") + "\n")
			}
			if i.Source != "" {
				b.WriteString("- Origem: " + i.Source + "\n")
			}
			fmt.Fprintf(&b, "- Situação: %s\n- Visibilidade: %s\n- Referência: %s\n", profileLabels[i.Status], profileLabels[i.Visibility], i.Ref)
		}
	}
	return b.String(), nil
}
