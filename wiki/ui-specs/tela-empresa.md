---
title: "Página da empresa"
type: ui-spec
status: active
tags: [ui]
sources: []
related: ["[[2026-12-31-busca-em-lotes-auditaveis]]", "[[plano-da-busca]]"]
created: 2026-12-31
updated: 2026-12-31
---

# Página da empresa

Uma página só, com minha nota no topo e as páginas de vagas iguais à pesquisa.

Peça 3.6 do [[plano-da-busca]] (issue #214), construída.

## Telas
| Tela | Onde | Marcação |
|---|---|---|
| [Empresa](../../docs/design/busca/telas/Empresa.png) | computador | [HTML](../../docs/design/busca/html/Empresa.html) |
| [Empresa-c](../../docs/design/busca/telas/Empresa-c.png) | celular | [HTML](../../docs/design/busca/html/Empresa-c.html) |
| [Acompanhadas](../../docs/design/busca/telas/Acompanhadas.png) | computador | [HTML](../../docs/design/busca/html/Acompanhadas.html) |

Regras completas da área: [empresas](../../docs/design/busca/regras/empresas.md). Palavras: [lista](../../docs/design/busca/regras/palavras.md).

![Página da empresa](../../docs/design/busca/telas/Empresa.png)

## Textos e comportamento
Ordem: nome e site, minha nota, aviso de problema, chave Acompanhar, O que dizem dela, Páginas de vagas, Pesquisa da empresa, vagas e candidaturas.

| Lugar | Texto |
|---|---|
| Minha nota | `Minha nota 8` e `Mudar`; sem nota, `Dar minha nota` |
| Chave | `Acompanhar esta empresa` e uma frase: `O hub procura vagas nela todo dia`, `O Claude olha quando você pedir` ou `Falta a página de vagas` |
| Situação da página | `Lida hoje, 6h10. 12 vagas abertas, 2 novas`; as outras estão na folha de regras |
| Menu da página | `Testar agora`, `Trocar o endereço`, `Remover` |

Como ficou (o que o desenho não dizia ou o hub não tem como mostrar):

- A linha de um link da pesquisa mostra o endereço: o hub não guarda a data em que o link entrou.
- Uma página ativada ou desativada diz quem mudou, como antes ("Ativada pelo Claude"). A desativada troca "Testar agora" por "Ativar"; a que o hub não lê não oferece "Testar agora".
- "desde" no aviso vem do registro das buscas do hub. Sem registro da falha, ou se ela for mais antiga que as 150 buscas mais recentes que a tela percorre, o aviso sai sem a data.
- Uma página que o hub ainda não leu diz "A primeira leitura sai em alguns minutos" (ver [[leitura-diaria]]).
- Com a chave desligada, a frase é "O hub não procura vagas nela" e a página aparece como "Pausada".

Saem o formulário aberto "Adicionar fonte / Reconhecer", o nome do sistema que hospeda a página e a prioridade.

## Estados, acessibilidade e tamanhos
Vazio, carregando, erro e avisos seguem [[tela-estados]]. Computador: lista à esquerda e item à direita. Até 1.000 px, um de cada vez; até 760 px, menu embaixo. Toque com 44 px ou mais.

## Testes esperados
- T1: Dada uma empresa com minha nota 8, quando o usuário abre a página, então a nota está embaixo do nome, e não no meio dela.
- T2: Dada uma empresa aberta, quando o usuário compara Páginas de vagas e Pesquisa da empresa, então as duas usam o mesmo desenho de lista, situação e "Adicionar".
- T3: Dada uma empresa que o hub não lê, quando o usuário liga a chave, então a frase diz "O Claude olha quando você pedir".
- T4: Dada uma página de vagas, quando o usuário toca em Remover, então a caixa pergunta antes e diz que as vagas ficam.
- T5: Dada uma página que falha desde 28/12, quando o usuário abre a empresa, então o aviso diz desde quando e oferece "Trocar o endereço" e "Tentar agora".
