---
title: Integrações e MCP
type: concept
status: active
tags: [integracoes, mcp]
sources: [raw/2026-12-21-pivot-claude-como-cerebro.md]
related: [pipeline-de-vagas, modelo-de-dominio, 2026-12-21-claude-como-cerebro-hub-como-mcp]
created: 2026-12-12
updated: 2027-01-01
---

# Integrações e MCP

## Servidor MCP do hub
O hub expõe um MCP que qualquer Claude (desktop, celular, remoto, terminal) usa. Operações de negócio:
- ler os **critérios de busca** em uso e, com permissão separada, criar, editar, ligar e ocultar critérios a pedido do usuário ([[br-035-agente-muda-criterio-so-a-pedido]]);
- observar **empresas** e ativar ou desativar **fontes de vagas**, só a pedido do usuário na conversa ([[watchlist-mcp-a-pedido-do-usuario]]); `consultar_watchlist` traz só fontes ativas de empresas observadas;
- cadastrar e consultar **vagas** e **empresas**, com link e anexos/links de pesquisa; uma empresa pode ser registrada sem vaga (`registrar_empresa`), e a ordem é `avaliar_empresa`, `registrar_pesquisa_empresa` e `sugerir_fonte` ([[ui-adicionar-empresa]]);
- sugerir descarte de vaga, com motivo (o usuário confirma no hub);
- obter o **template, as regras de ATS e as instruções** de CV;
- cadastrar **candidaturas** com os dados do CV em JSON (validados), criando vaga e empresa se preciso;
- pedir pré-visualização do PDF e avisos, e baixar o PDF compilado na hora;
- marcar candidatura como enviada e registrar eventos de status;
- ler, editar, importar e exportar o **perfil** ([[perfil-no-mcp]]), com escopos próprios;
- checar duplicatas antes de enviar.

Acesso protegido por autenticação ([[autenticacao-mcp-e-ui]]), pois o hub fica online 24/7. Ver [[2026-12-21-claude-como-cerebro-hub-como-mcp]].

## Estado real (2026-12-21)
Implementado em [[servidor-mcp-hub]]: `ler_criterio_ativo`, `checar_vaga`, `registrar_vaga`, `consultar_vagas`, `consultar_vaga`, `sugerir_descarte_vaga`, `registrar_pesquisa_empresa`, `registrar_candidatura`, `marcar_candidatura_enviada`, `consultar_candidaturas`, `consultar_candidatura`, `obter_template_cv`, `validar_curriculo`, `editar_vaga`, `contexto_candidatura` (somente leitura) e `registrar_anotacao_candidatura` ([[candidatura-pronta-para-enviar]]). Na época, a autenticação definitiva ainda não existia e o acesso usava um token de API do `.env`.

**Atualizado em 2026-12-31:** a autenticação existe ([[autenticacao-mcp-e-ui]], [[oauth-no-mcp]]). A interface entra pelo Cognito, e o MCP aceita token de API com escopos e validade, criado em **Mais > Acesso do Claude**, ou OAuth para clientes que pedem ID e segredo. O servidor tem hoje 38 ferramentas, a lista completa está no README. Além das de cima, cobrem empresas (`registrar_empresa`, `consultar_empresa`, `avaliar_empresa`), watchlist e coletor (`consultar_watchlist`, `observar_empresa`, `ativar_fonte`, `sugerir_fonte`, `registrar_verificacao_fonte`, `consultar_coletadas`, `dispensar_coletada`), avaliação e edição de vagas e candidaturas, revisão de ATS (`revisar_curriculo_ats`, `ver_pdf_curriculo`) e perfil.

## Interesse e "não serve" nas vagas novas (2027-01-01)
O agente não encerra vaga nova ([[br-053-agente-nao-encerra-vaga-nova]]). `dispensar_coletada` (escopo `vagas:escrever`) recebe `{"id","motivo"}` e só sugere: responde `{"id","estado":"acha_que_nao_serve"}`. A vaga sai de `consultar_coletadas` e continua em `GET /api/collected`, com o estado e o motivo, esperando o usuário. O mesmo vale para a nova que `registrar_vaga` recusa por nota abaixo do mínimo com compatibilidade menor que 7 ou sem nota: o motivo é o do mínimo, e o interesse fica. Com 7 ou mais, ela sai das novas e vai para Decidir, no grupo "Empresa abaixo do seu mínimo". Não há ferramenta que encerre, reabra ou marque interesse. Na tela, para o dono da sessão: `POST /api/collected/{id}/interest` (marca interesse; tira o "não serve"), `/dismiss` (encerra) e `/reopen` (volta a `nova` sem marca, de `dispensada`, de `acha_que_nao_serve` ou do interesse; recusa a descartada em Decidir, que só volta para aquele grupo; recusa a que já está nas vagas com o mesmo endereço). A com interesse segue na lista do agente, na frente, para receber nota. A tela que mostra esses grupos é a [[tela-novas]], ainda não construída: até lá, a que o agente acha que não serve não aparece na aba Novas.

