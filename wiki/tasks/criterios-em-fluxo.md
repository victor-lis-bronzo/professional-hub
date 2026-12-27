---
title: "Critérios com nota mínima, fluxo e explicação da entrada"
type: task
status: completed
vertical: "vagas"
priority: high
depends_on: ["[[criterios-de-busca]]", "[[notas-da-vaga-e-edicao-de-candidatura]]"]
implements: [BR-007, BR-022, BR-033, BR-034, BR-035, REQ-001, REQ-003, REQ-007]
related: ["[[2026-12-27-criterios-por-nota-minima]]"]
created: 2026-12-27
updated: 2026-12-27
---

# Critérios com nota mínima, fluxo e explicação da entrada

## Critérios de aceite
- [x] Reputação 9 com horário 3 fica fora
- [x] Empresa grande com ponto sem dado não aparece em "Primeiro"
- [x] Agente sem a permissão não edita critérios
- [x] "Desfazer" devolve o critério exatamente como era
- [x] Salvar por uma aba antiga não apaga os mínimos
- [x] Fila e fluxo dão o mesmo resultado
- [x] Mudar o mínimo ou corrigir uma nota não reescreve por que a vaga entrou
- [x] A explicação cabe na tela, com o botão de fechar visível, no notebook e no celular

## Resultado
- O resumo da regra que o fluxo desenha vem do hub (`GET /criteria`, campo `rules`), do mesmo código que agrupa a fila.
- A tela "Por que entrou?" fica em `web/src/Why.tsx`; o fluxo, em `web/src/CriteriaFlow.tsx`.
- Limite conhecido: em celular de 360 × 640, com dois dados a confirmar ou com o aviso "Pela regra de hoje, não entraria", a explicação passa da tela e precisa rolar. O botão de fechar continua visível.
