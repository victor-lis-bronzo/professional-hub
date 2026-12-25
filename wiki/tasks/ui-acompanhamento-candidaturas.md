---
title: "Criar UI de acompanhamento de candidaturas com histórico de status"
type: task
status: completed
vertical: "vagas"
priority: high
depends_on: ["[[modelo-de-vagas]]"]
implements: [BR-003, BR-010, BR-013, REQ-002]
github_issue: 17
sources: [raw/2026-12-21-pivot-claude-como-cerebro.md]
related: ["[[pipeline-de-vagas]]"]
created: 2026-12-21
updated: 2026-12-25
---

# Criar UI de acompanhamento de candidaturas com histórico de status

## Contexto e Objetivo
Acompanhar candidaturas é a dor original do projeto. Ver [[pipeline-de-vagas]].

## Critérios de Aceite
- [x] Lista e detalhe de candidaturas com vaga, empresa e arquivos
- [x] Estados: pendente, enviada, entrevista, oferta, reprovada, arquivada
- [x] Mudança de estado pela UI registra evento com data
- [x] Pré-visualizar e baixar o PDF do CV, compilado no navegador (typst.ts) a partir dos dados e da versão do template da candidatura

## Casos de Borda e Erros (Alvos do TDD)
- [x] Falha de serviço externo (banco, armazenamento) tem mensagem clara e não corrompe dados.
- [x] Nenhum dado pessoal ou segredo é gravado no repositório (schema R1, R2).

## Entrega
- Tela `Applications.tsx`: lista por situação, detalhe com histórico datado, transições (BR-010) e hash congelado após o envio (BR-013).
- Pré-visualização e download do PDF compilados **no navegador** (typst.ts 0.7.0, Typst 0.14.2), verificados em navegador real: texto igual ao da CLI, PDF com tags e fontes embutidas. O WASM tem 28 MB (a decisão estimava ~13 MB); o binário passou a ~51 MB.
- Arquivos da candidatura vêm de [[anexos-e-links]] (mesma ressalva: UI não clicada em navegador).

## Atualização (2026-12-25)
As abas deram lugar a grupos: com você, com a empresa e encerradas. As situações e transições não mudaram. Ver [[2026-12-25-design-balcao]] e `docs/design.md`.
