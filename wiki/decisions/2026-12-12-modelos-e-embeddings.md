---
title: "Usar Groq e Gemini por API key e EmbeddingGemma configurável"
type: decision
status: active
tags: [decisao]
sources: [raw/2026-12-12-grill-professional-hub.md]
related: [overview]
supersedes: ""
created: 2026-12-12
updated: 2026-12-12
---

# Usar Groq e Gemini por API key e EmbeddingGemma configurável

## Contexto
A máquina tem pouca RAM e o hub roda sob demanda; a qualidade do texto na voz do usuário importa.

## Decisão
LLMs por API key (Groq, Gemini, Gemma incluso), configurados por agente. Claude e Ollama opcionais. Embedding: interface configurável, padrão EmbeddingGemma via Ollama, alternativa Gemini API.

## Alternativas consideradas
| Alternativa | Por que não |
|---|---|
| Modelo local como padrão (RAM); só Gemini (menos flexível). | Ver contexto |

## Consequências
- ✅ Custo baixo e troca por configuração. ⚠️ Texto vai a APIs de terceiros: definir quais arquivos do dossiê podem sair. ⚠️ Trocar o modelo de embedding exige reindexar.

## Origem
- Sessão `/grill` de 2026-12-12
