---
title: Pipeline de posts
type: concept
status: active
tags: [posts, adk, mvp]
sources: [raw/2026-12-12-grill-professional-hub.md]
related: [aprendizado-de-voz, regras-de-publicacao, 2026-12-12-stack-e-banco, 2026-12-12-modelos-e-embeddings]
created: 2026-12-12
updated: 2026-12-12
---

# Pipeline de posts

O MVP do hub: transforma uma ideia anotada em rascunho de post no tom do Victor. Ele publica manualmente no LinkedIn.

## Definição
Fluxo ideia → refinada → rascunho → aprovado → publicado, orquestrado por agentes do Google ADK com o usuário entre as etapas (raw/2026-12-12-grill-professional-hub.md, itens 3 e 8).

## Como funciona no projeto
```mermaid
flowchart LR
  A[Ideia anotada] --> B[Refinador: perguntas e ângulos]
  B --> C{Usuário escolhe o ângulo}
  C --> D[Redator: guia de voz + posts parecidos + dossiê]
  D --> E[Crítico: tom, fatos, regras de publicação]
  E --> F{Usuário aprova}
  F --> G[Usuário publica e marca como publicado]
  G --> H[Texto final entra no corpus de voz]
```

Estados do post: `ideia`, `refinada`, `rascunho`, `revisado`, `publicado`.

## Regras de negócio e casos de borda
| Caso | Comportamento esperado | Fonte |
|---|---|---|
| Sem posts parecidos no corpus | Redator usa só o guia de voz e o dossiê, e avisa | [[aprendizado-de-voz]] |
| Rascunho viola regra de publicação | Crítico reprova e explica; o usuário vê o motivo | [[regras-de-publicacao]] |
| Modelo barato falha ou excede limite | Mensagem clara e opção de trocar o provedor do agente | [[2026-12-12-modelos-e-embeddings]] |
| Usuário não aprova | Volta ao Refinador ou Redator sem perder histórico | raw item 8 |

## Relação com outros conceitos
Usa [[aprendizado-de-voz]] e [[regras-de-publicacao]]. Fora de escopo: publicar via API do LinkedIn, vídeo.
