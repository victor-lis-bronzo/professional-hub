---
title: Modelo de domínio
type: concept
status: active
tags: [vagas]
sources: [raw/2026-12-21-pivot-claude-como-cerebro.md, raw/2026-12-21-respostas-dominio-e-seguranca.md]
related: [pipeline-de-vagas, integracoes-e-mcp, 2026-12-21-claude-como-cerebro-hub-como-mcp]
created: 2026-12-21
updated: 2027-01-01
---

# Modelo de domínio

> [!NOTE] Vocabulário oficial no [[glossary]]; regras de negócio no [[catalog]]. Esta página descreve o modelo técnico de dados.

Quatro entidades principais, em cadeia: **candidatura → vaga → empresa**. Modelagem detalhada (campos, tabelas) fica para a task [[modelo-de-vagas]].

## Entidades
| Entidade | Papel | Relações |
|---|---|---|
| Empresa | Quem contrata. Guarda a pesquisa: links (ex.: Glassdoor), anexos e notas para avaliar se a empresa é boa. | Tem várias vagas. |
| Vaga | Oportunidade com link, título e origem (agente, manual ou candidatura). Pode existir sem candidatura. | Pertence a uma empresa; pode ter candidaturas. |
| Candidatura | Entidade mais complexa: dados do CV em JSON, versão do template, estado, histórico de eventos e datas. | Sempre pertence a uma vaga. |
| Critério de busca | Regra que o usuário edita e o agente lê por MCP. É obrigatório (da vaga ou nota mínima da empresa) ou de tamanho, que só ordena. Vários em uso ao mesmo tempo; o histórico guarda autor e motivo. | Independente. |
| Item do perfil | Fato, ponto de vista ou regra do usuário, com prova, situação e visibilidade, em uma categoria. Tem histórico e lixeira. | Pertence a uma categoria do perfil. |
| Evento de status | Registro datado de cada mudança de estado de vaga ou candidatura. | Pertence a uma vaga ou candidatura. |
| Anotação de candidatura | Registro de uma etapa do processo seletivo (entrevista, teste, pergunta, retorno, nota), com data, texto e origem (usuário ou agente). Tem lixeira. | Pertence a uma candidatura. |
| Anexo ou link | Arquivo ou URL guardado, ligado à empresa (pesquisa). O CV não é arquivo: são dados em JSON na candidatura, e o PDF é compilado na hora. | Pertence a uma empresa ou candidatura. |

## Regras
- Criar candidatura sem vaga existente cria a vaga; sem empresa existente, cria a empresa.
- Uma empresa pode existir sem vaga: o usuário a adiciona na tela e o agente usa `registrar_empresa` ([[ui-adicionar-empresa]]). Duas empresas são a mesma pelo site (`norm.CompanySite`): `dominio/empresa` num sistema de recrutamento, `linkedin.com/company/<slug>` no LinkedIn, o endereço em outro site de vagas e o domínio próprio nos demais; nunca só o domínio de uma plataforma. As anotações e os links de pesquisa se editam na página da empresa.
- Uma vaga sem candidatura continua válida (curadoria).
- Uma vaga pode ter **mais de uma candidatura**, se a vaga permitir (reaplicar).
- **Mesma empresa:** compara nome aproximado (não exato), domínio e links. Em caso de dúvida, avisa em vez de mesclar.
- **Duplicatas só avisam**, nunca bloqueiam (decidido em 2026-12-21).
- Preparado para múltiplos usuários: toda entidade pertence a um usuário (ver [[autenticacao-mcp-e-ui]]).

## Estado real (2026-12-21)
Implementado em [[modelo-de-vagas]]: tabelas `companies`, `jobs`, `applications`, `status_events`, `search_criteria`, `attachments`, todas com `owner_id` e chaves estrangeiras compostas `(owner_id, id)`. Valores de situação gravados em português sem acento (`para_revisar`, `candidatada`, `pendente`, `enviada`...). Anotações do processo ficam em `application_notes` (migração 0009). Anexos pertencem à empresa (pesquisa ou endereço de divulgação) ou à candidatura. Descarte sugerido fica na própria vaga (`discard_suggested_*`) até o usuário confirmar ou recusar.

