---
title: "Plano dos alertas por e-mail"
type: synthesis
status: active
tags: [planejamento, vagas, integracoes]
sources: []
related: ["[[2027-01-02-alertas-por-email-no-apps-script]]", "[[alertas-por-email]]", "[[codigo-do-apps-script]]"]
created: 2027-01-02
updated: 2027-01-02
---

# Plano dos alertas por e-mail

As peças de [[2027-01-02-alertas-por-email-no-apps-script]], na ordem em que podem ser feitas. **A situação de cada uma está na issue do GitHub**, que traz o código da peça no texto (`Plan code: A2.3`). Esta página não repete a situação.

## O que ler antes de qualquer peça
1. A decisão: [[2027-01-02-alertas-por-email-no-apps-script]].
2. O contrato: [[alertas-por-email]] (dados, rotas, situações) e [[codigo-do-apps-script]] (o que roda no Google).
3. As telas: [[tela-alertas]], [[tela-alertas-instalar]], [[tela-alertas-avisos]], com as imagens em `docs/design/alertas/`.
4. As regras: [[br-059-alerta-so-vale-depois-de-conferido]], [[br-060-email-so-sai-da-entrada-depois-de-recebido]], [[br-061-email-sem-vaga-nao-e-mexido]], [[br-062-alerta-que-falha-nao-para-os-outros]], [[br-063-vaga-de-email-passa-pelos-mesmos-cortes]].

A entrega de uma peça segue "Como uma peça é entregue" em [[plano-da-busca]]: testes primeiro, só o que a issue pede, e no mesmo PR a página passa de `draft` para `active`, com a tarefa em `wiki/tasks/`.

**Uma página coberta por várias peças** ([[alertas-por-email]], [[codigo-do-apps-script]], [[tela-alertas]] e [[tela-alertas-avisos]]) fica em `draft` até a última. A [[tela-alertas-instalar]] tem uma peça só (A3.3), que já a ativa. Cada peça lista em `wiki/tasks/` os testes que fez, em uma seção "Testes já feitos", **fora** de "Rastreabilidade de testes" (`rastreabilidade.mjs` recusa linha de página em `draft`). A última peça da página ativa a página e passa todas para "Rastreabilidade de testes".

## Ordem
```mermaid
flowchart LR
  A11[A1.1 Prova<br/>com e-mails reais] --> A21[A2.1 Tabelas] & A22[A2.2 Leitor] & A24[A2.4 Parte fixa]
  A21 --> A23[A2.3 Chave] --> A26[A2.6 Receber vagas]
  A21 & A22 & A24 --> A25[A2.5 Código e versões]
  A25 --> A26
  A25 & A26 --> A27[A2.7 Rotas da tela]
  A25 & A27 --> A28[A2.8 Ferramentas do Claude]
  A27 --> A31[A3.1 Lista] --> A32[A3.2 Alerta] --> A33[A3.3 Instalar]
  A31 --> A34[A3.4 Novas e Acesso] & A35[A3.5 Buscas]
  A28 & A32 & A33 & A34 & A35 --> A41[A4.1 Prova<br/>de ponta a ponta]
```

## Etapa A1: A prova
| Peça | Título da issue | Depende de | Regras e telas |
|---|---|---|---|
| A1.1 | spike(alerts): prove the job links and the Apps Script behavior with real e-mails | permissão do usuário | [[alertas-por-email]] |

**Nada mais começa antes dela.** Se as vagas não tiverem link próprio, o contrato muda.

## Etapa A2: O hub
| Peça | Título da issue | Depende de | Regras e telas |
|---|---|---|---|
| A2.1 | feat(alerts): store e-mail alerts and compute their state | A1.1 | [[alertas-por-email]] T1, T11, T14; [[br-059-alerta-so-vale-depois-de-conferido]] |
| A2.2 | feat(alerts): check and test an alert reader safely | A1.1 | [[codigo-do-apps-script]] T1, T2, T3 |
| A2.3 | feat(auth): a key that only delivers alert jobs, with a safe swap | A2.1 | [[alertas-por-email]] T9, T10 |
| A2.4 | feat(alerts): the fixed part of the Apps Script | A1.1 | [[codigo-do-apps-script]] T7 a T11 |
| A2.5 | feat(alerts): build one script with a version | A2.1, A2.2, A2.4 | [[codigo-do-apps-script]] T4, T5, T6; [[alertas-por-email]] T16 |
| A2.6 | feat(alerts): receive jobs from e-mails | A2.3, A2.5 | [[alertas-por-email]] T2 a T8, T12, T13, T15; BR-060 a BR-063 |
| A2.7 | feat(api): routes for the alerts screen | A2.5, A2.6 | [[alertas-por-email]] |
| A2.8 | feat(mcp): let Claude create and fix an e-mail alert | A2.5, A2.7 | [[alertas-por-email]]; [[req-013-receber-as-vagas-dos-alertas-por-email]] |

## Etapa A3: As telas
| Peça | Título da issue | Depende de | Regras e telas |
|---|---|---|---|
| A3.1 | feat(web): the e-mail alerts list, its help and its place in Mais | A2.7 | [[tela-alertas]], [[tela-alertas-avisos]] |
| A3.2 | feat(web): open an alert, check what Claude read and choose what happens to the e-mail | A3.1 | [[tela-alertas]] |
| A3.3 | feat(web): install the script, swap the key and restart it | A3.2 | [[tela-alertas-instalar]] |
| A3.4 | feat(web): show alert problems in Novas and the alerts key in Acesso | A3.1 | [[tela-alertas-avisos]] |
| A3.5 | feat(web): show e-mail readings in Buscas | A3.1, A2.6 | [[tela-alertas-avisos]] |

## Etapa A4: No ar
| Peça | Título da issue | Depende de | Regras e telas |
|---|---|---|---|
| A4.1 | test(alerts): first real installation, from Claude to Novas | todas | [[req-013-receber-as-vagas-dos-alertas-por-email]] |

## O que pode andar junto
- Depois da A1.1: A2.1, A2.2 e A2.4 não mexem nos mesmos arquivos.
- A2.8 entra depois da A2.7, porque usa o que ela cria.
- A3.3 entra depois da A3.2: as duas mexem na mesma tela.
- A3.4 e A3.5 são independentes das duas.

## O que espera uma decisão do usuário
- **Ler alguns e-mails de verdade** para a A1.1. Nada deles vai para o repositório.
- **O que fazer se não houver link por vaga**, ou se ele mudar a cada e-mail: as propostas estão em [[alertas-por-email#O que muda conforme a prova dos links]].
- **Aceitar a permissão do Google** na A4.1, na conta do próprio usuário.
