---
title: "Limitar o estrago de uma invasão (privilégio mínimo e contenção)"
type: task
status: planned
vertical: "integracoes"
priority: high
depends_on: ["[[autenticacao-mcp-e-ui]]", "[[isolamento-por-dono]]"]
implements: [BR-020, REQ-007]
github_issue: 25
sources: [raw/2026-12-21-respostas-dominio-e-seguranca.md]
related: ["[[contencao-de-dano]]", "[[2026-12-21-autenticacao-cognito]]"]
created: 2026-12-21
updated: 2026-12-21
---

# Limitar o estrago de uma invasão (privilégio mínimo e contenção)

## Contexto e Objetivo
Ver [[contencao-de-dano]].

## Critérios de Aceite
- [ ] Credencial do Claude com escopos mínimos e vida curta; sem apagar em massa nem exportar tudo
- [ ] Ações destrutivas e exportação só pela UI, com MFA recente; exclusão vai para lixeira com retenção
- [ ] Quota e rate limit por credencial, com alerta em pico
- [ ] Arquivo do banco com permissão 0600 e dono único; disco EBS criptografado; nenhuma porta de banco exposta
- [ ] Função IAM mínima na instância, sem chaves longas; acesso por SSM, sem SSH aberto
- [ ] Backups criptografados e versionados fora da instância
- [ ] Interruptor que revoga todos os tokens de uma vez
- [ ] Teste: credencial do agente tenta apagar tudo e exportar, e é barrada

## Casos de Borda e Erros (Alvos do TDD)
- [ ] Falha de serviço externo (banco, armazenamento, AWS) tem mensagem clara e não corrompe dados.
- [ ] Nenhum dado pessoal ou segredo é gravado no repositório (schema R1, R2).
