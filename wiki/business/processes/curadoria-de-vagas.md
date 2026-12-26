---
title: "Curadoria de vagas"
type: process
status: active
tags: [business]
sources: [raw/2026-12-21-pivot-claude-como-cerebro.md, raw/2026-12-21-respostas-dominio-e-seguranca.md]
related: ["[[catalog]]", "[[usuario]]", "[[agente-de-ia]]"]
created: 2026-12-21
updated: 2026-12-26
---

# Curadoria de vagas

O agente procura vagas que cumprem o critério de busca e entrega ao usuário só as que valem a pena, para ele aprovar ou descartar.

## Gatilho
O usuário pede uma busca, ou o agente a faz por rotina.

## Resultado esperado
Uma lista curta de vagas "para revisar", cada uma com a pesquisa sobre a empresa; as demais já descartadas ou nem enviadas.

## Atores
- [[agente-de-ia]] — busca, confere e envia.
- [[usuario]] — revisa e decide.

## Como é hoje
```mermaid
flowchart TD
  A[Usuário quer vagas] --> B[Usuário procura em vários sites]
  B --> C[Usuário anota o que achou]
  C --> D{Já viu essa vaga?}
  D -- Não sei --> E[Usuário confere à mão]
  D -- Não --> F[Usuário pesquisa a empresa]
```

## Como deve ser
```mermaid
flowchart TD
  A[Usuário pede busca] --> B[Agente pergunta o critério ativo]
  B --> C[Agente busca em várias fontes até cumprir a cobertura mínima]
  C --> D{Cumpre o critério?}
  D -- Não --> X[Não envia]
  D -- Sim --> E{Já existe no hub?}
  E -- Sim --> Y[Não envia de novo]
  E -- Não --> F[Agente envia a vaga com a pesquisa da empresa]
  F --> G[Vaga fica para revisar]
  G --> H{Usuário decide}
  H -- Aprova --> I[Vaga aprovada]
  H -- Descarta --> J[Vaga descartada]
```

## Passos e regras aplicadas
| # | Passo | Quem | Regras |
|---|---|---|---|
| 1 | Perguntar o critério ativo | [[agente-de-ia]] | [[br-008-um-criterio-ativo-por-vez]] |
| 1a | Buscar seguindo o roteiro do hub: várias fontes, muitas consultas e regra de parada; ao fim, relatar a cobertura | [[agente-de-ia]] | |
| 2 | Avaliar cada vaga contra o critério | [[agente-de-ia]] | [[br-007-agente-so-envia-vagas-que-cumprem-criterio]] |
| 3 | Conferir se a vaga já existe | [[agente-de-ia]] | [[br-009-agente-confere-se-vaga-ja-existe]] |
| 4 | Enviar a vaga, que começa "para revisar" | [[agente-de-ia]] | [[br-012-vaga-nova-comeca-para-revisar]] |
| 5 | Aprovar, descartar ou confirmar um descarte sugerido | [[usuario]] | [[br-011-descarte-sugerido-exige-motivo-e-confirmacao]] |
| 6 | Avisar se houver repetição, sem impedir | hub | [[br-006-repeticao-so-avisa]] |

## Exceções
| Situação | O que deve acontecer | Regra |
|---|---|---|
| O anúncio não informa contrato, porte ou local | O agente procura na página da empresa; sem resposta, e se o resto cumpre o critério, envia com "A confirmar" na descrição | [[br-007-agente-so-envia-vagas-que-cumprem-criterio]] |
| Nenhuma vaga cumpre o critério | O agente só conclui isso depois da cobertura mínima e mostra as que chegaram mais perto | [[br-007-agente-so-envia-vagas-que-cumprem-criterio]] |
| O agente não consegue conferir se a vaga existe | Guarda a vaga e avisa o usuário | [[br-009-agente-confere-se-vaga-ja-existe]] |
| O usuário recusa um descarte sugerido | A vaga volta para revisar | [[br-011-descarte-sugerido-exige-motivo-e-confirmacao]] |
