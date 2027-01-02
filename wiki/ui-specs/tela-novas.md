---
title: "Decidir: novas"
type: ui-spec
status: active
tags: [ui]
sources: []
related: ["[[2026-12-31-busca-em-lotes-auditaveis]]", "[[plano-da-busca]]"]
created: 2026-12-31
updated: 2027-01-02
---

# Decidir: novas

O usuário vê o que chegou sem nota e, se quiser, diz o que interessa.

Construída na peça 3.4 do [[plano-da-busca]] (`web/src/NewJobs.tsx`, resumo em `web/src/FactSheet.tsx`). O resumo e a ordem vêm do hub ([[resumo-e-ordem-das-novas]]).

## Telas
| Tela | Onde | Marcação |
|---|---|---|
| [Novas](../../docs/design/busca/telas/Novas.png) | computador | [HTML](../../docs/design/busca/html/Novas.html) |
| [Novas-c](../../docs/design/busca/telas/Novas-c.png) | celular | [HTML](../../docs/design/busca/html/Novas-c.html) |
| [Nova-c](../../docs/design/busca/telas/Nova-c.png) | celular | [HTML](../../docs/design/busca/html/Nova-c.html) |
| [Interesse-c](../../docs/design/busca/telas/Interesse-c.png) | celular | [HTML](../../docs/design/busca/html/Interesse-c.html) |

Regras completas da área: [decidir](../../docs/design/busca/regras/decidir.md). Palavras: [lista](../../docs/design/busca/regras/palavras.md).

![Decidir: novas](../../docs/design/busca/telas/Novas.png)

## Textos e comportamento
Grupos, na ordem: Você tem interesse; As que mais combinam primeiro; O título não diz se serve; O Claude acha que não servem; Você disse que não servem. O número da aba conta só o segundo grupo.

| Lugar | Texto |
|---|---|
| Topo | `14 vagas novas`, `Ainda sem nota do Claude` |
| Linha | empresa, fatos e, em negrito, o motivo da posição |
| Vaga, em cima do título | `Porto Névoa. O hub achou hoje, 6h10` ou `O Claude achou hoje` |
| Barra | `Não serve` e `Tenho interesse`; no grupo de interesse, `Tirar da lista` |
| Avisos | `Marcada com interesse`, `Não serve mais` e `Voltou para Novas` (de uma cortada), com `Desfazer` |

## Como está na tela
- **Grupos:** interesse e "As que mais combinam primeiro" ficam abertos; este mostra 5 linhas e "Mostrar mais N". Os outros começam fechados. Depois dos cinco grupos há um grupo "Cortadas", com "Trazer de volta" ([[br-042-vaga-filtrada-pode-ser-recuperada]]), porque [[tela-cortadas]] só alcança o que uma busca cortou ao ler: a vaga cortada ao mudar os Critérios, e a cortada antes do registro das buscas, só volta por este grupo.
- **Depois de escolher:** abre a próxima do mesmo grupo; depois da última, a primeira do grupo. Grupo vazio: no computador abre a primeira que espera; no celular volta à lista. "Voltar para Novas" e "Trazer de volta" mantêm a vaga aberta.
- **Desfazer:** `POST /api/collected/{id}/undo` devolve a vaga como estava antes, também com a marca e o motivo do Claude. "Tirar da lista" não tem aviso. O "Desfazer" de "Trazer de volta" é `POST /api/collected/{id}/recover/undo`. A linha volta para a mesma posição sem esperar a lista nova, e uma segunda volta da mesma escolha é recusada.
- **Toque repetido:** quando o botão acionado some ou muda de lugar (fechar a vaga, "Mostrar mais", "Ocultar", "Desfazer", "Tentar de novo" e, no celular, abrir uma linha), por 0,6 s o segundo toque no mesmo ponto e o segundo Enter não valem.
- **Falha no envio:** a mensagem fica na barra, à vista, e a vaga continua.
- **Vazio, topo e leitura que falhou:** como em [[tela-estados]].

- **Alertas por e-mail:** quando um alerta para, um aviso aparece embaixo do aviso da busca do hub e antes dos grupos; a vaga que veio por e-mail diz de qual alerta, na linha e aberta. Textos e ordem em [[tela-alertas-avisos]] (`web/src/alertNotice.ts`).

## Estados, acessibilidade e tamanhos
Vazio, carregando, erro e avisos seguem [[tela-estados]]. Computador: lista à esquerda e item à direita. Até 1.000 px, um de cada vez; até 760 px, menu embaixo. Toque com 44 px ou mais.

## Testes esperados
- T1: Dadas 14 vagas comuns, 2 com interesse e 3 em dúvida, quando o usuário abre Novas, então a aba diz 14 e os outros grupos têm número próprio.
- T2: Dada uma vaga nova, quando o usuário toca em "Tenho interesse", então ela vai para o primeiro grupo, sem nota e sem chamar o Claude.
- T3: Dada uma vaga nova, quando o usuário toca em "Não serve" e em "Desfazer", então ela volta para a mesma posição.
- T4: Dada uma vaga que o Claude acha que não serve, quando o usuário abre o grupo, então a linha mostra o motivo e os dois botões funcionam.
- T5: Dada uma vaga cujo texto não foi separado, quando o usuário a abre, então o aviso aparece e o anúncio inteiro está na página.
- T6: Dada uma vaga nova, quando o usuário a abre, então não há nota nem título de opinião.
