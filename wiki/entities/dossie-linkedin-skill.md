---
title: Dossiê linkedin-skill
type: entity
status: active
tags: [fonte-de-dados, privado]
sources: [raw/2026-12-12-grill-professional-hub.md, raw/2026-12-21-pivot-claude-como-cerebro.md]
related: [regras-de-publicacao, my-job-search]
created: 2026-12-12
updated: 2026-12-27
---

# Dossiê linkedin-skill

Repo privado `victor-lis-bronzo/victor-lis-bronzo-linkedin-skill`: fonte única dos fatos profissionais do Victor, em Markdown e JSON, empacotada como skill para agentes.

## Responsabilidades
- Fatos de perfil, experiência, métricas, projetos, formação, certificações (`resources/`).
- Regras de publicação ([[regras-de-publicacao]]).

## Onde vive
Repo privado. Decidido em 2026-12-26: o dossiê passa a ser editado na aba Perfil do hub ([[2026-12-26-perfil-no-hub]]). Até a importação, este repo continua sendo a fonte; depois, é a origem da importação e o destino da exportação. Antes (2026-12-21) nada dele entrava no banco. **Continua valendo:** nenhum dado do dossiê entra no repositório do hub.

## Interfaces e dependências
- É usado por: [[my-job-search]] e por qualquer agente ao gerar CV: o dossiê diz **o que** escrever; o template do hub diz **como** montar ([[2026-12-21-template-de-cv-no-mcp]]).

## Testes esperados
Não testável: descreve um repositório externo; o que o hub faz com o dossiê é provado em [[req-008-manter-meu-perfil-no-hub]].
