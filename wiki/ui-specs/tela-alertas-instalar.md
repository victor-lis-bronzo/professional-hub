---
title: "Instalar o código dos alertas"
type: ui-spec
status: active
tags: [ui, integracoes]
sources: []
related: ["[[2027-01-02-alertas-por-email-no-apps-script]]", "[[alertas-por-email]]", "[[codigo-do-apps-script]]", "[[tela-alertas]]", "[[tela-alertas-avisos]]", "[[plano-dos-alertas-por-email]]"]
created: 2027-01-02
updated: 2027-01-02
---

# Instalar o código dos alertas

O usuário copia o código do hub, cola no Google Apps Script e a tela diz quando funcionou. A mesma área serve para religar o código e para trocar a chave.

Peça A3.3 do [[plano-dos-alertas-por-email]].

## Telas
| Tela | Onde | Marcação |
|---|---|---|
| [Instalar](../../docs/design/alertas/telas/Instalar.png) | computador | [HTML](../../docs/design/alertas/html/Instalar.html) |
| [Instalar-c](../../docs/design/alertas/telas/Instalar-c.png) | celular | [HTML](../../docs/design/alertas/html/Instalar-c.html) |
| [Primeira](../../docs/design/alertas/telas/Primeira.png) | computador | [HTML](../../docs/design/alertas/html/Primeira.html) |
| [Primeira-c](../../docs/design/alertas/telas/Primeira-c.png) | celular | [HTML](../../docs/design/alertas/html/Primeira-c.html) |
| [Codigo-parou](../../docs/design/alertas/telas/Codigo-parou.png) | computador | [HTML](../../docs/design/alertas/html/Codigo-parou.html) |
| [Chave](../../docs/design/alertas/telas/Chave.png) | computador | [HTML](../../docs/design/alertas/html/Chave.html) |
| [Chave-c](../../docs/design/alertas/telas/Chave-c.png) | celular | [HTML](../../docs/design/alertas/html/Chave-c.html) |
| [Chave-vencida](../../docs/design/alertas/telas/Chave-vencida.png) | computador | [HTML](../../docs/design/alertas/html/Chave-vencida.html) |

`Codigo-parou-c` e `Chave-vencida-c` mostram só a lista com o aviso: são de [[tela-alertas-avisos]]. Ao tocar no aviso, o celular abre a mesma coluna direita do computador, com a arrumação de `Chave-c`.

Onde fica cada parte: [layout](../../docs/design/alertas/regras/layout.md), títulos "Instalar", "Primeira instalação", "Código parado", "Troca da chave" e "Celular". Palavras: [lista](../../docs/design/busca/regras/palavras.md).

![Instalar a versão nova](../../docs/design/alertas/telas/Instalar.png)

