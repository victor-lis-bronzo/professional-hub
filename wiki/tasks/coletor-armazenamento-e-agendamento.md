---
title: "feat(collector): store collected jobs and run on a schedule"
type: task
status: completed
vertical: "vagas"
priority: high
github_issue: 107
depends_on: ["[[empresas-preservar-dados-e-promissoras]]", "[[coletor-extracao-de-fatos-e-filtro]]", "[[watchlist-mcp-leitura-e-registro]]"]
related: ["[[2026-12-30-empresas-watchlist-coletor]]"]
created: 2026-12-30
updated: 2026-12-31
---

# feat(collector): store collected jobs and run on a schedule

Issue: https://github.com/victor-lis-bronzo/professional-hub/issues/107

## Contexto
Periodic run that fills `found_jobs` and updates source status.

## Critérios de aceite
- [x] Failure of one source does not stop the others.
- [x] A run that drops to zero is `vazia_suspeita`, not success.
- [x] Re-running creates no duplicates.

## Resultado
- **Migration 0024:** `found_jobs` ganha `source_id`, que volta a ser nulo se a fonte for apagada, e `facts`, a ficha em JSON.
- **Agendamento:** a cada 15 minutos o hub procura fontes no prazo e lê uma por vez. Só entra fonte ativa, de empresa observada e com leitor.
- **Prazo:** alta 24 h, normal 72 h, contado da última verificação (desde a [[coletor-mcp-entrega-para-avaliacao]], só da última leitura do coletor). Depois de um erro, a nova tentativa é em 24 h, em qualquer prioridade. A leitura começa até 30 minutos antes, para a fonte não aparecer como vencida enquanto espera a vez. Assim uma fonte quebrada não é chamada a cada rodada. "Verificar agora" não espera o prazo.
- **Repetição:** vaga que já está em `jobs` ou `found_jobs`, pelo `url_key`, é ignorada; a da lixeira também. A ficha só é montada para as novas.
- **Gravação:** a leitura da rede termina antes de abrir a transação; as vagas e a situação da fonte entram juntas.
- **Falha:** o texto do erro fica na fonte, e as outras seguem. Uma vaga com endereço inválido é erro da fonte inteira. Se quem pediu desiste no meio, nada é registrado.
- **API:** `POST /sources/{id}/check` devolve a fonte com a situação dela, mesmo quando a plataforma falha. `POST /sources/test` devolve `platform` e `count`, sem guardar nada; em página própria, `count` é nulo. A resposta do teste mudou na issue #208 ([[coletor-leitor-de-pagina-com-teste]]).
- **Chave:** `HUB_COLLECTOR=0` desliga o agendamento e as duas chamadas (409). O padrão é ligado.

## Decisões do usuário (2026-12-31)
- Depois de um erro, tentar de novo em até 24 h: uma falha passageira não deixa uma fonte normal três dias sem leitura.
- Fonte que costuma ter 1 ou 2 vagas e cai a zero não é "vazia suspeita". O mínimo continua 3: preencher as poucas vagas é comum, e o aviso seria quase sempre falso.

## Limites conhecidos
- Vaga já guardada não é atualizada nem retirada quando muda ou fecha na plataforma.
- Vaga apagada pelo usuário só é reconhecida enquanto está na lixeira. Depois da limpeza (30 dias), volta como nova se o anúncio continuar aberto. A que veio do coletor não volta, desde a [[coletor-mcp-entrega-para-avaliacao]].
- Mudar um critério não refaz o filtro do que já foi coletado.
