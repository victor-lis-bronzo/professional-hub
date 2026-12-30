---
title: "Só o usuário pode liberar uma vaga barrada pela nota da empresa"
type: business-rule
id: BR-038
rule_type: constraint
status: active
tags: [business]
sources: []
related: ["[[catalog]]", "[[br-033-nota-minima-em-cada-ponto]]", "[[br-036-nota-da-empresa-e-excecao-da-vaga]]"]
created: 2026-12-30
updated: 2026-12-30
---

# BR-038 — Só o usuário pode liberar uma vaga barrada pela nota da empresa

## Enunciado
**Só o usuário pode liberar uma vaga barrada pela nota da empresa.**

## Motivo de negócio
Quando uma vaga combina muito com o perfil mas a empresa está abaixo do mínimo, a decisão de abrir exceção é pessoal e precisa ficar registrada com motivo.

## Origem
- Conversa com o usuário em 2026-12-30

## Aplica-se a
- **Atores:** [[usuario]], [[agente-de-ia]]
- **Processos:** [[curadoria-de-vagas]]

## Exceções
- Liberar uma vaga exige informar o motivo; ele fica como exceção daquela vaga, sem mudar a nota da empresa.

## Exemplos

### Exemplo 1 — caminho feliz
- **Dado** que uma vaga da Empresa Boreal com compatibilidade 8 foi barrada por horário 3 e está na lista para reavaliar
- **Quando** o usuário libera a vaga informando o motivo
- **Então** ela entra na fila "para revisar" com exceção marcada como do usuário.

### Exemplo 2 — caso de borda (sem motivo)
- **Dado** que uma vaga da Empresa Boreal está na lista para reavaliar
- **Quando** o usuário tenta liberar a vaga sem informar motivo
- **Então** o hub recusa e a vaga continua na lista para reavaliar.

### Exemplo 3 — caso de borda (agente)
- **Dado** que o agente encontra uma vaga barrada na lista para reavaliar
- **Quando** se verificam as ações disponíveis para o agente
- **Então** não existe ação para o agente liberar uma vaga barrada.
