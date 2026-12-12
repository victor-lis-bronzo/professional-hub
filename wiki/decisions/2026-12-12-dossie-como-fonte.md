---
title: "Manter o dossiê como fonte dos fatos e o hub como importador"
type: decision
status: active
tags: [decisao]
sources: [raw/2026-12-12-grill-professional-hub.md]
related: [overview]
supersedes: ""
created: 2026-12-12
updated: 2026-12-12
---

# Manter o dossiê como fonte dos fatos e o hub como importador

## Contexto
O dossiê já alimenta a skill e o my-job-search, é privado e tem material confidencial. O hub é público.

## Decisão
O dossiê continua sendo editado no repo linkedin-skill. O hub o importa para o Postgres local (gitignored), com reimportação sob demanda. Dados pessoais nunca entram no repo do hub.

## Alternativas consideradas
| Alternativa | Por que não |
|---|---|
| Hub como dono dos dados (quebra skill e my-job-search); importar uma vez e abandonar. | Ver contexto |

## Consequências
- ✅ Um fato muda em um lugar. ⚠️ O hub precisa de um caminho local configurável para o dossiê.

## Origem
- Sessão `/grill` de 2026-12-12
