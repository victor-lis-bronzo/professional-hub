---
title: "Remover a marca de empresa-alvo"
type: task
status: completed
vertical: "vagas"
priority: medium
depends_on: ["[[empresas-notas-dados-e-migracao]]"]
implements: []
github_issue: 174
related: ["[[2026-12-30-empresas-watchlist-coletor]]"]
created: 2026-12-31
updated: 2026-12-31
---

# Remover a marca de empresa-alvo

## Contexto
Issue #174. O alvo só mudava ordem, grupos e filtro, mas parecia pedir uma busca. O usuário escolhe empresas de um jeito só: observando.

## Critérios de aceite
- [x] Depois da migração, a empresa que era alvo fica observada e mantém a prioridade; as outras não mudam.
- [x] Vagas com candidatura pendente continuam antes do corte de 100.
- [x] Nenhuma tela mostra "Alvo".

## Resultado
- Migração 0026: alvo vira observada, com o usuário como autor da mudança.
- A coluna `is_target` fica no banco, sem uso: o deploy que falha volta ao binário anterior, que ainda a lê. Pode sair em uma versão seguinte.
- Unir duplicadas mantém a observação se qualquer uma das duas for observada; entre duas observadas, vale a prioridade alta.
