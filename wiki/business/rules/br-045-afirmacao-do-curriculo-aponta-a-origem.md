---
title: "Toda experiência, habilidade ou resultado escrito no currículo deve apontar o item do perfil que o comprova"
type: business-rule
id: BR-045
rule_type: constraint
status: active
tags: [business]
sources: []
related: ["[[catalog]]", "[[2026-12-31-busca-em-lotes-auditaveis]]", "[[br-017-curriculo-so-com-fatos-do-dossie]]", "[[br-015-agente-nao-inventa-informacao]]"]
created: 2026-12-31
updated: 2026-12-31
---

# BR-045 — Toda experiência, habilidade ou resultado escrito no currículo deve apontar o item do perfil que o comprova

## Enunciado
**Toda experiência, habilidade ou resultado escrito no currículo deve apontar o item do perfil que o comprova.**

## Motivo de negócio
Com muitos currículos feitos de uma vez, o usuário não consegue reler cada linha. A origem mostra na hora o que não tem prova.

## Origem
- Conversa com o usuário em 2026-12-31, sobre a busca de vagas e os currículos das aprovadas ([[2026-12-31-busca-em-lotes-auditaveis]])

## Aplica-se a
- **Atores:** [[agente-de-ia]], [[usuario]]
- **Processos:** [[montagem-do-curriculo]]

## Exceções
- Nome, contato e títulos das partes do currículo não precisam de origem.

## Exemplos

### Exemplo 1 — caminho feliz
- **Dado** que o perfil tem o item "Serviço de pedidos em Go"
- **Quando** o agente escreve "Criei o Serviço de pedidos em Go" e aponta esse item
- **Então** o currículo é aceito e a exigência "Go" mostra esse item como prova.

### Exemplo 2 — caso de borda (sem origem)
- **Dado** que o perfil não fala de Kubernetes
- **Quando** o agente escreve "Experiência com Kubernetes" sem apontar um item
- **Então** o currículo é recusado, com o trecho que ficou sem origem.

### Exemplo 3 — origem que não existe mais
- **Dado** que o agente aponta um item que o usuário apagou do perfil
- **Quando** ele registra o currículo
- **Então** o currículo é recusado, com o trecho e o motivo.
