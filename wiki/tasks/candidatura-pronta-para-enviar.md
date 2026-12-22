---
title: "Candidatura pronta para enviar: nome do arquivo, 1 página, anexos claros, contexto e anotações do processo"
type: task
status: completed
vertical: "vagas"
priority: high
depends_on: ["[[ui-acompanhamento-candidaturas]]", "[[servir-template-cv-mcp]]"]
implements: [REQ-002, REQ-006, BR-018]
github_issue: 29
related: ["[[cv-typst-ats]]", "[[anexos-e-links]]", "[[integracoes-e-mcp]]", "[[acompanhamento-de-candidaturas]]"]
created: 2026-12-21
updated: 2026-12-21
---

# Candidatura pronta para enviar

## Contexto e Objetivo
No primeiro uso real o currículo baixado saiu com nome UUID e 2 páginas, a seção "Arquivos" confundia e faltava um ponto de partida para a hora de se candidatar. Spec: issue #29.

## Critérios de Aceite
- [x] Nome do download `<Nome> - <Vaga> - <Empresa>.pdf`, higienizado (`cv.FileName`, testado) e vindo pronto da API (`cv_filename`); iframe com `#toolbar=0`, botão "Baixar PDF" em destaque
- [x] Currículo em 1 página: o navegador compila e repete com `_fit` 0→3 (10,5 → 10 → 9,5 pt, margens e espaços menores); aviso "o currículo tem N páginas" se no piso ainda passa; período do cargo em `box` (não quebra)
- [x] "Arquivos" virou "Anexos (opcional)" com texto de ajuda; upload não mudou
- [x] Botão "Copiar contexto para me candidatar" (candidatura e vaga aprovada/candidatada) e ferramenta MCP somente leitura `contexto_candidatura`
- [x] Anotações do processo seletivo: tabela `application_notes` (migração 0009), API, linha do tempo na UI, MCP `registrar_anotacao_candidatura`, leitura em `consultar_candidatura`, isolamento por dono e lixeira

## Entrega
- Template v1: `_fit` é um campo interno que o navegador injeta ao compilar; não faz parte dos dados do agente nem do contrato de dados (só da regra de 1 página em `CONTRACT.md`). Fixtures `completo`, `minimo`, `patologico` (agora não cabe nem no piso) e `denso` (só cabe compactando); testes contam páginas com `pdfinfo`.
- Contexto: texto Markdown montado no servidor (`store.ApplicationContext`) com a instrução fixa, ids, vaga, links de pesquisa, situação, anotações e JSON do currículo; a UI (`GET /api/applications/{id}/context`, `GET /api/jobs/{id}/context`) e o MCP usam a mesma função. Por `job_id` usa a candidatura mais recente da vaga.
- Anotações: `kind` entrevista|teste|pergunta|retorno|nota, `happened_at` (data ou data e hora), `origin` usuario|agente. O agente só cria (`registrar_anotacao_candidatura`, escopo `candidaturas:escrever`); editar e apagar é só pela UI (apagar pede MFA recente e vai para a lixeira, como vaga e anexo, BR-020).
- Verificado em navegador real (hub em outra porta e banco temporário): currículo `denso` compilou em 1 página, download com o nome esperado, anotação criada pela UI e presente no contexto.
