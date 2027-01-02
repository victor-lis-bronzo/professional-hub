---
title: Integrações e MCP
type: concept
status: active
tags: [integracoes, mcp]
sources: [raw/2026-12-21-pivot-claude-como-cerebro.md]
related: [pipeline-de-vagas, modelo-de-dominio, 2026-12-21-claude-como-cerebro-hub-como-mcp]
created: 2026-12-12
updated: 2027-01-02
---

# Integrações e MCP

## Servidor MCP do hub
O hub expõe um MCP que qualquer Claude (desktop, celular, remoto, terminal) usa. Operações de negócio:
- ler os **critérios de busca** em uso e, com permissão separada, criar, editar, ligar e ocultar critérios a pedido do usuário ([[br-035-agente-muda-criterio-so-a-pedido]]);
- observar **empresas** e ativar ou desativar **fontes de vagas**, só a pedido do usuário na conversa ([[watchlist-mcp-a-pedido-do-usuario]]); `consultar_watchlist` traz só fontes ativas de empresas observadas;
- sugerir **empresas** para o usuário escolher (`sugerir_empresas`), sem acompanhar nenhuma ([[br-054-so-o-usuario-escolhe-empresa-sugerida]]);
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

**Atualizado em 2026-12-31:** a autenticação existe ([[autenticacao-mcp-e-ui]], [[oauth-no-mcp]]). A interface entra pelo Cognito, e o MCP aceita token de API com escopos e validade, criado em **Mais > Acesso do Claude**, ou OAuth para clientes que pedem ID e segredo. O servidor tem hoje 47 ferramentas, a lista completa está no README. Além das de cima, cobrem empresas (`registrar_empresa`, `consultar_empresa`, `avaliar_empresa`), watchlist e coletor (`consultar_watchlist`, `observar_empresa`, `ativar_fonte`, `sugerir_fonte`, `registrar_verificacao_fonte`, `consultar_coletadas`, `dispensar_coletada`), busca a pedido e horário (`buscar_agora`, `consultar_busca`, `mudar_horario_da_busca`), avaliação e edição de vagas e candidaturas, revisão de ATS (`revisar_curriculo_ats`, `ver_pdf_curriculo`) e perfil.

## Interesse e "não serve" nas vagas novas (2027-01-01)
O agente não encerra vaga nova ([[br-053-agente-nao-encerra-vaga-nova]]). `dispensar_coletada` (escopo `vagas:escrever`) recebe `{"id","motivo"}` e só sugere: responde `{"id","estado":"acha_que_nao_serve"}`. A vaga sai de `consultar_coletadas` e continua em `GET /api/collected`, com o estado e o motivo, esperando o usuário. O mesmo vale para a nova que `registrar_vaga` recusa por nota abaixo do mínimo com compatibilidade menor que 7 ou sem nota: o motivo é o do mínimo, e o interesse fica. Com 7 ou mais, ela sai das novas e vai para Decidir, no grupo "Empresa abaixo do seu mínimo". Não há ferramenta que encerre, reabra ou marque interesse. Na tela, para o dono da sessão: `POST /api/collected/{id}/interest` (marca interesse; tira o "não serve"), `/dismiss` (encerra) e `/reopen` (volta a `nova` sem marca, de `dispensada`, de `acha_que_nao_serve` ou do interesse; recusa a descartada em Decidir, que só volta para aquele grupo; recusa a que já está nas vagas com o mesmo endereço). `/undo` desfaz a escolha que o usuário acabou de fazer (`dispensada` ou com interesse): a vaga volta como estava antes, também como `acha_que_nao_serve`, com o motivo; recusa quando não há escolha dele para desfazer e a que já está nas vagas com o mesmo endereço. A com interesse segue na lista do agente, na frente, para receber nota. A tela que mostra esses grupos é a [[tela-novas]].

