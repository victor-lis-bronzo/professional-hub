---
title: "Conferir e enviar um currículo pelo celular"
type: task
status: in_progress
vertical: "vagas"
priority: high
github_issue: 198
implements: []
depends_on: ["[[aceitar-tudo-o-que-falta]]", "[[curriculo-aponta-o-perfil]]", "[[ui-candidaturas-falta-enviar]]"]
related: ["[[2026-12-31-busca-em-lotes-auditaveis]]", "[[plano-da-busca]]", "[[tela-curriculo]]"]
created: 2026-12-31
updated: 2026-12-31
---

# Conferir e enviar um currículo pelo celular

## Contexto
Peça 1.6 de [[plano-da-busca]], issue #198. A issue tem o passo a passo e o contrato; esta página guarda o que foi pedido e o que foi entregue. O usuário decide o que falta, vê o que mudou, baixa o PDF e marca como enviada, tudo no celular.

Especificação: [[tela-curriculo]].

## Critérios de aceite
- [ ] Todo teste esperado abaixo existe, tem o identificador no nome e passa.
- [ ] As telas batem com as imagens em 1440 px e 390 px, sem a página vazar para o lado, e funcionam pelo teclado.
- [ ] Nenhuma palavra da lista "Nunca apareçam na tela" fica visível.

## Rastreabilidade de testes
| Teste | Arquivo | Estado | Nota |
|---|---|---|---|
| `tela-curriculo/T1` | web/checks/curriculo-pronto.mjs | green |  |
| `tela-curriculo/T2` | web/checks/curriculo-pronto.mjs | green |  |
| `tela-curriculo/T3` | web/checks/curriculo-pronto.mjs | green |  |
| `tela-curriculo/T4` | web/checks/curriculo-pronto.mjs | green |  |
| `tela-curriculo/T5` | web/checks/curriculo-pronto.mjs | green |  |
| `tela-curriculo/T6` | web/checks/curriculo-pronto.mjs | green | A vaga virar candidatada é do hub: internal/store/store_test.go (BR-040) |
| `tela-curriculo/T7` | web/checks/curriculo-pronto.mjs | green |  |

## Arquivos previstos
- `web/src/Applications.tsx`
- `web/src/AtsReview.tsx`
- `web/src/PdfPreview.tsx`
- `web/src/pdf.ts`
- `web/checks/candidaturas.mjs`
- `web/checks/curriculo-pronto.mjs`
- `web/src/Resume.tsx` (novo), `web/src/ui.tsx`, `web/src/styles.css`, `web/src/Approved.tsx`, `web/src/api.ts`
- `internal/store/ats.go`: a revisão diz quando a decisão foi tomada (`accepted_at`)

## Fora do escopo
- Enviar qualquer coisa para a empresa: o usuário faz isso no site dela.
