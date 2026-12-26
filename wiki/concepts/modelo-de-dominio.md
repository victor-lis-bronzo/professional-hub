---
title: Modelo de domínio
type: concept
status: active
tags: [vagas]
sources: [raw/2026-12-21-pivot-claude-como-cerebro.md, raw/2026-12-21-respostas-dominio-e-seguranca.md]
related: [pipeline-de-vagas, integracoes-e-mcp, 2026-12-21-claude-como-cerebro-hub-como-mcp]
created: 2026-12-21
updated: 2026-12-26
---

# Modelo de domínio

> [!NOTE] Vocabulário oficial no [[glossary]]; regras de negócio no [[catalog]]. Esta página descreve o modelo técnico de dados.

Quatro entidades principais, em cadeia: **candidatura → vaga → empresa**. Modelagem detalhada (campos, tabelas) fica para a task [[modelo-de-vagas]].

## Entidades
| Entidade | Papel | Relações |
|---|---|---|
| Empresa | Quem contrata. Guarda a pesquisa: links (ex.: Glassdoor), anexos e notas para avaliar se a empresa é boa. | Tem várias vagas. |
| Vaga | Oportunidade com link, título e origem (agente, manual ou candidatura). Pode existir sem candidatura. | Pertence a uma empresa; pode ter candidaturas. |
| Candidatura | Entidade mais complexa: dados do CV em JSON, versão do template, estado, histórico de eventos e datas. | Sempre pertence a uma vaga. |
| Critério de busca | Perfil que o usuário edita e o agente lê por MCP. Um ativo por vez. | Independente. |
| Item do perfil | Fato, ponto de vista ou regra do usuário, com prova, situação e visibilidade, em uma categoria. Tem histórico e lixeira. | Pertence a uma categoria do perfil. |
| Evento de status | Registro datado de cada mudança de estado de vaga ou candidatura. | Pertence a uma vaga ou candidatura. |
| Anotação de candidatura | Registro de uma etapa do processo seletivo (entrevista, teste, pergunta, retorno, nota), com data, texto e origem (usuário ou agente). Tem lixeira. | Pertence a uma candidatura. |
| Anexo ou link | Arquivo ou URL guardado, ligado à empresa (pesquisa). O CV não é arquivo: são dados em JSON na candidatura, e o PDF é compilado na hora. | Pertence a uma empresa ou candidatura. |

## Regras
- Criar candidatura sem vaga existente cria a vaga; sem empresa existente, cria a empresa.
- Uma vaga sem candidatura continua válida (curadoria).
- Uma vaga pode ter **mais de uma candidatura**, se a vaga permitir (reaplicar).
- **Mesma empresa:** compara nome aproximado (não exato), domínio e links. Em caso de dúvida, avisa em vez de mesclar.
- **Duplicatas só avisam**, nunca bloqueiam (decidido em 2026-12-21).
- Preparado para múltiplos usuários: toda entidade pertence a um usuário (ver [[autenticacao-mcp-e-ui]]).

## Estado real (2026-12-21)
Implementado em [[modelo-de-vagas]]: tabelas `companies`, `jobs`, `applications`, `status_events`, `search_criteria`, `attachments`, todas com `owner_id` e chaves estrangeiras compostas `(owner_id, id)`. Valores de situação gravados em português sem acento (`para_revisar`, `candidatada`, `pendente`, `enviada`...). Anotações do processo ficam em `application_notes` (migração 0009). Anexos pertencem à empresa (pesquisa ou endereço de divulgação) ou à candidatura. Descarte sugerido fica na própria vaga (`discard_suggested_*`) até o usuário confirmar ou recusar.

## Contradições e incertezas
> Abertas: reenvio do mesmo CV vira nova versão? Qual limiar de similaridade de nome de empresa dispara o aviso?