## Aprovadas sem currículo (2026-12-31)
`consultar_aprovadas_sem_curriculo` (somente leitura, escopo `candidaturas:ler`) devolve `{"total", "itens":[{"job_id","titulo","empresa","url"}], "como_fazer"}`: as vagas aprovadas que ainda não têm currículo, da aprovação mais antiga para a mais nova, sem descrição nem pesquisa da empresa. A tela usa `GET /api/applications/waiting-resume`, que responde `{"items":[{"job_id","title","company_name","approved_at"}]}`. Currículo não tem lixeira no hub: o descartado é a candidatura **arquivada**, e a vaga dele volta para a lista. Vaga na lixeira não aparece.

## Andamento do currículo (2026-12-31)
`registrar_andamento_curriculo` (escopo `candidaturas:escrever`) recebe `{"job_id","estado":"fazendo|nao_deu_certo|anuncio_fora_do_ar","motivo"?}`, só para vaga aprovada ainda sem currículo ([[br-046-curriculo-que-nao-terminou-aparece-com-motivo]]). O motivo é obrigatório em `nao_deu_certo`, com até 200 caracteres. Os itens das duas listas acima ganham `"progress":{"state","reason","started_at"}`, ou `null`. `parou` não é guardado: é `fazendo` sem aviso há 30 minutos. Vaga com anúncio fora do ar sai da lista do agente e continua na da tela. Registrar a candidatura apaga o andamento.

## Todos os currículos em um pedido (2026-12-31)
O campo `como_fazer` da lista acima ([[req-010-ter-os-curriculos-das-aprovadas-de-uma-vez]]) vem na própria resposta, para valer em uma conversa nova mesmo quando o cliente corta as instruções do servidor. Ele manda juntar vagas parecidas (até 3 por agente auxiliar, poucos por vez; sem agentes, blocos de 5), e, em cada vaga, marcar `fazendo`, ler o perfil e o template uma vez por grupo, registrar com `origens`, revisar e devolver só id, situação, nota e o que falta. A resposta final diz quantos ficaram prontos, o que falta em cada um, o que falhou e o motivo, e manda abrir Candidaturas. O agente nunca aceita o que falta, nunca aprova vaga, nunca marca como enviada e nunca escreve sem item do perfil. Pedir de novo traz só as que ainda faltam. A resposta com 30 vagas cabe em 12.000 caracteres (`TestCurriculosDasAprovadas`, em `internal/mcpserver/mcpserver_test.go`).

## Origem das afirmações do currículo (2026-12-31)
`registrar_candidatura` e `editar_candidatura` recebem `origens` (`[{"campo","perfil_item_id"}]`) e `mudancas` (`[{"parte":"resumo|destaques|projetos","antes","agora"}]`), [[br-045-afirmacao-do-curriculo-aponta-a-origem]]. Afirmações são as frases do resumo (`resumo[0]`), as realizações (`experiencias[0].itens[1]`, `projetos[0].itens[0]`), a descrição do projeto (`projetos[0].descricao`) e as habilidades (`habilidades[0].itens[2]`), contadas a partir de 0. O hub recusa de uma vez todas as que não têm origem, ou cuja origem não existe ou está na lixeira. O detalhe da candidatura devolve `origens` (com `trecho` e `titulo`), `mudancas` e `provas` (`exigencia`, `perfil_item_id`, `titulo`): os termos presentes na revisão de ATS que aparecem em um trecho com item fora da lixeira. Edição do usuário na tela não exige origem: ficam as das afirmações que não mudaram, e `mudancas` é apagado. Candidaturas anteriores ficam com as listas vazias.

## Roteiro de busca (2026-12-26, atualizado em 2026-12-31)
`ler_criterio_ativo` devolve também `protocolo_de_busca`. Vai na resposta da primeira ferramenta, e não só nas instruções do servidor, porque há clientes que as cortam (visto em 2.048 e em 4.096 caracteres). As cotas são estimativas: rever depois de uma semana de uso.

