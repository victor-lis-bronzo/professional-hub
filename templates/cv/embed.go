// Package cvtemplate embute as versões do template de CV (Typst). O hub é a
// fonte única do template; o PDF é compilado no navegador e, quando um agente
// pede para ver, no servidor (decisões 2026-12-21-template-de-cv-no-mcp e
// 2026-12-26-agente-ve-o-pdf).
package cvtemplate

import _ "embed"

// Versões com que o template foi validado. Cada candidatura guarda estes
// valores; ao marcar "enviada" eles ficam congelados. Ajuste visual feito dentro da
// mesma versão aparece também nos currículos já enviados (BR-032).
const (
	// Version é a versão do template usada em currículo novo ou editado.
	Version = "v2"
	// Compiler é o compilador do navegador: typst.ts 0.7.0, que embute o Typst 0.14.2.
	Compiler = "typst.ts@0.7.0"
	// TypstCoreInBrowser é a versão do núcleo Typst dentro do typst.ts fixado.
	TypstCoreInBrowser = "0.14.2"
)

//go:embed v1/cv.typ
var v1 string

// Current é o código-fonte Typst da versão atual. Lê `data.json` do mesmo diretório.
//
//go:embed v2/cv.typ
var Current string

// Source devolve o código-fonte de uma versão. As antigas ficam, para o currículo já
// enviado continuar abrindo na versão dele.
func Source(version string) (string, bool) {
	switch version {
	case "v1":
		return v1, true
	case Version:
		return Current, true
	}
	return "", false
}

// Contract descreve os dados do currículo (campos obrigatórios e opcionais) e as
// regras de triagem automática, em texto para o agente.
//
//go:embed v1/CONTRACT.md
var Contract string
