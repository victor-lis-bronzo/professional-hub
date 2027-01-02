---
title: "Vagas dos alertas por e-mail entram por um código no Apps Script do usuário"
type: decision
status: active
tags: [decisao, vagas, integracoes, seguranca]
sources: []
related: ["[[2026-12-21-claude-como-cerebro-hub-como-mcp]]", "[[2026-12-30-empresas-watchlist-coletor]]", "[[2026-12-31-busca-em-lotes-auditaveis]]", "[[integracoes-e-mcp]]", "[[alertas-por-email]]", "[[codigo-do-apps-script]]", "[[plano-dos-alertas-por-email]]"]
supersedes: ""
created: 2027-01-02
updated: 2027-01-02
---

# Vagas dos alertas por e-mail entram por um código no Apps Script do usuário

> **Construído em 2027-01-02.** Falta provar com e-mails reais (#276) e no Google (#290). As peças estão em [[plano-dos-alertas-por-email]].

## Contexto
O usuário recebe vagas por e-mail de sites (LinkedIn, Glassdoor, Indeed) e de empresas. Elas não chegam ao hub: o coletor só lê páginas de empresas acompanhadas. Até aqui, Gmail estava fora do escopo ([[overview]]).

## Decisão
- **Quem lê o e-mail é um código no Google Apps Script, na conta do usuário.** O hub não entra no Gmail, não guarda senha dele e não recebe o e-mail: recebe só as vagas.
- **Um código só, montado pelo hub.** Ele tem uma parte fixa (igual para todos) e um **leitor** por alerta (muda conforme quem envia). Assim o usuário autoriza uma vez, guarda uma chave e tem uma execução por hora.
- **O Claude escreve os leitores, pelo MCP,** a pedido do usuário. Lê alguns e-mails daquele remetente, escreve o leitor, e o hub o testa de verdade antes de guardar.
- **Nada entra no código sem o usuário conferir** as vagas que o leitor achou ([[br-059-alerta-so-vale-depois-de-conferido]]).
- **Depois de lido, o e-mail sai da caixa de entrada:** recebe a etiqueta `Professional Hub/Lidas`, fica como lido e é arquivado. Só depois que o hub confirma que recebeu as vagas ([[br-060-email-so-sai-da-entrada-depois-de-recebido]]). Nunca é apagado. O usuário pode desligar isso em cada alerta.
- **E-mail sem vaga não é mexido** ([[br-061-email-sem-vaga-nao-e-mexido]]).
- **Alertas por e-mail é uma tela própria, dentro de Mais.** Não é aba de Acesso (mistura chave com vaga) nem de Buscas (lá se confere o que já foi lido). As duas telas se ligam nos dois sentidos.

## Alternativas recusadas
| Alternativa | Por que não |
|---|---|
| O hub ler o Gmail com a API do Google | O hub guardaria acesso à caixa inteira, com risco maior e verificação do Google para o app |
| O código mandar o e-mail inteiro e o hub extrair as vagas | Mensagem pessoal sairia da conta do usuário sem precisar |
| Um código por remetente | Uma autorização, uma chave e uma execução por código; consertar a parte fixa exigiria colar tudo de novo em cada um |
| O Claude ler os e-mails todo dia | Gasta uso do Claude para trabalho mecânico e depende de o usuário chamar |
| O código buscar os leitores no hub e executá-los | O hub, se invadido, passaria a mandar código para dentro do Gmail. O código só muda quando o usuário cola |

## O que isto custa
- **A permissão do Google é larga.** Tirar o e-mail da caixa de entrada pede `gmail.modify`, que também permite escrever e enviar (não permite apagar para sempre). É a menor que serve, e a tela diz isso antes de o usuário aceitar. O código não envia nem apaga.
- **O leitor é escrito por uma IA que leu e-mails de terceiros.** Por isso ele é tratado como código não confiável: o hub só aceita uma lista fechada de comandos, testa em processo separado, e o usuário confere ([[codigo-do-apps-script]]).
- **Mudança de formato quebra o leitor.** O hub percebe, avisa e o usuário pede a correção. Nada se conserta sozinho.
- **Colar à mão.** Toda mudança de leitor pede colar o código de novo. Pausar e desligar o arquivamento não pedem.

## O que ainda não se sabe
Precisa ser provado na peça 1.1 antes de qualquer outra:
1. Se cada vaga do e-mail tem um link próprio e estável.
2. Se o conector de Gmail do Claude entrega o HTML do e-mail, ou só o texto.
3. Se a execução de hora em hora continua depois de colar e salvar.

O que fazer em cada resposta está em [[alertas-por-email#O que muda conforme a prova dos links]].

## Origem
- Conversa com o usuário em 2027-01-01 e 2027-01-02. Telas aprovadas em `docs/design/alertas/`.
