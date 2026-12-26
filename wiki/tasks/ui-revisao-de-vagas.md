---
title: "Criar UI de revisão de vagas (aprovar, descartar, confirmar descarte)"
type: task
status: completed
vertical: "vagas"
priority: medium
depends_on: ["[[modelo-de-vagas]]"]
implements: [BR-011, BR-012, REQ-001]
github_issue: 16
sources: [raw/2026-12-21-pivot-claude-como-cerebro.md]
related: ["[[pipeline-de-vagas]]"]
created: 2026-12-21
updated: 2026-12-25
---

# Criar UI de revisão de vagas (aprovar, descartar, confirmar descarte)

## Contexto e Objetivo
Fluxo de curadoria. Ver [[pipeline-de-vagas]].

## Critérios de Aceite
- [x] Lista de vagas por estado (para revisar, aprovada, descartada, candidatada)
- [x] Detalhe da vaga com empresa, link, anexos e pesquisa
- [x] Aprovar, descartar e apagar vaga
- [x] Fila de descartes sugeridos pelo agente, com motivo, para confirmar ou rejeitar
- [x] Aviso visível de possível duplicata

## Casos de Borda e Erros (Alvos do TDD)
- [x] Falha de serviço externo (banco, armazenamento) tem mensagem clara e não corrompe dados.
- [x] Nenhum dado pessoal ou segredo é gravado no repositório (schema R1, R2).

## Entrega
- API: `GET /api/jobs` (filtro por situação e `suggested_discard=1`), `GET /api/jobs/{id}`, `POST .../approve|discard|restore`, `POST .../discard/confirm|reject`, `DELETE /api/jobs/{id}`. Detalhe traz empresa (links e notas de pesquisa), candidaturas, histórico e **possíveis repetições** (mesmo endereço, ou mesma empresa e título).
- UI (`web/src/Jobs.tsx`): abas por situação e fila de descartes sugeridos; detalhe com link, pesquisa da empresa, aviso amarelo de repetição, caixa de confirmar ou recusar o descarte com o motivo do agente, aprovar, descartar (com motivo), voltar para revisar e apagar. Conferida no navegador com dados enviados pelo MCP: o aviso de repetição, a pesquisa, a aprovação e a confirmação do descarte funcionaram.
- Apagar é ação só do usuário (BR-020; sem ferramenta MCP) e recusa vagas com candidatura. **Pendente:** exigir MFA recente para apagar de vez (schema R7), que depende de [[autenticacao-mcp-e-ui]] (#18) e [[limitar-estrago-invasao]] (#25); hoje a UI só pede uma confirmação.
- Testes da API cobrem lista, fila, confirmar, recusar, aprovar, descartar com motivo, restaurar, apagar e transições inválidas.

## Atualização (2026-12-25)
As abas deram lugar à fila "para decidir", com descartes sugeridos no fim e confirmação em lote; as vagas já decididas ficam em grupos com contagem. Ver [[2026-12-25-design-balcao]] e `docs/design.md`.
