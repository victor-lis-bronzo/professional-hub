---
title: "feat(mcp): hand collected jobs to the agent for evaluation"
type: task
status: completed
vertical: "integracoes"
priority: high
github_issue: 108
depends_on: ["[[coletor-armazenamento-e-agendamento]]"]
related: ["[[2026-12-30-empresas-watchlist-coletor]]"]
created: 2026-12-30
updated: 2026-12-31
---

# feat(mcp): hand collected jobs to the agent for evaluation

Issue: https://github.com/victor-lis-bronzo/professional-hub/issues/108

## Contexto
The agent evaluates ready material instead of searching.

## Critérios de aceite
- [x] A collected job registered twice does not duplicate.
- [x] Protocol test updated.

## Resultado
- **`consultar_coletadas`** (`vagas:ler`): vagas `nova`, com o texto do anúncio, a ficha, as notas da empresa e o total que falta avaliar. Vêm 5 por vez (até 20), porque cada uma traz o texto inteiro. A resposta diz para não abrir o anúncio: o site da Lever proíbe agentes de IA.
- **`registrar_vaga` com `found_id`**: título, endereço, empresa, local e texto vêm da coletada, e `found_via` é sempre `coletor`. A descrição enviada entra antes do texto do anúncio, para "A confirmar:" ficar na primeira linha. Repetir devolve a vaga que já existe, com o aviso `vaga_ja_registrada`, sem mudar notas.
- **Registro pelo endereço**, sem `found_id`: a coletada com o mesmo endereço (`nova` ou `filtrada`) também vira `virou_vaga`.
- **Recusa por nota mínima**: as notas ficam na empresa. Com compatibilidade 7 ou mais, a coletada vai para `reavaliar_empresa`; abaixo disso ou sem nota, para `filtrada`, com o motivo. Assim ela não volta a cada rodada.
- **`dispensar_coletada`** (`vagas:escrever`): só de `nova`, com motivo obrigatório.
- **Protocolo**: coletadas, depois as fontes que o hub não lê ou não conseguiu ler, depois a busca aberta, que deixou de citar a Lever.
- **Migration 0025**: `company_sources` ganha `collected_at` e `collect_failed`. O prazo do coletor conta só as leituras dele.
- **Lixeira**: a limpeza falhava quando uma vaga apagada tinha vindo de `found_jobs`. Agora a linha guardada fica sem a vaga, e o coletor não traz o anúncio de volta.

## Limites conhecidos
- O coletor só compara o endereço. Por isso o protocolo manda usar `checar_vaga` (título e empresa) antes de registrar uma coletada.
- A situação visível da fonte é a da última verificação, de quem for. Se o agente registrar `ok` numa fonte que o hub não conseguiu ler, ela aparece em dia até a próxima leitura do hub.

## Decisões do usuário (2026-12-31)
- O agente só vai às fontes que o coletor lê quando elas estão com problema, e a verificação dele não adia a próxima leitura do hub.
- O defeito da lixeira, anterior a esta tarefa, foi corrigido aqui.
