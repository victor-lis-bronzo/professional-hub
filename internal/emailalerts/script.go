package emailalerts

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/dop251/goja/parser"

	"github.com/victor-lis-bronzo/professional-hub/internal/store"
)

// Script monta o código e as permissões para um endereço do hub.
type Script struct{ hub string }

// NewScript recebe o endereço público do hub. Vazio (rodando local, sem login), o código é montado,
// mas não dá para instalar: Ready é falso.
func NewScript(hub string) Script { return Script{strings.TrimRight(hub, "/")} }

// Ready diz se o hub tem um endereço na internet.
func (s Script) Ready() bool { return s.hub != "" }

// literal escreve um valor em JavaScript. O JSON do Go já escapa <, >, & e as quebras U+2028 e U+2029.
func literal(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err) // só textos e listas de textos
	}
	return string(b)
}

func (s Script) hubLine() string { return "const HUB = " + literal(s.hub) + "\n" }

// Build monta o código inteiro. A chave nunca entra nele.
func (s Script) Build(version int, alerts []store.ScriptAlert) (string, error) {
	var b strings.Builder
	fmt.Fprintf(&b, "// Alertas do Professional Hub\nconst VERSAO = %d\n%s\nconst ALERTAS = [\n", version, s.hubLine())
	for _, a := range alerts {
		fmt.Fprintf(&b, "  {\n    id: %s,\n    nome: %s,\n    remetentes: %s,\n    ler: %s,\n  },\n",
			literal(a.ID), literal(a.Name), literal(a.Senders), strings.TrimSpace(a.Code))
	}
	b.WriteString("]\n\n// Daqui para baixo, a parte fixa: ler os e-mails, mandar as vagas ao hub e arquivar.\n\n")
	b.WriteString(fixedPart)
	source := b.String()
	prog, err := parser.ParseFile(nil, "codigo.js", source, 0, parser.WithDisableSourceMaps)
	if err == nil {
		err = compile(prog)
	}
	if err != nil {
		return "", fmt.Errorf("o código montado não é válido: %w", err)
	}
	return source, nil
}

// current diz se um código já montado tem a parte fixa e o endereço de agora.
func (s Script) current(source string) bool {
	// só a terceira linha: mais abaixo, o texto de um leitor pode ter uma linha igual
	lines := strings.SplitAfterN(source, "\n", 4)
	return len(lines) == 4 && lines[2] == s.hubLine() && strings.HasSuffix(source, fixedPart)
}

// Refresh monta uma versão nova quando esta versão do hub traz outra parte fixa ou outro endereço.
func (s Script) Refresh(ctx context.Context, repo *store.Repo) error {
	return repo.RefreshCode(ctx, s.current, s.Build)
}

// Manifest é o appsscript.json, com as permissões e o único endereço que o código pode chamar.
func (s Script) Manifest() string {
	var out bytes.Buffer
	raw := `{"timeZone":"America/Sao_Paulo","exceptionLogging":"STACKDRIVER","runtimeVersion":"V8",` +
		`"dependencies":{"enabledAdvancedServices":[{"userSymbol":"Gmail","serviceId":"gmail","version":"v1"}]},` +
		`"oauthScopes":["https://www.googleapis.com/auth/gmail.modify","https://www.googleapis.com/auth/script.external_request","https://www.googleapis.com/auth/script.scriptapp"],` +
		`"urlFetchWhitelist":[` + literal(s.hub+"/") + `]}`
	if err := json.Indent(&out, []byte(raw), "", "  "); err != nil {
		panic(err) // o texto acima é fixo
	}
	return out.String() + "\n"
}
