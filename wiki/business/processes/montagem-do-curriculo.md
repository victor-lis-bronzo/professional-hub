---
title: "Montagem do currículo"
type: process
status: active
tags: [business]
sources: [raw/2026-12-21-cv-sob-demanda-e-campos-vazios.md, raw/2026-12-21-respostas-dominio-e-seguranca.md, raw/2026-12-21-login-mcp-e-template-de-cv.md]
related: ["[[catalog]]", "[[usuario]]", "[[agente-de-ia]]"]
created: 2026-12-21
updated: 2026-12-26
---

# Montagem do currículo

O agente monta o currículo de uma candidatura com os fatos do dossiê, no modelo do hub, sem inventar nada.

## Gatilho
O usuário quer se candidatar a uma vaga.

## Resultado esperado
Um currículo completo, lido por inteiro pela triagem automática e sem seções vazias.

## Atores
- [[agente-de-ia]] — reúne, pergunta o que falta e monta.
- [[usuario]] — responde e revisa.

## Como deve ser
```mermaid
flowchart TD
  A[Agente obtém o modelo do hub] --> B[Agente reúne os fatos do dossiê]
  B --> I[Agente lê o anúncio e escolhe idioma e destaques]
  I --> C{Falta informação obrigatória?}
  C -- Sim --> D[Agente pergunta ao usuário]
  D --> C
  C -- Não --> E[Agente registra o currículo]
  E --> F{Hub aprova?}
  F -- Faltam informações --> D
  F -- Sim --> G[Usuário revisa e vê a pré-visualização]
  G --> H[Candidatura pendente]
```

## Como vai ficar com várias vagas
Aprovado em 2026-12-31 e ainda não em uso ([[2026-12-31-busca-em-lotes-auditaveis]]).
```mermaid
flowchart TD
  A[Usuário pede os currículos das aprovadas] --> B[Agente recebe as vagas aprovadas sem currículo]
  B --> C[Agente junta as parecidas e faz cada currículo]
  C --> D{Deu certo?}
  D -- Não --> E[A vaga mostra o motivo]
  D -- Sim --> F[Usuário vê o que falta e o que mudou]
  F --> G[Usuário envia no site da empresa]
```
Regras novas: [[br-044-aceite-vale-para-o-que-o-usuario-viu]], [[br-045-afirmacao-do-curriculo-aponta-a-origem]], [[br-046-curriculo-que-nao-terminou-aparece-com-motivo]].

## Passos e regras aplicadas
| # | Passo | Quem | Regras |
|---|---|---|---|
| 1 | Usar só fatos do dossiê, guardado no perfil, e suas regras de publicação | [[agente-de-ia]] | [[br-017-curriculo-so-com-fatos-do-dossie]] |
| 2 | Escolher o idioma pelo anúncio | [[agente-de-ia]] | [[br-023-idioma-do-curriculo-segue-a-vaga]] |
| 3 | Destacar o que a vaga pede | [[agente-de-ia]] | [[br-024-curriculo-destaca-o-que-a-vaga-pede]] |
| 4 | Conferir as informações mínimas | [[agente-de-ia]] | [[br-014-curriculo-exige-informacoes-minimas]] |
| 5 | Perguntar em vez de inventar | [[agente-de-ia]] | [[br-015-agente-nao-inventa-informacao]] |
| 6 | Omitir o que não tem conteúdo | hub | [[br-016-curriculo-sem-titulo-vazio]] |
| 7 | Manter o formato lido pela triagem automática | hub | [[br-018-curriculo-legivel-por-triagem-automatica]] |
| 8 | Congelar o conteúdo do currículo ao enviar | hub | [[br-032-conteudo-do-curriculo-enviado-nao-muda]] |

## Exceções
| Situação | O que deve acontecer | Regra |
|---|---|---|
| O usuário não quer informar algo opcional | O currículo sai sem a informação | [[br-015-agente-nao-inventa-informacao]] |
