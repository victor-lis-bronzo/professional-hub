---
title: "O hub guarda o perfil profissional, e o agente pode levá-lo e trazê-lo"
type: decision
status: active
tags: [vagas, integracoes, seguranca]
sources: []
related: [dossie-linkedin-skill, contencao-de-dano, integracoes-e-mcp, regras-de-publicacao, perfil-dados-e-api, perfil-no-mcp, ui-perfil]
supersedes: "a parte de 2026-12-21-claude-como-cerebro-hub-como-mcp que deixava o dossiê fora do hub"
created: 2026-12-26
updated: 2026-12-26
---

# O hub guarda o perfil profissional, e o agente pode levá-lo e trazê-lo

## Contexto
O dossiê ficava só em um repositório privado, lido pelo Claude na máquina do usuário. Quem usava outro cliente, ou o celular, precisava entregar os fatos na conversa. Um protótipo da aba foi aprovado pelo usuário em 2026-12-26.

## Decisão
- O hub passa a guardar o dossiê, na aba **Perfil**, e vira o único lugar onde ele é editado. O repositório [[dossie-linkedin-skill]] fica como origem da importação e destino da exportação.
- Dez categorias prontas; o usuário cria, renomeia e esconde ([[br-028-usuario-define-categorias-do-perfil]]).
- Cada item tem texto, prova, situação e visibilidade: **público**, **só em currículo** ou **interno**.
- O agente lê, edita, importa e exporta o perfil inteiro, **sem liberação nem prazo** ([[br-025-agente-acessa-o-perfil-inteiro]]). A primeira proposta pedia MFA e valia 15 minutos; o usuário dispensou.
- O agente grava direto e só pergunta nos casos da [[br-026-agente-pergunta-antes-de-mudar-o-perfil]] e da [[br-027-perfil-nao-guarda-conteudo-sigiloso]]. Uma importação é desfeita de uma vez.
- Contratos, notas fiscais e nomes sob sigilo não entram ([[br-027-perfil-nao-guarda-conteudo-sigiloso]]). Na dúvida, o agente pergunta **na conversa**: uma dúvida gravada no hub já seria o vazamento.

## Alternativas consideradas
| Alternativa | Por que não |
|---|---|
| Dossiê só no repositório | Não funciona fora da máquina do usuário |
| Dois lugares editáveis, sincronizados | Um dia se contradizem, e ninguém sabe qual vale |
| Agente só sugere, e o usuário confirma tudo | Uma importação teria dezenas de confirmações |
| Exportação com MFA e prazo | O usuário preferiu acesso livre ao perfil |

## Consequências
- ✅ Qualquer agente autorizado monta o currículo sem receber arquivos. ✅ Sair do hub é um pedido.
- ⚠️ Dados mais sensíveis passam a ficar no servidor e nos backups.
- ⚠️ Uma credencial com `perfil:ler` que vaze entrega o perfil inteiro. O que limita: escopo próprio, validade, auditoria e o interruptor que revoga tudo ([[contencao-de-dano]]).
- As credenciais antigas não ganham o acesso ao perfil: é preciso criar outra.

## Origem
- Conversa com o usuário em 2026-12-26. Issues #59 a #63.