A ordem começa pelo que o hub já leu ([[2026-12-30-empresas-watchlist-coletor]], [[coletor-mcp-entrega-para-avaliacao]]):
1. Chamar `consultar_coletadas` (com `found_id`, quando o usuário pedir uma vaga só), avaliar cada vaga sem abrir o anúncio e registrar (`registrar_vaga` com `found_id`) ou dizer que não serve (`dispensar_coletada`, com motivo). As vagas vêm na ordem do hub, cada uma com `summary` e, na lista, `order` com a posição e o motivo ([[resumo-e-ordem-das-novas]]); `GET /collected` usa a mesma ordem para a tela.
2. Chamar `consultar_watchlist` com `only_due=true`: vêm as fontes que o hub não lê ou não conseguiu ler. Visitar todas, menos `jobs.lever.co`, que proíbe agentes de IA (o problema é contado ao usuário), e registrar cada uma com `registrar_verificacao_fonte` (`result: "ok"` com `count`, ou `result: "erro"` com `error_text`). Bloqueio de site vira `erro`, nunca contorno.
3. Fazer busca aberta com cota menor (mínimo de 6 consultas em ao menos 3 tipos de fonte) para descobrir novas empresas.
4. Em toda chamada de `registrar_vaga`, informar `found_id` ou `found_via` (`"watchlist"` ou `"busca_aberta"`).
5. O relatório final lista coletadas avaliadas, registradas e as que o agente acha que não servem, e fontes vencidas, verificadas, com falha e não verificadas (com o motivo).

**Exemplo:** a rodada encontra 2 fontes vencidas (`Empresa Aurora` em `https://carreiras.example.com/aurora` com 3 vagas, registrada como `ok` e vagas com `found_via: "watchlist"`; e `Empresa Brisa` em `https://carreiras.example.com/brisa`, bloqueada e registrada como `erro`). Depois, o agente executa 6 consultas em 3 tipos de fonte (ex.: agregador, ATS e quadro de vagas) e registra eventuais vagas novas com `found_via: "busca_aberta"`.

**Teste:** `TestCriterioAtivo` em `internal/mcpserver/mcpserver_test.go` verifica que `protocolo_de_busca` nomeia `consultar_coletadas`, `dispensar_coletada`, `consultar_watchlist`, `registrar_verificacao_fonte`, `registrar_vaga`, `found_via`, as cotas (`6 consultas`, `ao menos 3 tipos`, `30 anúncios`) e os campos do relatório final. `TestOrdemDoProtocolo`, em `collected_test.go`, verifica a ordem dos passos.

## Critérios e notas (2026-12-27)
- `ler_criterio_ativo` devolve também `como_decidir`. `consultar_criterios` lista todos, inclusive os ocultos; `salvar_criterio` cria, edita, liga, oculta e exige o motivo. As duas pedem o escopo `criterios:escrever`, que é opcional.
- Desde a issue #201, `ler_criterio_ativo` devolve também `quero_ver` (área, nível, contrato, onde e cidades) e `salvar_criterio` aceita `quero_ver` para mudar essas escolhas, a pedido do usuário. Sem critério em uso, `ler_criterio_ativo` continua respondendo com o erro de antes. Ver [[criterios-de-corte]].
- `registrar_vaga` recebe as três notas da empresa e o tamanho. Abaixo do mínimo, o hub recusa o registro; ponto sem dado entra em "Falta saber algo". O agente não troca nota nem tamanho corrigido pelo usuário. Ver [[2026-12-27-criterios-por-nota-minima]].

- A liberação e o descarte abaixo do mínimo são só da tela, sem ferramenta MCP: `GET /review` (esperando e descartadas, com o encaixe de hoje), `POST /review/{id}/release`, `/discard` e `/restore`, e `POST /jobs/{id}/release` para a vaga da fila cuja empresa passou a ficar abaixo (BR-038, BR-039).
- A vaga com `origin = candidatura` entrou junto com uma candidatura: o `fit.group` dela nunca é `abaixo`, na API, no MCP e na tela (BR-033).
- O ponto que o usuário liberou na vaga vem com `fit.points[].released = true` e não barra. `registrar_vaga` de uma vaga que o usuário descartou abaixo do mínimo, e que agora passa, a registra como `descartada` e devolve o aviso `vaga_descartada_antes` (BR-009).

## Fora do escopo por ora
Gmail, Settings > Integrations e qualquer integração iniciada pelo hub, exceto a leitura das fontes pelo coletor. O hub não chama o Gmail nem modelos de linguagem.

## Coletor (2026-12-31)
O hub lê sozinho as APIs públicas de vagas de Greenhouse, Lever (também a europeia) e Ashby, sem login. O pacote é `internal/collector`; a decisão está em [[2026-12-30-empresas-watchlist-coletor]] e o estudo em [[coletor-viabilidade]].

