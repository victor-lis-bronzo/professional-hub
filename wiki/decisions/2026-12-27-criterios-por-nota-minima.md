---
title: "Critérios por nota mínima em cada ponto, com o encaixe calculado pelo hub"
type: decision
status: active
tags: [decisao, vagas, integracoes]
sources: []
related: [criterios-em-fluxo, modelo-de-dominio, integracoes-e-mcp]
supersedes: ""
created: 2026-12-27
updated: 2026-12-27
---

# Critérios por nota mínima em cada ponto, com o encaixe calculado pelo hub

## Contexto
O agente recebia todos os critérios como um conjunto só. Não dava para dizer "empresa grande primeiro, média também serve", nem para impedir que uma empresa famosa com horário ruim entrasse.

## Decisão
- **Papel do critério** (`role`): `obrigatorio` ou `tamanho`. O obrigatório pode ter nota mínima de horário, benefícios e reputação; com mais de um em uso, vale o maior mínimo. O de tamanho só ordena (`shows_first`).
- **Um cálculo só** (`internal/store/fit.go`), a cada leitura: mudar um mínimo ou uma nota atualiza a fila na hora. O hub recusa no registro a vaga abaixo do mínimo.
- **Grupos:** `primeiro`, `depois`, `confirmar`, `abaixo` e `unico` (sem tamanho em uso).
- **Notas:** reputação usa a nota de qualidade que já existia; horário e benefícios são novas. Sem nota e com texto quer dizer "sem dado". O agente não troca uma nota que o usuário corrigiu.
- **Motivo da entrada** (`entry_decision`): notas e mínimos do dia do registro, gravados uma vez e nunca reescritos.
- **Agente edita critérios** com `salvar_criterio` e o escopo `criterios:escrever`, que nunca vem marcado. Cada mudança guarda autor e motivo; só a última pode ser desfeita.
- **Aba antiga:** campo novo ausente mantém o valor guardado, e salvar sobre uma versão que já mudou é recusado.

## Consequências
- Sem nota mínima e sem tamanho em uso, a fila funciona como antes.
- Vaga que já estava no hub e fica abaixo do mínimo não some: vai para o grupo "Abaixo do mínimo".
- Vagas antigas ficam em "Falta confirmar" até o agente avaliar os três pontos.

## Alternativas consideradas
| Alternativa | Por que não |
|---|---|
| Média ponderada dos pontos | Uma reputação alta esconderia um horário ruim |
| Guardar o encaixe na vaga | Ficaria velho a cada mudança de critério |
| Notas guardadas na empresa | Fica para depois: a mesma empresa pode ter times diferentes |

## Origem
- Pedido do usuário em 2026-12-27, com o desenho aprovado antes.
