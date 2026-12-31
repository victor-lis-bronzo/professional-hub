---
title: "Plano da busca, das empresas e dos currículos"
type: synthesis
status: active
tags: [planejamento, vagas]
sources: []
related: ["[[2026-12-31-busca-em-lotes-auditaveis]]"]
created: 2026-12-31
updated: 2026-12-31
---

# Plano da busca, das empresas e dos currículos

As peças de [[2026-12-31-busca-em-lotes-auditaveis]], na ordem em que podem ser feitas. **A situação de cada uma está na issue do GitHub**, que traz o código da peça no texto (por exemplo, `Plan code: 2.3`). Esta página não repete a situação.

## Como uma peça é entregue
1. Ler a issue inteira e as páginas que ela cita. Conferir se as dependências estão fechadas.
2. Escrever primeiro os testes, com o identificador no nome (`BR-047/E1`, `tela-novas/T2`), e vê-los falhar.
3. Implementar até passar, sem ir além do que a issue pede.
4. No mesmo PR: passar a página da regra ou da tela de `draft` para `active`, no arquivo, no [[catalog]] e no índice; criar a página em `wiki/tasks/` com a tabela de rastreabilidade; atualizar o log.
5. Se a issue, a regra e o desenho discordarem, parar e perguntar. Não escolher um dos dois.

Até lá, regras e telas ficam em `draft`: valem como decisão, mas o verificador de testes não as cobra.

## Ordem
```mermaid
flowchart LR
  E1[1. Currículos<br/>das aprovadas] --> E3
  E2[2. Leitura, cortes<br/>e registro] --> E3[3. Telas]
  E2 --> E4[4. As três<br/>conversas]
  E3 --> M{Medição<br/>de 14 dias}
  E4 --> M
  M -->|muitos títulos em dúvida| E5[5. Títulos<br/>lidos por IA]
  M -->|vale trazer mais vagas| E6[6. Sites e<br/>ajuste avançado]
```

As etapas 1 e 2 podem andar ao mesmo tempo. Peças que mexem no mesmo arquivo não: cada issue lista os seus.

## Etapa 1: Currículos das aprovadas
| Peça | Título da issue | Depende de | Regras e telas |
|---|---|---|---|
| 1.1 | feat(applications): list approved jobs that have no resume | nada | só o que está na issue |
| 1.2 | feat(applications): show resume progress and why one did not finish | 1.1 | [[br-046-curriculo-que-nao-terminou-aparece-com-motivo]] |
| 1.3 | feat(applications): accept everything a job is missing at once | nada | [[br-044-aceite-vale-para-o-que-o-usuario-viu]] |
| 1.4 | feat(cv): point each resume statement to its Profile item | nada | [[br-045-afirmacao-do-curriculo-aponta-a-origem]] |
| 1.5 | feat(web): Candidaturas shows what is left to send and what waits for a resume | 1.1, 1.2 | [[tela-candidaturas]] |
| 1.6 | feat(web): check and send a resume on the phone | 1.3, 1.4, 1.5 | [[tela-curriculo]] |
| 1.7 | feat(mcp): instructions to make every approved resume in one request | 1.1, 1.2, 1.4 | [[req-010-ter-os-curriculos-das-aprovadas-de-uma-vez]] |

## Etapa 2: Leitura, cortes e registro
| Peça | Título da issue | Depende de | Regras e telas |
|---|---|---|---|
| 2.1 | test(collector): count the platforms in use and check their terms | issue #102 | só o que está na issue |
| 2.2 | feat(criteria): store what the user wants to see | nada | [[criterios-de-corte]] |
| 2.3 | feat(collector): cut only what the ad clearly says the user does not want | 2.2 | [[br-047-anuncio-com-opcao-desmarcada-e-cortado]], [[br-048-titulo-em-duvida-fica-visivel]] |
| 2.4 | feat(collector): keep a record of each search | 2.3 | [[br-049-toda-busca-mostra-o-que-leu-e-o-que-saiu]] |
| 2.5 | feat(collector): apply a change of choices to jobs already read | 2.3, 2.4 | [[br-050-mudanca-de-criterio-nao-desfaz-decisao]] |
| 2.6 | refactor(collector): read every page once a day and drop the priority | nada | [[leitura-diaria]] |
| 2.7 | fix(collector): never show a partial reading as complete | nada | [[br-051-leitura-incompleta-nao-parece-completa]] |
| 2.8 | feat(collector): short summary and explained order for new jobs | 2.3 | [[resumo-e-ordem-das-novas]] |
| 2.9 | feat(collector): read any page with standard job data, and test it first | 2.7 | [[leitor-de-pagina]] |
| 2.10 | feat(collector): add the reader chosen in the platform study | 2.1, 2.7 | só o que está na issue |
| 2.11 | feat(collector): count the same job only once | 2.4 | [[br-052-mesma-vaga-aparece-uma-vez]] |
| 2.12 | feat(collector): start a search now, from the hub or from Claude | 2.4, 2.6, 2.7 | [[br-057-usuario-pode-buscar-a-qualquer-momento]], [[busca-a-pedido]] |
| 2.13 | feat(collector): let the user choose when the hub searches | 2.4, 2.6, 2.12 | [[br-058-usuario-escolhe-o-horario-da-busca]] |

