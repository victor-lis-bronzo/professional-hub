---
title: "Cortar só o que o anúncio diz e o usuário não quer"
type: task
status: in_progress
vertical: "integracoes"
priority: high
github_issue: 202
implements: [BR-047, BR-048]
depends_on: ["[[criterios-do-que-quero-ver]]"]
related: ["[[2026-12-31-busca-em-lotes-auditaveis]]", "[[plano-da-busca]]", "[[br-047-anuncio-com-opcao-desmarcada-e-cortado]]", "[[br-048-titulo-em-duvida-fica-visivel]]"]
created: 2026-12-31
updated: 2026-12-31
---

# Cortar só o que o anúncio diz e o usuário não quer

## Contexto
Peça 2.3 de [[plano-da-busca]], issue #202. A issue tem o passo a passo e o contrato; esta página guarda o que foi pedido e o que foi entregue. Marcado aparece, desmarcado é cortado, e informação ausente nunca corta.

Especificação: [[br-047-anuncio-com-opcao-desmarcada-e-cortado]], [[br-048-titulo-em-duvida-fica-visivel]].

## Critérios de aceite
- [ ] Todo teste esperado abaixo existe, tem o identificador no nome e passa.
- [ ] Uma vaga fora do Brasil continua sendo cortada, como "lugar".
- [ ] Nenhuma vaga que hoje passa com as mesmas escolhas é cortada pela palavra de uma área marcada.
- [ ] Os dados de um dono nunca aparecem para outro.

## Testes esperados
- `BR-047/E1`: Dado que o usuário marcou Júnior e Pleno, quando o hub lê "Desenvolvedor Sr", então a vaga é cortada, com o motivo "O título diz 'Sr', nível que você não marcou".
- `BR-047/E2`: Dado que o usuário marcou Pleno e não marcou Sênior, quando o hub lê "Desenvolvedor Pleno/Sênior", então a vaga continua, porque Pleno está marcado.
- `BR-047/E3`: Dado que PJ está desmarcado e o anúncio não fala do contrato, quando o hub lê a vaga, então a vaga continua, com o contrato como "não informado".
- `BR-047/E4`: Dado que só CLT está marcado e o anúncio diz apenas "contratação PJ", quando o hub lê a vaga, então a vaga é cortada, com o motivo do contrato.
- `BR-047/E5`: Dado que o usuário aceita trabalho presencial só em São Paulo, quando o hub lê uma vaga presencial em Recife, então a vaga é cortada, com o motivo do lugar.
- `BR-047/E6`: Dado que o usuário marcou Remoto e Híbrido em São Paulo, quando o hub lê uma vaga híbrida em São Paulo, então a vaga continua.
- `BR-048/E1`: Dado que o usuário marcou Desenvolvimento, quando o hub lê "Programa de Estágio 2027", então a vaga aparece no grupo "O título não diz se serve".
- `BR-048/E2`: Dado que Suporte está desmarcado, quando o hub lê "Analista de Suporte ao Cliente", então a vaga é cortada, porque o título diz "Suporte".
- `BR-048/E3`: Dado que Desenvolvimento está marcado e Suporte não, quando o hub lê "Desenvolvedor para Suporte", então a vaga continua, porque uma das áreas está marcada.

## Arquivos previstos
- `internal/collector/filter.go`
- `internal/collector/facts.go`
- `internal/collector/runner.go`
- `internal/store/collection.go`
- `internal/collector/collector_test.go`
- `internal/collector/regras_test.go`
- `internal/collector/testdata/`

## Fora do escopo
- Reaplicar nas vagas já lidas (#204).
- Qualquer modelo de linguagem.
