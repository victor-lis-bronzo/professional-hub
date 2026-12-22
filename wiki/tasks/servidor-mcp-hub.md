---
title: "Criar servidor MCP do hub para vagas, candidaturas e critérios"
type: task
status: completed
vertical: "integracoes"
priority: high
depends_on: ["[[modelo-de-vagas]]", "[[autenticacao-mcp-e-ui]]"]
implements: [BR-007, BR-009, BR-012, REQ-001, REQ-005]
github_issue: 13
sources: [raw/2026-12-21-pivot-claude-como-cerebro.md]
related: ["[[integracoes-e-mcp]]", "[[pipeline-de-vagas]]"]
created: 2026-12-21
updated: 2026-12-21
---

# Criar servidor MCP do hub para vagas, candidaturas e critérios

## Contexto e Objetivo
Porta de entrada do Claude em qualquer lugar. Ver [[integracoes-e-mcp]].

## Critérios de Aceite
- [x] Ler o critério de busca ativo
- [x] Cadastrar e consultar vagas (com empresa, link e anexos/links)
- [x] Sugerir descarte de vaga com motivo (usuário confirma no hub)
- [x] Cadastrar candidatura com os dados do CV em JSON (validados); cria vaga e empresa se não existirem
- [x] Marcar candidatura como enviada e registrar evento de status
- [x] Checar se uma vaga já existe antes de enviar
- [x] Envio duplicado é aceito e sinalizado com aviso

## Casos de Borda e Erros (Alvos do TDD)
- [x] Falha de serviço externo (banco, armazenamento) tem mensagem clara e não corrompe dados.
- [x] Nenhum dado pessoal ou segredo é gravado no repositório (schema R1, R2).

## Entrega
- `internal/mcpserver`: 11 ferramentas sobre a camada de dados (SDK `go-sdk` v1.9.1), expostas em `/mcp` (transporte HTTP streamable): `ler_criterio_ativo`, `checar_vaga`, `registrar_vaga`, `consultar_vagas`, `consultar_vaga`, `sugerir_descarte_vaga`, `registrar_pesquisa_empresa`, `registrar_candidatura`, `marcar_candidatura_enviada`, `consultar_candidaturas`, `consultar_candidatura`. O campo `instructions` ensina o fluxo e as regras ao agente (BR-007, BR-009, BR-011, BR-015).
- **Sem ferramenta de apagar ou exportar** (BR-020); um teste garante que nenhum nome de ferramenta sugere isso.
- O dono dos dados vem do contexto autenticado (`internal/auth`), nunca dos argumentos (schema R6). Sem credencial: 401; sem `HUB_API_TOKEN` configurado: 503 (falha fechada).
- Currículo validado no servidor (BR-014): se faltar algo, o erro lista o que falta e manda perguntar ao usuário, sem deixar vaga nem empresa para trás. O hub carimba a versão do template e do compilador (`cvtemplate`); o agente só envia os dados.
- Repetições (vaga, empresa, candidatura) são aceitas e voltam em `warnings`; avisos do currículo voltam em `cv_warnings`.
- Erros de negócio têm mensagem clara; falha de banco vira mensagem genérica ("nada foi alterado") e o detalhe vai só ao log.
- Testes ponta a ponta com o cliente MCP do SDK sobre HTTP real: fluxos de curadoria e de candidatura direta, erros e mascaramento de falhas internas.
- **Pendente de outras tasks:** autenticação definitiva (Cognito, MFA, escopos curtos) em [[autenticacao-mcp-e-ui]] (#18): hoje o acesso é por `HUB_API_TOKEN` único; template e validação servidos por ferramenta em [[servir-template-cv-mcp]] (#26); edição do critério em [[criterios-de-busca]] (#14).
- Segurança: o arquivo do banco é criado com permissão 0600 (testado), junto com os arquivos `-wal` e `-shm`.