## Notas e motivo da entrada (2026-12-27)
Migração 0017: a vaga guarda nota, texto e origem de horário, benefícios e reputação (colunas `quality_*`), o tamanho da empresa e o `entry_decision`, o motivo da entrada, que não muda. O grupo na fila é calculado na leitura. Ver [[2026-12-27-criterios-por-nota-minima]].

## Notas na empresa e vagas abaixo do mínimo (2026-12-30)
Migrações 0018 e 0019: as notas de horário, benefícios e reputação passaram a morar em `company_ratings` (histórico só de acréscimo, com `scope`: `geral`, `ti`, `outro_setor` ou `nao_se_sabe`, e `origin`: `agente` ou `usuario`). A empresa também guarda `size`, `my_score` e `my_note`. A coluna `is_target` ficou sem uso na migração 0026: quem era alvo virou observada ([[empresas-remover-alvo]]). A vaga mantém apenas compatibilidade e, como exceção (`esta_vaga`), nota própria com evidência daquele time. Crítica com `scope = outro_setor` não barra: conta como sem dado. Vagas barradas apenas pela nota da empresa com compatibilidade 7 ou mais vão para `found_jobs` (estado `reavaliar_empresa`), preservando as notas da empresa; só o usuário pode liberar (criando exceção na vaga com motivo) ou descartar. Desde a issue #213 elas aparecem em Decidir, no grupo "Empresa abaixo do seu mínimo": descartar muda o estado para `dispensada` (a nota de compatibilidade a distingue da dispensada em Novas, que não tem) e "Voltar para decidir" a devolve a `reavaliar_empresa`, nunca à fila. A barrada que o agente registra de novo e passa vira vaga (`virou_vaga`) e sai do grupo; se o usuário a tinha descartado, a vaga começa `para revisar` (BR-012) e o hub a devolve em seguida a `descartada`, com o registro no histórico e o aviso `vaga_descartada_antes`, numa entrada só (BR-009). Se ele está se candidatando a ela, vai para decidir. Ver [[2026-12-30-empresas-watchlist-coletor]].

## Fontes e vagas coletadas (2026-12-31)
Migrações 0020 a 0025. `company_sources` guarda as fontes de cada empresa (plataforma, última verificação, contagem habitual, erro e quem ativou); `collected_at` é a leitura do coletor, separada da verificação que o agente registra. A coluna `companies.watch_priority` ficou sem uso: toda página é lida em cada horário da busca ([[leitura-diaria]]).

Migração 0032: `jobs.release_reason` guarda o motivo de o usuário ter liberado uma vaga apesar do mínimo (BR-038), e `jobs.released_points`, os pontos liberados. Só esses pontos, enquanto são a exceção do usuário nesta vaga, não a deixam abaixo do mínimo (`fit.points[].released` na API). A nota da empresa não muda; outro ponto que ficar abaixo, pela empresa, por uma nota dada depois só nesta vaga ou porque o mínimo subiu, volta a barrar; liberar de novo não regrava o motivo do ponto já liberado; e apagar a exceção ("Voltar à nota da empresa") tira o ponto dos liberados. Nas vagas liberadas antes, a migração marca só os pontos que a recusa guardada citava, com a mesma nota e um motivo só; na dúvida, o ponto continua barrando. O motivo de um descarte pode ser anotado depois, pelo usuário, em vaga descartada (`PATCH /jobs/{id}` com `discard_reason`).

Migração 0038: `company_sources.last_ok_at` guarda a última leitura boa, até o fim, da página; a falha e a leitura pela metade não a mudam ([[tela-acompanhadas]]). Nas páginas já lidas, só a que deu certo na última vez ganhou a data.

