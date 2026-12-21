---
title: Integrações e MCP
type: concept
status: active
tags: [integracoes, mcp]
sources: [raw/2026-12-21-pivot-claude-como-cerebro.md]
related: [pipeline-de-vagas, modelo-de-dominio, 2026-12-21-claude-como-cerebro-hub-como-mcp]
created: 2026-12-12
updated: 2026-12-21
---

# Integrações e MCP

## Servidor MCP do hub
O hub expõe um MCP que qualquer Claude (desktop, celular, remoto, terminal) usa. Operações de negócio:
- ler o **critério de busca** ativo;
- cadastrar e consultar **vagas** e **empresas**, com link e anexos/links de pesquisa;
- sugerir descarte de vaga, com motivo (o usuário confirma no hub);
- obter o **template, as regras de ATS e as instruções** de CV;
- cadastrar **candidaturas** com os dados do CV em JSON (validados), criando vaga e empresa se preciso;
- pedir pré-visualização do PDF e avisos, e baixar o PDF compilado na hora;
- marcar candidatura como enviada e registrar eventos de status;
- checar duplicatas antes de enviar.

Acesso protegido por autenticação ([[autenticacao-mcp-e-ui]]), pois o hub fica online 24/7. Ver [[2026-12-21-claude-como-cerebro-hub-como-mcp]].

## Fora do escopo por ora
Gmail, Settings > Integrations e qualquer integração iniciada pelo hub. O hub não chama o Gmail nem modelos de linguagem.

## Regras de negócio e casos de borda
| Caso | Comportamento esperado | Fonte |
|---|---|---|
| Hub fora do ar | O Claude avisa o usuário | a confirmar |
| Chamada sem credencial válida | Recusada com erro claro, sem vazar dados | schema R5 |
