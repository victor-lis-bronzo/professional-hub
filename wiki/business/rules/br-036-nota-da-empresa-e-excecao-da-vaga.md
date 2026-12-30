---
title: "A nota da empresa deve valer para todas as vagas dela, exceto quando uma vaga tem nota própria para aquele time"
type: business-rule
id: BR-036
rule_type: derivation
status: active
tags: [business]
sources: []
related: ["[[catalog]]", "[[br-033-nota-minima-em-cada-ponto]]", "[[br-037-critica-de-outro-setor-nao-barra]]"]
created: 2026-12-30
updated: 2026-12-30
---

# BR-036 — A nota da empresa deve valer para todas as vagas dela, exceto quando uma vaga tem nota própria para aquele time

## Enunciado
**A nota da empresa deve valer para todas as vagas dela, exceto quando uma vaga tem nota própria para aquele time.**

## Motivo de negócio
Horário, benefícios e reputação costumam valer para a empresa inteira. Quando um time foge à regra, a exceção vale só para aquela vaga, sem apagar o que se sabe sobre a empresa.

## Origem
- Conversa com o usuário em 2026-12-30

## Aplica-se a
- **Atores:** [[usuario]], [[agente-de-ia]]
- **Processos:** [[curadoria-de-vagas]]

## Exceções
- Uma correção feita pelo usuário na nota da empresa não pode ser sobrescrita pelo agente.
- A exceção da vaga exige evidência daquele time e não altera as outras vagas da mesma empresa.

## Exemplos

### Exemplo 1 — caminho feliz
- **Dado** que o mínimo é 7 em cada ponto e a Empresa Aurora tem horário 4, benefícios 8 e reputação 8
- **Quando** chega uma segunda vaga da Empresa Aurora sem nota própria
- **Então** ela herda as notas da empresa e fica abaixo do mínimo.

### Exemplo 2 — caso de borda (exceção da vaga)
- **Dado** que a Empresa Aurora tem horário 4 e mínimo 7
- **Quando** uma vaga do time de plataforma recebe nota própria de horário 9 com evidência daquele time
- **Então** só essa vaga sai do grupo "Abaixo do mínimo", e a nota da empresa e as outras vagas dela continuam em 4.

### Exemplo 3 — caso de borda (correção do usuário)
- **Dado** que o usuário corrigiu a nota de horário da Empresa Aurora para 5
- **Quando** o agente tenta atualizar essa nota para 9
- **Então** a nota da empresa continua 5 e o agente recebe um aviso.
