---
title: "Mostrar o PDF do currículo ao agente"
type: task
status: completed
vertical: "integracoes"
priority: high
depends_on: ["[[revisao-ats-mcp]]"]
implements: [BR-018, BR-029, BR-032, REQ-006, REQ-009]
related: ["[[2026-12-26-agente-ve-o-pdf]]"]
created: 2026-12-26
updated: 2026-12-26
---

# Mostrar o PDF do currículo ao agente

## Critérios de aceite
- [x] Ferramenta que devolve imagem, texto e número de páginas do PDF
- [x] Critérios do arquivo gravados sem o usuário abrir o hub
- [x] Mensagem clara quando o servidor não tem os programas
- [x] Modelo v2 sem o título encostado no primeiro item; v1 sem mudança
- [x] CI com o Typst e o poppler, para os testes do PDF não serem pulados

## Entrega
- `internal/render` (compila e lê), `internal/cv/filecheck.go` (critérios, mesmas regras de `web/src/atsFile.ts`) e `ver_pdf_curriculo` (escopo `candidaturas:escrever`).
- Depois de publicar, é preciso rodar o `install.sh` uma vez no servidor.
- Os testes de `templates/cv` falham no CI (`CI=true`) se faltar Typst, poppler, Python ou `pypdf`; na máquina local são pulados. `ci.yml` e `deploy.yml` instalam os mesmos programas em um passo repetido: ao mudar um, mude o outro.
