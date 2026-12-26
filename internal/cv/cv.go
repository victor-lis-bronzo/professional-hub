// Package cv valida e normaliza os dados do currículo (JSON) enviados pelo
// agente. O servidor é a autoridade: BR-014 (mínimo obrigatório), BR-015 (o
// agente pergunta em vez de inventar) e a proteção contra campos vazios do
// template (BR-016).
package cv

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/mail"
	"strings"

	"github.com/victor-lis-bronzo/professional-hub/internal/norm"
)

// MaxBytes limita o tamanho do JSON do currículo.
const MaxBytes = 256 << 10

// Result é o currículo aceito: JSON canônico (chaves ordenadas, valores
// normalizados) e avisos para o agente mostrar ao usuário.
type Result struct {
	Data     json.RawMessage
	Warnings []string
}

// InvalidError é um currículo malformado (JSON inválido, e-mail inválido...);
// a mensagem diz ao agente o que corrigir.
type InvalidError struct{ Msg string }

func (e *InvalidError) Error() string { return e.Msg }

func invalid(format string, a ...any) error { return &InvalidError{Msg: fmt.Sprintf(format, a...)} }

// MissingError lista o que falta; o agente deve perguntar ao usuário (BR-015).
type MissingError struct{ Missing []string }

func (e *MissingError) Error() string {
	return "currículo incompleto: faltam " + strings.Join(e.Missing, ", ") +
		". Pergunte ao usuário; não invente nem preencha com texto de enchimento."
}

// Validate normaliza e valida o JSON do currículo.
func Validate(raw []byte) (Result, error) {
	if len(raw) > MaxBytes {
		return Result{}, invalid("currículo grande demais (%d bytes; máximo %d)", len(raw), MaxBytes)
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return Result{}, invalid("currículo não é um JSON válido: %v", err)
	}
	obj, ok := v.(map[string]any)
	if !ok {
		return Result{}, invalid("currículo deve ser um objeto JSON")
	}
	clean, _ := normalize(obj).(map[string]any)
	if clean == nil {
		clean = map[string]any{}
	}

	if l, has := clean["lang"]; has {
		if s, _ := l.(string); s != "pt" && s != "en" {
			return Result{}, invalid(`campo "lang" deve ser "pt" ou "en"`)
		}
	}

	var missing []string
	if str(clean, "name") == "" {
		missing = append(missing, "nome")
	}
	email := str(clean, "email")
	switch {
	case email == "":
		missing = append(missing, "e-mail")
	default:
		if a, err := mail.ParseAddress(email); err != nil || a.Address != email || !strings.Contains(email[strings.Index(email, "@"):], ".") {
			return Result{}, invalid("e-mail inválido: %q; peça o e-mail correto ao usuário", email)
		}
	}
	exp := entries(clean["experience"], "role", "company")
	edu := entries(clean["education"], "institution", "degree")
	if len(exp) == 0 && len(edu) == 0 {
		missing = append(missing, "ao menos uma experiência (cargo ou empresa) ou formação (instituição ou curso)")
	}
	if len(missing) > 0 {
		return Result{}, &MissingError{Missing: missing}
	}

	var warns []string
	if str(clean, "lang") == "" {
		warns = append(warns, "idioma não informado: o currículo sairá em português")
	}
	if str(clean, "summary") == "" {
		warns = append(warns, "sem resumo profissional")
	}
	if str(clean, "phone") == "" {
		warns = append(warns, "sem telefone")
	}
	if len(exp) > 0 {
		semBullets := 0
		for _, e := range exp {
			if b, _ := e["bullets"].([]any); len(b) == 0 {
				semBullets++
			}
		}
		if semBullets > 0 {
			warns = append(warns, fmt.Sprintf("%d experiência(s) sem realizações (bullets)", semBullets))
		}
	}
	if len(exp) == 0 {
		warns = append(warns, "sem experiência profissional (só formação)")
	}
	if sk, _ := clean["skills"].([]any); len(sk) == 0 {
		warns = append(warns, "sem habilidades")
	}
	if v, has := clean["projects"]; has {
		projs, isList := v.([]any)
		semNome := 0
		for _, p := range projs {
			m, _ := p.(map[string]any)
			switch m["name"].(type) {
			case string, json.Number: // o template mostra os dois
			default:
				semNome++
			}
		}
		if !isList {
			warns = append(warns, "projetos fora do formato (lista de objetos): não aparecem no currículo")
		} else if semNome > 0 {
			warns = append(warns, fmt.Sprintf("%d projeto(s) sem nome: não aparecem no currículo", semNome))
		}
	}

	data, err := json.Marshal(clean) // chaves de mapa saem ordenadas: forma canônica
	if err != nil {
		return Result{}, err
	}
	return Result{Data: data, Warnings: warns}, nil
}

// Hash é o SHA-256 do JSON canônico; gravado ao marcar a candidatura como enviada.
func Hash(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func str(m map[string]any, k string) string { s, _ := m[k].(string); return s }

// entries devolve os itens do array que têm algum dos campos-chave preenchido.
func entries(v any, keys ...string) []map[string]any {
	var out []map[string]any
	arr, _ := v.([]any)
	for _, it := range arr {
		m, ok := it.(map[string]any)
		if !ok {
			continue
		}
		for _, k := range keys {
			if str(m, k) != "" {
				out = append(out, m)
				break
			}
		}
	}
	return out
}

// normalize apara textos e remove vazios ("", null, "N/A", "-") em qualquer
// profundidade; objetos e listas que ficam vazios também somem.
func normalize(v any) any {
	switch t := v.(type) {
	case nil:
		return nil
	case string:
		if norm.IsEmpty(t) {
			return nil
		}
		return norm.Text(t)
	case []any:
		var out []any
		for _, it := range t {
			if n := normalize(it); n != nil {
				out = append(out, n)
			}
		}
		if len(out) == 0 {
			return nil
		}
		return out
	case map[string]any:
		out := map[string]any{}
		for k, it := range t {
			if n := normalize(it); n != nil {
				out[k] = n
			}
		}
		if len(out) == 0 {
			return nil
		}
		return out
	default: // números e booleanos
		return t
	}
}
