---
title: Schema
type: schema
updated: 2026-12-26
---

# Schema do projeto Professional Hub

> Lido pelo agente no início de toda sessão. Mudanças só com aprovação do usuário (`/schema:*`).
> Base: skill RWS — Raw Sources, Wiki & Schema.

## 1. Localização e idioma
| Item | Valor |
|---|---|
| Raiz da base | `./` (raw/, wiki/, schema/) |
| Idioma da wiki | pt-BR |
| Ferramenta de leitura | VS Code / GitHub |
| Backlog | GitHub Issues + GitHub Projects (ver `/ticket:new`) |

## 2. Tipos de página
Padrão da skill: `overview`, `entity`, `concept`, `decision`, `ui-spec`, `synthesis`, `source-summary`, `task` (em `wiki/tasks/`).

| Tipo extra | Pasta | Template | Quando usar |
|---|---|---|---|
| task | wiki/tasks/ | templates/wiki/task.md | Tarefa do backlog, sincronizada com issue do GitHub |

## 3. Taxonomia de tags
| Tag | Significado |
|---|---|
| vagas | Vagas, empresas e candidaturas |
| integracoes | Servidor MCP e autenticação |
| seguranca | Segurança, custo e regras de publicação |

## 4. Workflows do projeto
- Ingestão: um a um com discussão (padrão)
- Lint: a cada ~10 ingestões
- Ao concluir uma feature: `/wiki:increment` na spec e na decisão com o estado real

## 5. Convenções de código e arquitetura
### R1 — Dados pessoais nunca versionados
- **Regra:** o repo é público. Banco, anexos, CVs, e-mails e qualquer dado do Victor ficam fora do git (gitignore).
- **Motivo:** o hub é público e os dados são pessoais.
- **Exemplo:** ✅ CV só no banco/armazenamento do hub / ❌ copiar um CV ou `experience.md` para o repo
- **Origem:** decisão de 2026-12-12 · mantida em 2026-12-21

### R2 — Credenciais só em .env
- **Regra:** chaves de API, tokens do MCP e senhas ficam em `.env` local ou segredo do host (com `.env.example` sem valores). Nunca no banco, no repo ou em logs.
- **Motivo:** repo público.
- **Origem:** 2026-12-12

### R3 — Fatos do currículo só do dossiê
- **Regra:** CV e candidaturas gerados pelo Claude usam apenas fatos do dossiê, guardado no perfil do hub, e respeitam as [[regras-de-publicacao]]. O hub não aplica essas regras sozinho.
- **Origem:** [[regras-de-publicacao]] · reformulada em 2026-12-21 e em 2026-12-26 ([[2026-12-26-perfil-no-hub]])

### R4 — Humano confirma descartes
- **Regra:** o Claude pode marcar candidatura como enviada e registrar eventos de status. Descartar vaga, quando sugerido pelo agente, exige motivo e confirmação do usuário no hub.
- **Origem:** [[2026-12-21-claude-como-cerebro-hub-como-mcp]] · substitui a regra do Gmail somente leitura

### R5 — Hub online exige autenticação forte
- **Regra:** o MCP e a UI só respondem com credencial válida (MFA obrigatório no login do usuário), pois o hub roda 24/7 com dados pessoais.
- **Origem:** [[2026-12-21-claude-como-cerebro-hub-como-mcp]] · 2026-12-21

### R6 — Toda tabela tem dono; isolamento na camada de dados
- **Regra:** toda tabela de negócio tem `owner_id`, e todo acesso passa por uma camada de dados única que filtra por dono, coberta por teste de isolamento. A identidade vem do token, nunca do corpo da requisição. RLS no Postgres entra se o hub migrar de SQLite.
- **Motivo:** hub preparado para vários usuários, sem custo de memória agora.
- **Origem:** [[2026-12-21-sqlite-no-inicio]] · 2026-12-21 (antes: RLS obrigatório)

### R7 — Privilégio mínimo e contenção de dano
- **Regra:** a credencial do Claude tem escopos mínimos e vida curta; apagar de vez e exportar em massa só pela UI com MFA recente. Exceção: o perfil, que o agente com escopo próprio lê e exporta inteiro. Credenciais de banco e AWS também com o mínimo necessário.
- **Motivo:** mesmo com uma invasão, o atacante não pode fazer tudo.
- **Origem:** [[contencao-de-dano]] · 2026-12-21 · exceção em 2026-12-26 ([[2026-12-26-perfil-no-hub]])

### R8 — Custo da AWS com teto e alertas
- **Regra:** nenhum recurso AWS sobe antes de existirem orçamento, alertas e Budget Action ([[guardrails-de-custo-aws]]).
- **Origem:** 2026-12-21

## 6. Outras regras
- Dados pessoais do Victor (candidaturas, CVs, anexos, tokens) nunca entram no repositório: o repo pode ser público.

## Camada de negócio
Regras e requisitos em linguagem de negócio vivem em `wiki/business/` e seguem `schema/business-rules.md`. Tasks que implementam comportamento declaram `implements: [BR-###, REQ-###]`.
