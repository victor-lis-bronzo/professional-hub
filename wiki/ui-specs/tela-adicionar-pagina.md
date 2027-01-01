---
title: "Adicionar página de vagas"
type: ui-spec
status: active
tags: [ui]
sources: []
related: ["[[2026-12-31-busca-em-lotes-auditaveis]]", "[[plano-da-busca]]"]
created: 2026-12-31
updated: 2026-12-31
---

# Adicionar página de vagas

O usuário cola o endereço, vê exemplos e só então adiciona.

Peça 3.7 do [[plano-da-busca]] (issue #215), construída em `web/src/SourceDialog.tsx`. A mesma caixa serve a "Adicionar empresa" ([[tela-acompanhadas]]).

## Telas
| Tela | Onde | Marcação |
|---|---|---|
| [Pagina-1-c](../../docs/design/busca/telas/Pagina-1-c.png) | celular | [HTML](../../docs/design/busca/html/Pagina-1-c.html) |
| [Pagina-2-c](../../docs/design/busca/telas/Pagina-2-c.png) | celular | [HTML](../../docs/design/busca/html/Pagina-2-c.html) |
| [Pagina-3-c](../../docs/design/busca/telas/Pagina-3-c.png) | celular | [HTML](../../docs/design/busca/html/Pagina-3-c.html) |
| [Pagina-4-c](../../docs/design/busca/telas/Pagina-4-c.png) | celular | [HTML](../../docs/design/busca/html/Pagina-4-c.html) |
| [Pagina-5-c](../../docs/design/busca/telas/Pagina-5-c.png) | celular | [HTML](../../docs/design/busca/html/Pagina-5-c.html) |
| [Pagina-3](../../docs/design/busca/telas/Pagina-3.png) | computador | [HTML](../../docs/design/busca/html/Pagina-3.html) |

Regras completas da área: [empresas](../../docs/design/busca/regras/empresas.md). Palavras: [lista](../../docs/design/busca/regras/palavras.md).

![Adicionar página de vagas](../../docs/design/busca/telas/Pagina-1-c.png)

## Textos e comportamento
| Passo | Tela | Botões |
|---|---|---|
| Colar o endereço | Pagina-1-c | `Cancelar`, `Testar` |
| Testando | Pagina-2-c | `Testando…` desligado |
| Achou | Pagina-3-c | `Voltar`, `Adicionar` |
| Achou só uma parte | Pagina-4-c | `Voltar`, `Adicionar assim` |
| Não consegue ler | Pagina-5-c | `Voltar`, `Guardar` |

- Endereço inválido: `Cole o endereço completo, começando com https://`.
- Endereço repetido: `Esta página já está na Empresa Aurora`.
- **Não mostre "Ajuste avançado"** antes da etapa 6.

A caixa só promete o que o hub faz ([[leitura-diaria]] lê só as três plataformas, e só de empresa acompanhada):

- Página própria que o teste leu: no lugar de "O hub vai ler esta página todo dia", `O hub ainda não lê esta página todo dia: o Claude olha quando você pedir.` Lida pela metade, sai também "Você ainda veria vagas novas".
- Com a chave da empresa desligada, a frase pede para ligar "Acompanhar esta empresa".
- Endereço de uma das três plataformas que falhou no teste: guardar diz que o hub tenta de novo na próxima leitura, com o motivo. Com a chave da empresa desligada, no lugar disso, pede para ligar "Acompanhar esta empresa".
- Em "Trocar o endereço", a página nova entra antes. Se o hub recusar apagar a antiga (apagar pede login recente), ela é desativada e a tela avisa; se nem desativar der, a tela diz que a antiga continua ativa e que dá para usar "Remover".
- Pela metade sem total anunciado maior: `Achei 5 vagas, mas pode haver mais` (BR-051). Sem nenhuma lida, vale "O hub não consegue ler".
- Página sem vagas agora: `Nenhuma vaga aberta agora`, com `Voltar` e `Adicionar`.
- Depois que a caixa muda de passo, um segundo Enter ou toque não vale por um instante, e o foco vai para o título.

## Estados, acessibilidade e tamanhos
Vazio, carregando, erro e avisos seguem [[tela-estados]]. Computador: lista à esquerda e item à direita. Até 1.000 px, um de cada vez; até 760 px, menu embaixo. Toque com 44 px ou mais.

## Testes esperados
- T1: Dado um endereço válido, quando o usuário testa, então aparecem a contagem e até 3 exemplos, e nada foi salvo.
- T2: Dado um teste que deu certo, quando o usuário muda o endereço, então é preciso testar de novo antes de adicionar.
- T3: Dada uma página que o hub não lê, quando o usuário guarda, então ela fica na empresa como "Só quando você chamar o Claude".
- T4: Dada uma página lida pela metade, quando o usuário testa, então a tela diz quantas leu e que há mais.
- T5: Dado um endereço que já é de outra empresa, quando o usuário testa, então a mensagem diz de qual empresa ele é.
- T6: Dado qualquer passo, quando o usuário lê a caixa, então não há "Ajuste avançado", nome de sistema nem "reconhecer".