## Qual tela abre
Tudo vem de `GET /api/email-alerts` ([[alertas-por-email#Rotas da tela]]).

| Endereço | Quando | Tela |
|---|---|---|
| `#/alertas/instalar` | `code.latest` é 0 | Nada para instalar |
| `#/alertas/instalar` | `code.installed` é 0 | Primeira instalação |
| `#/alertas/instalar` | `code.installed` menor que `code.latest` | Instalar a versão nova |
| `#/alertas/instalar` | os dois iguais | Código em dia |
| `#/alertas/parou` | `code.stopped` verdadeiro | O código parou |
| `#/alertas/parou` | `code.stopped` falso | A mesma de `#/alertas/instalar`: com a versão em dia, Código em dia |
| `#/alertas/chave` | `key.status` é `ok` ou `expiring` | Trocar a chave |
| `#/alertas/chave` | `key.status` é `expired` ou `revoked` | A chave não vale mais |
| `#/alertas/chave` | a chave nova espera sem `next` e `code.installed` não é 0 | A chave não vale mais (falta colar a nova) |
| `#/alertas/chave` | `key.status` é `none` | Leva a `#/alertas/instalar` |

Quando a chave não vale mais, `code.stopped` é falso: o aviso é o da chave.

**A chave em uso e a que espera são duas.** `key.status` e `key.expires_at` falam da chave que o código usou por último. A chave criada e ainda não usada vem em `key.next` (`{"created_at","expires_at"}` ou `null`). Por isso o aviso não some quando o usuário cria a chave, e sim quando o hub a recebe.

Sem outra chave válida (a primeira, ou a que se cria depois de uma revogada), o hub dá a chave nova como a própria chave em uso, sem `next`. A tela a reconhece como "esperando" quando a data de criação (`expires_at` menos 90 dias) é depois de `code.last_run_at`, ou quando não houve execução.

## Textos e comportamento

### Instalar a versão nova
| Lugar | Texto |
|---|---|
| Barra do celular | `Instalar o código` |
| Em cima do título | `Um código só, com todos os alertas` |
| Título | `Instalar a versão 4` |
| Dado 1 | `Versão nova`: `4`, e embaixo os nomes dos alertas conferidos: `LinkedIn, Glassdoor e Vila Norte` |
| Dado 2 | `Instalada`: `3`, e embaixo `Desde 20/12` |
| Dado 3 | `Última execução`: `Hoje, 9h`, e embaixo `O hub recebe uma por hora` |
| Dado 4 | `Chave`: `Vale até 20/03`, e embaixo `Faltam 77 dias`. Com 1, `Falta 1 dia`; com 0, `Vence hoje`. Vencida: `Venceu em 12/01`. Revogada: `Revogada`. Nas duas últimas, embaixo, `Troque a chave`, e, na versão nova, a nota de problema de [[#A chave não vale mais]] com o botão claro `Trocar a chave`, que leva a `#/alertas/chave` |
| Seção | `O que fazer` |
| Passo 1 | `1. Copie o código`, `Ele já traz os três alertas. A chave não vai junto.`, botão escuro `Copiar o código`. Com um alerta só: `Ele já traz o seu alerta. A chave não vai junto.` De dois a dez, por extenso; acima, em número |
| Passo 2 | `2. Cole no lugar do antigo`, `Abra o seu projeto, apague tudo, cole e salve.`, `Abrir o Apps Script` |
| Passo 3 | `3. Espere a próxima execução`, `Até uma hora. Esta tela mostra quando a versão 4 funcionar.` |
| No fim | `Ver o código`, fechado, com o texto inteiro em uma caixa só de leitura |

### Primeira instalação
| Lugar | Texto |
|---|---|
| Barra do celular | `Como começar` |
| Em cima do título | `Alertas por e-mail` |
| Título | `Instalar pela primeira vez` |
| Abertura | `São uns 10 minutos, no computador. Depois, só cole o código de novo quando um alerta mudar.` |
| Passo 1 | `1. Copie o código`, `Ele traz os alertas que você conferiu.`, `Copiar o código` |
| Passo 2 | `2. Cole em um projeto novo`, `Apague o que vier escrito, cole e salve.`, `Abrir o Apps Script` |
| Passo 3 | `3. Cole as permissões`, `Em Configurações do projeto, marque “Mostrar arquivo de manifesto”. Abra appsscript.json, apague tudo e cole.`, `Copiar as permissões` |
| Passo 4 | `4. Crie a chave`, `Ela só entrega vagas ao hub e vale 90 dias.`, `Criar chave` |
| Passo 5 | `5. Guarde a chave`, `Em Configurações do projeto, Propriedades do script, com o nome CHAVE_DO_HUB.` |
| Passo 6 | `6. Autorize e ligue`, `No editor, escolha “instalar” e toque em Executar. Se o Google avisar que o app não foi verificado, abra Avançado e continue: o código é seu. Esta tela muda quando a primeira leitura chegar.` |
| Nota | `O que o Google vai pedir`, `Ler, organizar e enviar e-mails, conectar a um serviço externo (o hub) e rodar quando você não está. O código não envia nem apaga e-mails, e você pode ler antes de colar.` |
| No fim | `Ver o código` |

### O código parou
| Lugar | Texto |
|---|---|
| Barra do celular | `O código parou` |
| Em cima do título | `Última execução hoje, 9h` |
| Título | `O código não roda desde as 9h`. À 1h, `desde a 1h`. Ontem, `desde ontem`. Antes, `desde 30/12` |
| Nota de problema | `Nenhum alerta está sendo lido`, `Seus e-mails continuam na caixa de entrada. Quando o código voltar, ele lê os que faltaram.` |
| Chave nova por colar | Só com uma chave criada e não usada: nota `Falta colar a chave nova no Apps Script.`, com o botão claro `Trocar a chave`, que leva a `#/alertas/chave` |
| Passo 1 | `1. Abra o projeto`, `No Apps Script, entre em Execuções e veja o último erro.`, botão escuro `Abrir o Apps Script` |
| Passo 2 | `2. Ligue de novo`, `No editor, escolha “instalar”, toque em Executar e aceite o que o Google pedir.` |
| Passo 3 | `3. Não voltou? Peça ao Claude`, `Mande o erro que aparece em Execuções.`, `Copiar o pedido` |
| O pedido copiado | `O código dos alertas por e-mail parou. O erro que aparece em Execuções é este:` |

### Trocar a chave
| Lugar | Texto |
|---|---|
| Barra do celular | `Trocar a chave` |
| Em cima do título | `A chave de agora vale até 12/01` |
| Título | `Trocar a chave` |
| Abertura | `A antiga vale até a nova ser usada, no máximo até 12/01. O código não muda.` |
| Passo 1 | `1. Crie a chave nova`, `Ela só entrega vagas ao hub e vale 90 dias.`, botão escuro `Criar chave` |
| Passo 2 | `2. Troque no Apps Script`, `Em Configurações do projeto, Propriedades do script, troque o valor de CHAVE_DO_HUB e salve.`, `Abrir o Apps Script` |
| Passo 3 | `3. Espere a próxima execução`, `Até uma hora. O aviso some quando o hub receber a chave nova.` |

### A chave não vale mais
Os mesmos três passos. Muda o começo:

| Lugar | Vencida | Revogada |
|---|---|---|
| Em cima do título | `As vagas por e-mail não chegam mais` | igual |
| Título | `A chave venceu em 12/01` | `A chave foi revogada` |
| Abertura | não há | não há |
| Nota de problema | `Nenhum alerta está sendo lido`, `Seus e-mails continuam na caixa de entrada. Com a chave nova, o código lê os que faltaram.` | igual |

Depois de uma revogada, a chave recém-criada já é a da situação. Quem sai e volta à troca antes de colá-la vê o mesmo começo, com o título `Falta colar a chave nova`: a antiga não vale, e a tela não diz que ela vale.

### A chave recém-criada
Igual na primeira instalação e na troca. Aparece logo abaixo do passo que a criou.

| Momento | O que a tela mostra |
|---|---|
| Antes | `Criar chave` |
| Criando | `Criando…`, desligado |
| Criada | no lugar do botão, `Criada hoje`. Embaixo, `Copie a chave agora, ela não aparece de novo`, a chave, botão escuro `Copiar` e `Já copiei` |
| Depois de `Já copiei` | a chave some. Fica `Criada hoje` e `Criar outra` |
| Voltou à tela com uma chave esperando | `Criada hoje` (ou `Criada em 30/12`) e `Criar outra` |

- `Criar outra` faz o mesmo que `Criar chave`. Serve a quem saiu sem copiar.
- A chave fica só na memória da tela. Não vai para endereço, `sessionStorage`, `localStorage` nem log.
- **Um botão escuro por vez.** Com a chave à vista, é o `Copiar` dela, e os outros ficam claros. Sem ela: `Copiar o código` na primeira instalação, e `Criar chave` na troca. Com a chave já guardada, nenhum na troca.

### Abrir o Apps Script
É um link com cara de botão, em aba nova, com `rel="noreferrer"`.
- Primeira instalação: `https://script.google.com/create`, que abre um projeto novo.
- Nas outras telas: `https://script.google.com/home`, a lista de projetos. O hub não sabe qual é o projeto.

### Copiar
| Botão | Copia | Aviso |
|---|---|---|
| `Copiar o código` | `source` de `GET /api/email-alerts/code` | `Código copiado. Cole no Apps Script` |
| `Copiar as permissões` | `manifest` | `Permissões copiadas. Cole em appsscript.json` |
| `Copiar` da chave | a chave | `Chave copiada. Guarde em CHAVE_DO_HUB` |
| `Copiar o pedido` | a frase acima | `Copiado. Cole no Claude` |

**Se o navegador não deixar:** embaixo do passo aparece `O navegador não deixou copiar: selecione o texto e copie.` e uma caixa só de leitura com o texto, que se seleciona inteiro ao receber o foco. Para a chave, que já está à vista, aparece só `O navegador não deixou copiar: selecione a chave e copie.`

O código é buscado ao abrir a tela, não no toque: com espera no meio, o navegador recusa copiar.

### Como a tela sabe que funcionou
Enquanto a tela está aberta e a aba visível, ela pergunta ao hub a cada 30 segundos, e também quando a aba volta a ficar visível. Não há botão "já instalei": quem diz é a execução.

| Tela | Funcionou quando | Aviso, no lugar de "O que fazer" |
|---|---|---|
| Primeira instalação e versão nova | `code.installed` chega a `code.latest` | `A versão 4 está funcionando`, `Última execução hoje, 10h. Não falta fazer nada.` |
| O código parou | `code.stopped` vira falso e chega uma execução nova | `O código voltou a rodar`, `Última execução hoje, 10h. Não falta fazer nada.` |
| Troca da chave | havia `key.next`, e agora é `null`, com `key.status` `ok` | `O hub recebeu a chave nova`, `Ela vale até 02/04. Não falta fazer nada.` |

Com o aviso vem `Ver os alertas`, que leva a `#/alertas`. O título fica o mesmo até o usuário sair. O leitor de tela lê o aviso, e o foco não sai do lugar.

**Se a execução trouxer uma versão antiga,** nada muda: o usuário ainda não salvou.

### Código em dia
Quando não há o que instalar nem religar. Título `O código está em dia`; em cima, `Um código só, com todos os alertas`; os quatro dados, com `Versão` no lugar de `Versão nova` e sem `Instalada`; `Última execução hoje, 9h. Não falta fazer nada.`; e `Ver o código`, com `Copiar o código`, para quem apagou o projeto.

`Não falta fazer nada.` só aparece quando não falta mesmo, aqui e nos avisos de [[#Como a tela sabe que funcionou]]. Se falta algo, a frase muda para a primeira linha que servir, e aqui vem embaixo um botão escuro:

| Situação | Frase | Botão |
|---|---|---|
| Chave vencida | `A chave venceu em 12/01.` | `Trocar a chave` |
| Chave revogada | `A chave foi revogada.` | `Trocar a chave` |
| Chave criada e não usada | `Falta colar a chave nova no Apps Script.` | `Trocar a chave` |
| `code.stopped` | `O código não roda desde as 9h.` | `Ver o que fazer`, para `#/alertas/parou` |
| Chave vencendo | `A chave vence em 10 dias.` ou `A chave vence hoje.` | `Trocar a chave` |

### Nada para instalar
Título `Nada para instalar ainda`, texto `Confira um alerta primeiro. O código é montado com os que você conferiu.` e `Ver os alertas`.

## Carregando e erros
| Situação | O que aparece |
|---|---|
| Abrindo | `Carregando…` na coluna do item, com a lista já visível |
| A situação não carregou | `Não foi possível carregar.` e `Tentar de novo` |
| Só o código não carregou | os passos aparecem; `Copiar o código` e `Copiar as permissões` desligados; embaixo do passo 1, `Não foi possível carregar o código.` e `Tentar de novo` |
| A conferência a cada 30 segundos falhou | nada muda, e tenta de novo na próxima |
| Criar a chave falhou | o texto do erro embaixo do passo, e `Criar chave` volta |
| Criar a chave pede login recente | a caixa que já existe: `Entre de novo para continuar`, `Entrar de novo`. Depois do login, o hub volta a este endereço, e o usuário toca de novo em `Criar chave` |
| Desistiu de entrar de novo | `ação não executada: é preciso entrar de novo` embaixo do passo |
| A versão mudou com a tela aberta | título, dados e código passam para a nova. Se o usuário já tinha copiado, embaixo do passo 1: `O código mudou. Copie de novo.` |

## Estados, acessibilidade e tamanhos
Avisos seguem [[tela-estados]]. Computador: lista à esquerda e passos à direita. Até 1.000 px, um de cada vez, com a barra do celular e a seta `Voltar para a lista`. Até 760 px, os botões ocupam a largura toda. Toque com 44 px ou mais. A chave e o código quebram linha ou rolam dentro da própria caixa: a página nunca rola para o lado.

Os passos são uma lista. Ao abrir no celular, o foco vai para o título. A chave recém-criada é lida pelo leitor de tela uma vez (`role="status"`), e o foco vai para o `Copiar` dela.

## Testes esperados
- T1: Dada a versão 3 instalada e a 4 montada, quando o usuário abre a instalação, então vê as duas versões, os alertas que entram, a última execução e a validade da chave.
- T2: Dada a tela de instalar, quando o usuário toca em "Copiar o código" e em "Copiar as permissões", então a área de transferência recebe exatamente o texto que o hub mandou, e a tela avisa.
- T3: Dado um navegador que não deixa copiar, quando o usuário toca em copiar, então o texto aparece em uma caixa para copiar à mão.
- T4: Dado nenhum código instalado, quando o usuário abre a instalação, então vê os seis passos da primeira vez e "O que o Google vai pedir".
- T5: Dado o passo da chave, quando o usuário cria, então a chave aparece uma vez, com um só botão escuro na tela; depois de "Já copiei", ela some, e não está em nenhum armazenamento do navegador.
- T6: Dado um login antigo, quando o usuário cria a chave, então a tela pede para entrar de novo e nenhuma chave aparece.
- T7: Dada a tela de instalar aberta, quando o hub recebe uma execução da versão nova, então a tela diz que funcionou sem o usuário recarregar; com uma execução da versão antiga, não diz.
- T8: Dado o código parado, quando o usuário abre o aviso, então vê desde quando, os três passos e o pedido para copiar; quando o código volta a rodar, a tela diz.
- T9: Dada uma chave que vence em 10 dias, quando o usuário cria a nova, então a tela ainda diz até quando a antiga vale; quando o hub recebe a nova, a tela diz que recebeu.
- T10: Dada a chave vencida ou revogada, quando o usuário abre a troca, então o título diz qual das duas é, e que os e-mails continuam na caixa de entrada.
- T11: Dado que o usuário saiu sem copiar a chave, quando volta, então vê "Criada hoje" e "Criar outra".
- T12: Dada uma falha ao carregar o código, quando a tela abre, então os passos aparecem, os botões de copiar ficam desligados e há "Tentar de novo".
- T13: Dadas as telas em 1.440, 768, 390 e 360 px, quando abertas, então nada passa da largura, os alvos têm 44 px ou mais e não há palavra proibida.
- T14: Dado o código em dia ou nenhum alerta conferido, quando o usuário abre o endereço da instalação, então a tela diz isso e não mostra passos; se a chave ou o código pedem algo, ela diz o que falta e não diz que não falta nada.
