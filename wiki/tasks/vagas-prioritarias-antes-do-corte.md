---
title: "Não perder vagas prioritárias no corte de 100"
type: task
status: completed
vertical: "vagas"
priority: medium
depends_on: ["[[agente-nao-aprova-vaga-no-store]]"]
implements: [REQ-001]
github_issue: 143
related: ["[[pipeline-de-vagas]]"]
created: 2026-12-30
updated: 2026-12-31
---

# Não perder vagas prioritárias no corte de 100

## Contexto
Issue #143. A lista traz as 100 vagas mais novas por situação; uma vaga antiga com currículo pronto, ou de empresa-alvo, pode sumir da tela.

## Critérios de aceite
- [x] Com 101 vagas para revisar, a mais antiga com candidatura pendente vem na lista que a tela recebe, no grupo "Currículo pronto, falta enviar".
- [x] O mesmo vale para uma vaga de empresa-alvo.
  - Mudou depois (#174): a marca de empresa-alvo foi removida, e só o currículo pronto passa na frente do corte. O critério fica como foi entregue.
- [x] A lista do agente (`consultar_vagas`) continua das mais novas para as mais antigas.

## Notas
- Só no servidor: a prioridade é um campo opcional de `JobFilter`, usado pela API da tela, aplicado antes do `LIMIT`.
- O limite de 100 e o aviso "100 ou mais" continuam.
- A API liga a prioridade só com `status=para_revisar`: a tela reordena essa lista, mas mostra aprovadas, descartadas e candidatadas na ordem do servidor.
- Testes (todos em `jobs_priority_test.go`):
  - `internal/store`: `TestVagaPrioritariaFicaAntesDoCorte` (101 vagas, com e sem a opção) e `TestOrdemDasVagasPrioritarias`.
  - `internal/api`: `TestTelaRecebeVagaPrioritariaAntiga` (101 vagas) e `TestVagasDecididasSeguemDasMaisNovas`.
  - `internal/mcpserver`: `TestConsultarVagasSegueDasMaisNovas` (101 vagas).
