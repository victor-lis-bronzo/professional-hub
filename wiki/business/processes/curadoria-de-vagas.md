---
title: "Curadoria de vagas"
type: process
status: active
tags: [business]
sources: [raw/2026-12-21-pivot-claude-como-cerebro.md, raw/2026-12-21-respostas-dominio-e-seguranca.md]
related: ["[[catalog]]", "[[usuario]]", "[[agente-de-ia]]"]
created: 2026-12-21
updated: 2026-12-30
---

# Curadoria de vagas

O agente procura vagas que cumprem o critério de busca e entrega ao usuário só as que valem a pena, para ele aprovar ou descartar.

## Gatilho
O usuário pede uma busca, ou o agente a faz por rotina.

## Resultado esperado
Uma lista curta de vagas "para revisar", cada uma com a pesquisa sobre a empresa; as demais já descartadas ou nem enviadas.

## Atores
- [[agente-de-ia]] — busca, confere e envia.
- [[usuario]] — revisa e decide.

## Como é hoje
```mermaid
flowchart TD
  A[Usuário quer vagas] --> B[Usuário procura em vários sites]
  B --> C[Usuário anota o que achou]
  C --> D{Já viu essa vaga?}
  D -- Não sei --> E[Usuário confere à mão]
  D -- Não --> F[Usuário pesquisa a empresa]
```

## Como deve ser
```mermaid
flowchart TD
  A[Usuário pede busca] --> B[Agente pergunta o critério ativo]
  B --> C[Agente busca em várias fontes até cumprir a cobertura mínima]
  C --> D{Cumpre o critério?}
  D -- Não --> X[Não envia]
  D -- Sim --> N{Horário, benefícios e reputação no mínimo ou acima?}
  N -- Algum abaixo --> X
  N -- Sim, ou falta um dado --> E{Já existe no hub?}
  E -- Sim --> Y[Não envia de novo]
  E -- Não --> F[Agente envia a vaga com as três notas e a pesquisa da empresa]
  F --> G[Vaga fica para revisar, no grupo Primeiro, Depois ou Falta confirmar]
  G --> H{Usuário decide}
  H -- Aprova --> I[Vaga aprovada]
  H -- Descarta --> J[Vaga descartada]
```

## Como vai ficar
Aprovado em 2026-12-31 e ainda não em uso ([[2026-12-31-busca-em-lotes-auditaveis]]).
```mermaid
flowchart TD
  A[Hub lê todo dia as páginas das empresas acompanhadas] --> B{O anúncio diz algo que o usuário não marcou?}
  B -- Sim --> C[Vaga cortada, com o motivo]
  C -- Usuário traz de volta --> D
  B -- Não, ou não informa --> D[Vaga nova]
  D --> E[Usuário chama o agente]
  E --> F{O agente acha que serve?}
  F -- Não --> G[Espera o usuário confirmar ou discordar]
  F -- Sim --> H[Vaga para revisar, com nota e opinião]
  H --> I{Usuário decide}
  I -- Aprova --> J[Vaga aprovada]
  I -- Descarta --> K[Vaga descartada]
```
Regras novas: [[br-047-anuncio-com-opcao-desmarcada-e-cortado]], [[br-048-titulo-em-duvida-fica-visivel]], [[br-049-toda-busca-mostra-o-que-leu-e-o-que-saiu]], [[br-050-mudanca-de-criterio-nao-desfaz-decisao]], [[br-051-leitura-incompleta-nao-parece-completa]], [[br-052-mesma-vaga-aparece-uma-vez]], [[br-053-agente-nao-encerra-vaga-nova]], [[br-054-so-o-usuario-escolhe-empresa-sugerida]], [[br-055-empresa-recusada-nao-volta]], [[br-056-falha-na-triagem-de-titulo-nao-corta]], [[br-057-usuario-pode-buscar-a-qualquer-momento]], [[br-058-usuario-escolhe-o-horario-da-busca]].

## Passos e regras aplicadas
| # | Passo | Quem | Regras |
|---|---|---|---|
| 1 | Perguntar o critério ativo | [[agente-de-ia]] | [[br-022-criterios-em-uso-ligados-ou-ocultos]] |
| 1a | Buscar seguindo o roteiro do hub: várias fontes, muitas consultas e regra de parada; ao fim, relatar a cobertura | [[agente-de-ia]] | |
| 2 | Avaliar cada vaga contra o critério | [[agente-de-ia]] | [[br-007-agente-so-envia-vagas-que-cumprem-criterio]] |
| 2a | Dar nota a horário, benefícios e reputação, com texto e fonte, e comparar com o mínimo de cada ponto | [[agente-de-ia]] | [[br-033-nota-minima-em-cada-ponto]] |
| 3 | Conferir se a vaga já existe | [[agente-de-ia]] | [[br-009-agente-confere-se-vaga-ja-existe]] |
| 4 | Enviar a vaga, que começa "para revisar" | [[agente-de-ia]] | [[br-012-vaga-nova-comeca-para-revisar]] |
| 4a | Ordenar: empresa que aparece primeiro, as outras, e por fim as que têm dado faltando | hub | [[br-034-tamanho-so-ordena]] |
| 5 | Aprovar, descartar ou confirmar um descarte sugerido | [[usuario]] | [[br-011-descarte-sugerido-exige-motivo-e-confirmacao]], [[br-039-so-o-usuario-decide-a-vaga]] |
| 6 | Avisar se houver repetição, sem impedir | hub | [[br-006-repeticao-so-avisa]] |

## Exceções
| Situação | O que deve acontecer | Regra |
|---|---|---|
| Nenhuma fonte fala de horário, benefícios ou reputação | O agente envia sem a nota e diz o que procurou; a vaga fica em "Falta confirmar" | [[br-033-nota-minima-em-cada-ponto]] |
| O usuário pede ao agente para mudar um critério | O agente muda, com o motivo; o usuário pode desfazer | [[br-035-agente-muda-criterio-so-a-pedido]] |
| O anúncio não informa contrato, nível ou local | O agente procura na página da empresa; sem resposta, e se o resto cumpre o critério, envia com "A confirmar" na descrição | [[br-007-agente-so-envia-vagas-que-cumprem-criterio]] |
| Nenhuma vaga cumpre o critério | O agente só conclui isso depois da cobertura mínima e mostra as que chegaram mais perto | [[br-007-agente-so-envia-vagas-que-cumprem-criterio]] |
| O agente não consegue conferir se a vaga existe | Guarda a vaga e avisa o usuário | [[br-009-agente-confere-se-vaga-ja-existe]] |
| A vaga para revisar já tem um currículo pronto | Continua para revisar, à frente das outras, até o usuário decidir | [[br-040-vaga-so-vira-candidatada-no-envio]] |
| O usuário recusa um descarte sugerido | A vaga volta para revisar | [[br-011-descarte-sugerido-exige-motivo-e-confirmacao]] |
