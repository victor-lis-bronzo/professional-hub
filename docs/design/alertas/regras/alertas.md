# Alertas por e-mail: como funciona

As vagas que chegam no Gmail entram em Novas. Um código seu, no Google Apps Script, lê os e-mails e manda só as vagas. O hub não entra no Gmail.

Onde fica cada coisa: [layout.md](layout.md). Regras exatas, limites e rotas: [alertas-por-email](../../../../wiki/concepts/alertas-por-email.md) e [codigo-do-apps-script](../../../../wiki/concepts/codigo-do-apps-script.md). **Se algo aqui for diferente do contrato, vale o contrato.**

## O caminho

1. Você pede ao Claude: "Cria um alerta para as vagas do Indeed".
2. Ele lê alguns e-mails daquele remetente e prepara a leitura. O hub testa.
3. O alerta aparece em **Precisam de atenção**, com as vagas que saíram de um e-mail de verdade. Você compara.
4. "Está certo" põe o alerta no código. "Pedir correção" copia uma frase para o Claude.
5. Você cola o código novo no lugar do antigo.
6. De hora em hora, o código lê os e-mails novos. As vagas vão para Novas, com os mesmos cortes de sempre.

## Um código só

- Todos os alertas estão no mesmo código, e cada mudança de leitura vira uma versão nova.
- Um alerta que falha não para os outros.
- **Não pedem colar de novo:** pausar, mudar o nome, tirar ou não da caixa de entrada, trocar a chave, apagar.
- **Pedem:** conferir um alerta novo ou uma correção.

## Depois de ler

- O e-mail com vagas ganha a etiqueta `Professional Hub/Lidas`, fica como lido e sai da caixa de entrada. Nada é apagado.
- Isso só acontece depois que o hub confirma que recebeu as vagas.
- E-mail sem vaga, e e-mail que o código não conseguiu ler, não são mexidos.
- O interruptor é de cada alerta e começa ligado. Ele vale a partir do próximo e-mail.
  - Ao ligar: "Vale a partir do próximo e-mail".
  - Ao desligar: "Os próximos ficam na caixa de entrada".

## Os avisos da lista

Um por vez, o primeiro que servir:

| Ordem | Quando | Título | Texto | Botão |
|---|---|---|---|---|
| 1 | chave vencida | A chave venceu em 12/01 | As vagas por e-mail não chegam mais. | Trocar a chave |
| 2 | o código parou | O código não roda desde as 9h | Nenhum alerta está sendo lido. | Ver o que fazer |
| 3 | nunca instalou, e há alerta conferido | Falta instalar o código | O alerta do LinkedIn está pronto. Instale para ele funcionar. | Instalar |
| 4 | faltam 14 dias ou menos para a chave vencer | A chave vence em 10 dias | Sem ela, o hub para de receber as vagas. | Trocar a chave |
| 5 | há versão nova | Há uma versão nova do código | A versão 4 traz o alerta da Vila Norte. Você usa a 3. | Instalar |

## O texto em Mais

Na mesma ordem dos avisos, e depois:

| Quando | Texto |
|---|---|
| chave vencida | A chave venceu em 12/01 |
| o código parou | O código parou de rodar |
| nunca instalou | Falta instalar o código |
| chave perto de vencer | A chave vence em 10 dias |
| algum alerta em Precisam de atenção | 1 alerta precisa de atenção · 2 alertas precisam de atenção |
| o resto, e sem nenhum alerta | Vagas que chegam no seu Gmail |

## O aviso em Novas

Um por vez, o primeiro que servir. A chave perto de vencer, a versão nova e o alerta a conferir **não** aparecem em Novas: não há vaga sendo perdida.

| Quando | Título | Texto | Botão |
|---|---|---|---|
| chave vencida | A chave dos alertas venceu em 12/01 | As vagas por e-mail não chegam mais. | Trocar a chave |
| o código parou | Os alertas por e-mail pararam | O código não roda desde as 9h. | Ver o que fazer |
| um alerta não é lido | O alerta do Glassdoor parou | Não consigo ler os e-mails desde 28/12. | Ver o alerta |

## As frases para o Claude

| Onde | O que é copiado |
|---|---|
| Lista | Cria um alerta para as vagas do Indeed |
| Lista vazia | Cria um alerta para as vagas do LinkedIn |
| Conferir, "Pedir correção" | O alerta da Vila Norte não leu certo. Vamos corrigir? |
| Alerta com problema | O alerta do Glassdoor parou de ler. Corrige para mim |
| Código parado | O código dos alertas por e-mail parou. O erro que aparece em Execuções é este: |

- "Pedir correção" só copia a frase. O alerta continua esperando a conferência.
- Depois de copiar: "Copiado. Cole no Claude". Se o navegador não deixar, o texto aparece para copiar à mão, como em `SayPhrase`.

## Os outros avisos curtos

| Depois de | Texto |
|---|---|
| Está certo | Alerta conferido. Falta instalar |
| Copiar o código | Código copiado. Cole no Apps Script |
| Copiar as permissões | Permissões copiadas |
| Copiar a chave | Chave copiada |

Usam `Toast` e somem sozinhos.

## A chave

- Só entrega vagas ao hub, e vale 90 dias.
- Aparece uma única vez. O hub pede a confirmação em dois passos antes de criar, como em Acesso do Claude.
- Trocar não para nada: a antiga vale até a nova ser usada.
- Também aparece em Acesso do Claude, e pode ser revogada lá.

## Sem imagem

Estas situações existem no contrato e não foram desenhadas. Siga o texto da especificação da tela; se ele não disser, pergunte:

- alerta pausado, aberto, e o que o menu mostra no lugar de "Pausar";
- chave revogada pelo usuário;
- as janelas de Mudar o nome e de Apagar (use `ask`, como no resto do hub);
- dois ou mais alertas que pararam, em Novas;
- alerta aguardando instalação ou funcionando que ainda não recebeu nenhum e-mail;
- carregando e falha ao carregar (use `LoadFailure`).
