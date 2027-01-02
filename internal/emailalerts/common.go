package emailalerts

import _ "embed"

// common é o trecho do código do Google que o teste do hub também usa: o que o leitor pode chamar e
// como a resposta dele vira vagas. Um arquivo só, para o teste dar o mesmo que o Google.
//
//go:embed script/common.js
var common string
