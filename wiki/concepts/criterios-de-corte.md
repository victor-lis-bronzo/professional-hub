---
title: "O que o usuário quer ver"
type: concept
status: active
tags: [vagas]
sources: []
related: ["[[2026-12-31-busca-em-lotes-auditaveis]]", "[[plano-da-busca]]"]
created: 2026-12-31
updated: 2027-01-01
---

# O que o usuário quer ver

As quatro escolhas que decidem o que o hub corta: área, nível, contrato e onde.

Guardado pelo hub desde a peça 2.2 do [[plano-da-busca]] (issue #201). Desde a peça 2.3 (#202) o coletor corta por elas. A tela é a [[tela-criterios]] (#217).

## Regras
| Escolha | Opções, nesta ordem | Valor no hub |
|---|---|---|
| Área | Desenvolvimento, Dados, Testes e automação, Infraestrutura, Suporte, Produto e design | `desenvolvimento`, `dados`, `testes`, `infraestrutura`, `suporte`, `produto` |
| Nível | Estágio, Júnior, Pleno, Sênior, Liderança | `estagio`, `junior`, `pleno`, `senior`, `lideranca` |
| Contrato | CLT, Estágio, PJ, Temporário | `clt`, `estagio`, `pj`, `temporario` |
| Onde | Remoto, Híbrido, Presencial | `remoto`, `hibrido`, `presencial` |
| Cidades | texto livre; valem para híbrido e presencial | lista; vazia = qualquer cidade do Brasil |

- É um registro único por usuário. Não se apaga nem se desliga.
- **Antes de o usuário salvar pela primeira vez, o hub corta exatamente o que corta hoje** (nível acima do alvo, contrato, modalidade e fora do Brasil, conforme os critérios em uso). A tela abre com as opções equivalentes já marcadas, todas as áreas marcadas e o aviso "Confira e salve".
- Vaga fora do Brasil continua cortada, como hoje, em "longe demais".
- Os textos dos outros critérios continuam valendo para o Claude. Eles não cortam nada no hub.
- Toda mudança guarda antes, depois, data e autor, com desfazer.

## Como o hub corta
- A ordem é área, nível, contrato e lugar, e o primeiro corte decide. O que o anúncio não diz não corta.
- **Área:** só o título, por uma lista de palavras de cada área no servidor. Sem palavra que diga a área, nem palavra genérica de uma área marcada, o título fica em dúvida; com duas áreas, basta uma marcada. Palavra genérica mantém a vaga quando a área dela está marcada: "software", "development" e "desenvolvimento" (Desenvolvimento), "qualidade", "quality", "test", "tests", "automação" e "automation" (Testes). Sozinhas, elas não cortam; dentro de um cargo que diz a área, como "desenvolvimento de software" ou "quality assurance", quem corta é o cargo. "engenheiro de produto" mantém a vaga com Desenvolvimento marcado, e "centro de dados" ou "data centers", com Infraestrutura. Como "produto", "dados" e "data" dizem uma área, sem nenhuma área do título marcada essas expressões são cortadas: só com Suporte marcado, "Engenheiro de Produto" é cortado por Produto, e "Centro de Dados", por Dados. Já "data center", no singular, não conta como Dados nem como Infraestrutura. Assim, com Desenvolvimento desmarcado, "Desenvolvedor de Software" é cortada, e "Vendedor de Software" fica em dúvida.
- **Nível:** só o título. `Sênior`, `Staff`, `Principal` e `Especialista` são Sênior; `Lead`, `Líder` e `Gerente` são Liderança ("Gerente de Produto", "de Projetos" e "de Contas" não). Também lê `Sr`, `Pl` e `Jr`. Com dois níveis, basta um marcado.
- **Contrato:** campo, título ou texto, como na ficha. Com duas opções, basta uma marcada. Trabalho autônomo não tem caixa e não corta.
- **Lugar:** fora do Brasil; forma de trabalho desmarcada; e, em híbrido ou presencial, cidade não escolhida. A forma de trabalho vem da primeira parte do anúncio que a informa (campo, local, título ou texto); se essa parte também diz remoto e Remoto está marcado, a cidade não corta. A cidade só corta quando todos os locais dizem uma cidade da lista conhecida pelo servidor; sigla de estado nunca é cidade, e um local com a UF de outro estado fica em dúvida. Como as cidades escolhidas são texto livre, o hub reconhece a cidade conhecida dentro do texto. Ao lado dela só podem sobrar "capital", "Brasil", "cidade", "de", "e", "ou" e a UF dela; se sobrar outra coisa ("SP", "Grande São Paulo", "Estado de São Paulo"), não há corte por cidade.
- **Antes de o usuário salvar:** `Sr`, `Pl`, `Líder` e `Gerente` não são lidos, e um anúncio com duas formas de trabalho ou dois contratos passa, como antes.
- Na leitura, só a vaga lida pela primeira vez passa pelos cortes. As já lidas só passam de novo quando o usuário aplica a mudança a elas.

## Aplicar às vagas já lidas
Construído na peça 2.5 do [[plano-da-busca]] (issue #204, [[br-050-mudanca-de-criterio-nao-desfaz-decisao]]). A caixa da tela está em [[tela-criterios]].

- `POST /api/preferences/preview` recebe as escolhas, como o `PUT`, e responde `{"back","leave","token"}` sem mudar nada: `back` são as cortadas que voltam às novas, e `leave`, as novas que saem.
- `PUT /api/preferences` com `apply_to_read: true` e o `token` salva e aplica em uma transação. Se as escolhas, o dono ou as mudanças nas vagas já não forem os da prévia, responde 409 com `error` e os novos `back`, `leave` e `token`, e não grava nada. Sem `apply_to_read`, as vagas já lidas não mudam.
- O hub passa o mesmo filtro da coleta sobre o título, o texto, a ficha e os campos da plataforma que guardou.
- Só mudam as vagas lidas pelo coletor que o hub cortou e as novas em que ninguém mexeu. Ficam como estão: a trazida de volta, a dispensada, a registrada (em qualquer situação, também na lixeira), a que tem nota, a com interesse, a que o agente acha que não serve, a recusada pelo agente, a que espera reavaliação e a cortada antes da migração 0030, que não tem o tipo do corte.
- A cortada que agora é barrada por outro motivo continua cortada, com o motivo que vale (salvo as exceções abaixo, em que fica com o antigo); ela não conta em `back` nem em `leave`.
- Fora do Brasil não depende das escolhas, e a vaga continua cortada.
- Com o texto já apagado (ou sem texto), a cortada só volta quando as opções do grupo que a cortou mudaram; aí vale a ficha, e o que ela não diz não corta.
- A vaga lida antes da migração 0034 não tem os campos da plataforma guardados. Cortada por contrato ou lugar, só volta quando as opções desse grupo mudaram; nova, só sai por contrato ou lugar se o hub lê o mesmo que está na ficha, e não sai por fora do Brasil.
- Nessas vagas antigas, uma cortada fica com o corte e o motivo que tinha quando o hub não tem certeza do novo: o contrato, a forma de trabalho ou o lugar que ele lê difere da ficha, ou seria "fora do Brasil". A cortada pelo lugar já tinha passado pela conferência do país. A cortada por área, nível ou contrato, mesmo que por uma aplicação anterior, não volta nem passa a "lugar" quando o país, que não foi guardado, poderia tirá-la do Brasil, como em um local "Austin" ou só "Remote" sem nada no anúncio que cite o Brasil ou a América Latina; uma cidade conhecida como primeiro local conta como Brasil. O motivo mostrado pode então citar uma opção já marcada; "trazer de volta" continua disponível.
- As buscas passadas não mudam, e a volta por aqui não conta como "trazida de volta" ([[br-049-toda-busca-mostra-o-que-leu-e-o-que-saiu]]).
- Desfazer as escolhas não move as vagas de volta: para isso, é preciso aplicar de novo.
- O agente muda as escolhas por `salvar_criterio` sem aplicar às já lidas.

## Como o hub guarda
- `GET` e `PUT /api/preferences` devolvem `areas`, `levels`, `contracts`, `modes`, `cities`, `saved`, `updated_at` e `updated_by`. O `PUT` é o registro inteiro. `POST /api/preferences/undo`, sem corpo, desfaz a última mudança.
- Enquanto `saved` é falso, os valores saem do que o coletor corta hoje: nível acima de pleno sempre fora; PJ fora só se um critério obrigatório em uso pede CLT; só remoto se um deles pede home office.
- Desfazer o primeiro salvamento volta a `saved` falso. Desfazer duas vezes refaz.
- O agente recebe `quero_ver` em `ler_criterio_ativo` e muda com `salvar_criterio` (só os campos enviados, com motivo, no escopo `criterios:escrever`, BR-035). `quero_ver` e campos de um critério vão em chamadas separadas.

## Testes esperados
- T1: Dado que o usuário nunca salvou, quando o hub lê as escolhas, então elas equivalem aos cortes de hoje, com todas as áreas marcadas.
- T2: Dado um grupo sem nenhuma opção, quando o usuário salva, então o hub recusa e diz qual grupo falta, como "Marque ao menos uma área".
- T3: Dada uma mudança salva, quando o usuário desfaz, então os valores anteriores voltam e o histórico guarda os dois passos.
- T4: Dado que o usuário pediu na conversa, quando o agente muda um campo, então os outros campos continuam iguais e o autor fica como agente.
- T5: Dados dois usuários, quando um muda as escolhas, então as do outro não mudam.