Migração 0039: `companies` ganha a sugestão do Claude ([[br-054-so-o-usuario-escolhe-empresa-sugerida]], [[br-055-empresa-recusada-nao-volta]]): `suggestion` (vazio, `sugerida`, `aceita` ou `recusada`), `suggestion_reason`, `suggestion_page`, `suggested_at`, `suggestion_new` (a sugestão criou o cadastro; volta a zero quando o usuário a adiciona ou a acompanha por outro caminho), `suggestion_choice` e `suggestion_source` (a escolha que o desfazer pode reverter) e `refused_at`, que fica mesmo se o usuário adicionar a empresa depois. As três notas vão para `company_ratings` e a página para `company_sources`, desligada. A sugerida não entra em `GET /api/companies` nem em `GET /api/watchlist`; a recusada que só existia pela sugestão também não, enquanto não tiver vaga nem for acompanhada ou adicionada; depois de adicionada, ela continua em Todas mesmo sem acompanhamento.

Migração 0031: `company_sources.partial` marca a leitura que não chegou ao fim da lista e `announced_count` guarda quantas vagas a página anuncia (0, não se sabe). Nas respostas, `last_result` e a situação aparecem como `parcial` (BR-051). Uma vaga coletada entra em `found_jobs` com a ficha (`facts`: valor literal e origem) e passa por estes estados:

| Estado | Significado | Quem muda |
|---|---|---|
| `nova` | Espera a avaliação do agente | coletor; usuário, ao recuperar ou ao aplicar as escolhas às já lidas |
| `filtrada` | O anúncio contraria um critério; guarda o motivo. A nova que o agente avalia abaixo do mínimo não vem para cá: com compatibilidade 7 ou mais passa a `reavaliar_empresa`; senão, continua `nova` com `unfit_at` (aparece como `acha_que_nao_serve`) | coletor; usuário, ao aplicar as escolhas às já lidas ou ao desfazer uma recuperação |
| `reavaliar_empresa` | Barrada só pela nota da empresa | agente, ao registrar |
| `virou_vaga` | Já está em `jobs`. Com `found_via = coletor`, salvo quando o agente a registrou pelo endereço, com outra origem | agente, ao registrar; usuário, ao liberar em Decidir |
| `dispensada` | Encerrada antes de virar vaga. A encerrada em Novas volta a `nova` quando o usuário quiser; a descartada abaixo do mínimo (tem nota de compatibilidade) só volta para aquele grupo, em Decidir | usuário (as dispensadas pelo agente antes da migração 0036 continuam assim) |

O mesmo endereço nunca entra duas vezes, então outra leitura não desfaz uma escolha. A mesma vaga em outro endereço também não entra; se a conhecida é de um site de vagas e a nova é da página da empresa, o endereço dela, em `found_jobs` e em `jobs`, passa a ser o da página da empresa ([[br-052-mesma-vaga-aparece-uma-vez]], [[leitura-diaria]]). Regras: [[br-041-coletor-nao-inventa-fato]], [[br-042-vaga-filtrada-pode-ser-recuperada]] e [[br-043-falha-de-leitura-fica-visivel]].

Migração 0036. `found_jobs` ganha `interest_at` (o usuário marcou interesse) e `unfit_at` (o agente acha que não serve; o motivo fica em `reason`). Nos dois casos o estado gravado continua `nova`; nas respostas, a que tem `unfit_at` aparece como `acha_que_nao_serve` e sai da lista de avaliação do agente, e a com interesse leva `interest: true`. `found_job_events` guarda quem mudou a situação de uma vaga nova (`agente` ou `usuario`), de qual para qual (`nova`, `com_interesse`, `acha_que_nao_serve`, `filtrada`, `reavaliar_empresa`, `dispensada`), o motivo e a data; tem `owner_id`. Entram as escolhas do usuário, a sugestão do agente (também a recusa de `registrar_vaga` por nota abaixo do mínimo que a deixa em `nova`) e, em Decidir, o descartar e o "Voltar para decidir"; os cortes do hub, o registro da vaga e a passagem para `reavaliar_empresa` não ([[br-053-agente-nao-encerra-vaga-nova]]).

