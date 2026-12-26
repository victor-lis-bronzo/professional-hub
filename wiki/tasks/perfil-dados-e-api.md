---
title: "Guardar o perfil e servi-lo à interface"
type: task
status: planned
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
- [ ] Categorias, itens, histórico e dúvidas, todos com dono
- [ ] Importar duas vezes não repete nem desfaz o que o usuário mudou
- [ ] Desfazer uma importação inteira
- [ ] Lixeira e retenção
- [ ] Rotas em `/api/profile`
- [ ] Testes, com isolamento por dono
