---
title: "O servidor compila o PDF do currículo quando um agente pede para ver"
type: decision
status: active
tags: [decisao, integracoes, vagas]
sources: []
related: [2026-12-21-template-de-cv-no-mcp, 2026-12-21-hospedar-em-ec2, contencao-de-dano, revisao-ats-mcp]
supersedes: ""
created: 2026-12-26
updated: 2026-12-26
---

# O servidor compila o PDF do currículo quando um agente pede para ver

## Contexto
O PDF só existia no navegador do usuário. O agente revisava os dados sem ver o arquivo, e os critérios de texto, página e contato esperavam o usuário abrir o hub. Um defeito visual (o título de cada item encostava no primeiro marcador) passou por todas as revisões.

## Decisão
- A ferramenta `ver_pdf_curriculo` compila o currículo no servidor e devolve a imagem das páginas, o texto extraído e o número de páginas. Em candidatura pendente, grava os critérios do arquivo.
- O navegador continua compilando para o usuário. O servidor compila **só a pedido de um agente** e não guarda o PDF.
- Typst 0.14.2, o mesmo núcleo do typst.ts do navegador, e poppler (`pdftotext`, `pdftoppm`), instalados pelo `install.sh`. Sem eles, a ferramenta diz o que falta e o resto funciona.
- O modelo **v2** corrige o espaço do título. A v1 continua desenhando os currículos enviados; ajustes visuais nela são permitidos ([[br-032-conteudo-do-curriculo-enviado-nao-muda]]). Uma candidatura pendente passa para a v2 quando o currículo é editado.

## Contenção
Um PDF por vez, limite de 30 segundos, pasta temporária apagada no fim. Os programas não recebem o ambiente do hub, que tem segredos. O código Typst é sempre o do hub; do agente vêm só dados em JSON.

## Medida
Num currículo de uma página, em x86-64 (2026-12-26): Typst 28 MB e 0,03 s; `pdftotext` 20 MB; `pdftoppm` 24 MB e 0,12 s. Falta medir na instância ARM.

## Alternativas consideradas
| Alternativa | Por que não |
|---|---|
| Navegador envia o PDF ao servidor | Continua exigindo o usuário a cada mudança |
| Agente compila com o modelo e os dados | Exige Typst em cada cliente; o resultado pode divergir do hub |
| Embutir o Typst no binário do hub | Dezenas de MB a mais em cada versão |

## Origem
- Pedido do usuário em 2026-12-26.