## Andamento do currículo (2026-12-31)
Uma linha por vaga em `resume_progress`: estado (`fazendo`, `nao_deu_certo`, `anuncio_fora_do_ar`), motivo, começo e último aviso. `parou` é calculado. A linha some quando a candidatura é registrada e junto com a vaga apagada de vez ([[br-046-curriculo-que-nao-terminou-aparece-com-motivo]], [[integracoes-e-mcp]]).

## Origem das afirmações (2026-12-31)
A candidatura guarda, em JSON, a origem de cada afirmação do currículo no perfil (`cv_origins`) e o que mudou do currículo base (`cv_changes`), na migração 0028 ([[br-045-afirmacao-do-curriculo-aponta-a-origem]], [[integracoes-e-mcp]]).

## O que o usuário quer ver (2026-12-31)
Migração 0029. `preferences` tem um registro por dono (`owner_id`), com as escolhas em JSON (`data`), criado no primeiro salvamento; sem linha, o hub responde o equivalente dos cortes de hoje. `preferences_history` guarda, a cada mudança, a ação (`salvo` ou `desfeito`), o antes e o depois (`before_data`, `after_data`), o autor (`actor`: `agente`, `usuario` ou `sistema`), o motivo (`reason`) e a data (`created_at`), o que permite desfazer ([[criterios-de-corte]]).

## Corte como dado (2026-12-31)
Migração 0030. `found_jobs` ganha `cut_kind` (`area`, `nivel`, `contrato` ou `lugar`; vazio quando o hub não cortou) e `in_doubt` (0 ou 1: a vaga passou, mas o título não diz a área). A frase com a palavra do anúncio continua em `reason`. Trazer a vaga de volta apaga o motivo e mantém `cut_kind`: uma `nova` com tipo de corte foi trazida de volta. Se o agente depois a recusar, o tipo é apagado. Aplicar as escolhas às vagas já lidas também muda o tipo e o motivo, e a que volta assim fica sem eles. Vagas cortadas antes da migração ficam sem tipo ([[criterios-de-corte]], [[br-047-anuncio-com-opcao-desmarcada-e-cortado]], [[br-048-titulo-em-duvida-fica-visivel]]).

## Registro de cada busca (2026-12-31)
Migração 0033. `searches` é uma busca (`kind`: `hub`, `claude` ou `varrida`; frase, começo e fim; `day` é o horário da busca do horário, como `2026-12-30T06`). As do tipo `hub` são as leituras; as do tipo `claude`, os pedidos ao Claude (abaixo); as do tipo `varrida`, as varridas nas empresas (abaixo). `search_pages` tem uma linha por página lida na busca, com quantas vagas contou e o problema (`failed` ou `partial`). `search_jobs` liga cada vaga lida pela primeira vez à busca, com o título, o endereço, o corte, o motivo, a dúvida e quando foi trazida de volta. Os totais saem dessas linhas, que guardam o que aconteceu na leitura mesmo que a vaga em `found_jobs` mude ou a página seja removida. Vagas lidas antes da migração não têm busca. A migração 0040 acrescenta `search_pages.read_ok`: a página chegou a ser lida nesta busca, mesmo que uma leitura posterior tenha falhado; nas linhas antigas, vale para a que não falhou ou que já contava vagas. Todas têm `owner_id` ([[leitura-diaria]], [[br-049-toda-busca-mostra-o-que-leu-e-o-que-saiu]]).

Migração 0043 (busca a pedido, [[busca-a-pedido]]). `searches` ganha `asked_by` (`usuario` ou `agente`; vazio nas outras), `state` (`running` enquanto o hub lê, `stopped` quando parou no meio, vazio quando terminou) e `finished_at`, o fim da última leitura inteira, de onde contam os 15 minutos. A busca a pedido é do tipo `hub` com `day` vazio: não soma na do dia. Ao subir, o hub marca como `stopped` a que ficou aberta. A leitura a pedido não muda `company_sources.collected_at` nem `collect_failed`: não adia a do horário nem mexe na nova tentativa.

