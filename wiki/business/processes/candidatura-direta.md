---
title: "Candidatura direta"
type: process
status: active
tags: [business]
sources: [raw/2026-12-21-pivot-claude-como-cerebro.md, raw/2026-12-21-respostas-dominio-e-seguranca.md]
related: ["[[catalog]]", "[[usuario]]", "[[agente-de-ia]]"]
created: 2026-12-21
updated: 2026-12-30
---

# Candidatura direta

O usuário escolhe uma vaga (do hub ou achada fora dele), conversa com o agente, que monta o currículo e registra a candidatura.

## Gatilho
O usuário diz que gostou de uma vaga e quer tentar.

## Resultado esperado
Uma candidatura "pendente", com o currículo pronto e ligada à vaga e à empresa. A situação da vaga só muda no envio.

## Atores
- [[usuario]] — escolhe, revisa e envia à empresa.
- [[agente-de-ia]] — monta e registra.

## Como é hoje
```mermaid
flowchart TD
  A[Usuário gostou da vaga] --> B[Usuário adapta o currículo à mão]
  B --> C[Usuário envia à empresa]
  C --> D[Usuário tenta lembrar o que enviou]
```

## Como deve ser
```mermaid
flowchart TD
  A[Usuário gostou da vaga] --> B[Agente monta o currículo]
  B --> C[Agente registra a candidatura: vaga e empresa criadas se não existirem]
  C --> D[Candidatura pendente]
  D --> R[Revisão de ATS aprovada]
  R --> E[Usuário envia à empresa]
  E --> F[Agente ou usuário marca como enviada]
```

## Passos e regras aplicadas
| # | Passo | Quem | Regras |
|---|---|---|---|
| 1 | Montar o currículo | [[agente-de-ia]] | [[montagem-do-curriculo]] |
| 2 | Registrar a candidatura, criando a vaga e a empresa se faltarem | [[agente-de-ia]] | [[br-001-candidatura-sempre-tem-vaga]], [[br-004-candidatura-cria-vaga-desconhecida]], [[br-005-empresa-igual-por-nome-site-links]] |
| 3 | Candidatura começa pendente, e a vaga continua na situação em que estava | hub | [[br-013-candidatura-nova-comeca-pendente]], [[br-039-so-o-usuario-decide-a-vaga]], [[br-040-vaga-so-vira-candidatada-no-envio]] |
| 4 | Revisar o currículo e aceitar as lacunas | [[agente-de-ia]] e [[usuario]] | [[br-029-uma-candidatura-so-e-enviada-com-revisao-aprovada]], [[br-030-so-o-usuario-aceita-lacuna]], [[br-031-curriculo-alterado-perde-a-revisao]] |
| 5 | Enviar à empresa | [[usuario]] | — |
| 6 | Marcar como enviada; a vaga passa a "candidatada" | [[agente-de-ia]] ou [[usuario]] | [[br-010-agente-marca-candidatura-enviada]], [[br-040-vaga-so-vira-candidatada-no-envio]] |

## Exceções
| Situação | O que deve acontecer | Regra |
|---|---|---|
| A vaga ou a candidatura parece repetida | Avisa e registra mesmo assim | [[br-006-repeticao-so-avisa]] |
