---
title: "Documentação, diagramas e capturas do hub atual"
type: task
status: completed
vertical: "base"
priority: medium
depends_on: ["[[ui-observar-da-vaga-e-da-candidatura]]", "[[ui-adicionar-empresa]]"]
implements: []
github_issue: 145
related: ["[[2026-12-30-empresas-watchlist-coletor]]", "[[2026-12-25-design-balcao]]"]
created: 2026-12-31
updated: 2026-12-31
---

# Documentação, diagramas e capturas do hub atual

## Contexto
Issue #145. O README, o desenho da interface e as capturas descreviam o hub de antes das empresas, da watchlist e do coletor. Só documentação: nenhum código de produto muda.

## Critérios de aceite
- [x] O README conta o que existe hoje (quem une empresas duplicadas é o usuário, em "Unir duplicada", com login recente): empresas, watchlist, Coletadas, Cobertura, Reavaliar e "Currículo pronto, falta enviar", e diz que aprovar, descartar e enviar o currículo são do usuário.
- [x] O selo e a tabela de ferramentas MCP batem com a lista real de `tools/list` (36).
- [x] O diagrama da candidatura diz que a vaga só vira candidatada quando a candidatura é marcada como enviada, pelo usuário na tela ou pelo agente quando o usuário avisa, e mostra os dois caminhos.
- [x] Há um diagrama do caminho da watchlist até a fila ou Reavaliar, e um das situações da vaga (o envio leva a vaga a candidatada de qualquer situação).
- [x] As capturas 01 a 23 foram refeitas, e há novas de Empresas, Watchlist, Reavaliar, Coletadas, Cobertura e currículo pronto, em 1440x900 e 390x844, todas com dados inventados.
- [x] `docs/design.md`, `docs/deploy.md` e `docs/deploy-aws.md` batem com a interface e com os workflows.
- [x] Links e imagens relativos resolvem, e a tela de Credenciais, que não existe, não aparece como existente.

## Resultado
- A captura 06 mostra o PDF já compilado, e a 38 mostra a vaga com o aviso "Currículo pronto, falta enviar" no celular.
- As capturas vêm de um hub de verdade em `localhost`, com banco temporário fora do repositório e dados criados pela API e pelo MCP. O coletor rodou com uma resposta falsa das páginas de vagas.
- O banner foi gerado de novo a partir de `docs/design/banner.html`.
- `docs/deploy-aws.md` pedia o check `test` na regra da `main`. O check de hoje é `Testes aprovados`, que junta as quatro camadas do `ci.yml`.
- Notas "mudou depois" em páginas antigas da wiki, sem reescrever a história: [[watchlist-mcp-a-pedido-do-usuario]], [[ui-empresas-lista-e-ficha]], [[ui-falha-de-carregamento]] e [[vagas-prioritarias-antes-do-corte]]. [[overview]] e [[integracoes-e-mcp]] foram atualizadas.
- Pendente, fora desta tarefa: o vídeo de demonstração (decisão do dono do projeto) e a tela de Credenciais, que ainda não foi construída ([[spike-credenciais-de-terceiros]]).
