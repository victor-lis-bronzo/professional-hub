---
title: "Interface no desenho Balcão, com a fila de decisões no topo"
type: decision
status: active
tags: [vagas]
sources: [raw/2026-12-25-escolha-do-design-balcao.md]
related: [2026-12-21-go-e-spa-react, ui-revisao-de-vagas, ui-acompanhamento-candidaturas, ui-celular-navegacao, ui-celular-lista-e-detalhe]
supersedes: ""
created: 2026-12-25
updated: 2026-12-25
---

# Interface no desenho Balcão, com a fila de decisões no topo

## Contexto
A interface tratava tudo como cadastro: abas por situação, lista e formulário. Não dizia quantas decisões esperavam pelo usuário, e o parecer do agente ficava longe dos botões. Cinco desenhos foram comparados.

## Decisão
O usuário escolheu a **opção A, Balcão**, em 2026-12-25. O hub abre com um número, uma fila e a vaga da vez já aberta, com o parecer do agente no topo; decidiu, a próxima aparece. Guia de identidade, componentes e navegação: `docs/design.md`.

- Só a apresentação mudou: regras de negócio, API e banco ficaram iguais.
- O descarte sugerido continua dependendo do usuário ([[br-011-descarte-sugerido-exige-motivo-e-confirmacao]]). A confirmação em lote mostra cada vaga com o motivo.
- "Com você", "com a empresa" e "encerradas" são só agrupamentos na tela das situações que já existem.
- Fontes servidas pelo hub, sem CDN. Sem service worker, como antes.

## Alternativas consideradas
| Alternativa | Por que não |
|---|---|
| B. Torra | Quadro da vaga à oferta; bom para muitas candidaturas, fraco com poucas |
| C. Dossiê | Parecer em forma de artigo; lento para muitas vagas |
| D. Espresso | Tabela e teclado; perde força no celular |
| E. Xícara | Uma carta por vez; fraco para ver tudo em andamento |

## Fora desta entrega
- Peças emprestadas de outras opções: a escala de torra por etapa (B) e o botão "Decidir em sequência" (E).
- Ideias que criam ou mudam regra, a decidir antes de qualquer código: agente aprender com descartes, aprovar já pedir o currículo, prazo de silêncio, voltar situação marcada por engano, anúncio fora do ar e nota por critério.

## Consequências
- ✅ Decidir no computador e no celular sem voltar à lista. ⚠️ Vaga e candidatura continuam em telas diferentes.

## Origem
- raw/2026-12-25-escolha-do-design-balcao.md
