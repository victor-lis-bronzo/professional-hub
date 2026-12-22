// Package cvtemplate embute as versões do template de CV (Typst). O hub é a
// fonte única do template; o PDF é compilado no navegador (ver decisão
// 2026-12-21-template-de-cv-no-mcp).
package cvtemplate

import _ "embed"

// Versões com que o template foi validado. Cada candidatura guarda estes
// valores; ao marcar "enviada" eles ficam congelados.
const (
	// Version é a versão do template.
	Version = "v1"
	// Compiler é o compilador do navegador: typst.ts 0.7.0, que embute o Typst 0.14.2.
	Compiler = "typst.ts@0.7.0"
	// TypstCoreInBrowser é a versão do núcleo Typst dentro do typst.ts fixado.
	TypstCoreInBrowser = "0.14.2"
)

// V1 é o código-fonte Typst da versão v1. Lê `data.json` do mesmo diretório.
//
//go:embed v1/cv.typ
var V1 string

// Contract descreve os dados do currículo (campos obrigatórios e opcionais) e as
// regras de triagem automática, em texto para o agente.
//
//go:embed v1/CONTRACT.md
var Contract string
