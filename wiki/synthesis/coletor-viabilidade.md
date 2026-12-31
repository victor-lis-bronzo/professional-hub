---
title: "Viabilidade do coletor: APIs, cobertura e memória"
type: synthesis
status: active
tags: [integracoes, vagas]
sources: []
related: ["[[2026-12-30-empresas-watchlist-coletor]]", "[[coletor-spike-apis-e-memoria]]", "[[integracoes-e-mcp]]"]
created: 2026-12-30
updated: 2026-12-30
---

# Viabilidade do coletor: APIs, cobertura e memória

Estudo da issue #104, feito em 2026-12-30. As chamadas de teste usaram só o quadro de vagas da própria plataforma (no Lever, o de demonstração).

## Resposta curta
| Plataforma | Decisão | Motivo |
|---|---|---|
| Greenhouse | **Sim** | API pública documentada; leitura sem chave |
| Lever | **Sim**, com ressalva | API pública documentada, sem chave; o site `jobs.lever.co` veta agentes de IA |
| Ashby | **Sim**, com ressalva | API pública documentada, mas descrita para a página da própria empresa |
| Gupy | **Não** | A API oficial exige token de cliente; endpoint público permitido: não verificado |
| Workable | **Não** | A API oficial exige token da conta; endpoint público permitido: não verificado |

A memória não é obstáculo. **A meta de 85% não pôde ser confirmada:** depende de quantas fontes observadas estão em cada plataforma.

## O que cada API oferece
| | Greenhouse | Lever | Ashby |
|---|---|---|---|
| Endereço | `boards-api.greenhouse.io/v1/boards/{id}/jobs?content=true` | `api.lever.co/v0/postings/{id}?mode=json` | `api.ashbyhq.com/posting-api/job-board/{id}?includeCompensation=true` |
| Páginas | Não documentadas para vagas; `meta.total` permite conferir se veio tudo | `skip` e `limit` | Não documentadas |
| Limite de uso para leitura | Não documentado | `Crawl-delay: 1` no robots.txt da API | Não documentado |
| robots.txt | Proíbe só `/embed/` | API: permite tudo. Site: veta `ClaudeBot`, `anthropic-ai` e outros robôs de IA | O host da API responde 401; o do site proíbe `/meeting/`, `/b/` e `/api/` |
| Quadro inexistente | 404 | 404 | 404 |
| Modalidade | Sem campo próprio; vem no local ou no texto | `workplaceType` | `workplaceType`, `isRemote` |
| Contrato | Sem campo próprio | `categories.commitment` (texto livre) | `employmentType` |
| Salário | Só na consulta de uma vaga, com `pay_transparency=true`: `pay_input_ranges` | `salaryRange`, opcional | `compensation`, opcional |
| Data de publicação | `first_published` | `createdAt` (criação) | `publishedAt` |

Os campos são os vistos na resposta de cada quadro de teste; outro quadro pode omitir alguns.

**Fontes**
- Greenhouse: [documentação](https://docs.greenhouse.io/job-board.html) (só o envio de candidatura exige autenticação), [robots.txt](https://boards-api.greenhouse.io/robots.txt), [chamada](https://boards-api.greenhouse.io/v1/boards/greenhouse/jobs?content=true).
- Lever: [documentação](https://github.com/lever/postings-api/blob/master/README.md) (avisa a empresa cliente que terceiros podem ler as vagas; não é uma licença), [robots.txt da API](https://api.lever.co/robots.txt), [robots.txt do site](https://jobs.lever.co/robots.txt), [chamada](https://api.lever.co/v0/postings/leverdemo?mode=json).
- Ashby: [documentação](https://developers.ashbyhq.com/docs/public-job-posting-api), [robots.txt do site](https://jobs.ashbyhq.com/robots.txt), [chamada](https://api.ashbyhq.com/posting-api/job-board/Ashby?includeCompensation=true).

## Gupy e Workable
- **Gupy:** a [API oficial](https://developers.gupy.io/reference/authentication) pede token, disponível a clientes dos planos Premium e Enterprise. O [robots.txt do portal](https://portal.gupy.io/robots.txt) não proíbe nada, mas isso não torna oficial o endpoint interno do portal. Endpoint público e permitido: **não verificado**.
- **Workable:** a [API oficial de vagas](https://help.workable.com/hc/en-us/articles/115012771647) pede um token gerado na conta da empresa. Um endpoint sem chave é [citado por terceiros](https://dev.to/zsevic/integration-with-workable-public-jobs-api-3nk4), sem página oficial achada: **não verificado**.

As fontes nessas plataformas continuam com o agente, como `pagina`.

## Memória
Leitura em Go 1.27, em um computador x86 com dois núcleos liberados. Não foi medido no `t4g.nano` (ARM): o tempo lá será maior, e a memória deve ser parecida.

| Resposta | Vagas (Ashby) | Tudo na memória | Uma vaga por vez |
|---|---|---|---|
| 1 MiB | 25 | 6 MiB | 4 MiB |
| 5 MiB | 110 | 14 MiB | 7 MiB |
| 20 MiB | 440 | 52 MiB | 8 MiB |

É o pico do processo inteiro. As respostas de 1, 5 e 20 MiB foram montadas repetindo as vagas do quadro de teste; não são o maior quadro real.

## O que muda nas próximas issues
1. **O limite de 5 MiB da #105 é baixo para o Ashby.** O quadro de teste tem 55 vagas e 2,6 MB, cerca de 47 KB por vaga: perto de 110 vagas, a fonte passaria a falhar sempre. Proposta: 20 MiB, lendo uma vaga por vez.
2. **Lever tem um segundo endereço, na Europa** ([`api.eu.lever.co`, `jobs.eu.lever.co`](https://github.com/lever/postings-api/blob/master/README.md)), que o hub ainda não reconhece: hoje a fonte entra como `pagina`.
3. **No Greenhouse, modalidade e contrato só saem do título, do local ou do texto.** Pela regra da #106, muitos ficarão vazios. Salário exige uma chamada por vaga.
4. **O site do Lever veta agentes de IA.** O coletor lê só pela API; o agente não deve abrir páginas em `jobs.lever.co`. A #108 precisa entregar o texto da vaga pronto, com o link só para o usuário.
5. **O Ashby pode trazer vagas com `isListed: false`,** que a documentação diz serem só para quem tem o link. Proposta: a #105 ignora essas vagas.

## Cobertura: o que falta
Contar quantas fontes observadas estão em cada plataforma (só números, sem nomes). O número só existe na produção, depois da #102.

O coletor alcança, no máximo, as vagas publicadas em Greenhouse, Lever e Ashby. **Exemplo:** se 6 de 10 fontes estão nessas três e todas publicam o mesmo tanto, o teto é 60%, e 85% não é alcançável sem outra plataforma.

## Decisões do usuário (2026-12-30)
- **Plataformas:** Greenhouse, Lever e Ashby. Gupy e Workable ficam com o agente.
- **Limite de resposta da #105:** pode passar de 20 MiB, se for preciso. O valor sai na #105, no lugar dos 5 MiB da issue.
- **Lever Europa:** entra no coletor.
- **Meta de 85%:** continua em aberto até a contagem; a #105 começa sem ela.
