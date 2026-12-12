---
title: Aprendizado de voz
type: concept
status: active
tags: [posts, rag, pgvector]
sources: [raw/2026-12-12-grill-professional-hub.md]
related: [pipeline-de-posts, 2026-12-12-modelos-e-embeddings, dossie-linkedin-skill]
created: 2026-12-12
updated: 2026-12-12
---

# Aprendizado de voz

Como o hub faz o rascunho soar como o Victor: RAG vetorial sobre posts antigos e dossiê, mais um guia de estilo revisado por ele.

## Definição
Embedding é uma função texto → vetor feita por um modelo treinado; textos parecidos ficam próximos. O código chama o modelo ao importar e ao buscar. Não é agente. Os vetores ficam no Postgres com pgvector.

## Como funciona no projeto
1. Importar `Shares.csv` do export do LinkedIn (caminho local configurável) e o dossiê (ver [[dossie-linkedin-skill]]), dividir em chunks e gravar com embedding.
2. Um agente extrai um guia de estilo (tom, estruturas, vocabulário, o que evitar); o usuário revisa e edita.
3. Ao rascunhar, o Redator recebe o guia e os 3 a 5 posts mais próximos da ideia.
4. Todo post publicado pelo hub volta ao corpus com o texto final.

## Regras de negócio e casos de borda
| Caso | Comportamento esperado | Fonte |
|---|---|---|
| Trocar o modelo de embedding | Exige reindexar tudo; o hub avisa e oferece a ação | [[2026-12-12-modelos-e-embeddings]] |
| `Shares.csv` ausente | Importador informa o caminho esperado; o fluxo segue só com dossiê | raw item 9 |
| O CSV não entra no repo | Fica fora do versionamento | schema/schema.md |

## Contradições e incertezas
> [!CAUTION] A skill do LinkedIn não contém posts antigos, só fatos. A voz depende do `Shares.csv`.
