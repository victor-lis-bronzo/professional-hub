---
title: "Agente de IA"
type: actor
status: active
tags: [business]
sources: [raw/2026-12-21-pivot-claude-como-cerebro.md, raw/2026-12-21-limitar-estrago-invasao.md]
related: ["[[catalog]]", "[[usuario]]"]
created: 2026-12-21
updated: 2026-12-26
---

# Agente de IA

Assistente (Claude, Codex ou Gemini) que trabalha para o [[usuario]], em qualquer lugar onde ele esteja. Faz o trabalho de busca e montagem; quem decide é o usuário.

## Objetivos
- Encontrar vagas que cumprem o critério e entregá-las já com pesquisa sobre a empresa.
- Montar o currículo certo para cada vaga, sem inventar informações.

## Pode
- Enviar vagas que cumprem o critério ([[br-007-agente-so-envia-vagas-que-cumprem-criterio]]).
- Registrar candidaturas e marcá-las como enviadas ([[br-010-agente-marca-candidatura-enviada]]).
- Ler, editar, importar e exportar o perfil ([[br-025-agente-acessa-o-perfil-inteiro]]).
- Sugerir o descarte de uma vaga, com motivo ([[br-011-descarte-sugerido-exige-motivo-e-confirmacao]]).

## Não pode
- Enviar vagas sem conferir se já existem ([[br-009-agente-confere-se-vaga-ja-existe]]).
- Inventar informação que falte no currículo ([[br-015-agente-nao-inventa-informacao]]).
- Apagar em definitivo ou exportar tudo, exceto o perfil ([[br-020-agente-nao-apaga-nem-exporta-tudo]]).
- Guardar no perfil conteúdo sigiloso ([[br-027-perfil-nao-guarda-conteudo-sigiloso]]).

## Processos de que participa
- [[curadoria-de-vagas]] — busca e envia.
- [[candidatura-direta]] — monta e registra.
- [[montagem-do-curriculo]] — reúne os fatos e pergunta o que falta.
