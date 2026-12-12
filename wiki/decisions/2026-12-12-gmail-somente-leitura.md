---
title: "Ler o Gmail somente leitura e deixar o usuário confirmar o status"
type: decision
status: active
tags: [decisao]
sources: [raw/2026-12-12-grill-professional-hub.md]
related: [overview]
supersedes: ""
created: 2026-12-12
updated: 2026-12-12
---

# Ler o Gmail somente leitura e deixar o usuário confirmar o status

## Contexto
Um e-mail mal classificado gravaria uma reprovação falsa sem o usuário perceber.

## Decisão
MCP do Gmail com escopo somente leitura. O agente gera sugestões; o status muda só após confirmação. Nunca envia ou apaga e-mail. Rascunhos de resposta ficam para fase posterior.

## Alternativas consideradas
| Alternativa | Por que não |
|---|---|
| Atualização automática; rascunhar respostas já na primeira versão. | Ver contexto |

## Consequências
- ✅ Seguro e auditável. ⚠️ Um clique extra por e-mail.

## Origem
- Sessão `/grill` de 2026-12-12