Migração 0044 ([[br-058-usuario-escolhe-o-horario-da-busca]]). `search_times` guarda, por dono, os horários escolhidos (`times`, como `06:00,18:00`), desde quando vale cada um (`since`, na mesma ordem; vazio, desde sempre), a última troca (`changed_at`) e quem a fez (`changed_by`); sem linha, 6h. Tem `owner_id`. Em `searches`, `day` passa a dizer a hora, e as buscas antigas viram as das 6h.

Migração 0037. `search_offers` tem uma linha por vaga entregue em um pedido ao Claude, com o resultado (`sugerida`, `nao_serve` ou vazio, sem resposta), o estado devolvido e quando foi respondida; tem `owner_id`. `searches.left_count` são as vagas novas que ficaram para depois, na última chamada do pedido. Nesse tipo de busca, `ended_at` é a última chamada ([[integracoes-e-mcp]]).

Migração 0041. `found_jobs` ganha `found_by` (vazio: o hub; `claude`: o agente, em uma varrida). `search_companies` liga cada empresa sugerida à varrida, uma vez; tem `owner_id`. Na busca do tipo `varrida`, `search_pages` e `search_jobs` guardam as páginas olhadas e as vagas achadas ([[integracoes-e-mcp]]).

O texto do anúncio de uma vaga que o hub cortou, e o resumo, que traz frases dele, são apagados 90 dias depois do corte (`cut_at` na vaga cortada depois de lida; `created_at` nas outras), na limpeza diária do servidor; endereço, título, corte, motivo e ficha ficam. A trazida de volta antes desse prazo mantém o texto; depois dele, o texto já não existe. Se o mesmo endereço for registrado como vaga antes do prazo, o texto fica. Vagas cortadas antes da migração 0030, sem tipo de corte, mantêm o texto.

## Aplicar as escolhas às já lidas (2026-12-31)
Migração 0034. `found_jobs` ganha `brought_back_at` (quando o usuário devolveu a cortada às novas; ela não é cortada de novo), `cut_at` (quando o hub cortou uma vaga que já tinha sido lida) e `posting` (JSON com o que a plataforma informou em campo próprio: locais, país, forma de trabalho e contrato). A migração marca em `brought_back_at` as novas coletadas que já tinham mudado depois de lidas; vagas lidas antes dela ficam sem `posting`, e o filtro usa a ficha ([[criterios-de-corte]]).

## Resumo da vaga nova (2026-12-31)
Migração 0035. `found_jobs` ganha `summary` (JSON do resumo montado por regra quando a vaga é lida; vazio nas lidas antes, que o ganham na hora de mostrar). A ordem e o motivo não são guardados: saem, a cada pedido, das escolhas, do Perfil e da data ([[resumo-e-ordem-das-novas]]).

## Conferência dos cortes (2027-01-01)
Migração 0042. `cut_checks` é a conferência de uma semana (`week`: a segunda-feira, no horário de São Paulo; uma por dono e semana; `finished_at` quando a última vaga é respondida). `cut_check_jobs` guarda as até 10 vagas sorteadas, na ordem em que são perguntadas, com o tipo de corte e a resposta (`certo`, `errado` ou vazia). O tipo é o do dia do sorteio; na resposta, se a vaga ainda está cortada, é trocado pelo atual, o que a tela mostra, e é por ele que os erros são contados. Entram as que estão cortadas, com tipo de corte, há 7 dias ou menos. "Errado" devolve a vaga às novas como o "Trazer de volta"; nenhuma regra de corte muda sozinha. Todas têm `owner_id` ([[tela-conferir-cortes]]).

## Contradições e incertezas
> Abertas: reenvio do mesmo CV vira nova versão? Qual limiar de similaridade de nome de empresa dispara o aviso?

## Testes esperados
- T1: Dada uma vaga sem empresa ou uma candidatura sem vaga, quando chega ao banco, então é recusada.
- T2: Dados dois donos, quando um pede a vaga ou a candidatura do outro, então ela não é encontrada.
