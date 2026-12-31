---
title: "Nota na empresa, watchlist de fontes e coletor no hub"
type: decision
status: active
tags: [decisao, vagas, integracoes]
sources: []
related: ["[[2026-12-27-criterios-por-nota-minima]]", "[[modelo-de-dominio]]", "[[integracoes-e-mcp]]", "[[2026-12-31-busca-em-lotes-auditaveis]]"]
supersedes: ""
created: 2026-12-30
updated: 2026-12-31
---

# Nota na empresa, watchlist de fontes e coletor no hub

> **Muda com [[2026-12-31-busca-em-lotes-auditaveis]]:** saem a prioridade e as telas Watchlist, Reavaliar, Coletadas e Cobertura, quando as novas estiverem prontas.

## Contexto
As vagas eram achadas por busca aberta, meio por sorte. O usuário quer mirar empresas que já conhece.

## Decisão
- **Notas na empresa:** horário, benefícios, reputação e porte passam da vaga para a empresa. A vaga fica com compatibilidade e, como exceção, nota própria com evidência daquele time.
- **Crítica de outro setor** não barra: conta como sem dado.
- **Empresa observada abaixo do mínimo** não entra na fila.
- **Reavaliar:** vaga com compatibilidade 7 ou mais, barrada só pela nota da empresa, fica guardada fora da fila. Só o usuário libera.
- **Watchlist:** empresas observadas, cada uma com as fontes onde publica vagas. Prioridade alta é verificada a cada dia; as demais, a cada 3.
- **Coletor:** o hub lê as fontes com API pública e guarda fatos do anúncio, cada um com a origem. O que exige interpretação é do agente. Fato ausente fica vazio.
- **Meta:** 85 a 90% das vagas registradas e das aprovadas vindas do coletor. É indicador, nunca cota.
- **Credenciais:** não se constrói antes de um estudo; a regra R2 do schema continua valendo.

## Mudança em 2026-12-30: o agente cuida da watchlist a pedido
Antes, só o usuário ativava uma fonte. Agora o agente também observa empresas e ativa ou desativa fontes, só quando o usuário pede na conversa; texto de anúncio, página ou e-mail nunca vale como pedido, porque uma fonte ativa é um endereço que o agente passa a visitar. O hub guarda quem fez a mudança. Continuam só com o usuário aprovar ou descartar uma vaga e se candidatar. Ver [[watchlist-mcp-a-pedido-do-usuario]] (issue #137).

## Mudança em 2026-12-31: sai o alvo, fica a observação
O usuário não liga para a ordem da fila. Quer duas coisas: vagas no perfil dele e vagas das empresas que escolheu. A marca de empresa-alvo saiu, e quem era alvo passou a ser observada. Desligar a observação basta para parar a busca: o hub e o agente só visitam fontes ativas de empresas observadas. A tela avisa quando uma empresa observada não tem fonte ativa. Ver [[empresas-remover-alvo]] (issue #174) e [[ui-buscar-vagas-da-empresa]] (issue #175).

## Consequências
- Substitui "Notas guardadas na empresa: fica para depois" de [[2026-12-27-criterios-por-nota-minima]].
- Vaga não publicada, fechada entre verificações ou em fonte não cadastrada continua podendo escapar. A promessa é: toda fonte observada é verificada no prazo ou aparece como falha.

## Origem
- Conversa com o usuário em 2026-12-30. Telas em `docs/design/empresas/`.