| Limite | Valor |
|---|---|
| O que lê | Fontes ativas de empresas observadas, nas três plataformas. As outras são do agente |
| Prazo | Uma vez por dia, a partir das 6h de São Paulo; o que falhar é tentado de novo às 7h, uma vez ([[leitura-diaria]]) |
| Ritmo | Uma fonte por vez, com 1 s entre chamadas ao mesmo endereço |
| Resposta | Das plataformas, até 50 MiB; resposta que falha, cortada ou fora do formato é erro. O teste de uma página tem limites próprios ([[leitor-de-pagina]]) |
| Fim da lista | Sem prova do fim, a leitura é `parcial` ("pela metade"): guarda as vagas, marca a página e não conta como leitura boa (BR-051). Greenhouse: total ausente ou maior que o lido. Lever: lista que mudou no meio ou páginas demais. Ashby: a resposta inteira é o fim. Página testada: ver [[leitor-de-pagina]] |
| Rede | Só `https`. A leitura diária visita só os endereços das três plataformas; o teste de um endereço visita também o site digitado, na porta 443 ([[leitor-de-pagina]]). Endereço de rede interna é recusado |
| Filtro | Área, nível, contrato e lugar, conforme o que o usuário quer ver. Só corta o que o anúncio afirma ([[criterios-de-corte]]) |

**Não há garantia** para vaga não publicada, fechada entre duas leituras ou em fonte não cadastrada. `POST /api/sources/test` recebe `{"url"}`, não guarda nada e devolve `{"result":"ok|parcial|nenhuma|nao_le","reason","count","announced","examples":[{"title","mode","contract"}]}`, com até 3 exemplos. A tela Alcance da busca mostra as fontes com problema e as vagas que o coletor não achou. `HUB_COLLECTOR=0` desliga a leitura (ver `docs/deploy.md`).

### Registro das buscas
Rotas só de leitura, da sessão do usuário, que respondem também com a leitura automática desligada. Não há ferramenta MCP.

| Rota | Resposta |
|---|---|
| `GET /api/searches?before=ID` | `{"items":[{"id","kind","phrase","started_at","read","kept","problem"}],"next"}`, 30 por vez, da mais nova para a mais antiga. `next` é o `before` da parte seguinte, ou `null` |
| `GET /api/searches/{id}` | O mesmo, com `ended_at`, `seen`, `cuts` (`area`, `nivel`, `contrato`, `lugar`), `new`, `in_doubt`, `brought_back` (por corte) e `pages_with_problem` (`source_id`, `company_name`, `url`, `problem`: `failed` ou `partial`, e `reason` na falha) |
| `GET /api/searches/{id}/cuts/{kind}` | `{"items":[{"id","company_name","title","url","reason","brought_back"}]}`; `id` é o da vaga lida |

`problem` é `failed` quando nenhuma vaga foi lida e todas as páginas falharam; `few` quando leu zero, ou menos da metade da média das 7 buscas anteriores do mesmo tipo (as que falharam inteiras ficam fora da média); senão, `null`. A busca do dia ainda em andamento pode aparecer como `few` até terminar ([[leitura-diaria]]).

### Escolhas e vagas já lidas
Rotas da sessão do usuário, sem ferramenta MCP ([[criterios-de-corte]]).

| Rota | Resposta |
|---|---|
| `POST /api/preferences/preview` com `{"areas","levels","contracts","modes","cities"}` | `{"back","leave","token"}`, sem mudar nada |
| `PUT /api/preferences` com os mesmos campos, `apply_to_read: true` e `token` | As escolhas salvas, com as vagas já lidas atualizadas; 409 com `{"error","back","leave","token"}` se a prévia não vale mais |

## Regras de negócio e casos de borda
| Caso | Comportamento esperado | Fonte |
|---|---|---|
| Hub fora do ar | O Claude avisa o usuário | a confirmar |
| Chamada sem credencial válida | Recusada com erro claro, sem vazar dados | schema R5 |

## Revisão de ATS
`ver_pdf_curriculo` devolve a imagem e o texto do PDF e grava os critérios do arquivo ([[2026-12-26-agente-ve-o-pdf]]). A revisão tem duas etapas: `revisar_curriculo_ats` e depois `ver_pdf_curriculo`, que traz a nota de leitura ([[2026-12-26-nota-de-leitura-ats]]).

O agente grava a revisão do currículo com `revisar_curriculo_ats`; o hub deriva a situação dos critérios e só o usuário aceita lacuna ([[req-009-so-enviar-curriculo-revisado]]).

## Testes esperados
- T1: Dada uma chamada sem credencial válida, quando ela chega ao MCP, então é recusada sem devolver dados.
- T2: Dada qualquer ferramenta do MCP, quando ela é publicada, então exige uma permissão declarada.