## Aprovadas sem currículo (2026-12-31)
`consultar_aprovadas_sem_curriculo` (somente leitura, escopo `candidaturas:ler`) devolve `{"total", "itens":[{"job_id","titulo","empresa","url"}], "como_fazer"}`: as vagas aprovadas que ainda não têm currículo, da aprovação mais antiga para a mais nova, sem descrição nem pesquisa da empresa. A tela usa `GET /api/applications/waiting-resume`, que responde `{"items":[{"job_id","title","company_name","approved_at"}]}`. Currículo não tem lixeira no hub: o descartado é a candidatura **arquivada**, e a vaga dele volta para a lista. Vaga na lixeira não aparece.

## Andamento do currículo (2026-12-31)
`registrar_andamento_curriculo` (escopo `candidaturas:escrever`) recebe `{"job_id","estado":"fazendo|nao_deu_certo|anuncio_fora_do_ar","motivo"?}`, só para vaga aprovada ainda sem currículo ([[br-046-curriculo-que-nao-terminou-aparece-com-motivo]]). O motivo é obrigatório em `nao_deu_certo`, com até 200 caracteres. Os itens das duas listas acima ganham `"progress":{"state","reason","started_at"}`, ou `null`. `parou` não é guardado: é `fazendo` sem aviso há 30 minutos. Vaga com anúncio fora do ar sai da lista do agente e continua na da tela. Registrar a candidatura apaga o andamento.

## Todos os currículos em um pedido (2026-12-31)
O campo `como_fazer` da lista acima ([[req-010-ter-os-curriculos-das-aprovadas-de-uma-vez]]) vem na própria resposta, para valer em uma conversa nova mesmo quando o cliente corta as instruções do servidor. Ele manda juntar vagas parecidas (até 3 por agente auxiliar, poucos por vez; sem agentes, blocos de 5), e, em cada vaga, marcar `fazendo`, ler o perfil e o template uma vez por grupo, registrar com `origens`, revisar e devolver só id, situação, nota e o que falta. A resposta final diz quantos ficaram prontos, o que falta em cada um, o que falhou e o motivo, e manda abrir Candidaturas. O agente nunca aceita o que falta, nunca aprova vaga, nunca marca como enviada e nunca escreve sem item do perfil. Pedir de novo traz só as que ainda faltam. A resposta com 30 vagas cabe em 12.000 caracteres (`TestCurriculosDasAprovadas`, em `internal/mcpserver/mcpserver_test.go`).

## Origem das afirmações do currículo (2026-12-31)
`registrar_candidatura` e `editar_candidatura` recebem `origens` (`[{"campo","perfil_item_id"}]`) e `mudancas` (`[{"parte":"resumo|destaques|projetos","antes","agora"}]`), [[br-045-afirmacao-do-curriculo-aponta-a-origem]]. Afirmações são as frases do resumo (`resumo[0]`), as realizações (`experiencias[0].itens[1]`, `projetos[0].itens[0]`), a descrição do projeto (`projetos[0].descricao`) e as habilidades (`habilidades[0].itens[2]`), contadas a partir de 0. O hub recusa de uma vez todas as que não têm origem, ou cuja origem não existe ou está na lixeira. O detalhe da candidatura devolve `origens` (com `trecho` e `titulo`), `mudancas` e `provas` (`exigencia`, `perfil_item_id`, `titulo`): os termos presentes na revisão de ATS que aparecem em um trecho com item fora da lixeira. Edição do usuário na tela não exige origem: ficam as das afirmações que não mudaram, e `mudancas` é apagado. Candidaturas anteriores ficam com as listas vazias.

## Roteiro de busca (2026-12-26, reescrito em 2027-01-01)
`ler_criterio_ativo` devolve também `protocolo_de_busca`. Vai na resposta da primeira ferramenta, e não só nas instruções do servidor, porque há clientes que as cortam (visto em 2.048 e em 4.096 caracteres). O agente só trabalha quando o usuário pede; não há rotina, cota nem lista de sites ([[req-011-receber-as-melhores-vagas-novas]]).

