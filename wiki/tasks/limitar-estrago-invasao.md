---
title: "Limitar o estrago de uma invasão (privilégio mínimo e contenção)"
type: task
status: completed
vertical: "integracoes"
priority: high
depends_on: ["[[autenticacao-mcp-e-ui]]", "[[isolamento-por-dono]]"]
implements: [BR-020, REQ-007]
github_issue: 25
sources: [raw/2026-12-21-respostas-dominio-e-seguranca.md]
related: ["[[contencao-de-dano]]", "[[2026-12-21-autenticacao-cognito]]"]
created: 2026-12-21
updated: 2026-12-30
---

# Limitar o estrago de uma invasão (privilégio mínimo e contenção)

## Contexto e Objetivo
Ver [[contencao-de-dano]].

## Critérios de Aceite
- [x] Credencial do Claude com escopos mínimos e vida curta; sem apagar em massa nem exportar tudo
- [x] Ações destrutivas e exportação só pela UI, com MFA recente; exclusão vai para lixeira com retenção
- [x] Quota e rate limit por credencial, com alerta em pico
- [x] Arquivo do banco com permissão 0600 e dono único; disco EBS criptografado; nenhuma porta de banco exposta
- [x] Função IAM mínima na instância, sem chaves longas; acesso por SSM, sem SSH aberto
- [x] Backups criptografados e versionados fora da instância
- [x] Interruptor que revoga todos os tokens de uma vez
- [x] Teste: credencial do agente tenta apagar tudo e exportar, e é barrada

## Casos de Borda e Erros (Alvos do TDD)
- [ ] Falha de serviço externo (banco, armazenamento, AWS) tem mensagem clara e não corrompe dados.
- [x] Nenhum dado pessoal ou segredo é gravado no repositório (schema R1, R2).

## Entrega (parcial)
- Rate limit por credencial (`HUB_RATE_LIMIT_PER_MIN`, padrão 300/min, janela fixa) com `429` e `Retry-After`; a primeira recusa de cada janela gera `ALERTA` no log. Conta só chamadas já autenticadas.
- Interruptor de emergência: se o arquivo `HUB_LOCKDOWN_FILE` (padrão `data/LOCKDOWN`) existir, toda chamada autenticada recebe 503 até ele ser removido. Hoje há um só token, então isso equivale a revogar todos; com a #18 passa a revogar as sessões também.
- Banco com 0600 (já testado). O agente não tem ferramenta de apagar nem exportar (teste do MCP); a credencial dele não alcança nada além das 13 ferramentas.
- Teste "agente tenta apagar e exportar e é barrado": coberto só no nível do MCP (as ferramentas não existem). Falta testar a barreira de MFA na UI, que depende da #18.
- **Pendente:** escopos e vida curta da credencial e MFA recente para apagar/exportar e lixeira com retenção (#18); EBS criptografado, IAM mínima, SSM sem SSH e backups (#19, AWS). O alerta de pico só vai ao log do processo.

## Atualização (com a #18)
- Tokens do agente têm escopo mínimo e validade de no máximo 90 dias; apagar e emitir token exigem MFA recente na UI; `revoke-all` derruba tudo. Isso fecha, no que o código alcança, o critério de credencial do Claude e de ações destrutivas só pela UI com MFA. **Ainda aberto:** lixeira com retenção (hoje apagar é definitivo, mas só pela UI com MFA) e toda a parte de AWS.

## Atualização (lixeira)
- Apagar vaga ou anexo pela UI (com MFA recente) manda para a lixeira (`deleted_at`); a tela "Lixeira" restaura; depois de `HUB_TRASH_RETENTION_DAYS` (padrão 30) uma limpeza diária apaga de vez, inclusive o arquivo do armazenamento. Não há exportação em massa em lugar nenhum (nem na UI). Testado no armazenamento (isolamento por dono, restauração, retenção); a tela nova só compila, não foi clicada em navegador.
- Continuam abertos só os itens de AWS (EBS, IAM, SSM, backups) e a falha de serviço externo.

## Atualização (cabeçalhos do site)
- O servidor manda Content-Security-Policy, `X-Frame-Options`, `nosniff` e `Referrer-Policy` em toda resposta. Conferido no Chromium: outro site não consegue exibir o hub num quadro, e o PDF do currículo continua sendo gerado e baixado.

## Conclusão (2026-12-30)
- **AWS:** disco criptografado, função IAM mínima e acesso por SSM sem SSH em `docs/seguranca/rede.md`. Backups no S3 a cada 6 horas, com restauração testada fora da produção ([[deploy-24x7]]); configuração do bucket confirmada pelo usuário.
- **Falha de serviço externo:** banco indisponível gera erro sem detalhes internos (`TestOpenFalhaComMensagemClara`, `TestErroInternoEhMascarado`). Backup ou ensaio com falha recusa o deploy, com o hub no ar (`deploy/test-hub-deploy.sh`). O item fica aberto porque a falha do armazenamento de anexos não tem teste próprio.
- O aviso externo de falhas de login fica em [[alertas-do-servidor]]. O de pico de uso continua só no log do hub.
