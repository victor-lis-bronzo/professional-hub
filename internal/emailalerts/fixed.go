package emailalerts

import _ "embed"

//go:embed script/fixed.js
var fixedJS string

// fixedPart é igual para todos os donos: vem depois da lista de alertas no código montado.
var fixedPart = common + "\n" + fixedJS
