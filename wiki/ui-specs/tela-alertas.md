---
title: "Mais: alertas por e-mail"
type: ui-spec
status: active
tags: [ui]
sources: []
related: ["[[2027-01-02-alertas-por-email-no-apps-script]]", "[[alertas-por-email]]", "[[plano-dos-alertas-por-email]]", "[[tela-alertas-instalar]]", "[[tela-alertas-avisos]]", "[[tela-mais]]", "[[tela-estados]]", "[[br-059-alerta-so-vale-depois-de-conferido]]", "[[br-060-email-so-sai-da-entrada-depois-de-recebido]]", "[[br-061-email-sem-vaga-nao-e-mexido]]"]
created: 2027-01-02
updated: 2027-01-02
---

# Mais: alertas por e-mail

O usuário vê se cada alerta está funcionando, confere o que o Claude leu antes de valer, e escolhe o que acontece com o e-mail depois de lido.

> Feita em duas peças do [[plano-dos-alertas-por-email]]: item em Mais, lista, ajuda e primeiro uso em [[alertas-lista-da-tela]]; o alerta aberto em [[alertas-alerta-aberto]].

## Telas
| Tela | Onde | O que mostra | Marcação |
|---|---|---|---|
| [Mais](../../docs/design/alertas/telas/Mais.png) | computador | o item, depois de Buscas | [HTML](../../docs/design/alertas/html/Mais.html) |
| [Mais-c](../../docs/design/alertas/telas/Mais-c.png) | celular | o mesmo | [HTML](../../docs/design/alertas/html/Mais-c.html) |
| [Main](../../docs/design/alertas/telas/Main.png) | computador | a lista e um alerta funcionando | [HTML](../../docs/design/alertas/html/Main.html) |
| [Lista-c](../../docs/design/alertas/telas/Lista-c.png) | celular | a lista | [HTML](../../docs/design/alertas/html/Lista-c.html) |
| [Alerta-c](../../docs/design/alertas/telas/Alerta-c.png) | celular | um alerta funcionando | [HTML](../../docs/design/alertas/html/Alerta-c.html) |
| [Situacoes](../../docs/design/alertas/telas/Situacoes.png) | computador | todas as situações da lista | [HTML](../../docs/design/alertas/html/Situacoes.html) |
| [Situacoes-c](../../docs/design/alertas/telas/Situacoes-c.png) | celular | o mesmo | [HTML](../../docs/design/alertas/html/Situacoes-c.html) |
| [Conferir](../../docs/design/alertas/telas/Conferir.png) | computador | conferir o que o Claude leu | [HTML](../../docs/design/alertas/html/Conferir.html) |
| [Conferir-c](../../docs/design/alertas/telas/Conferir-c.png) | celular | o mesmo | [HTML](../../docs/design/alertas/html/Conferir-c.html) |
| [Parou](../../docs/design/alertas/telas/Parou.png) | computador | um alerta que parou de ler | [HTML](../../docs/design/alertas/html/Parou.html) |
| [Parou-c](../../docs/design/alertas/telas/Parou-c.png) | celular | o mesmo | [HTML](../../docs/design/alertas/html/Parou-c.html) |
| [Vazio](../../docs/design/alertas/telas/Vazio.png) | computador | sem nenhum alerta | [HTML](../../docs/design/alertas/html/Vazio.html) |
| [Vazio-c](../../docs/design/alertas/telas/Vazio-c.png) | celular | o mesmo | [HTML](../../docs/design/alertas/html/Vazio-c.html) |
| [Ajuda](../../docs/design/alertas/telas/Ajuda.png) | computador | Como funciona | [HTML](../../docs/design/alertas/html/Ajuda.html) |
| [Ajuda-c](../../docs/design/alertas/telas/Ajuda-c.png) | celular | o mesmo | [HTML](../../docs/design/alertas/html/Ajuda-c.html) |