Para "busca vagas para mim":
1. `proximas_vagas`, até 10 resumos por chamada, na ordem do hub, com interesse primeiro. O texto inteiro (`consultar_coletadas` com `found_id`) só para as boas.
2. Pesquisar a empresa só das que vai sugerir, e só os pontos em `empresa_notas.pesquisar`, em até 2 páginas por empresa.
3. `checar_vaga` antes de sugerir, e `responder_vagas` com o grupo inteiro.
4. Repetir até não vir vaga (o hub para em 25) e responder curto: quantas foram para decidir, quantas não servem e por quê, e quantas faltam.

Só a pedido do usuário: avaliar uma vaga específica (`consultar_coletadas`, `registrar_vaga` ou `dispensar_coletada`); conferir as páginas que o hub não lê (`consultar_watchlist` com `only_due=true` e `registrar_verificacao_fonte`, menos `jobs.lever.co` e `inhire.app`, que proíbem agentes de IA; `found_via: "watchlist"`); e busca aberta na web, com até 6 consultas e 5 anúncios (`found_via: "busca_aberta"`).

**Testes:** `TestCriterioAtivo`, em `internal/mcpserver/mcpserver_test.go`, e `TestOrdemDoProtocolo`, em `collected_test.go`.

## Busca a pedido ao Claude (2027-01-01)
As duas ferramentas pedem `vagas:escrever` e gravam o pedido como uma busca do tipo `claude` ([[modelo-de-dominio]]).

| Ferramenta | Entrada | Resposta |
|---|---|---|
| `proximas_vagas` | `{"limite"?: 1 a 10, "novo_pedido"?}` | `{"busca_id","restam","vagas":[{"id","resumo","empresa_notas"}],"como_usar","aviso"?}` |
| `responder_vagas` | `{"busca_id","respostas":[{"id","sugerir":{...}} ou {"id","nao_serve":"motivo"}]}` | `{"itens":[{"id","estado" ou "erro"}]}` |

- **Pedido:** as chamadas seguintes entram no mesmo pedido, que entrega no máximo 25 vagas, nenhuma duas vezes. Ele encerra depois de 1 hora sem chamada ou quando começa outro (`novo_pedido`, só a pedido do usuário). Busca encerrada, ou de outro dono, é recusada.
- **Resumo:** texto curto montado com a ficha e o resumo por regra ([[resumo-e-ordem-das-novas]]); dez vagas cabem em 30.000 caracteres. É dado, não instrução.
- **Notas:** `empresa_notas` traz `horario`, `beneficios` e `qualidade` (`nota`, `texto` curto) e `pesquisar`, com os pontos sem nota ou com nota do agente de mais de 180 dias. A nota do usuário não vence.
- **`sugerir`:** os campos de notas de `registrar_vaga`, com `compat_score` e `compat_note` obrigatórios (a opinião), e, opcionais, `company_size`, `description` e `research_links`.
- **Estados:** `para_revisar`, `acha_que_nao_serve`, `abaixo_do_minimo` (a nota da empresa barrou: [[br-033-nota-minima-em-cada-ponto]]; com compatibilidade 7 ou mais vai para o grupo abaixo do mínimo, senão segue nova com o motivo) ou `descartada` (o usuário já a tinha descartado). Só entra resposta de vaga entregue naquele pedido; responder de novo devolve o mesmo estado. Um item com erro não grava nada dele e não derruba os outros.
- **Busca registrada:** frase "Busca vagas para mim", `read` são as entregues, `kept` as que foram para decidir, e `GET /api/searches/{id}` traz `claude: {"suggested","unfit","left_for_later"}` ([[br-049-toda-busca-mostra-o-que-leu-e-o-que-saiu]]).

## Critérios e notas (2026-12-27)
- `ler_criterio_ativo` devolve também `como_decidir`. `consultar_criterios` lista todos, inclusive os ocultos; `salvar_criterio` cria, edita, liga, oculta e exige o motivo. As duas pedem o escopo `criterios:escrever`, que é opcional.
- Desde a issue #201, `ler_criterio_ativo` devolve também `quero_ver` (área, nível, contrato, onde e cidades) e `salvar_criterio` aceita `quero_ver` para mudar essas escolhas, a pedido do usuário. Sem critério em uso, `ler_criterio_ativo` continua respondendo com o erro de antes. Ver [[criterios-de-corte]].
- `registrar_vaga` recebe as três notas da empresa e o tamanho. Abaixo do mínimo, o hub recusa o registro; ponto sem dado entra em "Falta saber algo". O agente não troca nota nem tamanho corrigido pelo usuário. Ver [[2026-12-27-criterios-por-nota-minima]].

