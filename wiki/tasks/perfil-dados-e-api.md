---
title: "Guardar o perfil e servi-lo à interface"
type: task
status: done
vertical: "base"
priority: high
depends_on: []
implements: [BR-026, BR-028, REQ-008]
github_issue: 61
related: ["[[2026-12-26-perfil-no-hub]]"]
created: 2026-12-26
updated: 2026-12-26
---

# Guardar o perfil e servi-lo à interface

## Contexto e Objetivo
Camada de dados e API do perfil. Decisão: [[2026-12-26-perfil-no-hub]].

## Critérios de aceite
- [x] Categorias, itens, histórico e dúvidas, todos com dono
- [x] Importar duas vezes não repete nem desfaz o que o usuário mudou
- [x] Desfazer uma importação inteira
- [x] Lixeira e retenção
- [x] Rotas em `/api/profile`
- [x] Testes, com isolamento por dono

## Entrega
- Migração 0014; `internal/store/profile.go` (categorias e itens), `profile_agent.go` (gravação do agente, dúvidas e importações), `profile_export.go`; rotas em `internal/api/profile.go`.
- **Referência estável (`ref`):** identifica o item entre importações. Sem ela, sai da categoria e do título.
- **Número sem prova:** qualquer número novo no título ou texto sem prova vira dúvida. Datas, endereços e nomes como EC2 não contam. Regras de publicação ficam de fora.
- **Apagado de vez:** fica só o hash da referência, para uma importação não trazer o item de volta.
- **Lixeira sem MFA:** o item volta com um clique, então não pede confirmação reforçada.
