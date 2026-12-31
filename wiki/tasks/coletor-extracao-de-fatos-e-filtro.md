---
title: "feat(collector): extract job facts and filter deterministically"
type: task
status: completed
vertical: "integracoes"
priority: high
github_issue: 106
depends_on: ["[[coletor-cliente-http-e-adaptadores]]"]
related: ["[[2026-12-30-empresas-watchlist-coletor]]"]
created: 2026-12-30
updated: 2026-12-31
---

# feat(collector): extract job facts and filter deterministically

Issue: https://github.com/victor-lis-bronzo/professional-hub/issues/106

## Contexto
Turn each posting into a fact sheet, each fact with its origin.

## Critérios de aceite
- [x] "Senior" filtered; "Júnior/Pleno" passes; unknown level passes.
- [x] No test case produces a value absent from the input.

## Resultado
- `internal/collector`: `ExtractFacts` monta a ficha de uma vaga e `Filter` devolve o motivo para barrá-la, ou vazio. São funções puras; nada as chama ainda, isso é da [[coletor-armazenamento-e-agendamento]].
- **Valor literal:** o fato guarda o trecho do anúncio como está escrito ("Remote", "Júnior"). A tela traduz, se quiser. Vários locais vêm separados por "; ".
- **Ordem:** campo, título, texto. A primeira origem que informa decide; se ela se contradiz ("CLT ou PJ"), o fato fica vazio e as seguintes não são consultadas. O local do anúncio é um campo: no Greenhouse, é dele que sai "Remoto".
- **No texto, a palavra solta não basta:** vale "modelo híbrido" ou "contratação PJ", e não "hybrid cloud", "clientes PJ" ou "não é remoto". Se a mesma frase também oferece trabalho remoto ("presencial em Recife e remoto para as demais cidades"), a modalidade fica vazia.
- **Contrato:** "FullTime" não diz se é CLT ou PJ, então não preenche o contrato. "Contract", do Ashby, é guardado, mas não conta como PJ.
- **Tecnologias:** soma as do título e as do texto; a lista fixa está em `facts.go`.
- **Condições:** `ConditionsFrom` lê `remoto` e `contrato` dos params dos critérios. Híbrido e presencial contrariam `remoto`. Quem chama passa só os critérios obrigatórios em uso.

## Filtro: o que passa
- Título com um nível alto e outro mais baixo ("Pleno/Sênior"). Nível alto só no texto também passa.
- Vaga de outro país que cita o Brasil, uma cidade brasileira conhecida ou a América Latina, ou que tem algum local sem país reconhecido.

## Limites conhecidos
- O filtro de nível usa só as palavras da issue: "Sr." não barra, e o nível pedido no critério não é consultado.
- A data de publicação só vem do campo da plataforma. O salário do texto só é lido ao lado de "salário" ou "remuneração".
- As listas de países, cidades e tecnologias são curtas; o que falta nelas fica sem fato ou passa.
