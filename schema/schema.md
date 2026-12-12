---
title: Schema
type: schema
updated: 2026-12-12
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
| posts | Módulo de posts (MVP) |
| vagas | Módulo de vagas (fase 2) |
| adk | Agentes do Google ADK |
| integracoes | Conectores e MCP |

## 4. Workflows do projeto
- Ingestão: um a um com discussão (padrão)
- Lint: a cada ~10 ingestões
- Ao concluir uma feature: `/wiki:increment` na spec e na decisão com o estado real

## 5. Convenções de código e arquitetura
### R1 — Dados pessoais nunca versionados
- **Regra:** o repo é público. Banco, dossiê importado, `Shares.csv`, e-mails e qualquer dado do Victor ficam fora do git (gitignore).
- **Motivo:** o dossiê tem material confidencial e o hub é público.
- **Exemplo:** ✅ caminho do dossiê em config local / ❌ copiar `experience.md` para o repo
- **Origem:** [[2026-12-12-dossie-como-fonte]] · 2026-12-12

### R2 — Credenciais só em .env
- **Regra:** chaves de API e tokens de MCP ficam em `.env` local (com `.env.example` sem valores). Nunca no banco, no repo ou em logs.
- **Motivo:** repo público.
- **Origem:** [[integracoes-e-mcp]] · 2026-12-12

### R3 — Todo texto publicável passa pelo Crítico
- **Regra:** nenhum rascunho de post, CV ou carta é marcado como revisado sem passar pela checagem das [[regras-de-publicacao]].
- **Origem:** [[regras-de-publicacao]] · 2026-12-12

### R4 — Humano no meio das decisões
- **Regra:** agentes sugerem; o usuário confirma mudanças de estado (ângulo do post, status de candidatura vindo de e-mail). Gmail é somente leitura.
- **Origem:** [[2026-12-12-gmail-somente-leitura]] · 2026-12-12

### R5 — Modelo configurável por agente
- **Regra:** provedor e modelo de cada agente vêm de configuração, nunca fixos no código.
- **Origem:** [[2026-12-12-modelos-e-embeddings]] · 2026-12-12


## 6. Outras regras
- Dados pessoais do Victor (candidaturas, e-mails, tokens) nunca entram no repositório: o repo pode ser público.
