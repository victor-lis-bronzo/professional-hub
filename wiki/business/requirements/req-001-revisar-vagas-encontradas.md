---
title: "Revisar com facilidade as vagas que o agente encontrou"
type: requirement
id: REQ-001
priority: must
status: active
rules: ["[[br-007-agente-so-envia-vagas-que-cumprem-criterio]]", "[[br-009-agente-confere-se-vaga-ja-existe]]", "[[br-011-descarte-sugerido-exige-motivo-e-confirmacao]]", "[[br-012-vaga-nova-comeca-para-revisar]]", "[[br-006-repeticao-so-avisa]]", "[[br-033-nota-minima-em-cada-ponto]]", "[[br-034-tamanho-so-ordena]]", "[[br-039-so-o-usuario-decide-a-vaga]]", "[[br-041-coletor-nao-inventa-fato]]", "[[br-042-vaga-filtrada-pode-ser-recuperada]]", "[[br-043-falha-de-leitura-fica-visivel]]"]
tags: [business]
sources:
  - raw/2026-12-21-pivot-claude-como-cerebro.md
  - raw/2026-12-21-respostas-dominio-e-seguranca.md
related: ["[[catalog]]"]
created: 2026-12-21
updated: 2026-12-31
---

# REQ-001 — Revisar com facilidade as vagas que o agente encontrou

## Necessidade
**Como** [[usuario]], **eu preciso** eu preciso ver só as vagas que cumprem meu critério, com a pesquisa sobre a empresa, e decidir se aprovo ou descarto, **para** eu escolher bem onde me candidatar.

## Regras relacionadas
- [[br-007-agente-so-envia-vagas-que-cumprem-criterio]] — O agente deve enviar ao hub apenas vagas que cumprem o critério de busca ativo.
- [[br-009-agente-confere-se-vaga-ja-existe]] — O agente deve conferir se a vaga já existe no hub antes de enviá-la.
- [[br-011-descarte-sugerido-exige-motivo-e-confirmacao]] — O agente que sugere o descarte de uma vaga deve informar o motivo, e o descarte só vale depois da confirmação do usuário.
- [[br-012-vaga-nova-comeca-para-revisar]] — Toda vaga enviada pelo agente deve começar na situação "para revisar".
- [[br-006-repeticao-so-avisa]] — O hub não pode impedir o registro de vaga, empresa ou candidatura que pareça repetida; deve apenas avisar.
- [[br-033-nota-minima-em-cada-ponto]] — O agente não pode enviar uma vaga cuja empresa fica abaixo da nota mínima em horário, benefícios ou reputação.
- [[br-034-tamanho-so-ordena]] — O tamanho da empresa deve apenas ordenar as vagas que passaram.
- [[br-039-so-o-usuario-decide-a-vaga]] — Só o usuário pode aprovar ou descartar uma vaga.
- [[br-041-coletor-nao-inventa-fato]] — O coletor não pode completar uma informação que o anúncio não traz.
- [[br-042-vaga-filtrada-pode-ser-recuperada]] — Uma vaga filtrada pelo coletor deve continuar disponível para o usuário recuperar.
- [[br-043-falha-de-leitura-fica-visivel]] — Uma falha na leitura de uma fonte de vagas deve ficar visível para o usuário.

## Critérios de aceite

### Critério 1
- **Dado** que o agente enviou 3 vagas que cumprem o critério
- **Quando** o usuário abre a revisão
- **Então** ele vê as 3 vagas "para revisar", cada uma com a pesquisa sobre a empresa.

### Critério 2
- **Dado** que o agente sugeriu descartar uma vaga
- **Quando** o usuário vê a sugestão
- **Então** ele vê o motivo e pode confirmar ou recusar.

### Critério 3
- **Dado** que uma vaga entrou com horário 7, benefícios 8 e reputação 9
- **Quando** o usuário a abre, mesmo já aprovada ou descartada
- **Então** ele vê as três notas, com o texto e a fonte de cada uma.

### Critério 4
- **Dado** que uma vaga entrou quando o mínimo de horário era 5, e hoje ele é 7
- **Quando** o usuário pergunta por que ela entrou
- **Então** ele vê as notas e os mínimos do dia da entrada e o aviso de que hoje ela não entraria.

## Fora de escopo
- Nada além do descrito acima por ora.