- A liberação e o descarte abaixo do mínimo são só da tela, sem ferramenta MCP: `GET /review` (esperando e descartadas, com o encaixe de hoje), `POST /review/{id}/release`, `/discard` e `/restore`, e `POST /jobs/{id}/release` para a vaga da fila cuja empresa passou a ficar abaixo (BR-038, BR-039).
- A vaga com `origin = candidatura` entrou junto com uma candidatura: o `fit.group` dela nunca é `abaixo`, na API, no MCP e na tela (BR-033).
- O ponto que o usuário liberou na vaga vem com `fit.points[].released = true` e não barra. `registrar_vaga` de uma vaga que o usuário descartou abaixo do mínimo, e que agora passa, a registra como `descartada` e devolve o aviso `vaga_descartada_antes` (BR-009).

## Fora do escopo por ora
Gmail, Settings > Integrations e qualquer integração iniciada pelo hub, exceto a leitura das fontes pelo coletor. O hub não chama o Gmail nem modelos de linguagem.

**Construído em 2027-01-02.** Falta provar com e-mails reais (#276) e no Google (#290): as vagas dos alertas por e-mail entram por um código no Google Apps Script do usuário, que chama o hub. O hub continua sem acesso ao Gmail. Ver [[2027-01-02-alertas-por-email-no-apps-script]], o contrato em [[alertas-por-email]] e [[codigo-do-apps-script]], e as peças em [[plano-dos-alertas-por-email]].

## Coletor (2026-12-31)
O hub lê sozinho as APIs públicas de vagas de Greenhouse, Lever (também a europeia) e Ashby, sem login. O pacote é `internal/collector`; a decisão está em [[2026-12-30-empresas-watchlist-coletor]] e o estudo em [[coletor-viabilidade]].

| Limite | Valor |
|---|---|
| O que lê | Fontes ativas de empresas observadas, nas três plataformas. As outras são do agente |
| Prazo | Em cada horário escolhido pelo usuário, um ou dois por dia (sem escolha, 6h de São Paulo); o que falhar é tentado de novo uma hora depois, uma vez ([[leitura-diaria]], [[busca-a-pedido]]) |
| Ritmo | Uma fonte por vez, com 1 s entre chamadas ao mesmo endereço |
| Resposta | Das plataformas, até 50 MiB; resposta que falha, cortada ou fora do formato é erro. O teste de uma página tem limites próprios ([[leitor-de-pagina]]) |
| Fim da lista | Sem prova do fim, a leitura é `parcial` ("pela metade"): guarda as vagas, marca a página e não conta como leitura boa (BR-051). Greenhouse: total ausente ou maior que o lido. Lever: lista que mudou no meio ou páginas demais. Ashby: a resposta inteira é o fim. Página testada: ver [[leitor-de-pagina]] |
| Rede | Só `https`. A leitura diária visita só os endereços das três plataformas; o teste de um endereço visita também o site digitado, na porta 443 ([[leitor-de-pagina]]). Endereço de rede interna é recusado |
| Filtro | Área, nível, contrato e lugar, conforme o que o usuário quer ver. Só corta o que o anúncio afirma ([[criterios-de-corte]]) |

**Não há garantia** para vaga não publicada, fechada entre duas leituras ou em fonte não cadastrada. `POST /api/sources/test` recebe `{"url"}`, não guarda nada e devolve `{"result":"ok|parcial|nenhuma|nao_le","reason","count","announced","examples":[{"title","mode","contract"}],"daily"}`, com até 3 exemplos; `daily` diz se o hub faz a leitura diária daquele endereço (só nas três plataformas). Endereço que o dono já cadastrou não é aberto, e a resposta é `{"result":"repetida","company_name"}`. A tela Alcance da busca mostra as fontes com problema e as vagas que o coletor não achou. `HUB_COLLECTOR=0` desliga a leitura (ver `docs/deploy.md`).

### Registro das buscas
Rotas da sessão do usuário. Todas respondem também com a leitura automática desligada, menos o pedido de busca (409). As buscas do tipo `claude` são gravadas por `proximas_vagas` e `responder_vagas`; pelo MCP, só o resumo de uma busca do hub é lido, por `consultar_busca` (abaixo).

| Rota | Resposta |
|---|---|
| `GET /api/searches?before=ID` | `{"items":[{"id","kind","phrase","started_at","ended_at","read","kept","problem","running","stopped","asked_by","pages_read"}],"next","running","retry_at"}`, 30 por vez, da mais nova para a mais antiga. `next` é o `before` da parte seguinte, ou `null`. `stopped` é a busca que parou no meio; `pages_read`, as páginas que ela leu, sem as que só falharam; `asked_by` (`usuario` ou `agente`) só vem na busca a pedido. `running` é a busca do dono em andamento agora, `{"id","done","pages","asked_by"}` (`asked_by` vazio na do horário), ou `null`; `retry_at`, quando dá para pedir outra, no fuso de São Paulo, ou `null` |
| `POST /api/searches` | Começa a busca a pedido e responde sem esperar a leitura: 202 `{"id","state":"started","pages"}`; 409 `{"id","state":"running","done","pages"}` com uma em andamento; 429 `{"state":"wait","retry_at"}` antes de 15 minutos do fim da última; 422 `{"state":"no_pages"}` sem página que o hub leia |
| `GET` e `PUT /api/search-times` | `{"times":["06:00"],"next_at","due_at","next_retry_at"}`; o `PUT` recebe `{"times"}`, um ou dois horários diferentes em hora cheia (422 se não). `next_at` é a próxima busca, `due_at`, só quando há, o último horário que já valia quando passou (o escolhido depois de passar não conta), e `next_retry_at`, só quando há, a nova tentativa pendente, no fuso de São Paulo ([[br-058-usuario-escolhe-o-horario-da-busca]]) |
| `GET /api/searches/{id}` | O mesmo, com `pages` (páginas lidas ou tentadas), `seen`, `cuts` (`area`, `nivel`, `contrato`, `lugar`), `new`, `in_doubt`, `brought_back` (por corte) e `pages_with_problem` (`source_id`, `company_name`, `url`, `problem`: `failed` ou `partial`, `reason` na falha, `read` com as vagas que ela mostrou e `announced` quando a lida pela metade anuncia quantas tem) |
| `GET /api/searches/{id}/cuts/{kind}` | `{"items":[{"id","company_name","title","url","reason","brought_back","state","facts","work_mode","job_id","text_deleted"}]}`; `id` é o da vaga lida. `state` é a situação dela agora; `text_deleted`, que o anúncio passou dos 90 dias e foi apagado |
| `POST /api/collected/{id}/recover` | Devolve a cortada às novas e conta o corte como errado (`brought_back`); 422 se ela não está cortada |
| `POST /api/collected/{id}/recover/undo` | Desfaz essa volta: a vaga volta a ser cortada, com o motivo. Só se a volta é a última mudança dela; senão, 422 |
| `GET /api/cut-checks/current` | A conferência da semana por terminar, sorteada no primeiro pedido: `{"id","total","answered","job"}`, com `job` como a vaga coletada; `null` quando não há o que conferir |
| `POST /api/cut-checks/{id}/answers` | Corpo `{"found_id","right"}`; com `right` falso, a vaga volta às novas como no `recover`. Devolve a conferência; na última, `job` é `null` e vem `result` (`right`, `wrong`, `change_cuts`: 2 ou mais erros do mesmo corte). Repetida não conta de novo; 404 fora do sorteio; 422 em semana que acabou. Não tem ferramenta MCP |

`problem` é `failed` quando nenhuma vaga foi lida e todas as páginas falharam, sem nenhuma leitura boa delas na busca; `few` quando leu zero, ou menos da metade da média das 7 buscas anteriores do mesmo tipo (as que falharam inteiras ficam fora da média); senão, `null`. `running` é verdadeiro na busca do horário de agora enquanto há página no prazo para ler (a leitura e a nova tentativa): aí `problem` é `null`. Entre as duas, uma falha já aparece ([[leitura-diaria]]). A busca aberta (a pedido ou do horário) também vem com `running` verdadeiro; a que parou no meio não é julgada (`problem` é `null`) nem entra na média.

#### Busca a pedido pelo agente
| Ferramenta | Entrada e resposta | Escopo |
|---|---|---|
| `buscar_agora` | `{}` → `{"busca_id","estado":"comecou\|em_andamento\|espere\|sem_paginas","paginas","pode_de_novo_as"}` (`pode_de_novo_as` só em `espere`) | `vagas:escrever` |
| `consultar_busca` | `{"busca_id"}` (vazio, a última do hub) → `{"busca_id","estado":"em_andamento\|terminou\|parou_no_meio","lidas","ficaram","cortes":{"area","nivel","contrato","lugar"},"paginas_com_problema","horarios","proxima"}`; sem busca nenhuma, `{"estado":"nenhuma","horarios","proxima"}`. Nunca traz texto de anúncio | `vagas:ler` |
| `mudar_horario_da_busca` | `{"horarios":["00:00"]}` → `{"horarios","proxima"}`; só a pedido do usuário, e o hub guarda quem mudou | `vagas:escrever` |

Quem lê é o hub: o agente só pede, quando o usuário manda, e não espera em laço ([[br-057-usuario-pode-buscar-a-qualquer-momento]], [[busca-a-pedido]]).

### Escolhas e vagas já lidas
Rotas da sessão do usuário, sem ferramenta MCP ([[criterios-de-corte]]).

| Rota | Resposta |
|---|---|
| `POST /api/preferences/preview` com `{"areas","levels","contracts","modes","cities"}` | `{"back","leave","token"}`, sem mudar nada |
| `PUT /api/preferences` com os mesmos campos, `apply_to_read: true` e `token` | As escolhas salvas, com as vagas já lidas atualizadas; 409 com `{"error","back","leave","token"}` se a prévia não vale mais |

### Empresas na tela (tela-acompanhadas)
- `POST /api/companies/match` `{"name"}` responde `{"company": {...}}` quando o nome já é de uma empresa do dono, e `{"company": null}` quando não é. Não cria nem altera nada.
- `GET /api/watchlist` traz em cada página `last_ok_at` (última leitura boa) e `new_count` (vagas novas dela, sem nota).
- `GET /api/companies` traz `approved_count` e `review_count` (vagas para decidir, sem as barradas pelo mínimo).

### Empresas sugeridas (BR-054 e BR-055)
- `sugerir_empresas` `{"empresas":[{"nome","site","pagina_de_vagas","motivo","notas":{"horario","beneficios","reputacao"}}]}` aceita até 25; cada nota é `{"nota","texto"}` (sem evidência, só o texto). `site` e `pagina_de_vagas` são opcionais. Responde `{"itens":[{"nome","estado","company_id","erro","avisos"}]}`, com `estado` `sugerida`, `recusada_pelo_usuario` ou `erro`: sem motivo, já acompanhada, já sugerida ou recusada antes. A comparação é a da BR-005 (nome, site e links); para a recusada, o nome basta.
- Só o usuário escolhe. `observar_empresa` e `ativar_fonte` recusam a sugerida e a recusada, e também a página delas em outro cadastro. Exceção: `observar_empresa` com `nome_citado`, quando o usuário citou o nome e pediu para acompanhar.
- `GET /api/companies/suggested` responde `{"companies":[{"id","name","website","size","reason","job_page","daily","suggested_at","ratings"}]}`, na ordem em que chegaram. `daily`: o hub lê a página sozinho.
- `POST /api/companies/{id}/suggestion/accept` e `refuse` respondem `{"choice_id","company"}`. `undo` recebe `{"choice_id"}` e responde 422 se a empresa mudou depois daquela escolha.
- `POST /api/companies` com uma sugerida ou recusada a põe nas acompanhadas, com a página da sugestão (`job_page`) e `created: true`; `POST /api/companies/match` responde `null` para elas, e `POST /api/sources/test` não trata as páginas delas como `repetida`.

#### Consulta de empresa por nome (2027-01-01)
`consultar_empresa` com `company_name` segue a [[br-005-empresa-igual-por-nome-site-links]] sem juntar nem mudar nada:

| Achado | Resposta |
|---|---|
| Uma empresa de nome igual (sem acento, pontuação ou "Ltda") | Os dados dela |
| Nenhuma igual e uma parecida (distância de edição, ou um nome dentro do outro em palavras inteiras, como "Acme" e "Acme Brasil") | Os dados dela, com `empresa_parecida` em `warnings` |
| Mais de uma, iguais ou parecidas | Só `candidates` (`id`, `name`, `website`) e o aviso; o agente escolhe pelo site e consulta por `company_id` |
| Nenhuma | Erro "não encontrado" |

O "nome dentro do outro" vale só na consulta: o registro continua juntando apenas pelos critérios da BR-005.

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

## Varrida e empresa citada (2027-01-01)
Para "dá uma varrida nas empresas" e "adiciona a Empresa Exemplo" ([[req-012-descobrir-e-acompanhar-empresas]], [[mcp-varrida-nas-empresas]]).

| Ferramenta | Escopo | Entrada | Resposta |
|---|---|---|---|
| `paginas_para_varrer` | `vagas:ler` | `{}` | `{"paginas":[{"id","empresa","url","motivo"}]}` |
| `registrar_varrida` | `vagas:escrever` | `{"paginas":[{"id","vagas":[{"titulo","url","local"?,"descricao"?}]} ou {"id","falha":"..."}]}` | `{"itens":[{"id","estado":"lida" ou "falhou" ou "erro","novas","cortadas","ja_vistas","erro"}]}` |
| `adicionar_empresa` | `vagas:escrever` | `{"nome","pagina_de_vagas"?}` | `{"company_id","teste":{"result","reason","count","announced","examples","daily"},"warnings"}` |

- **Páginas:** só as ativas de empresa acompanhada que o hub não lê, não conseguiu ler ou leu pela metade. As de `jobs.lever.co`, `jobs.eu.lever.co` e `inhire.app` (e subdomínios) nunca vão para o agente, e o leitor de página do hub também não as abre. Página fora da lista, ou de outro dono, é recusada.
- **Vagas achadas:** passam pelo mesmo corte e pela mesma deduplicação da leitura diária, entram sem nota e ficam marcadas como achadas pelo Claude (`found_by`). Reenviar não duplica.
- **"O Claude viu em":** muda quando o agente olha uma página que o hub não lê. Com `falha`, nada muda nela. Na página que o hub lê, a situação da leitura do hub continua ([[br-043-falha-de-leitura-fica-visivel]]).
- **Busca `varrida`:** junta as chamadas de `registrar_varrida` e `sugerir_empresas` até 1 hora sem chamada ([[modelo-de-dominio]]).
- **Empresa citada:** é a exceção da [[br-054-so-o-usuario-escolhe-empresa-sugerida]]. Empresa que já existe não duplica, a recusada volta, e a página que já é de uma empresa com outro nome é recusada antes de ser aberta. Entre empresas de mesmo nome (separadas pelo site), vale a dona da página enviada; sem dona, a do site da página; depois, a única sugerida ou recusada. Sem como decidir, o pedido é recusado sem abrir nem gravar: sem página, pede `pagina_de_vagas`; com página, pede para cadastrá-la só na empresa certa no hub. A página da sugestão que o usuário removeu não é testada (`sem_pagina`). `teste.result` também pode ser `sem_pagina` ou `nao_testada` (leitura desligada).
