---
title: "feat(collector): add a safe HTTP client and platform adapters"
type: task
status: completed
vertical: "integracoes"
priority: high
github_issue: 105
depends_on: ["[[coletor-spike-apis-e-memoria]]"]
related: ["[[2026-12-30-empresas-watchlist-coletor]]"]
created: 2026-12-30
updated: 2026-12-30
---

# feat(collector): add a safe HTTP client and platform adapters

Issue: https://github.com/victor-lis-bronzo/professional-hub/issues/105

## Contexto
New package `internal/collector` that turns a source into a list of raw postings.

## Critérios de aceite
- [x] SSRF tests: private IP, redirect to another host, oversized body, invalid identifier are all refused.
- [x] Each adapter parses its fixture and reports partial pagination as error.

## Resultado
- `internal/collector`: `Client.Fetch` recebe uma fonte (plataforma e identificador) e devolve todas as vagas ou um erro, nunca uma parte. Nada chama o pacote ainda; isso é da [[coletor-armazenamento-e-agendamento]].
- **Proteção:** só HTTPS e só os quatro hosts das plataformas aprovadas; o IP é conferido na hora da conexão, sem proxy; redirecionamento para outro host é recusado; 20 s por chamada; 1 s entre chamadas ao mesmo host, também nos redirecionamentos.
- **Limite de 50 MiB por resposta**, no lugar dos 5 MiB da issue. O usuário autorizou passar de 20 MiB se preciso ([[coletor-viabilidade]]); 50 foi a escolha desta task, cerca de 1.100 vagas do Ashby. As vagas são lidas uma por vez e só o texto puro fica na memória.
- **Leitura incompleta é erro:** Greenhouse confere o total informado; Lever começa cada página na última vaga já lida e recusa a leitura se a lista mudou no meio; Ashby não informa total, então só a resposta cortada é percebida.
- **Lever Europa:** `jobs.eu.lever.co` passa a ser reconhecido como Lever. O endereço cadastrado só escolhe entre os dois hosts; a URL visitada sai do identificador.
- **Campos vazios:** o Lever informa a data de criação, não a de publicação; modalidade e contrato não existem no Greenhouse; salário do Greenhouse exigiria uma chamada por vaga e não é lido.
- Vaga do Ashby com `isListed: false` é ignorada: a empresa só a mostra a quem tem o link.

## Limites conhecidos
- O identificador aceita só letras, números, `_` e `-`, como pede a issue. Uma página do Ashby com ponto ou espaço no nome é recusada com erro.
- Uma fonte do Lever Europa cadastrada antes desta versão continua como `pagina`.
