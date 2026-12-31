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

## Testes esperados
- `tela-para-decidir/T1`: Dado vagas em cinco grupos, quando o usuário abre Decidir, então os grupos estão na ordem da especificação e a aba soma só os quatro primeiros.
- `tela-para-decidir/T2`: Dada uma vaga aberta, quando o usuário aprova, então ela sai de Decidir na hora, a próxima abre e o aviso traz "Desfazer".
- `tela-para-decidir/T3`: Dada uma vaga descartada há um mês, quando o usuário toca em "Voltar para decidir", então ela volta para o grupo que cabe a ela hoje.
- `tela-para-decidir/T4`: Dada uma vaga sem nota de benefícios, quando o usuário a abre, então o ponto diz "sem nota" e "Aprovar" funciona.
- `tela-para-decidir/T5`: Dadas notas 9, 6 e 4, quando o usuário abre as três, então os títulos são "Combina com você", "Combina em parte" e "Combina pouco".
- `tela-para-decidir/T6`: Dado um descarte sugerido, quando o usuário toca em "Manter na lista", então a sugestão some e a vaga volta ao grupo dela.
- `tela-para-decidir/T7`: Dada a última vaga decidida, quando a lista esvazia, então a tela diz "Você decidiu tudo" e oferece as duas frases para o Claude.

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
