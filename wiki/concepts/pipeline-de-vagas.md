---
title: Pipeline de vagas
type: concept
status: active
tags: [vagas]
sources: [raw/2026-12-12-grill-professional-hub.md, raw/2026-12-21-pivot-claude-como-cerebro.md]
related: [my-job-search, integracoes-e-mcp, dossie-linkedin-skill, modelo-de-dominio, 2026-12-21-claude-como-cerebro-hub-como-mcp]
created: 2026-12-12
updated: 2026-12-31
---

# Pipeline de vagas

> [!NOTE] As regras e os processos em linguagem de negócio ficam em `wiki/business/` (ver [[catalog]]). Esta página guarda só o desenho técnico do fluxo; em caso de divergência, vale a regra de negócio.

O Claude (em qualquer lugar) busca e avalia vagas e prepara candidaturas; o hub guarda tudo e acompanha o estado. Decisão: [[2026-12-21-claude-como-cerebro-hub-como-mcp]].

> Entidades e relações: [[modelo-de-dominio]] (candidatura → vaga → empresa).

> [!NOTE] Substitui o desenho de 2026-12-12, em que agentes ADK dentro do hub (Extrator, Avaliador de fit, Redator, Revisor) faziam o trabalho.

## Entidades de negócio
| Entidade | O que é |
|---|---|
| Critério de busca | Perfil que o usuário edita no hub; um perfil ativo por vez. Hoje: CLT, home office, júnior. |
| Vaga | Oportunidade com link, ligada a uma empresa, e origem (agente, manual ou candidatura). Pode existir sem candidatura. |
| Empresa | Dona da pesquisa: links (ex.: Glassdoor) e anexos para avaliar se vale a pena. Tem várias vagas. |
| Candidatura | Envio (ou preparo de envio) a uma vaga, com os dados do CV em JSON (o PDF é compilado na hora, a partir do template do hub). Sempre tem uma vaga. |

## Fluxo 1 — curadoria
1. O agente pede o critério ativo ao hub (MCP).
2. Segue o `protocolo_de_busca` que vem na resposta de `ler_criterio_ativo`: primeiro avalia as vagas que o hub coletou (`consultar_coletadas`), depois verifica as fontes da watchlist que o hub não leu (`consultar_watchlist` com `only_due=true` e `registrar_verificacao_fonte`), por fim faz busca aberta com cota menor (6 consultas em 3 tipos de fonte) para descobrir novas empresas, informando `found_via` em todo `registrar_vaga` (texto em `internal/mcpserver/search_protocol.go`).
3. Envia ao hub só as que cumprem o critério, com link e a empresa (com material de pesquisa); chegam como `para revisar` (a tela diz "para decidir", ver [[tela-nomes-e-enderecos]]). A que o usuário já tinha descartado abaixo do mínimo passa em seguida a `descartada`, com o aviso `vaga_descartada_antes`.
4. O usuário revisa na UI: aprova ou descarta (apaga). A lista traz até 100 vagas `para revisar`; as com candidatura pendente entram antes do corte.
5. O agente também pode marcar vaga como descartada, com um motivo; o usuário confirma no hub.
6. Vaga aprovada vira candidatura quando o usuário decide tentar.

## Fluxo 2 — candidatura direta
O usuário vê uma vaga, conversa com o Claude, que gera o CV e envia a candidatura ao hub. Se a vaga não existe, o hub a cria a partir do link; se existe, liga a ela. A situação da vaga não muda até o envio.

## Estados
- **Vaga:** `para revisar` → `aprovada` ou `descartada`; `candidatada` só quando uma candidatura é marcada como enviada ([[br-040-vaga-so-vira-candidatada-no-envio]]). Só o usuário aprova ou descarta ([[br-039-so-o-usuario-decide-a-vaga]]). Com candidatura pendente, a vaga mantém a situação e aparece como "Currículo pronto, falta enviar". Descarte sugerido pelo agente fica aguardando confirmação.
- **Candidatura:** `pendente` (CV pronto, não enviado) → `enviada` → `entrevista` → `oferta`; ou `reprovada`, `arquivada`. Histórico em eventos de status.

## Regras de negócio e casos de borda
| Caso | Comportamento esperado | Fonte |
|---|---|---|
| Fatos do currículo | Só do dossiê, sob as [[regras-de-publicacao]] | [[2026-12-26-perfil-no-hub]]; até a importação, [[dossie-linkedin-skill]] |
| Candidatura sem vaga existente | Hub cria a vaga automaticamente a partir do link | raw 2026-12-21 |
| Vaga duplicada enviada | Aceita e sinaliza com aviso; o agente deve checar antes de enviar (decidido) | raw 2026-12-21 |
| Nova candidatura em vaga que já tem uma | Permitida, se a vaga permitir | raw 2026-12-21 |
| Claude marca candidatura como enviada | Permitido | raw 2026-12-21 |
| Claude marca vaga como descartada | Permitido com motivo; usuário confirma no hub | raw 2026-12-21 |

## Contradições e incertezas
> [!CAUTION] Ambiguidade a confirmar: "um perfil por fase" foi entendido como um perfil de critério ativo por vez.
> Abertos: ver [[modelo-de-dominio]]. Depois de `enviada`, o conteúdo do CV fica congelado; a aparência acompanha o template ([[2026-12-21-template-de-cv-no-mcp]]).

## Testes esperados
- T1: Dada uma vaga aprovada, quando uma candidatura é registrada nela, então a vaga continua aprovada, e só vira candidatada quando a candidatura é marcada como enviada.
- T2: Dada uma candidatura pendente, quando alguém tenta passá-la para entrevista, então a mudança é recusada.
