---
title: "O que o usuário quer ver"
type: concept
status: active
tags: [vagas]
sources: []
related: ["[[2026-12-31-busca-em-lotes-auditaveis]]", "[[plano-da-busca]]"]
created: 2026-12-31
updated: 2026-12-31
---

# O que o usuário quer ver

As quatro escolhas que decidem o que o hub corta: área, nível, contrato e onde.

Ainda não construído: peça 2.2 do [[plano-da-busca]].

## Regras
| Escolha | Opções, nesta ordem | Valor no hub |
|---|---|---|
| Área | Desenvolvimento, Dados, Testes e automação, Infraestrutura, Suporte, Produto e design | `desenvolvimento`, `dados`, `testes`, `infraestrutura`, `suporte`, `produto` |
| Nível | Estágio, Júnior, Pleno, Sênior, Liderança | `estagio`, `junior`, `pleno`, `senior`, `lideranca` |
| Contrato | CLT, Estágio, PJ, Temporário | `clt`, `estagio`, `pj`, `temporario` |
| Onde | Remoto, Híbrido, Presencial | `remoto`, `hibrido`, `presencial` |
| Cidades | texto livre; valem para híbrido e presencial | lista; vazia = qualquer cidade do Brasil |

- É um registro único por usuário. Não se apaga nem se desliga.
- **Antes de o usuário salvar pela primeira vez, o hub corta exatamente o que corta hoje** (nível acima do alvo, contrato, modalidade e fora do Brasil, conforme os critérios em uso). A tela abre com as opções equivalentes já marcadas, todas as áreas marcadas e o aviso "Confira e salve".
- Vaga fora do Brasil continua cortada, como hoje, em "longe demais".
- Os textos dos outros critérios continuam valendo para o Claude. Eles não cortam nada no hub.
- Toda mudança guarda antes, depois, data e autor, com desfazer.

## Testes esperados
- T1: Dado que o usuário nunca salvou, quando o hub lê as escolhas, então elas equivalem aos cortes de hoje, com todas as áreas marcadas.
- T2: Dado um grupo sem nenhuma opção, quando o usuário salva, então o hub recusa e diz qual grupo falta, como "Marque ao menos uma área".
- T3: Dada uma mudança salva, quando o usuário desfaz, então os valores anteriores voltam e o histórico guarda os dois passos.
- T4: Dado que o usuário pediu na conversa, quando o agente muda um campo, então os outros campos continuam iguais e o autor fica como agente.
- T5: Dados dois usuários, quando um muda as escolhas, então as do outro não mudam.
