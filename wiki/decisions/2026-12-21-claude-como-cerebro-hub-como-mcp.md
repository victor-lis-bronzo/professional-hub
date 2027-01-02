---
title: "Claude como cérebro e hub como plataforma MCP 24/7"
type: decision
status: active
tags: [decisao, vagas, integracoes]
sources: [raw/2026-12-21-pivot-claude-como-cerebro.md]
related: [pipeline-de-vagas, integracoes-e-mcp, modelo-de-dominio, 2026-12-21-hospedar-em-ec2]
supersedes: "decisões de 2026-12-12 (stack Python/ADK, modelos e embeddings, Gmail somente leitura, dossiê como fonte), removidas"
created: 2026-12-21
updated: 2027-01-02
---

# Claude como cérebro e hub como plataforma MCP 24/7

> [!NOTE] Superada em parte em 2026-12-26: o hub passou a guardar o dossiê na aba Perfil ([[2026-12-26-perfil-no-hub]]). O resto continua valendo.

> **Exceção prevista em 2026-12-31:** na etapa 5 do [[plano-da-busca]], e só se passar no teste, o hub chama um modelo para ler títulos em dúvida. Ver [[2026-12-31-busca-em-lotes-auditaveis]].
> **Parte reaberta em 2027-01-02:** as vagas dos alertas por e-mail voltam ao escopo. Quem lê o e-mail é um código na conta do usuário, e o hub continua sem acesso ao Gmail. Ver [[2027-01-02-alertas-por-email-no-apps-script]].

## Contexto
O desenho de 2026-12-12 colocava agentes ADK dentro do hub, rodando local e sob demanda. O usuário quer fazer tudo pelo Claude, de qualquer lugar (desktop, celular, remoto, terminal), e usar o hub só para guardar e acompanhar.

## Decisão
- O **Claude, rodando onde o usuário estiver, é o agente**: busca vagas, avalia contra o critério, gera CV (Typst e PDF) e conversa com o usuário.
- O **hub é a plataforma**: guarda vagas, candidaturas, anexos, links e critérios; mostra o acompanhamento; expõe um **servidor MCP** que o Claude usa para ler o critério e gravar vagas e candidaturas.
- O hub roda **24/7 em VPS ou EC2**.
- O módulo de **posts sai do escopo**, junto com RAG, embeddings, agentes ADK, importação do dossiê, Gmail e Settings > Integrations. Só vagas. Issues correspondentes fechadas como "not planned".
- Modelo: **candidatura → vaga → empresa** ([[modelo-de-dominio]]).

## Alternativas consideradas
| Alternativa | Por que não |
|---|---|
| Manter agentes ADK no hub, local e sob demanda | Não atende o uso pelo celular e por Claude remoto |

## Consequências
- ✅ Um só lugar de verdade, acessível de qualquer Claude. ⚠️ O hub fica online com dados pessoais: exige autenticação no MCP e na UI (a definir). ⚠️ Substitui o "local-first, sob demanda" e os agentes ADK do desenho de 2026-12-12.
- Hospedagem em [[2026-12-21-hospedar-em-ec2]]; linguagem e framework em [[scaffold-projeto]].

## Origem
- Conversa de 2026-12-21, ver `raw/2026-12-21-pivot-claude-como-cerebro.md`.