Medidas e ordem de cada região: layout, partes [Mais](../../docs/design/alertas/regras/layout.md#mais), [Lista](../../docs/design/alertas/regras/layout.md#lista), [Vazio](../../docs/design/alertas/regras/layout.md#vazio), [Ajuda](../../docs/design/alertas/regras/layout.md#ajuda), [Alerta](../../docs/design/alertas/regras/layout.md#alerta), [Conferir](../../docs/design/alertas/regras/layout.md#conferir), [Situações](../../docs/design/alertas/regras/layout.md#situações) e [Celular](../../docs/design/alertas/regras/layout.md#celular). Palavras: [lista](../../docs/design/busca/regras/palavras.md).

![A lista e um alerta funcionando](../../docs/design/alertas/telas/Main.png)

## Textos e comportamento
Os dados são os de [[alertas-por-email#Rotas da tela]]. O que está marcado com **(sem desenho)** não aparece em nenhuma imagem: o texto daqui é o que vale.

**Datas:** `hoje`, `ontem` ou `28/12`. Com hora, `hoje, 8h12`. O ano só aparece depois de 330 dias.

**"do":** a tela sempre escreve `do` antes do nome do alerta. O hub não sabe se o nome pede "do" ou "da". Nas imagens, "da Vila Norte" é a única exceção.

### O item em Mais
Logo depois de Buscas, com o ícone `mail`, `Alertas por e-mail` e uma frase. Vale a primeira que servir:

| Quando | Frase |
|---|---|
| nenhum alerta, carregando ou falha | `Vagas que chegam no seu Gmail` |
| chave vencida | `A chave venceu em 12/01` |
| chave revogada (sem desenho) | `A chave foi revogada` |
| o código parou | `O código parou de rodar` |
| nunca foi instalado, e há o que instalar | `Falta instalar o código` |
| chave perto de vencer | `A chave vence em 10 dias`, `em 1 dia`, `hoje` |
| alerta em Precisam de atenção | `1 alerta precisa de atenção`, `2 alertas precisam de atenção` |
| o resto | `Vagas que chegam no seu Gmail` |

### A lista
Endereço `#/alertas`; um alerta aberto, `#/alertas/ID`. Topo: `Mais`, `Como funciona`, `Alertas por e-mail` e `Vagas que chegam no seu Gmail`.

**Um aviso, no máximo,** o primeiro que servir. O botão abre uma das telas de [[tela-alertas-instalar]].

| Quando | Título | Texto | Botão | Abre |
|---|---|---|---|---|
| chave vencida | `A chave venceu em 12/01` | `As vagas por e-mail não chegam mais.` | `Trocar a chave` | `#/alertas/chave` |
| chave revogada (sem desenho) | `A chave foi revogada` | `As vagas por e-mail não chegam mais.` | `Trocar a chave` | `#/alertas/chave` |
| o código parou | `O código não roda desde as 9h` (`desde a 1h`, `desde ontem`, `desde 30/12`) | `Nenhum alerta está sendo lido.` | `Ver o que fazer` | `#/alertas/parou` |
| nunca foi instalado | `Falta instalar o código` | `O alerta do LinkedIn está pronto. Instale para ele funcionar.` Com mais de um: `Os alertas do LinkedIn e do Indeed estão prontos. Instale para eles funcionarem.` | `Instalar` | `#/alertas/instalar` |
| chave perto de vencer | `A chave vence em 10 dias` | `Sem ela, o hub para de receber as vagas.` | `Trocar a chave` | `#/alertas/chave` |
| há versão nova | `Há uma versão nova do código` | `A versão 4 traz o alerta do Indeed. Você usa a 3.` Com mais de um: `traz os alertas do LinkedIn e do Indeed`. Se só a parte fixa mudou: `A versão nova é a 4. Você usa a 3.` | `Instalar` | `#/alertas/instalar` |

**Grupos,** nesta ordem, com a contagem: `Precisam de atenção, 2`, `Aguardando instalação, 1`, `Parados, 1`, `Funcionando, 3`, `Pausados, 1`. Grupo vazio não aparece. Dentro de cada um, a ordem é a do hub.

| Situação | Em caramelo | Em cinza |
|---|---|---|
| `conferir` | `Confira o que o Claude leu` | `Criado hoje, 9h05`, `Criado em 20/12`. Em uma correção, nada |
| `nao_le` | `Não consigo ler desde 28/12` | `Última leitura boa: 27/12`. Se nunca houve, nada |
| `aguardando` | | `Entra com a versão 4 do código`. Na versão 1, `Conferido hoje, 9h05` |
| `parado` | | `Última leitura: hoje, 8h12`. Se nunca houve, nada |
| `funcionando` | | `14 foram para Novas em 7 dias. Último e-mail hoje, 8h12`. Com 1, `1 foi`; com 0, `Nenhuma foi` |
| `sem_email` | | `Sem e-mail desde 10/12`. Se nunca chegou, conta desde a conferência |
| `sem_vagas` | | `Sem vagas desde 15/12. Os e-mails de depois não traziam vaga` |
| `pausado` | | `Você pausou em 30/12`, `Você pausou hoje` |

**No fim,** `Para criar outro alerta, peça ao Claude`, `“Cria um alerta para as vagas do Indeed”`, `Ele lê alguns e-mails, prepara a leitura e põe aqui para você conferir.` e `Copiar`. Depois de copiar: `Copiado. Cole no Claude`.

- **Nenhum alerta abre sozinho,** nem no computador: a coluna da direita diz `Escolha um alerta da lista.`
- O alerta nasce na conversa com o Claude, fora daqui. Quando o usuário volta para esta aba, a lista e o alerta aberto são lidos de novo.

### Sem nenhum alerta
- Na lista: `Nenhum alerta ainda.`, `Peça ao Claude`, `“Cria um alerta para as vagas do LinkedIn”`, a mesma explicação e `Copiar`.
- À direita: `Nenhum alerta ainda`, `Receba aqui as vagas que chegam por e-mail`, `O Claude prepara a leitura de cada remetente, você confere e instala. Quando um alerta muda, você cola o código de novo. O hub nunca entra no seu Gmail.` e `Como fica`.
- Os três passos: `1. Você pede ao Claude`, `Diga de quem quer receber: LinkedIn, Glassdoor ou uma empresa.`; `2. Você confere`, `O alerta aparece aqui com vagas de um e-mail de verdade.`; `3. Você instala`, `Copia o código e cola no Apps Script, do Google.` No celular, eles vêm no fim da lista.

### Como funciona
Uma janela com `Um código seu, no Apps Script do Google, lê os alertas e manda só as vagas para o hub.`, seis linhas e `Entendi`:

| Linha | Explicação |
|---|---|
| `O hub não entra no seu Gmail` | `O código roda na sua conta e manda só as vagas. O Claude lê alguns e-mails quando você pede um alerta.` |
| `E-mail lido sai da caixa de entrada` | `Ele vai para a etiqueta Professional Hub/Lidas. Nada é apagado. Dá para desligar em cada alerta.` |
| `E-mail sem vaga não muda` | `Convite e resposta de empresa continuam na caixa de entrada.` |
| `É um código só` | `Quando um alerta muda, copie de novo e cole no lugar do antigo.` |
| `O Google pode estranhar` | `Ele pode avisar que o app não foi verificado, porque o código é só seu.` |
| `A chave vale 90 dias` | `O hub avisa 14 dias antes de vencer.` |

### Um alerta aberto
Em cima do título, `Criado pelo Claude em 20/12` (ou `hoje, 9h05`). Título, `Vagas do LinkedIn`.

| Situação | O que vem primeiro |
|---|---|
| `funcionando` | `Funcionando. O último e-mail chegou hoje, 8h12, e as 6 vagas dele foram lidas.` Com uma, `e a vaga dele foi lida`. Se o último não trouxe vaga, a frase para em `hoje, 8h12`. Sem nenhum e-mail ainda, só `Funcionando.` |
| `sem_email`, `sem_vagas`, `pausado`, `parado` (sem desenho) | a frase cinza da lista, com ponto no fim |
| `aguardando` | a nota `Falta instalar`, `Este alerta já está na versão 4 do código.` e `Instalar o código`. Antes da primeira instalação (sem desenho): `Você já conferiu este alerta. Ele começa a ler depois da instalação.` |
| `conferir` | `Confira se está certo. O alerta só entra no código depois do seu sim.` |
| `nao_le` | a nota de problema, abaixo |

**A nota de problema:** `Não consigo ler os e-mails desde 28/12`; `Chegaram 3, e nenhuma vaga saiu deles. Eles continuam na sua caixa de entrada.` (com um: `Chegou 1, e nenhuma vaga saiu dele. Ele continua na sua caixa de entrada.`); `“O alerta do Glassdoor parou de ler. Corrige para mim”`; `Depois da correção, confira e instale a versão nova. O código lê de novo os e-mails que falharam.`; e o botão escuro `Copiar o pedido`. Se há uma versão esperando instalação, a explicação começa com `A versão 4 ainda não corrige isto.`

**Os fatos:**
| Situação | Fatos |
|---|---|
| `conferir` e `aguardando` | `E-mails conferidos`: `4`, `De 03/12 a 29/12`. `Vagas achadas`: `3`, `Em 1 e-mail. Os outros não trazem vaga`. A amostra guarda as vagas de um e-mail só: com vagas em mais de um, `No e-mail de 29/12` |
| `nao_le` | `Última leitura boa`: `27/12, 7h35`, `5 vagas`. `Último e-mail`: `Hoje, 7h40`, `Nenhuma vaga lida` |
| as outras | `Últimos 7 dias`: `41 vagas lidas`, `14 foram para Novas`. `Último e-mail`: `Hoje, 8h12`, `6 vagas. Já saiu da caixa de entrada` |
| todas | `Quem envia`: um endereço por linha |

- `Já saiu da caixa de entrada` só quando o código confirmou. Se não, só `6 vagas`.
- Fato sem dado não aparece.
- A imagem Conferir diz "Os outros são convites". O hub não sabe o que eram, só que não traziam vaga: vale o texto da tabela.

**As vagas:** título, empresa, lugar e o que aconteceu: `Empresa Aurora. São Paulo, remoto. Foi para Novas`, `Você já tinha visto` ou, em caramelo, `Cortada: o título diz “Sênior”` (o motivo que o hub guardou). `Abrir o anúncio` abre em outra aba, só se o endereço começa com `http://` ou `https://`.
- `No último e-mail`: 4 à vista, `Mostrar mais 2` e `Ver a leitura em Buscas`.
- `Na última leitura boa`, quando a última falhou ou não trazia vaga: 2 à vista e `Mostrar mais 3`.
- `O que o Claude leu`, em `conferir` e `aguardando`: todas, com `Compare com o e-mail de 29/12, “Oportunidades para o seu perfil”.`

**Depois de ler:** a chave `Tirar o e-mail da caixa de entrada`, com `Ele fica como lido, na etiqueta Professional Hub/Lidas. Só acontece depois que o hub recebe as vagas.` Ao conferir, a segunda frase é `E-mail sem vaga, como um convite, não sai da caixa de entrada.` Começa ligada. Ligar: `Vale a partir do próximo e-mail`. Desligar: `Os próximos ficam na caixa de entrada`. Não pede colar o código de novo.

**O código:** `Ver o código deste alerta`, fechado, só para ler.

### Conferir
- `Está certo` aprova o leitor que está na tela. Depois: `Alerta conferido. Falta instalar`, e o alerta passa a Aguardando instalação.
- Se o Claude trocou o leitor com a tela aberta, nada é aprovado. A tela mostra o leitor novo e diz `O Claude mudou este alerta enquanto a tela estava aberta. Confira de novo.` (sem desenho)
- `Pedir correção` copia `O alerta do LinkedIn não leu certo. Vamos corrigir?` e avisa `Copiado. Cole no Claude`. O alerta continua esperando.
- Na correção de um alerta que já funciona a tela é a mesma, e a leitura antiga continua até o usuário conferir.

### O menu ⋯
| Item | O que faz |
|---|---|
| `Pausar` | pausa na hora, sem perguntar. `Alerta pausado`, com `Desfazer`. Não aparece em um alerta que nunca foi conferido |
| `Voltar a ler` (sem desenho) | no lugar de Pausar, quando está pausado. `Alerta ligado de novo`, com `Desfazer` |
| `Mudar o nome` | janela `Mudar o nome do alerta`, campo `Nome`, `Salvar`. Depois: `Nome mudado` |
| `Apagar` | janela `Apagar o alerta do LinkedIn?`, `O hub para de ler os e-mails dele. As vagas que ele trouxe ficam.`, `Apagar alerta`. Depois, volta à lista com `Apagado: LinkedIn` |

Nenhuma dessas ações pede entrar de novo: isso é só para criar a chave ([[tela-alertas-instalar]]).

## Estados, acessibilidade e tamanhos
- **Carregando:** `Carregando…`. **Falha na lista:** `Não foi possível carregar os alertas.` e `Tentar de novo`, sem dizer que não há alertas. **Falha no alerta:** `Não foi possível carregar o alerta.` e `Tentar de novo`. **Alerta que não existe mais:** `Este item não existe mais.`
- **Falha em uma ação:** o erro aparece embaixo do título, e tudo fica como estava, a chave inclusive. Toque repetido durante o envio não faz nada.
- **Não deixou copiar:** aparece o texto para copiar à mão.
- **Foco:** no celular, abrir leva ao título, e voltar, à linha de onde saiu. `Mostrar mais` leva à primeira vaga que apareceu. Depois de `Está certo`, a barra some e o foco vai para o título. A ajuda fecha com `Entendi`, Esc ou toque fora, e o foco volta a `Como funciona`.
- **Computador:** lista à esquerda e alerta à direita. Até 1.000 px, um de cada vez; até 760 px, menu embaixo. Toque com 44 px ou mais. Em 360 px nada passa da largura.
- Um botão escuro por tela: `Está certo` ou `Copiar o pedido`. Nenhum verde.

## Testes esperados
Em `web/checks/alertas.mjs` (T1 a T5, T11, T12 e T13) e `web/checks/alertas-detalhe.mjs` (T6 a T10 e T12).

- T1: Dado cada caso da tabela de Mais, quando o usuário abre Mais, então o item vem depois de Buscas, com a frase do caso; com falha ao carregar, com a frase de sempre.
- T2: Dado um alerta em cada situação, quando o usuário abre a lista, então os grupos e as linhas são os das tabelas, e nenhum alerta abre sozinho.
- T3: Dado nenhum alerta, quando o usuário abre a tela, então vê o convite, a frase para o Claude e os três passos.
- T4: Dada uma falha ao carregar, quando a tela abre, então diz que não carregou, não diz que está vazia, e "Tentar de novo" traz a lista; um endereço que não existe diz isso.
- T5: Dada a lista, quando o usuário abre "Como funciona" e aperta Esc, então a janela fecha e o foco volta ao botão.
- T6: Dado um alerta com vaga nova, vista, cortada e uma com link que não é `http`, quando o usuário o abre, então cada uma diz o que aconteceu, 4 aparecem, e o link ruim não vira link.
- T7: Dado um alerta que parou de ler, quando o usuário o abre, então vê desde quando, quantos e-mails falharam, o pedido para copiar e a última leitura boa.
- T8: Dado um alerta a conferir, quando o usuário toca em "Está certo", então só o leitor que estava na tela é aprovado; se ele mudou, nada é aprovado e a tela avisa.
- T9: Dada a chave de tirar da caixa de entrada, quando o usuário a muda, então o aviso diz que vale para os próximos; se o envio falha, ela fica como estava.
- T10: Dado um alerta, quando o usuário pausa, desfaz, muda o nome e apaga, então cada ação aparece no alerta e na lista; cancelar não apaga.
- T11: Dado o celular, quando o usuário abre um alerta e volta, então o foco vai ao título e depois à linha.
- T12: Dadas a lista e cada tela de alerta em 390 e 360 px, quando o teste mede, então nada passa da largura e os alvos têm 44 px.
- T13: Dado cada caso da tabela de avisos, com dois valendo ao mesmo tempo, quando a lista abre, então há um aviso só, o primeiro, e o botão leva ao endereço dele.
