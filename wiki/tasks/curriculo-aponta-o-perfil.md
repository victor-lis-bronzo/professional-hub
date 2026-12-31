---
title: "Ligar cada afirmação do currículo ao item do Perfil"
type: task
status: in_progress
vertical: "vagas"
priority: high
github_issue: 196
implements: [BR-045]
depends_on: []
related: ["[[2026-12-31-busca-em-lotes-auditaveis]]", "[[plano-da-busca]]", "[[br-045-afirmacao-do-curriculo-aponta-a-origem]]"]
created: 2026-12-31
updated: 2026-12-31
---

# Ligar cada afirmação do currículo ao item do Perfil

## Contexto
Peça 1.4 de [[plano-da-busca]], issue #196. A issue tem o passo a passo e o contrato; esta página guarda o que foi pedido e o que foi entregue. Com muitos currículos feitos de uma vez, o hub mostra o que está sem prova, em vez de pedir que o usuário leia cada linha.

Especificação: [[br-045-afirmacao-do-curriculo-aponta-a-origem]].

## Critérios de aceite
- [ ] Todo teste esperado abaixo existe, tem o identificador no nome e passa.
- [ ] A recusa cita todas as afirmações com problema, e não só a primeira.
- [ ] A migração roda em um banco com dados e em um vazio, sem perder nada.
- [ ] Os dados de um dono nunca aparecem para outro.

## Testes esperados
- `BR-045/E1`: Dado que o perfil tem o item "Serviço de pedidos em Go", quando o agente escreve "Criei o Serviço de pedidos em Go" e aponta esse item, então o currículo é aceito e a exigência "Go" mostra esse item como prova.
- `BR-045/E2`: Dado que o perfil não fala de Kubernetes, quando o agente escreve "Experiência com Kubernetes" sem apontar um item, então o currículo é recusado, com o trecho que ficou sem origem.
- `BR-045/E3`: Dado que o agente aponta um item que o usuário apagou do perfil, quando ele registra o currículo, então o currículo é recusado, com o trecho e o motivo.

## Arquivos previstos
- `internal/store/applications.go`
- `internal/store/profile.go`
- `internal/mcpserver/mcpserver.go`
- `internal/mcpserver/cv_tailoring.go`
- `internal/db/migrations/` (next free number)
- `internal/mcpserver/regras_curriculo_test.go`

## Fora do escopo
- Julgar se a frase está bem escrita.
- Mostrar isso na tela (#198).
