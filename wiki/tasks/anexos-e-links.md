---
title: "Guardar anexos e links de pesquisa da empresa e arquivos da candidatura"
type: task
status: completed
vertical: "vagas"
priority: medium
depends_on: ["[[modelo-de-vagas]]"]
implements: [REQ-004]
github_issue: 15
sources: [raw/2026-12-21-pivot-claude-como-cerebro.md]
related: ["[[modelo-de-dominio]]"]
created: 2026-12-21
updated: 2026-12-21
---

# Guardar anexos e links de pesquisa da empresa e arquivos da candidatura

## Contexto e Objetivo
Só pesquisa da empresa (links e anexos). O CV não é arquivo: ver [[2026-12-21-template-de-cv-no-mcp]]. Ver [[modelo-de-dominio]].

## Critérios de Aceite
- [x] Links e anexos associados à empresa, com descrição e origem
- [x] Limite de tamanho e tipos permitidos
- [x] Armazenamento escolhido na etapa técnica

## Casos de Borda e Erros (Alvos do TDD)
- [x] Falha de serviço externo (banco, armazenamento) tem mensagem clara e não corrompe dados.
- [x] Nenhum dado pessoal ou segredo é gravado no repositório (schema R1, R2).

## Entrega
- Armazenamento escolhido: disco local (`HUB_FILES_DIR`, padrão `data/files`, fora do git, pasta 0700 e arquivos 0600), atrás da interface `Blobs` para trocar por S3 no deploy (#19). Chave do arquivo = ULID; o nome original só vai no banco.
- Links: `POST /api/companies/{id}/links` (e o MCP `registrar_pesquisa_empresa`), com descrição, finalidade e **origem** (`agente`/`usuario`), migration 0004.
- Arquivos: `POST /api/companies/{id}/files` e `/api/applications/{id}/files` (multipart). Limite de 10 MB; tipos pdf, png, jpg, txt, md, decididos pela extensão e confirmados pelo conteúdo (não pelo Content-Type do cliente); nome sanitizado. Falhas devolvem mensagem clara (413/415/422) e não deixam arquivo órfão. Download com `attachment`, `nosniff` e CSP `sandbox`.
- Isolamento por dono testado. Apagar anexo é ação da UI (`DELETE /api/attachments/{id}`); o agente não tem ferramenta de apagar (BR-020). Falta o MFA recente para apagar (#25).
- Verificado: testes de API e armazenamento e fumaça no binário real. O componente React `Files.tsx` compila (tsc e build), mas **não foi clicado em um navegador** nesta entrega.
- Fora do escopo: o agente enviar arquivos pelo MCP (hoje só links).