## Etapa 3: Telas
| Peça | Título da issue | Depende de | Regras e telas |
|---|---|---|---|
| 3.1 | feat(web): one word for each thing, with new tabs and addresses | nada | [[tela-nomes-e-enderecos]] |
| 3.2 | feat(web): Decidir with the opinion first and simple groups | 1.5, 3.1 | [[tela-para-decidir]] |
| 3.3 | feat(web): decide jobs from companies below the minimum inside Decidir | 3.2 | [[tela-abaixo-do-minimo]] |
| 3.4 | feat(web): Novas, what arrived and has no score yet | 2.8, 3.1, 4.1 | [[tela-novas]] |
| 3.5 | feat(web): Acompanhadas, Todas and adding a company | 2.6, 2.7, 2.9, 3.1, 3.7 | [[tela-acompanhadas]] |
| 3.6 | feat(web): company page with my score on top and one layout for links | 2.6, 2.7, 3.1 | [[tela-empresa]] |
| 3.7 | feat(web): add a job page step by step | 2.9, 3.6 | [[tela-adicionar-pagina]] |
| 3.8 | feat(web): choose among the companies Claude suggested | 3.5, 4.3 | [[tela-sugeridas]] |
| 3.9 | feat(web): Buscas shows what was read and why the rest left | 2.4, 3.1, 4.2 | [[tela-buscas]] |
| 3.10 | feat(web): see cut jobs and bring one back | 3.4, 3.9 | [[tela-cortadas]] |
| 3.11 | feat(web): check 10 cut jobs a week | 3.10 | [[tela-conferir-cortes]] |
| 3.12 | feat(web): choose what I want to see, with the effect before saving | 2.2, 2.5, 3.1 | [[tela-criterios]] |
| 3.13 | refactor(web): finish Mais and remove the screens that were replaced | 3.3, 3.4, 3.5, 3.6, 3.8, 3.9, 3.10, 3.12 | [[tela-mais]] |
| 3.14 | fix(web): tell the truth when empty, loading, failed or done | 3.4, 3.5, 3.8, 3.9 | [[tela-estados]] |
| 3.15 | feat(web): search now and change the time, in Buscas | 2.12, 2.13, 3.9 | [[tela-buscar-agora]] |

## Etapa 4: As três conversas
| Peça | Título da issue | Depende de | Regras e telas |
|---|---|---|---|
| 4.1 | feat(jobs): interest, and jobs Claude thinks do not fit | nada | [[br-053-agente-nao-encerra-vaga-nova]] |
| 4.2 | feat(mcp): "Busca vagas para mim" in few and short calls | 2.4, 2.8, 4.1 | [[req-011-receber-as-melhores-vagas-novas]] |
| 4.3 | feat(companies): companies suggested by Claude, chosen by the user | 2.9 | [[br-054-so-o-usuario-escolhe-empresa-sugerida]], [[br-055-empresa-recusada-nao-volta]] |
| 4.4 | feat(mcp): "Dá uma varrida nas empresas" and add a named company | 2.4, 2.7, 2.9, 4.1, 4.3 | [[req-012-descobrir-e-acompanhar-empresas]] |
| 4.5 | test(jobs): measure 14 days of use and decide the next step | 3.11, 3.13, 4.2, 4.4 | só o que está na issue |

## Etapa 5: Títulos lidos por IA (condicional)
| Peça | Título da issue | Depende de | Regras e telas |
|---|---|---|---|
| 5.1 | test(collector): test a small model on titles the user labelled | 4.5 | só o que está na issue |
| 5.2 | feat(collector): read titles in doubt with the approved model | 5.1 | [[br-056-falha-na-triagem-de-titulo-nao-corta]] |

## Etapa 6: Sites e ajuste avançado (condicional)
| Peça | Título da issue | Depende de | Regras e telas |
|---|---|---|---|
| 6.1 | test(collector): choose which job sites may be read | 4.5 | só o que está na issue |
| 6.2 | feat(collector): read approved job sites | 2.11, 3.9, 6.1 | [[tela-sites]] |
| 6.3 | feat(collector): advanced settings for a page the test could not read | 2.9, 3.7, 4.5 | [[tela-ajuste-avancado]] |

## O que espera uma decisão do usuário
- **2.1:** qual plataforma ganha leitor, com a contagem e os termos na mão.
- **4.5:** seguir ou não para as etapas 5 e 6, com os números de 14 dias.
- **5.1 e 6.1:** aprovar o modelo e os sites.
