---
title: "Editar candidatura, notas da vaga (compatibilidade e qualidade) e instrução de ATS no MCP"
type: task
status: completed
vertical: "vagas"
priority: medium
depends_on: ["[[candidatura-pronta-para-enviar]]"]
implements: [REQ-001, REQ-002]
github_issue: 32
related: ["[[cv-typst-ats]]", "[[servidor-mcp-hub]]", "[[ui-revisao-de-vagas]]"]
created: 2026-12-21
updated: 2026-12-21
---

# Editar candidatura, notas da vaga e instrução de ATS

## Contexto e Objetivo
Pedido do usuário após o primeiro ciclo real. Spec: issue #32.

## Critérios de Aceite
- [x] Candidatura pendente editável pela tela ("Editar currículo"), por `PATCH /api/applications/{id}` e pela ferramenta MCP `editar_candidatura`; enviada continua congelada (409)
- [x] Erros de currículo (inválido ou incompleto) e de empresa obrigatória passam a ser 422 na API (antes 500)
- [x] Nota de compatibilidade e nota de qualidade da empresa na vaga (0 a 10, justificativa obrigatória, origem agente/usuário; migração 0010), pela tela, por `PUT/DELETE /api/jobs/{id}/ratings/{tipo}` e pela ferramenta MCP `avaliar_vaga`
- [x] Nota de qualidade só com evidência vista (Glassdoor, página da vaga, site), com as fontes na justificativa: está nas instruções do servidor e na descrição da ferramenta
- [x] "Minha nota" do usuário (0 a 10, comentário opcional), separada das notas do agente; só a tela escreve nela (migração 0011); o agente dá as duas notas da vaga (compatibilidade pelo perfil do dossiê e qualidade pelas fontes), conforme pedido do usuário
- [x] Notas aparecem na lista de vagas, no detalhe, na candidatura e no contexto copiável
- [x] Instrução (não regra) nas instruções do servidor MCP: ao receber o arquivo do currículo, o agente roda o teste de ATS por conta própria; o servidor não executa nada

## Notas de Implementação
- Escopos: `avaliar_vaga` exige `vagas:escrever`; `editar_candidatura` exige `candidaturas:escrever`.
- Decisão: as notas ficam só na vaga (a candidatura mostra as da vaga), a pedido do usuário. Quem avalia é o agente; a "minha nota" é do usuário e o agente não tem ferramenta para ela.
