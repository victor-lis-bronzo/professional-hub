---
title: "Só enviar um currículo que passou por uma revisão de triagem automática"
type: requirement
id: REQ-009
priority: must
status: active
rules: ["[[br-029-uma-candidatura-so-e-enviada-com-revisao-aprovada]]", "[[br-030-so-o-usuario-aceita-lacuna]]", "[[br-031-curriculo-alterado-perde-a-revisao]]"]
tags: [business]
sources: []
related: ["[[catalog]]"]
created: 2026-12-26
updated: 2026-12-26
---

# REQ-009 — Só enviar um currículo que passou por uma revisão de triagem automática

## Necessidade
**Como** [[usuario]], **eu preciso** ver o que a revisão do currículo achou e só enviar quando estiver aprovado, **para** não entregar um currículo que a triagem da empresa reprovaria por algo que dava para corrigir.

## Critérios
Oito, em três perguntas:
- **O programa consegue ler?** texto inteiro e na ordem, uma página, contato, seções e datas.
- **Combina com a vaga?** idioma, palavras-chave, exigências que eliminam.
- **É verdade?** fiel ao perfil, no nível real do usuário.

Uma nota de 0 a 100 mostra quanto do arquivo a triagem consegue ler. Ela orienta e não impede o envio.

Um termo que o usuário está estudando poderia estar no currículo: ele escolhe incluir, no nível real, ou deixar fora.

## Regras relacionadas
- [[br-029-uma-candidatura-so-e-enviada-com-revisao-aprovada]]
- [[br-030-so-o-usuario-aceita-lacuna]]
- [[br-031-curriculo-alterado-perde-a-revisao]]

## Critérios de aceite

### Critério 1
- **Dado** um currículo com algo a corrigir
- **Quando** o usuário abre a candidatura
- **Então** vê o que falta e não consegue marcá-la como enviada.

### Critério 2
- **Dado** um currículo em que só restam lacunas
- **Quando** o usuário aceita cada uma
- **Então** a candidatura fica apta para envio.

## Fora de escopo
- Garantir a aprovação: cada empresa configura a triagem do seu jeito.
