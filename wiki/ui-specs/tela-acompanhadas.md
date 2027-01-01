---
title: "Empresas: acompanhadas, todas e adicionar"
type: ui-spec
status: active
tags: [ui]
sources: []
related: ["[[2026-12-31-busca-em-lotes-auditaveis]]", "[[plano-da-busca]]"]
created: 2026-12-31
updated: 2027-01-01
---

# Empresas: acompanhadas, todas e adicionar

O usuário vê o que é lido, o que precisa de atenção e adiciona uma empresa.

Peça 3.5 do [[plano-da-busca]] (issue #216), construída em `web/src/Companies.tsx`, `web/src/Watchlist.tsx` e `web/src/SourceDialog.tsx`.

## Telas
| Tela | Onde | Marcação |
|---|---|---|
| [Acompanhadas](../../docs/design/busca/telas/Acompanhadas.png) | computador | [HTML](../../docs/design/busca/html/Acompanhadas.html) |
| [Acompanhadas-c](../../docs/design/busca/telas/Acompanhadas-c.png) | celular | [HTML](../../docs/design/busca/html/Acompanhadas-c.html) |
| [Todas-c](../../docs/design/busca/telas/Todas-c.png) | celular | [HTML](../../docs/design/busca/html/Todas-c.html) |
| [Nova-empresa-c](../../docs/design/busca/telas/Nova-empresa-c.png) | celular | [HTML](../../docs/design/busca/html/Nova-empresa-c.html) |

Regras completas da área: [empresas](../../docs/design/busca/regras/empresas.md). Palavras: [lista](../../docs/design/busca/regras/palavras.md).

![Empresas: acompanhadas, todas e adicionar](../../docs/design/busca/telas/Acompanhadas.png)

## Textos e comportamento
Grupos de Acompanhadas: Precisam de atenção; O hub lê sozinho; Só quando você chamar o Claude. Sem filtro e sem prioridade.

| Lugar | Texto |
|---|---|
| Frase do topo | só as partes que existem: `O hub lê 24, 4 só com o Claude, 1 sem página` |
| Problemas | `Não consegui ler`, `Leitura pela metade`, `Falta a página de vagas` |
| Adicionar empresa | campos `Nome` e `Endereço da página de vagas`, marca `Acompanhar esta empresa`, botões `Cancelar` e `Continuar` |
| Nome repetido | `Você já tem esta empresa. Abrir?` |

Como ficou (o que o desenho não dizia ou o hub não tem como mostrar):

- A aba `Sugeridas` só aparece quando a tela existir. O link provisório `Ver o alcance da busca` saiu quando [[tela-buscas]] passou a existir.
- "O hub lê" conta a empresa com alguma página ativa de uma das três plataformas ([[leitura-diaria]]); "só com o Claude", a que só tem páginas que o hub não lê; "sem página", a sem página ativa, que entra em "Precisam de atenção". Os grupos somam o total de acompanhadas.
- Vazia quando costuma ter vagas e leitura atrasada ficam em "O hub lê sozinho", com a linha dizendo isso. Só os três problemas da tabela pedem atenção.
- "Última leitura boa" só aparece quando o hub guardou uma: página que já falhava quando o campo passou a existir sai sem a linha.
- Todas é de A a Z, sem filtro e sem nota solta. A linha diz o ponto abaixo do mínimo (`Horário 3, seu mínimo é 6`) ou o que falta saber, e se é acompanhada. Vaga barrada pelo mínimo não conta como "para decidir".
- Adicionar empresa: o nome é conferido antes; com endereço, o teste de [[tela-adicionar-pagina]] roda antes, e só a confirmação cria a empresa, a chave e a página. Sem nome: `Escreva o nome da empresa.` A caixa não pede mais o site da empresa.
- Quando a caixa fecha (também a de [[tela-adicionar-pagina]]), toque, clique e Enter não valem por um instante: a repetição não alcança a tela de trás nem reabre a caixa. Esc e Tab seguem valendo.

## Estados, acessibilidade e tamanhos
Vazio, carregando, erro e avisos seguem [[tela-estados]]. Computador: lista à esquerda e item à direita. Até 1.000 px, um de cada vez; até 760 px, menu embaixo. Toque com 44 px ou mais.

## Testes esperados
- T1: Dadas 24 empresas lidas pelo hub e 4 só pelo Claude, quando o usuário abre Empresas, então a frase do topo diz isso e as contas dos grupos somam 28.
- T2: Dada uma página que falhou, quando o usuário abre Empresas, então a empresa está em "Precisam de atenção", com a última leitura boa.
- T3: Dado um nome novo sem endereço, quando o usuário continua, então a empresa é criada e aparece com "Falta a página de vagas".
- T4: Dado um nome e um endereço, quando o usuário continua, então o teste roda antes, e a empresa só é criada quando ele confirma.
- T5: Dado um nome que já existe, quando o usuário continua, então nada é criado e a tela oferece abrir a empresa.
- T6: Dada uma empresa abaixo do mínimo, quando o usuário abre Todas, então a linha diz qual ponto ficou abaixo, sem número solto.
