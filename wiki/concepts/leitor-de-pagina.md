---
title: "Leitor de página de vagas"
type: concept
status: active
tags: [vagas]
sources: []
related: ["[[2026-12-31-busca-em-lotes-auditaveis]]", "[[plano-da-busca]]"]
created: 2026-12-31
updated: 2026-12-31
---

# Leitor de página de vagas

O hub lê qualquer página que publique vagas no formato padrão `JobPosting` (schema.org), e testa antes de salvar.

Ainda não construído: peça 2.9 do [[plano-da-busca]].

## Regras
- Entrada: um endereço `https://`. O hub reconhece Greenhouse, Lever e Ashby como hoje; nos outros, procura `JobPosting` na página e nas vagas ligadas a ela no mesmo site.
- Respeita `robots.txt` para o nome do hub, espera 1 segundo entre chamadas, segue no máximo 100 vagas e desiste do teste em 20 segundos.
- Continua recusando endereço interno, redirecionamento para dentro da rede, porta fora de 443 e resposta acima do limite (`refusePrivate` e `isPublic`, em `internal/collector/client.go`).
- Não entra em site com login, não contorna bloqueio e não usa navegador no servidor.
- **O teste não salva nada.** Resultado: `ok`, `parcial`, `nenhuma` ou `nao_le`, com a contagem e até 3 exemplos (título, modalidade e contrato).

## Testes esperados
- T1: Dada uma página com 12 vagas em `JobPosting`, quando o usuário testa, então o resultado é ok, 12, com 3 exemplos.
- T2: Dada uma página que mostra 40 de 60, quando o usuário testa, então o resultado é parcial e diz as duas contagens.
- T3: Dada uma página sem `JobPosting`, quando o usuário testa, então o resultado é que o hub não consegue ler.
- T4: Dado um endereço que redireciona para um IP interno, quando o usuário testa, então o hub recusa sem abrir o destino.
- T5: Dado um site cujo robots.txt proíbe a página, quando o usuário testa, então o hub não abre a página e diz o motivo.
- T6: Dado um teste qualquer, quando ele termina, então nenhuma empresa, página ou vaga foi criada.
