---
title: "Decidir com a opinião primeiro e grupos simples"
type: task
status: in_progress
vertical: "vagas"
priority: high
github_issue: 212
implements: []
depends_on: ["[[ui-candidaturas-falta-enviar]]", "[[ui-nomes-e-enderecos]]"]
related: ["[[2026-12-31-busca-em-lotes-auditaveis]]", "[[plano-da-busca]]", "[[tela-para-decidir]]"]
created: 2026-12-31
updated: 2026-12-31
---

# Decidir com a opinião primeiro e grupos simples

## Contexto
Peça 3.2 de [[plano-da-busca]], issue #212. A issue tem o passo a passo e o contrato; esta página guarda o que foi pedido e o que foi entregue. Ler a opinião, olhar as três notas, aprovar ou descartar.

Especificação: [[tela-para-decidir]].

## Critérios de aceite
- [ ] Todo teste esperado abaixo existe, tem o identificador no nome e passa.
- [ ] As telas batem com as imagens em 1440 px e 390 px, sem a página vazar para o lado, e funcionam pelo teclado.
- [ ] Nenhuma palavra da lista "Nunca apareçam na tela" fica visível.
- [ ] Os dados de um dono nunca aparecem para outro.

## Rastreabilidade de testes
| Teste | Arquivo | Estado | Nota |
|---|---|---|---|
| `tela-para-decidir/T1` | `web/checks/decidir.mjs` | green | a aba soma os quatro primeiros grupos |
| `tela-para-decidir/T2` | `web/checks/decidir.mjs` | green | sai, a próxima abre, "Desfazer" devolve |
| `tela-para-decidir/T3` | `web/checks/decidir.mjs` | green | Enter ou toque repetido não decide; o grupo é calculado na leitura; também em `internal/store/decidir_test.go` |
| `tela-para-decidir/T4` | `web/checks/decidir.mjs` | green | "sem nota" e "Aprovar" funciona |
| `tela-para-decidir/T5` | `web/checks/decidir.mjs` | green | 8 a 10, 6 e 7, até 5 |
| `tela-para-decidir/T6` | `web/checks/decidir.mjs` | green | "Manter na lista"; Enter ou toque repetido não descarta |
| `tela-para-decidir/T7` | `web/checks/decidir.mjs` | green | as duas frases |
| `BR-006/E1` | `web/checks/decidir.mjs` | green | aviso de possível repetição, com link para a outra vaga |

## Arquivos previstos
- `web/src/Jobs.tsx`
- `web/src/Ratings.tsx`
- `web/src/Why.tsx`
- `web/src/styles.css`
- `internal/api/api.go`
- `internal/store/jobs.go`
- `web/checks/fila-textos.mjs`
- `web/checks/decisao-repetida.mjs`
- `web/checks/empresas-vaga.mjs`

## Fora do escopo
- O grupo das empresas abaixo do mínimo (#213).
- Novas (#219).
