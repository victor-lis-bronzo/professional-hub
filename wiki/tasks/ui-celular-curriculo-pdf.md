---
title: "UI no celular: currículo em PDF e peso do compilador"
type: task
status: in-progress
vertical: "base"
priority: medium
depends_on: ["[[cv-typst-ats]]"]
implements: [REQ-006]
github_issue: 40
related: ["[[ui-revisao-de-vagas]]", "[[ui-acompanhamento-candidaturas]]"]
created: 2026-12-25
updated: 2026-12-25
---

# UI no celular: currículo em PDF e peso do compilador

## Contexto e Objetivo
O Chrome do Android em geral não mostra PDF dentro da página, e o compilador de 28 MB ia sem compressão nem cache. Spec: issue #40.

## Critérios de Aceite
- [ ] Testado no celular: compilar, ver e baixar o PDF
- [x] Sem `iframe` útil, abrir o PDF em nova aba ou no leitor do aparelho
- [x] O download mantém o nome de arquivo pronto para envio
- [x] Compiladores servidos com compressão e cache longo (arquivos com hash no nome)
- [x] Aviso de carregamento na primeira compilação

## Entrega
- No Android, ou quando o navegador informa que não exibe PDF, o quadro dá lugar a "Abrir PDF" (nova aba); "Baixar PDF" segue ao lado (`web/src/PdfPreview.tsx`).
- A construção grava cópias `.br` e `.gz` (`web/vite.config.ts`) e o servidor escolhe pela negociação do navegador: o compilador cai de 28,3 MB para 8,1 MB (br) ou 10,7 MB (gzip). `assets/` tem cache de um ano; `index.html` é sempre conferido; asset de versão antiga responde 404.
- Custo: o binário cresce cerca de 21 MB (de 53 para 74 MB).
- **Pendente:** compilar, abrir e baixar no Galaxy S25 Ultra. Só emulação foi usada até aqui.
