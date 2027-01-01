---
title: "Uma vaga lida pelo hub deve ser cortada quando o anúncio diz uma área, um nível, um contrato ou um lugar que o usuário não marcou"
type: business-rule
id: BR-047
rule_type: derivation
status: active
tags: [business]
sources: []
related: ["[[catalog]]", "[[2026-12-31-busca-em-lotes-auditaveis]]", "[[br-041-coletor-nao-inventa-fato]]", "[[br-042-vaga-filtrada-pode-ser-recuperada]]", "[[br-022-criterios-em-uso-ligados-ou-ocultos]]"]
created: 2026-12-31
updated: 2026-12-31
---

# BR-047 — Uma vaga lida pelo hub deve ser cortada quando o anúncio diz uma área, um nível, um contrato ou um lugar que o usuário não marcou

## Enunciado
**Uma vaga lida pelo hub deve ser cortada quando o anúncio diz uma área, um nível, um contrato ou um lugar que o usuário não marcou.**

## Motivo de negócio
O usuário entende a regra em uma frase: marcado aparece, desmarcado é cortado. Assim ele sabe por que uma vaga não apareceu e como mudar isso.

## Origem
- Conversa com o usuário em 2026-12-31, sobre a busca de vagas e os currículos das aprovadas ([[2026-12-31-busca-em-lotes-auditaveis]])

## Aplica-se a
- **Atores:** [[usuario]]
- **Processos:** [[curadoria-de-vagas]]

## Exceções
- **Informação ausente nunca corta:** se o anúncio não diz o nível, o contrato ou o lugar, a vaga continua ([[br-041-coletor-nao-inventa-fato]]).
- **Mais de uma opção no anúncio:** a vaga continua se ao menos uma estiver marcada.
- **Vaga que o usuário já marcou, decidiu ou trouxe de volta:** não é cortada.

## Exemplos

### Exemplo 1 — caminho feliz
- **Dado** que o usuário marcou Júnior e Pleno
- **Quando** o hub lê "Desenvolvedor Sr"
- **Então** a vaga é cortada, com o motivo "O título diz 'Sr', nível que você não marcou".

### Exemplo 2 — caso de borda (dois níveis)
- **Dado** que o usuário marcou Pleno e não marcou Sênior
- **Quando** o hub lê "Desenvolvedor Pleno/Sênior"
- **Então** a vaga continua, porque Pleno está marcado.

### Exemplo 3 — informação ausente
- **Dado** que PJ está desmarcado e o anúncio não fala do contrato
- **Quando** o hub lê a vaga
- **Então** a vaga continua, com o contrato como "não informado".

### Exemplo 4 — contrato
- **Dado** que só CLT está marcado e o anúncio diz apenas "contratação PJ"
- **Quando** o hub lê a vaga
- **Então** a vaga é cortada, com o motivo do contrato.

### Exemplo 5 — lugar
- **Dado** que o usuário aceita trabalho presencial só em São Paulo
- **Quando** o hub lê uma vaga presencial em Recife
- **Então** a vaga é cortada, com o motivo do lugar.

### Exemplo 6 — híbrido aceito
- **Dado** que o usuário marcou Remoto e Híbrido em São Paulo
- **Quando** o hub lê uma vaga híbrida em São Paulo
- **Então** a vaga continua.
