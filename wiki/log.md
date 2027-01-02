---
title: Log
type: log
---

# Log

> Append-only. Formato: `## [AAAA-MM-DD] <operação> | <título>`

## [2026-12-12] setup | Inicialização greenfield (setup-green-space)
- Base RWS inicializada para o projeto Professional Hub.
- Criados: [[overview]], wiki/index.md, wiki/log.md, schema/schema.md, raw/2026-12-12-pedido-inicial.md.

## [2026-12-12] grill | Professional Hub
- Criados: `pipeline-de-posts` (removida), `aprendizado-de-voz` (removida), [[regras-de-publicacao]], [[pipeline-de-vagas]], [[integracoes-e-mcp]], [[dossie-linkedin-skill]], [[my-job-search]], `2026-12-12-stack-e-banco` (removida), `2026-12-12-modelos-e-embeddings` (removida), `2026-12-12-dossie-como-fonte` (removida), `2026-12-12-gmail-somente-leitura` (removida).
- Atualizados: [[overview]], schema/schema.md (regras R1 a R5), wiki/index.md.
- Fonte primária: raw/2026-12-12-grill-professional-hub.md.

## [2026-12-12] ticket:new | Backlog inicial do Professional Hub
- Criado: [[scaffold-projeto]] (issue #1, vertical: base)
- Criado: `importador-dossie` (removida) (issue #2, vertical: dados)
- Criado: `importador-shares-csv` (removida) (issue #3, vertical: posts)
- Criado: `backlog-de-ideias` (removida) (issue #4, vertical: posts)
- Criado: `pipeline-adk-posts` (removida) (issue #5, vertical: posts)
- Criado: `validador-regras-publicacao` (removida) (issue #6, vertical: posts)
- Criado: `settings-integrations` (removida) (issue #7, vertical: integracoes)
- Criado: [[modelo-de-vagas]] (issue #8, vertical: vagas)
- Criado: `ferramentas-busca-vagas` (removida) (issue #9, vertical: vagas)
- Criado: `agentes-extrator-fit` (removida) (issue #10, vertical: vagas)
- Criado: `agentes-cv-carta` (removida) (issue #11, vertical: vagas)
- Criado: `gmail-mcp-leitura` (removida) (issue #12, vertical: integracoes)

## [2026-12-21] grill-business | Mudança de rumo: Claude como cérebro, hub como MCP 24/7
- Criados: raw/2026-12-21-pivot-claude-como-cerebro.md, [[2026-12-21-claude-como-cerebro-hub-como-mcp]].
- Reescritos: [[pipeline-de-vagas]], [[integracoes-e-mcp]]. Atualizados: [[overview]], `2026-12-12-stack-e-banco` (removida) (nota de superação parcial), wiki/index.md.
- Adiados (posts): `pipeline-de-posts` (removida), `aprendizado-de-voz` (removida), [[regras-de-publicacao]], `importador-shares-csv` (removida), `backlog-de-ideias` (removida), `pipeline-adk-posts` (removida), `validador-regras-publicacao` (removida), `importador-dossie` (removida), `gmail-mcp-leitura` (removida).
- Cancelados: `ferramentas-busca-vagas` (removida), `agentes-extrator-fit` (removida), `agentes-cv-carta` (removida).
- A rever: [[scaffold-projeto]], `settings-integrations` (removida), [[modelo-de-vagas]].
- Issues do GitHub (#1 a #12) não alteradas; schema não alterado.

## [2026-12-21] refactor | Foco só em vagas; entidade empresa; backlog refeito
- Decisão do usuário: posts, RAG, agentes ADK, importação do dossiê, Gmail e Settings > Integrations não serão feitos.
- Removidas páginas: pipeline-de-posts, aprendizado-de-voz, decisões de modelos/embeddings, Gmail somente leitura e dossiê como fonte, e 10 tasks obsoletas (histórico no git).
- Criado: [[modelo-de-dominio]] (candidatura → vaga → empresa). Reescritos: [[integracoes-e-mcp]], [[pipeline-de-vagas]], [[dossie-linkedin-skill]], [[overview]], [[regras-de-publicacao]] (agora para CV), schema/schema.md (R3 a R5 novas, tags).
- Issues #2 a #7 e #9 a #12 fechadas como "not planned" com comentário. #1 e #8 reescritas. Novas: #13 a #19, no GitHub Project.
- Novas tasks: [[servidor-mcp-hub]], [[criterios-de-busca]], [[anexos-e-links]], [[ui-revisao-de-vagas]], [[ui-acompanhamento-candidaturas]], [[autenticacao-mcp-e-ui]], [[deploy-24x7]].

## [2026-12-21] grill-business | Domínio, formato do CV e segurança
- Fonte: raw/2026-12-21-respostas-dominio-e-seguranca.md.
- Atualizados: [[modelo-de-dominio]] (várias candidaturas por vaga, casamento aproximado de empresa, duplicata só avisa), [[pipeline-de-vagas]], wiki/index.md.
- Em análise (sem decisão): Typst vs LaTeX para ATS; Cognito como autenticação.

## [2026-12-21] ticket:new | Segurança, custo e formato do CV
- Aprovado pelo usuário: Typst, Cognito provisório, multiusuário com RLS. Novo requisito: limitar o estrago de uma invasão.
- Criadas decisões: [[2026-12-21-cv-em-typst]], [[2026-12-21-autenticacao-cognito]]. Criados conceitos: [[guardrails-de-custo-aws]], [[contencao-de-dano]].
- Criadas tasks: [[cv-typst-ats]] (#20), [[spike-cognito-oauth-mcp]] (#21), [[isolamento-por-dono]] (#22), [[controles-de-custo-aws]] (#23), [[auditoria-e-logs]] (#24), [[limitar-estrago-invasao]] (#25).
- Atualizadas: [[autenticacao-mcp-e-ui]] (#18), [[deploy-24x7]] (#19), schema/schema.md (R5 reforçada; novas R6, R7, R8).

## [2026-12-21] grill-business | Login do MCP por token e template de CV no hub
- Fonte: raw/2026-12-21-login-mcp-e-template-de-cv.md.
- Criada decisão proposta: [[2026-12-21-template-de-cv-no-mcp]]. Revista: [[2026-12-21-autenticacao-cognito]] (token de API no MCP, Cognito na UI).
- Nova task: [[servir-template-cv-mcp]] (#26). Reescritas: [[cv-typst-ats]] (#20), [[spike-cognito-oauth-mcp]] (#21); ajustada [[autenticacao-mcp-e-ui]] (#18).
- Atualizados: [[my-job-search]], [[dossie-linkedin-skill]], [[contencao-de-dano]], wiki/index.md.

## [2026-12-21] decision | CV só em dados; PDF compilado sob demanda
- Fonte: raw/2026-12-21-cv-sob-demanda-e-campos-vazios.md. Referência de padrão: projeto privado do trabalho do usuário (só a ideia; nada copiado para este repo, que é público).
- Decisão [[2026-12-21-template-de-cv-no-mcp]] agora **ativa**: hub guarda JSON e versão do template; compila o PDF na hora; três camadas contra campos vazios.
- Atualizados: [[modelo-de-dominio]], [[pipeline-de-vagas]], [[integracoes-e-mcp]], [[cv-typst-ats]] (#20), [[servir-template-cv-mcp]] (#26), [[anexos-e-links]] (#15), [[servidor-mcp-hub]] (#13), [[ui-acompanhamento-candidaturas]] (#17), [[modelo-de-vagas]] (#8), [[2026-12-21-cv-em-typst]].

## [2026-12-21] decision | EC2, stack descartada, login do MCP encerrado
- Fonte: raw/2026-12-21-ec2-e-decisoes-tecnicas.md.
- Removida: decisão de stack Python/ADK (2026-12-12-stack-e-banco). Criada (proposta): [[2026-12-21-hospedar-em-ec2]] com estimativa de custo.
- [[spike-cognito-oauth-mcp]] (#21) encerrada: MCP usa token de API. Campos obrigatórios do CV confirmados. Uso pelo celular não é requisito.
- Conta AWS já é paga: [[guardrails-de-custo-aws]] e #23 ajustadas. #1 (scaffold), #18 e #19 reescritas.

## [2026-12-21] decision | PDF no navegador; EC2 micro enxuta; nível gratuito
- Fonte: raw/2026-12-21-compilacao-no-navegador-e-free-tier.md.
- [[2026-12-21-template-de-cv-no-mcp]] reescrita: PDF compilado no navegador (typst.ts), servidor sem compilação, hash do JSON no lugar do hash do PDF.
- [[2026-12-21-hospedar-em-ec2]] agora ativa com t4g.micro, plano enxuto e seção sobre o nível gratuito (sem EC2 gratuita permanente; fontes divergem).
- Atualizadas: [[servir-template-cv-mcp]], [[cv-typst-ats]], [[modelo-de-vagas]], [[ui-acompanhamento-candidaturas]], [[deploy-24x7]], [[scaffold-projeto]].

## [2026-12-21] decision | Go e SPA React estática
- Fonte: raw/2026-12-21-go-e-frontend-leve.md.
- Criada decisão [[2026-12-21-go-e-spa-react]]. Reescrita [[scaffold-projeto]] (#1). [[2026-12-21-hospedar-em-ec2]]: seção sobre t4g.nano e decisão de não consultar o Billing.

## [2026-12-21] decision | SQLite no início; RLS adiado
- Fonte: raw/2026-12-21-sqlite-e-seguranca-multiusuario.md.
- Criada [[2026-12-21-sqlite-no-inicio]]. Renomeada a task [[isolamento-por-dono]] (#22; antes isolamento por RLS). Schema R6 reescrita (isolamento na camada de dados).
- Atualizadas: [[scaffold-projeto]] (#1), [[deploy-24x7]] (#19, agora nano), [[modelo-de-vagas]] (#8), [[limitar-estrago-invasao]] (#25), [[contencao-de-dano]], [[2026-12-21-hospedar-em-ec2]].

## [2026-12-21] grill-business | Camada de negócio criada na reestruturação
- Fontes: raw/2026-12-21-*.md (decisões do pivô).
- Criados [[catalog]], [[glossary]], 3 atores, 4 processos, 21 regras (BR-001 a BR-021) e 7 requisitos (REQ-001 a REQ-007). [[br-019-curriculo-enviado-nao-muda]] está em rascunho, aguardando confirmação do usuário.
- Criado `schema/business-rules.md` (adaptação ao pt-BR do modelo do RWS).
- Tasks passaram a declarar `implements:` para as regras e requisitos; status normalizado (`done` virou `completed`).

## [2026-12-21] lint | Reestruturação e saneamento
- [[regras-de-publicacao]] generalizada: os detalhes sensíveis ficam só no dossiê privado (schema R1). O texto anterior continua no histórico do git (commit 2476098); o repositório é privado.
- Links quebrados do log para páginas removidas viraram texto simples. Lint: 69 páginas, 0 erros, 0 avisos.
- Backup do SQLite: diário e leve, sem processo residente; o usuário aceita o risco (ver [[2026-12-21-sqlite-no-inicio]] e [[deploy-24x7]]).

## [2026-12-21] implement | Scaffold do hub entregue (#1)
- Task [[scaffold-projeto]] concluída: módulo Go com API, MCP e SPA React no mesmo binário; SQLite em WAL com migrações; build ARM64; RSS em repouso ~14 MiB.
- Atualizados: [[2026-12-21-go-e-spa-react]] e [[2026-12-21-sqlite-no-inicio]] (estado real), índice.

## [2026-12-21] implement | Template de CV em Typst (#20, parcial)
- Task [[cv-typst-ats]] em andamento: template v1, fixtures, testes com `pdftotext` e `pypdf`, equivalência CLI × typst.ts, comparativo com LaTeX (em [[2026-12-21-cv-em-typst]]).
- Pendente: validação em analisadores reais de currículo (ação do usuário).

## [2026-12-21] implement | Modelo de vagas entregue (#8)
- Task [[modelo-de-vagas]] concluída: esquema com isolamento por dono no banco, camada de dados única, regras BR-001 a BR-006, BR-008, BR-010 a BR-013 testadas, congelamento do CV ao enviar.
- Atualizada [[modelo-de-dominio]] (estado real). Suposições a confirmar listadas na task.

## [2026-12-21] implement | Servidor MCP entregue (#13)
- Task [[servidor-mcp-hub]] concluída: 11 ferramentas, dono pela credencial, currículo validado, avisos de repetição, sem apagar nem exportar (BR-020). Atualizada [[integracoes-e-mcp]].
- Corrigido no caminho: arquivo do banco passou a ser criado com permissão 0600.

## [2026-12-21] implement | Isolamento por dono (#22) e template pelo MCP (#26, parcial)
- [[isolamento-por-dono]] concluída (guarda de camada, isolamento no banco e na API). [[servir-template-cv-mcp]] em andamento: ferramentas `obter_template_cv` e `validar_curriculo` prontas; faltam a compilação no navegador (UI) e o teste nos três clientes.

## [2026-12-21] implement | Critério de busca editável (#14)
- Task [[criterios-de-busca]] concluída: API, histórico e primeira tela do front-end React. #20 segue aberta só pelo teste em analisadores reais de currículo.

## [2026-12-21] implement | UI de revisão de vagas (#16)
- Task [[ui-revisao-de-vagas]] concluída (apagar sem MFA recente, ver pendência na task). Cobre REQ-001 e BR-011.

## [2026-12-21] implement | UI de acompanhamento (#17) e anexos e links (#15)
- [[ui-acompanhamento-candidaturas]] e [[anexos-e-links]] concluídas: PDF compilado no navegador, armazenamento local de arquivos com limite e tipos permitidos, origem dos anexos. WASM do typst.ts medido em 28 MB. #20 segue aberta só pelo teste em analisadores reais; #26 ainda precisa do teste nos clientes Claude, Codex e Gemini CLI.

## [2026-12-21] implement | Auditoria (#24, parcial)
- [[auditoria-e-logs]] em andamento: log de MCP, mudanças da UI e falhas de login, retenção e alerta no log do processo. Falta a autenticação real (#18) e o alerta externo.

## [2026-12-21] implement | Contenção de dano (#25, parcial)
- [[limitar-estrago-invasao]] em andamento: rate limit por credencial com alerta e interruptor de emergência. Faltam MFA, lixeira e a parte de AWS.

## [2026-12-21] implement | Autenticação do MCP e da UI (#18, parcial)
- [[autenticacao-mcp-e-ui]] em andamento: login simulado com senha e TOTP, tokens de API com escopo, validade, hash e revogação, MFA recente para ações destrutivas, interruptor de revogação total. Falta o Cognito real e a passkey. Atualizadas [[limitar-estrago-invasao]] e [[auditoria-e-logs]].

## [2026-12-21] implement | Lixeira com retenção (#25)
- [[limitar-estrago-invasao]]: apagar vai para a lixeira e some de vez depois de 30 dias. Restam os itens de AWS.

## [2026-12-21] test | Primeiro analisador de currículo real (#20)
- [[cv-typst-ats]]: Affinda (Docker local) leu o PDF fictício com qualidade 0,95; achados no GitHub quebrado em duas linhas, formação duplicada e conquistas vazias. Falta o segundo analisador.

## [2026-12-21] test | Segundo analisador de currículo (#20 concluída)
- [[cv-typst-ats]]: OpenResume (código aberto, harness local) leu tudo no PDF em inglês e nada das seções no PDF em português (limite do parser, só inglês). Dois analisadores testados; task concluída.

## [2026-12-21] test | Clientes MCP (#26)
- [[servir-template-cv-mcp]]: Claude Code instalado, mas com login expirado e aprovação manual pendente; Codex e Gemini CLI ausentes. Critério dos três clientes segue aberto.

## [2026-12-21] test | Subagente Claude no MCP (#26)
- [[servir-template-cv-mcp]]: fluxo completo exercitado por um agente independente; corrigidos aviso de vaga ambígua, instruções, ferramenta desconhecida e descrições de parâmetros. Os três clientes reais seguem sem teste.

## [2026-12-21] ui | Redesenho da interface
- Layout de barra lateral com lista e detalhe e paleta quente editorial (creme, marrom, terracota), escolhidos pelo usuário entre cinco propostas. Só o visual mudou; a lógica das telas é a mesma. Código em `web/src/styles.css` e nas telas de `web/src`.

## [2026-12-21] test | MCP no Claude Code real (#26)
- [[servir-template-cv-mcp]]: o usuário rodou `scripts/testar-mcp-claude.sh`; 9 passos passaram e 1 foi parcial (nota 8,5). Ajustadas as descrições de `id` e o contrato do currículo. Faltam Codex e Gemini CLI.

## [2026-12-21] test | MCP no Antigravity CLI (#26)
- [[servir-template-cv-mcp]]: 10 de 10 passos passaram (nota 9,0). Gemini CLI saiu do critério (o usuário usa o Antigravity CLI). Script unificado `scripts/testar-mcp.sh`. Falta o Codex.

## [2026-12-21] decision | Codex fora do critério de clientes do MCP (#26)
- [[servir-template-cv-mcp]]: por decisão do usuário, o critério de clientes passa a ser Claude Code e Antigravity CLI, ambos testados. Sobra em aberto só o critério da checagem de PDF na pré-visualização (decisão pendente).

## [2026-12-21] done | Concluída a #26 (template e validação do CV pelo MCP)
- [[servir-template-cv-mcp]]: critério da checagem de PDF reescrito com o aval do usuário (avisos no `validar_curriculo`; a checagem de PDF fica nos testes do template) e task marcada como concluída. Clientes testados: Claude Code e Antigravity CLI.

## [2026-12-21] fix | Empresa não é mais ligada pelo domínio de agregador (BR-005)
- [[br-005-empresa-igual-por-nome-site-links]]: no primeiro uso real, a vaga de uma empresa foi ligada a outra só porque os dois anúncios estavam em guiadeti.com.br. Agora agregadores brasileiros conhecidos contam como site de vagas, o site da empresa só é deduzido do anúncio quando o nome também é, e domínio compartilhado com nome diferente mantém as empresas separadas e avisa. `registrar_vaga` passa a devolver `company`, `research_links` e `warnings` (lista, nunca ausente).
- Login local: `HUB_MOCK_ALLOW_WEAK=1` permite senha curta, só com `HUB_ADDR` em endereço local.

## [2026-12-21] fix | Local da vaga e remoção de link de pesquisa da empresa
- Pedido do usuário após o primeiro ciclo real (busca → aprovação → candidatura). Vaga ganha o campo `location` (migração 0008; `registrar_vaga` aceita `location`; a tela mostra "local"). A tela de vagas ganha o botão "Remover" nos links de pesquisa da empresa (usa `DELETE /attachments/{id}`, vai para a lixeira).

## [2026-12-21] feature | Edição de vaga (tela, API e MCP)
- Pedido do usuário. `PATCH /api/jobs/{id}` e botão "Editar vaga" na tela (título, endereço, local, descrição; situação e empresa não mudam; endereço repetido salva e avisa). Nova ferramenta MCP `editar_vaga` (escopo `vagas:escrever`) para o agente corrigir ou completar vagas já registradas.

## [2026-12-21] feature | Candidatura pronta para enviar (#29)
- [[candidatura-pronta-para-enviar]]: nome do PDF `<Nome> - <Vaga> - <Empresa>.pdf` e visualizador sem barra; currículo em 1 página com compactação automática (`_fit`) e aviso se não couber; "Arquivos" renomeado para "Anexos (opcional)" com ajuda; botão "Copiar contexto para me candidatar" e MCP `contexto_candidatura`; anotações do processo seletivo por candidatura (migração 0009, API, linha do tempo, MCP `registrar_anotacao_candidatura`, lixeira, isolamento por dono). Atualizados [[integracoes-e-mcp]], [[modelo-de-dominio]] e [[acompanhamento-de-candidaturas]]; `CONTRACT.md` ganhou a regra de 1 página.

## [2026-12-21] feature | Notas da vaga, edição de candidatura e instrução de ATS (#32)
- [[notas-da-vaga-e-edicao-de-candidatura]]: `editar_candidatura` (tela, API e MCP), notas de compatibilidade e qualidade da vaga (`avaliar_vaga`, migração 0010) e instrução de teste de ATS nas instruções do servidor MCP. A API passou a responder 422/409 para currículo inválido/congelado (antes 500).

## [2026-12-21] decision | Critérios separados com liga e desliga (BR-022 substitui BR-008)
- Pedido do usuário (`raw/2026-12-21-criterios-em-uso.md`): o perfil de empresa (grande, consolidada, internacional, com benefícios, sem startup imatura nem PJ) vira um critério separado, e cada critério pode ser ligado ou ocultado. [[br-008-um-criterio-ativo-por-vez]] fica `deprecated`; vale [[br-022-criterios-em-uso-ligados-ou-ocultos]]. A pergunta em aberto sobre "um perfil por fase" foi respondida e saiu do catálogo.
- Código: migração 0012 (remove o índice único e aceita a ação "ocultado" no histórico), `DeactivateCriteria`, rota `deactivate`, `ler_criterio_ativo` com lista, interruptor na tela. A edição que eu tinha feito no critério original foi desfeita e o perfil de empresa virou o critério "Perfil de empresa: grande, consolidada e internacional".

## [2026-12-25] feature | Login da interface pelo Cognito; login simulado removido (#18)
- [[autenticacao-mcp-e-ui]]: fluxo OpenID Connect com PKCE, acesso restrito a um e-mail (`HUB_COGNITO_ALLOWED_EMAIL`) e confirmação de ação destrutiva por novo login. Saíram `HUB_MOCK_*`, `hub mfa-secret` e `POST /api/auth/reauth`; entrou `hub criteria` (usado pelo `scripts/testar-mcp.sh`). Falta o teste no navegador.

## [2026-12-24] update | Controles de custo aplicados na AWS (#23, parcial)
- [[guardrails-de-custo-aws]]: corrigido o plano da conta (Free, não pago); registrados orçamento, alertas e Budget Action. Documento público em `docs/seguranca/aws.md` e versão interativa ao lado.

## [2026-12-24] implement | Controles de custo (#23, quase concluída)
- [[controles-de-custo-aws]]: detecção de anomalia configurada; revisão mensal e emergência em `docs/seguranca/emergencia.md`. Falta decidir o alarme de cobrança.

## [2026-12-24] test | Orçamento ainda conta os créditos (#23)
- [[controles-de-custo-aws]]: falta excluir Credit e Refund; a lista de valores não carrega sem dados de custo. Repetir em 24 a 48 h.

## [2026-12-24] fix | Índice: status das tasks #19 e #23
- [[deploy-24x7]] aparecia como `completed` e está `planned`; [[controles-de-custo-aws]] está `in-progress`.

## [2026-12-24] update | #23 encerrada; restante na #35
- [[controles-de-custo-aws]]: `completed`; orçamento ignorar créditos e teste do bloqueio seguem na #35.

## [2026-12-25] update | Desenho de rede do servidor (#19, #25)
- [[contencao-de-dano]]: portas 80 e 443, sem SSH; `docs/seguranca/rede.md` e versão interativa. Grupo de segurança e instância criados pelo usuário e conferidos por leitura; hub ainda não instalado.

## [2026-12-25] feature | Interface no celular (#37, #38, #39, #40)
- Criados: [[ui-celular-navegacao]], [[ui-celular-lista-e-detalhe]], [[ui-celular-toques-e-textos]] e [[ui-celular-curriculo-pdf]] (esta aberta até o teste do PDF no aparelho). Capturas de celular em `docs/ui` refeitas com dados fictícios.
- [[autenticacao-mcp-e-ui]]: login real pelo Cognito confirmado pelo usuário, com passkey.

## [2026-12-25] implement | Deploy preparado e login contra enxurrada (#19, #24, #25)
- [[deploy-24x7]]: `deploy/` com instalação, Caddy e Cognito; limite por endereço e teto na auditoria.

## [2026-12-25] fix | Deploy em pacote único (#19)
- O repositório é privado: o servidor não baixa nada dele; `make bundle` gera o pacote enviado por endereço temporário do S3.

## [2026-12-25] deploy | Primeira instalação no EC2 (#19)
- [[deploy-24x7]]: instalado pelo usuário; `/healthz` 200 por HTTPS. Fluxo documentado em `docs/deploy.md`.

## [2026-12-25] feature | Instalar o hub como app no celular
- `manifest.json` e ícones; abre sem a barra do navegador. Sem service worker: não há uso offline nem cache de dados pessoais. Falta conferir no aparelho.

## [2026-12-25] feature | Cabeçalhos de segurança do site (#25)
- [[contencao-de-dano]], [[limitar-estrago-invasao]]: política de conteúdo e bloqueio de clickjacking em toda resposta. `'unsafe-eval'` fica liberado só porque o compilador do currículo (typst.ts) precisa dele.

## [2026-12-25] implement | Deploy automático por tag (#19, #25)
- [[2026-12-25-deploy-por-tag]]: workflows, `hub-deploy`, documento SSM e modelos IAM; guia do console em `docs/deploy-aws.md`. Falta configurar a AWS e o GitHub e publicar a `v0.3.0`.

## [2026-12-25] decision | Interface no desenho Balcão (opção A)
- Criados: raw/2026-12-25-escolha-do-design-balcao.md, [[2026-12-25-design-balcao]] e `docs/design.md`, com as telas de referência em `docs/design/`. Capturas de `docs/ui` refeitas com dados inventados.
- Atualizados: [[ui-celular-navegacao]], [[ui-celular-lista-e-detalhe]], [[ui-revisao-de-vagas]], [[ui-acompanhamento-candidaturas]]. Nenhuma regra de negócio, rota da API ou tabela mudou. Falta conferir no aparelho o ícone, a tela de abertura e o PDF.

## [2026-12-25] update | README de portfólio e repositório público
- README refeito com banner (`docs/banner.png`, fonte em `docs/design/banner.html`), telas fictícias, arquitetura e medição: 18 MiB de RSS em repouso e pico de 33 MiB sob carga, em notebook limitado a 2 CPUs. Falta medir na t4g.micro.
- Projeto migrado para um repositório novo, com o histórico, as issues e os PRs. `raw/` ficou só no arquivo privado.

## [2026-12-25] update | Regra contra vazamentos no CLAUDE.md
- O `CLAUDE.md` passa a dizer o que nunca pode ser publicado e o que conferir antes de cada commit, issue ou PR.

## [2026-12-26] feature | Roteiro de busca de vagas para o agente
- [[integracoes-e-mcp]], [[pipeline-de-vagas]], [[curadoria-de-vagas]]: o hub passa a dizer como buscar (fontes, cotas de esforço, regra de parada e relatório de cobertura). O agente parava cedo porque as instruções só tratavam da vaga já encontrada. Nenhuma regra de negócio mudou.

## [2026-12-26] feature | Login OAuth no MCP para o Gemini (#54)
- Criada [[oauth-no-mcp]]. Atualizados: [[2026-12-21-autenticacao-cognito]], [[contencao-de-dano]]. O hub emite client ID, segredo e tokens; o Cognito segue fazendo o login. O token de API fixo continua. Falta conectar o Gemini de verdade.

## [2026-12-26] update | Exceção na BR-007 e ajustes da revisão do OAuth
- [[br-007-agente-so-envia-vagas-que-cumprem-criterio]]: vaga com informação ausente pode ser enviada com "A confirmar". Corrige a entrada do roteiro de busca, que dizia que nenhuma regra mudou.
- Autorizar um cliente OAuth deixa de contar como falha de login no alerta. `docs/deploy.md` avisa que "Revogar tudo" em versão anterior à `v0.4.0` não alcança os clientes OAuth.

## [2026-12-26] feature | Currículo adaptado à vaga: idioma, destaques e projetos
- Criadas [[br-023-idioma-do-curriculo-segue-a-vaga]] e [[br-024-curriculo-destaca-o-que-a-vaga-pede]]. Atualizados: [[catalog]], [[montagem-do-curriculo]], [[req-006-gerar-curriculo-adequado-a-triagem]], [[2026-12-21-template-de-cv-no-mcp]].
- O modelo v1 ganhou a seção opcional de projetos, e `obter_template_cv` devolve `adaptacao_a_vaga`. Currículo sem `lang` gera aviso.

## [2026-12-26] decision | O hub guarda o perfil profissional (#59, #60)
- Criadas: [[2026-12-26-perfil-no-hub]], [[br-025-agente-acessa-o-perfil-inteiro]], [[br-026-agente-pergunta-antes-de-mudar-o-perfil]], [[br-027-perfil-nao-guarda-conteudo-sigiloso]], [[br-028-usuario-define-categorias-do-perfil]], [[req-008-manter-meu-perfil-no-hub]] e as tasks [[perfil-dados-e-api]], [[perfil-no-mcp]] e [[ui-perfil]].
- Atualizados: schema R3 e R7 (aprovado pelo usuário), [[br-020-agente-nao-apaga-nem-exporta-tudo]], [[dossie-linkedin-skill]], [[regras-de-publicacao]], [[contencao-de-dano]], [[2026-12-21-claude-como-cerebro-hub-como-mcp]], [[glossary]], [[catalog]], [[overview]], [[modelo-de-dominio]], atores e montagem do currículo.

## [2026-12-26] implement | Revisão de ATS: regras, dados e API (#66, #67)
- Criadas: [[br-029-uma-candidatura-so-e-enviada-com-revisao-aprovada]], [[br-030-so-o-usuario-aceita-lacuna]], [[br-031-curriculo-alterado-perde-a-revisao]], [[req-009-so-enviar-curriculo-revisado]], [[revisao-ats-dados-e-api]].
- Atualizados: [[catalog]], [[index]].

## [2026-12-26] implement | Revisão de ATS no MCP (#68)
- Criada [[revisao-ats-mcp]]. Atualizados: [[integracoes-e-mcp]], [[index]].

## [2026-12-26] implement | Revisão de ATS na tela e trava do envio (#69)
- Criada [[revisao-ats-interface]]. Atualizados: [[br-010-agente-marca-candidatura-enviada]] (exceção), [[candidatura-direta]] (passo de revisão), [[index]].

## [2026-12-26] implement | Dados e API do perfil (#61)
- Atualizados: [[perfil-dados-e-api]], [[index]].

## [2026-12-26] implement | Perfil no MCP (#62)
- Atualizados: [[perfil-no-mcp]], [[integracoes-e-mcp]], [[index]].

## [2026-12-26] implement | Aba Perfil (#63)
- Atualizados: [[ui-perfil]], [[index]].

## [2026-12-26] update | README com perfil e revisão de ATS
- README: resumo do que o hub faz, fluxo, estrutura do código e ferramentas MCP. Capturas novas em `docs/ui` (18 a 21), com dados inventados.

## [2026-12-26] implement | O agente vê o PDF do currículo; modelo v2
- Criadas: [[2026-12-26-agente-ve-o-pdf]], [[agente-ve-o-pdf]]. Atualizados: [[2026-12-21-template-de-cv-no-mcp]], [[integracoes-e-mcp]], [[index]].

## [2026-12-26] implement | Revisão de ATS em duas etapas, com nota de leitura
- Criadas: [[2026-12-26-nota-de-leitura-ats]], [[nota-de-leitura-ats]]. Atualizados: [[req-009-so-enviar-curriculo-revisado]], [[integracoes-e-mcp]], [[index]]. Capturas 18 e 20 refeitas, com dados inventados.

## [2026-12-26] decision | Linha acima do título no currículo e aparência dos enviados
- Criada [[br-032-conteudo-do-curriculo-enviado-nao-muda]], que substitui a [[br-019-curriculo-enviado-nao-muda]]: o usuário aceitou que a aparência dos currículos já enviados acompanhe o modelo. O conteúdo continua congelado. A linha mudou na v1 e na v2 do modelo.
- Atualizados: [[2026-12-21-template-de-cv-no-mcp]], [[catalog]], [[montagem-do-curriculo]], [[req-006-gerar-curriculo-adequado-a-triagem]], [[pipeline-de-vagas]], [[servir-template-cv-mcp]], [[2026-12-26-agente-ve-o-pdf]], [[agente-ve-o-pdf]], [[index]].

## [2026-12-27] grill-business | BR-032 no lugar da BR-019
- Corrige o rótulo da entrada anterior: criar [[br-032-conteudo-do-curriculo-enviado-nao-muda]] e aposentar [[br-019-curriculo-enviado-nao-muda]] é uma operação de negócio, não `decision`. Nenhuma regra mudou agora.
- A interface passa a dizer que o que fica guardado é o conteúdo do currículo enviado.

## [2026-12-27] update | Testes do modelo de currículo rodam por inteiro no CI
- Atualizado: [[agente-ve-o-pdf]], [[index]]. O `pypdf` faltava no `ci.yml`, e o `deploy.yml` não instalava nenhum dos programas; os testes eram pulados sem aviso.

## [2026-12-27] grill-business | Nota mínima por ponto, tamanho só ordena, agente edita critérios
- Criadas: [[br-033-nota-minima-em-cada-ponto]], [[br-034-tamanho-so-ordena]], [[br-035-agente-muda-criterio-so-a-pedido]], [[2026-12-27-criterios-por-nota-minima]], [[criterios-em-fluxo]].
- Atualizados: [[br-007-agente-so-envia-vagas-que-cumprem-criterio]], [[br-022-criterios-em-uso-ligados-ou-ocultos]], [[req-001-revisar-vagas-encontradas]], [[req-003-manter-criterio-de-busca]], [[req-007-proteger-meus-dados-e-limitar-o-agente]], [[curadoria-de-vagas]], [[catalog]], [[glossary]], [[index]].

## [2026-12-27] implement | Critérios com nota mínima, fluxo e explicação da entrada
- Concluída: [[criterios-em-fluxo]]. Migração 0017, regra no hub, `consultar_criterios` e `salvar_criterio` no MCP, telas de Critérios (lista e fluxo) e Decidir.
- Atualizados: [[integracoes-e-mcp]], [[modelo-de-dominio]], [[index]].

## [2026-12-27] update | Revisão dos critérios com nota mínima
- Condições da vaga e nota mínima ficam em critérios separados; o agente não troca o tamanho corrigido; ligar ou ocultar com o critério aberto não esconde mais uma mudança feita em outro lugar.
- Atualizados: [[2026-12-27-criterios-por-nota-minima]], [[br-033-nota-minima-em-cada-ponto]], [[integracoes-e-mcp]], [[criterios-em-fluxo]].

## [2026-12-27] ticket:tdd | criterios-em-fluxo
- Testes dos pontos da revisão escritos contra o código antigo: oito falharam pelo motivo esperado (RED). [[criterios-em-fluxo]] ganhou a tabela de rastreabilidade.

## [2026-12-27] ticket:code | criterios-em-fluxo
- Correções aplicadas e todos os testes passando (GREEN) em [[criterios-em-fluxo]]. Atualizada: [[2026-12-27-criterios-por-nota-minima]].

## [2026-12-27] ticket:tdd | testes-esperados-da-wiki
- Um teste para cada um dos 71 exemplos sem teste ligado. Três falharam por falta no hub (RED): [[br-002-vaga-sempre-tem-empresa]], [[br-009-agente-confere-se-vaga-ja-existe]] e [[br-029-uma-candidatura-so-e-enviada-com-revisao-aprovada]]. Os outros já estavam implementados.

## [2026-12-27] ticket:code | testes-esperados-da-wiki
- Três faltas corrigidas e tudo passando (GREEN) em [[testes-esperados-da-wiki]]. Testes esperados declarados em [[contencao-de-dano]], [[integracoes-e-mcp]], [[modelo-de-dominio]], [[pipeline-de-vagas]] e [[regras-de-publicacao]]; motivo registrado em [[guardrails-de-custo-aws]], [[dossie-linkedin-skill]] e [[my-job-search]]. O CI passou a rodar em camadas.

## [2026-12-30] wiki:add | empresas-watchlist-coletor
- Decisão [[2026-12-30-empresas-watchlist-coletor]] registrada. Design em `docs/design/empresas/`.

## [2026-12-30] ticket:new | Backlog de empresas, watchlist, coletor e credenciais
- Criadas 26 tasks em `wiki/tasks/` ligadas às issues #85–#95, #97–#102, #104–#111 e #113.

## [2026-12-30] orchestrate | empresas-notas-dados-e-migracao
- Delivered [[empresas-notas-dados-e-migracao]] (PR #116, cycle 0, ci_retries 0). Wiki delta: none. UI: na (db-only).

## [2026-12-30] orchestrate | empresas-encaixe-por-nota-da-empresa
- Delivered [[empresas-encaixe-por-nota-da-empresa]] (PR #117, cycle 0, ci_retries 0). Wiki delta: none. UI: na (store-only).

## [2026-12-30] orchestrate | empresas-preservar-dados-e-promissoras
- Delivered [[empresas-preservar-dados-e-promissoras]] (PR #118, cycle 0, ci_retries 0). Wiki delta: none. UI: na (store/migration-only).

## [2026-12-30] orchestrate | empresas-mcp-ler-e-avaliar
- Delivered [[empresas-mcp-ler-e-avaliar]] (PR #119, cycle 0, ci_retries 0). Wiki delta: none. UI: na (mcp-only).

## [2026-12-30] orchestrate | empresas-api-lista-detalhe-e-reavaliar
- Delivered [[empresas-api-lista-detalhe-e-reavaliar]] (PR #120, cycle 0, ci_retries 0). Wiki delta: none. UI: na (api/types-only).

## [2026-12-30] orchestrate | ui-vaga-notas-da-empresa-e-excecao
- Delivered [[ui-vaga-notas-da-empresa-e-excecao]] (PR #121, cycle 1, ci_retries 0). Wiki delta: none. UI: pass.

## [2026-12-30] orchestrate | watchlist-dados-e-fontes
- Delivered [[watchlist-dados-e-fontes]] (PR #122, cycle 0, ci_retries 0). Wiki delta: none. UI: na (db/store-only).

## [2026-12-30] orchestrate | watchlist-mcp-leitura-e-registro
- Delivered [[watchlist-mcp-leitura-e-registro]] (PR #123, cycle 0, ci_retries 0). Wiki delta: none. UI: na (mcp-only).

## [2026-12-30] orchestrate | watchlist-mcp-protocolo-de-busca
- Delivered [[watchlist-mcp-protocolo-de-busca]] (PR #124, cycle 0, ci_retries 0). Wiki delta: [[integracoes-e-mcp]], [[pipeline-de-vagas]]. UI: na (mcp-only).

## [2026-12-30] orchestrate | ui-empresas-lista-e-navegacao
- Delivered [[ui-empresas-lista-e-navegacao]] (PR #125, cycle 0, ci_retries 0). Wiki delta: none. UI: pass.

## [2026-12-30] orchestrate | ui-empresa-pagina-e-historico
- Delivered [[ui-empresa-pagina-e-historico]] (PR #126, cycle 0, ci_retries 0). Wiki delta: none. UI: pass.

## [2026-12-30] orchestrate | ui-reavaliar-vagas-promissoras
- Delivered [[ui-reavaliar-vagas-promissoras]] (PR #127, cycle 0, ci_retries 0). Wiki delta: none. UI: pass.

## [2026-12-30] orchestrate | docs-empresas-regras-e-modelo
- Delivered [[docs-empresas-regras-e-modelo]] (PR #128, cycle 1, ci_retries 0). Wiki delta: [[br-033-nota-minima-em-cada-ponto]], [[br-036-nota-da-empresa-e-excecao-da-vaga]], [[br-037-critica-de-outro-setor-nao-barra]], [[br-038-so-o-usuario-libera-vaga-barrada]], [[modelo-de-dominio]], [[notas-na-empresa]]. UI: na (docs/tests).

## [2026-12-30] orchestrate | watchlist-api-e-fontes
- Delivered [[watchlist-api-e-fontes]] (PR #129, cycle 0, ci_retries 0). Wiki delta: none. UI: na (api/types-only).

## [2026-12-30] orchestrate | ui-watchlist-e-formulario-de-fonte
- Delivered [[ui-watchlist-e-formulario-de-fonte]] (PR #130, cycle 0, ci_retries 0). Wiki delta: none. UI: pass.

## [2026-12-30] orchestrate | empresas-mesclar-duplicadas
- Delivered [[empresas-mesclar-duplicadas]] (PR #131, cycle 0, ci_retries 0). Wiki delta: none. UI: pass.

## [2026-12-30] increment | backup a cada 6 horas
- Backup passa de diário para cada 6 horas; cópias guardadas por 30 dias, com limpeza pelo S3. Atualizadas [[2026-12-21-sqlite-no-inicio]] e [[deploy-24x7]]. Aplicar no servidor e no console é manual.
- Restauração testada fora da produção, inclusive as migrações até a 0021; anexos em arquivo não foram testados, por não haver nenhum.

## [2026-12-30] increment | backup e ensaio antes do deploy
- Criada [[backup-e-ensaio-antes-do-deploy]] (issues #133 e #134); atualizada [[2026-12-25-deploy-por-tag]]. Falta instalar o `hub-deploy` novo no servidor.

## [2026-12-30] implement | vaga só vira candidatada no envio
- Criados: [[br-039-so-o-usuario-decide-a-vaga]], [[br-040-vaga-so-vira-candidatada-no-envio]], [[vaga-candidatada-so-no-envio]] (issue #136).
- Atualizados: [[pipeline-de-vagas]] (estados e T1), [[candidatura-direta]], [[acompanhamento-de-candidaturas]], [[curadoria-de-vagas]], [[glossary]], [[catalog]], [[req-001-revisar-vagas-encontradas]], [[req-002-acompanhar-candidaturas]], [[modelo-de-vagas]].
- Decisão de tela: a vaga para revisar com candidatura pendente vai para o grupo "Currículo pronto, falta enviar", o primeiro da fila.
- Vagas já marcadas como candidatadas sem envio voltam à situação anterior pela migração 0022, a pedido do usuário.

## [2026-12-30] increment | conclusões da v0.11.0 e tasks da Fila 1
- Concluídas: [[autenticacao-mcp-e-ui]], [[limitar-estrago-invasao]], [[ui-celular-curriculo-pdf]], [[oauth-no-mcp]].
- [[deploy-24x7]]: prova de reinício e memória; falta o alarme. [[backup-e-ensaio-antes-do-deploy]]: `install.sh` da v0.11.0 executado.
- Criadas: [[agente-nao-aprova-vaga-no-store]] (#144), [[vagas-prioritarias-antes-do-corte]] (#143), [[alertas-do-servidor]] (#24, #19), [[ui-ativar-fontes]] (#138).

## [2026-12-30] orchestrate | agente-nao-aprova-vaga-no-store
- Entregue [[agente-nao-aprova-vaga-no-store]] (PR #160, cycle 0, ci_retries 0). Wiki delta: nenhum. UI: na (só o servidor).

## [2026-12-30] orchestrate | vagas-prioritarias-antes-do-corte
- Entregue [[vagas-prioritarias-antes-do-corte]] (PR #162, cycle 0, ci_retries 0). Wiki delta: [[pipeline-de-vagas]]. UI: na (só o servidor).

## [2026-12-30] implement | agente cuida da watchlist a pedido
- Criada: [[watchlist-mcp-a-pedido-do-usuario]] (issue #137). Atualizadas: [[2026-12-30-empresas-watchlist-coletor]] (o agente também ativa fontes, só a pedido) e [[integracoes-e-mcp]].

## [2026-12-30] orchestrate | alertas-do-servidor
- Código entregue de [[alertas-do-servidor]] (PR #163, cycle 0, ci_retries 0). A task segue em andamento até a ativação no servidor. Wiki delta: [[contencao-de-dano]]. UI: na (só o servidor).

## [2026-12-30] query | viabilidade do coletor
- Criada: [[coletor-viabilidade]] (issue #104): Greenhouse, Lever e Ashby viáveis; Gupy e Workable não. O usuário aprovou as três e o Lever Europa; a meta de 85% espera a contagem por plataforma.

## [2026-12-30] implement | leitor das plataformas do coletor
- Concluída: [[coletor-cliente-http-e-adaptadores]] (issue #105): Greenhouse, Lever (com a Europa) e Ashby. Limite por resposta de 50 MiB, escolhido na task depois que o usuário autorizou passar de 20 MiB.

## [2026-12-30] increment | v0.12.0 em produção
- Concluída [[backup-e-ensaio-antes-do-deploy]] (#133, #134): primeira tag com backup e ensaio automáticos. [[alertas-do-servidor]] espera o `install.sh` da v0.12.0.

## [2026-12-30] increment | alertas ativos em produção
- Concluídas: [[alertas-do-servidor]] e [[auditoria-e-logs]] (#24): os três avisos chegaram por e-mail. Concluída também [[deploy-24x7]] (#19); a ressalva dos créditos no orçamento fica na #35.

## [2026-12-31] implement | fatos e filtro do coletor
- Concluída: [[coletor-extracao-de-fatos-e-filtro]] (issue #106): ficha com a origem de cada fato, em valor literal, e filtro que só barra o que o anúncio afirma.

## [2026-12-31] implement | toque duplo em Reavaliar e volta no celular
- Entregue [[ui-reavaliar-toque-e-volta]] (#148, #149). Wiki delta: nenhum. UI: conferida em 390 px e 1440x900.

## [2026-12-31] implement | falha de carregamento visível
- Entregue [[ui-falha-de-carregamento]] (#150). Wiki delta: nenhum. UI: conferida em 390 px e 1440x900.

## [2026-12-31] implement | coleta agendada
- Concluída: [[coletor-armazenamento-e-agendamento]] (issue #107): migration 0024, leitura no prazo, "Verificar agora" e teste de endereço pela API, `HUB_COLLECTOR=0` para desligar. O usuário manteve em 3 o mínimo para acusar "vazia suspeita".

## [2026-12-31] implement | foco ao abrir, voltar e fechar diálogos
- Entregue [[ui-foco-ao-abrir-e-voltar]] (#152). Wiki delta: nenhum. UI: conferida em 390 px e 1440x900.

## [2026-12-31] implement | lista e ficha de Empresas
- Entregue [[ui-empresas-lista-e-ficha]] (#151, #155, #156, #157). Wiki delta: nenhum. UI: conferida em 390 px e 1440x900. O usuário decidiu que "Ver as fontes" leva à pesquisa da empresa.

## [2026-12-31] implement | ativar e desativar fontes na tela
- Entregue [[ui-ativar-fontes]] (#138). Wiki delta: nenhum. UI: conferida em 390 px e 1440x900. O usuário decidiu mostrar quem mudou a fonte por último.

## [2026-12-31] implement | coletadas entregues ao agente
- Concluída: [[coletor-mcp-entrega-para-avaliacao]] (issue #108): `consultar_coletadas`, `dispensar_coletada`, `registrar_vaga` com `found_id`, protocolo em três passos, migration 0025 e correção da limpeza da lixeira. Atualizadas: [[integracoes-e-mcp]], [[pipeline-de-vagas]].

## [2026-12-31] implement | tela Coletadas e ficha do anúncio
- Concluída: [[ui-coletadas-e-ficha-de-fatos]] (issue #109): abas em Decidir, grupos com motivo, filtro de modalidade, ficha com a origem de cada fato, dispensar, recuperar e pedir avaliação. `consultar_coletadas` aceita `found_id`.
- Atualizados: [[integracoes-e-mcp]], `docs/design.md`, wiki/index.md.

## [2026-12-31] implement | tela Cobertura
- Concluída: [[ui-cobertura-e-saude-das-fontes]] (issue #110): fontes em dia, parcela do coletor entre registradas e aprovadas, vagas que ele não achou e fontes com problema. O usuário decidiu o que entra na conta. Atualizados: `docs/design.md`, wiki/index.md.

## [2026-12-31] grill-business | regras e limites do coletor
- Concluída: [[docs-coletor-regras-e-limites]] (issue #111). Criadas: [[br-041-coletor-nao-inventa-fato]], [[br-042-vaga-filtrada-pode-ser-recuperada]], [[br-043-falha-de-leitura-fica-visivel]].
- Atualizados: [[catalog]], [[glossary]], [[req-001-revisar-vagas-encontradas]], [[modelo-de-dominio]], [[integracoes-e-mcp]], `docs/deploy.md`, wiki/index.md.

## [2026-12-31] implement | sai o alvo, um controle só para observar
- Entregues [[empresas-remover-alvo]] (#174) e [[ui-buscar-vagas-da-empresa]] (#175), migration 0026. O usuário decidiu que a ordem da fila não importa e que escolher uma empresa é observá-la. Atualizadas: [[2026-12-30-empresas-watchlist-coletor]], [[modelo-de-dominio]], [[pipeline-de-vagas]], [[integracoes-e-mcp]].

## [2026-12-31] implement | textos da fila e do histórico
- Entregue [[ui-textos-da-fila]] (#140, #141, #142). Wiki delta: nenhum. UI: conferida em 390 px e 1440x900.

## [2026-12-31] implement | entrevista na lista e etiquetas da revisão
- Entregue [[ui-candidaturas-entrevista-e-etiquetas]] (#153, #154). Wiki delta: nenhum. UI: conferida em 390 px e 1440x900.

## [2026-12-31] implement | adicionar empresa sem vaga
- Concluída: [[ui-adicionar-empresa]] (issue #180): tela, API, ferramenta `registrar_empresa` e pesquisa editável na página da empresa; empresas do mesmo LinkedIn ou Gupy não se juntam mais. Atualizados: [[modelo-de-dominio]], [[integracoes-e-mcp]], wiki/index.md.

## [2026-12-31] implement | observar a empresa a partir da vaga e da candidatura
- Entregue [[ui-observar-da-vaga-e-da-candidatura]] (#181): a chave "Buscar vagas desta empresa" nas páginas da vaga e da candidatura, com o aviso de falta de fonte e o caminho até "Fontes de vagas". Wiki delta: nenhum. UI: conferida em 390 px e 1440x900.

## [2026-12-31] implement | documentação do hub atual
- Concluída: [[docs-hub-atual]] (issue #145): README, diagramas, capturas, `docs/design.md`, `docs/deploy.md` e `docs/deploy-aws.md`. Atualizados: [[overview]], [[integracoes-e-mcp]] e notas "mudou depois" em quatro tarefas antigas. Wiki index atualizado. UI: capturas em 390 px e 1440x900.

## [2026-12-31] wiki:add | Busca de vagas em lotes auditáveis
- Criada: [[2026-12-31-busca-em-lotes-auditaveis]] (proposta, sem código nem issue). Atualizados: [[2026-12-30-empresas-watchlist-coletor]] (relação), wiki/index.md.

## [2026-12-31] wiki:increment | Busca de vagas em lotes auditáveis
- [[2026-12-31-busca-em-lotes-auditaveis]]: o usuário escolheu o Groq, no plano gratuito, para triar títulos dentro do hub; o Claude avalia as vagas. Atualizado: wiki/index.md.

## [2026-12-31] wiki:increment | Revisão crítica da busca em lotes
- [[2026-12-31-busca-em-lotes-auditaveis]]: furos conferidos, correções e entrega em três fases com condição de parada.

## [2026-12-31] wiki:increment | Economia de tokens na busca em lotes
- [[2026-12-31-busca-em-lotes-auditaveis]]: fluxo final depois de três rodadas com um revisor: um corte só, ficha por regra, triagem na tela ou em lote, pesquisa só com interesse. Atualizado: wiki/index.md.

## [2026-12-31] wiki:increment | As três conversas da busca
- [[2026-12-31-busca-em-lotes-auditaveis]]: vagas da semana, currículos em lote e varredura de empresas, só a pedido; lista do que falta e do que não refazer.

## [2026-12-31] wiki:increment | Aprovação na tela e currículos por subagentes
- [[2026-12-31-busca-em-lotes-auditaveis]]: o usuário aprova no hub vendo notas e opiniões; os currículos saem em outra sessão, orquestrados em subagentes.

## [2026-12-31] wiki:add | Regras, telas e plano da busca, das empresas e dos currículos
- [[2026-12-31-busca-em-lotes-auditaveis]] aprovada, com quatro fluxogramas. Regra confirmada pelo usuário: o que não estiver marcado em Critérios é cortado; informação ausente nunca corta.
- Criadas, em `draft` até a implementação: BR-044 a BR-056, REQ-010 a REQ-012, 4 conceitos e 18 especificações de tela. Criada: [[plano-da-busca]], com 42 peças em 6 etapas.
- Desenho em `docs/design/busca/`: 60 telas com imagem, marcação e regras em texto. O de empresas ficou substituído em parte.
- Atualizados: [[catalog]], [[glossary]], [[curadoria-de-vagas]], [[montagem-do-curriculo]], [[2026-12-21-claude-como-cerebro-hub-como-mcp]], [[2026-12-30-empresas-watchlist-coletor]], wiki/index.md.
- Tarefas: [[coletor-spike-apis-e-memoria]] concluída (a contagem foi para a peça 2.1), [[spike-credenciais-de-terceiros]] cancelada, [[watchlist-mover-listas-temporarias]] ajustada.

## [2026-12-31] ticket:new | Fila da busca, das empresas e dos currículos
- Criadas 34 tarefas das issues #193 a #228 (menos #200 e #209), na ordem de [[plano-da-busca]]: [[aprovadas-sem-curriculo]], [[andamento-do-curriculo]], [[aceitar-tudo-o-que-falta]], [[curriculo-aponta-o-perfil]], [[ui-candidaturas-falta-enviar]], [[ui-curriculo-no-celular]], [[mcp-curriculos-das-aprovadas]], [[criterios-do-que-quero-ver]], [[coletor-corta-so-o-que-o-anuncio-diz]], [[coletor-registro-de-cada-busca]], [[coletor-reaplica-criterios]], [[coletor-leitura-diaria-sem-prioridade]], [[coletor-leitura-parcial-aparece]], [[coletor-resumo-e-ordem-das-novas]], [[coletor-leitor-de-pagina-com-teste]], [[coletor-mesma-vaga-uma-vez]], [[ui-nomes-e-enderecos]], [[ui-decidir-opiniao-primeiro]], [[ui-decidir-abaixo-do-minimo]], [[ui-empresa-minha-nota-no-topo]], [[ui-adicionar-pagina-passo-a-passo]], [[ui-acompanhadas-e-todas]], [[ui-criterios-com-efeito]], [[vagas-novas-interesse-e-nao-serve]], [[ui-novas]], [[mcp-busca-vagas-para-mim]], [[ui-buscas]], [[ui-cortadas]], [[ui-conferir-cortes]], [[empresas-sugeridas-pelo-claude]], [[ui-sugeridas]], [[ui-mais-e-limpeza]], [[ui-estados-verdadeiros]], [[mcp-varrida-nas-empresas]].
- Os testes esperados ficam em lista; a tabela de rastreabilidade entra com o código de cada uma.

## [2026-12-31] orchestrate | aprovadas-sem-curriculo
- Entregue [[aprovadas-sem-curriculo]] (#193, PR #236, cycle 0, ci_retries 0): Listar as vagas aprovadas que não têm currículo. Wiki delta: [[integracoes-e-mcp]]. UI: na (sem tela).

## [2026-12-31] wiki:add | Buscar agora e horário da busca
- Pedido do usuário: rodar o hub na hora, por botão ou pelo Claude, e escolher o horário. Criadas, em `draft`: [[br-057-usuario-pode-buscar-a-qualquer-momento]], [[br-058-usuario-escolhe-o-horario-da-busca]], [[busca-a-pedido]] e [[tela-buscar-agora]]. Peças 2.12, 2.13 e 3.15 no [[plano-da-busca]].
- Quatro telas novas em `docs/design/busca/`. Atualizados: [[2026-12-31-busca-em-lotes-auditaveis]], [[curadoria-de-vagas]], [[catalog]], wiki/index.md.

## [2026-12-31] orchestrate | andamento-do-curriculo
- Entregue [[andamento-do-curriculo]] (#194, PR #241, cycle 0, ci_retries 0): Mostrar o andamento do currículo e por que um não terminou. Wiki delta: [[integracoes-e-mcp]], [[modelo-de-dominio]]. UI: na (sem tela).

## [2026-12-31] orchestrate | aceitar-tudo-o-que-falta
- Entregue [[aceitar-tudo-o-que-falta]] (#195, PR #242, cycle 0, ci_retries 0): Aceitar de uma vez tudo o que falta em uma vaga. Wiki delta: nenhum. UI: na (sem tela).

## [2026-12-31] orchestrate | curriculo-aponta-o-perfil
- Entregue [[curriculo-aponta-o-perfil]] (#196, PR #243, cycle 0, ci_retries 0): Ligar cada afirmação do currículo ao item do Perfil. Wiki delta: [[integracoes-e-mcp]], [[modelo-de-dominio]]. UI: na (sem tela).

## [2026-12-31] orchestrate | ui-candidaturas-falta-enviar
- Entregue [[ui-candidaturas-falta-enviar]] (#197, PR #244, cycle 1, ci_retries 0): Candidaturas mostra o que falta enviar e o que espera currículo. Wiki delta: [[tela-candidaturas]]. UI: pass.

## [2026-12-31] orchestrate | mcp-curriculos-das-aprovadas
- Entregue [[mcp-curriculos-das-aprovadas]] (#199, PR #245, cycle 0, ci_retries 0): Instruções para fazer todos os currículos aprovados em um pedido. Wiki delta: [[integracoes-e-mcp]]. UI: na (sem tela).

## [2026-12-31] orchestrate | ui-curriculo-no-celular
- Entregue [[ui-curriculo-no-celular]] (#198, PR #246, cycle 0, ci_retries 0): Conferir e enviar um currículo pelo celular. Wiki delta: [[tela-curriculo]]. UI: pass.

## [2026-12-31] orchestrate | criterios-do-que-quero-ver
- Entregue [[criterios-do-que-quero-ver]] (#201, PR #247, cycle 1, ci_retries 0): Guardar o que o usuário quer ver. Wiki delta: [[criterios-de-corte]], [[integracoes-e-mcp]], [[modelo-de-dominio]]. UI: na (sem tela).

## [2026-12-31] orchestrate | coletor-leitura-diaria-sem-prioridade
- Entregue [[coletor-leitura-diaria-sem-prioridade]] (#205, PR #249, cycle 1, ci_retries 0): Ler toda página uma vez por dia e tirar a prioridade. Wiki delta: [[leitura-diaria]], [[integracoes-e-mcp]], [[modelo-de-dominio]], [[glossary]]. UI: pass.

## [2026-12-31] orchestrate | coletor-leitura-parcial-aparece
- Entregue [[coletor-leitura-parcial-aparece]] (#206, PR #249, cycle 1, ci_retries 0): Nunca mostrar uma leitura parcial como completa. Wiki delta: [[leitura-diaria]], [[integracoes-e-mcp]], [[modelo-de-dominio]], [[glossary]]. UI: pass.

## [2026-12-31] orchestrate | coletor-leitor-de-pagina-com-teste
- Entregue [[coletor-leitor-de-pagina-com-teste]] (#208, PR #250, cycle 2, ci_retries 0): Ler qualquer página com dados padrão de vaga, testando antes. Wiki delta: [[leitor-de-pagina]], [[integracoes-e-mcp]]. UI: na (sem tela).

## [2026-12-31] orchestrate | ui-nomes-e-enderecos
- Entregue [[ui-nomes-e-enderecos]] (#211, PR #251, cycle 1, ci_retries 0): Uma palavra para cada coisa, com abas e endereços novos. Wiki delta: [[tela-nomes-e-enderecos]], [[integracoes-e-mcp]], [[pipeline-de-vagas]]. UI: pass.

## [2026-12-31] orchestrate | coletor-corta-so-o-que-o-anuncio-diz
- Travada em needs-human: [[coletor-corta-so-o-que-o-anuncio-diz]] (#202, PR #248, cycle 2, ci_retries 0). O QA reprovou pela terceira vez: o teste BR-047/E3 não confere o contrato "não informado", e [[criterios-de-corte]] diz "nunca corta" para títulos que o código corta. Falta decidir se há mais uma correção.

## [2026-12-31] orchestrate | coletor-registro-de-cada-busca
- Entregue [[coletor-registro-de-cada-busca]] (#203, PR #253, cycle 0, ci_retries 0): Guardar o registro de cada busca. Wiki delta: [[coletor-registro-de-cada-busca]] [[leitura-diaria]] [[modelo-de-dominio]] [[integracoes-e-mcp]]. UI: na (sem mudança de tela).

## [2026-12-31] orchestrate | coletor-reaplica-criterios
- Entregue [[coletor-reaplica-criterios]] (#204, PR #254, cycle 2, ci_retries 0): Aplicar a mudança das escolhas nas vagas já lidas. Wiki delta: [[coletor-reaplica-criterios]] [[coletor-mesma-vaga-uma-vez]] [[criterios-de-corte]] [[leitura-diaria]] [[modelo-de-dominio]] [[integracoes-e-mcp]]. UI: na (sem mudança de tela).

## [2026-12-31] orchestrate | coletor-mesma-vaga-uma-vez
- Entregue [[coletor-mesma-vaga-uma-vez]] (#210, PR #254, cycle 2, ci_retries 0): Contar a mesma vaga uma vez só. Wiki delta: [[coletor-reaplica-criterios]] [[coletor-mesma-vaga-uma-vez]] [[criterios-de-corte]] [[leitura-diaria]] [[modelo-de-dominio]] [[integracoes-e-mcp]]. UI: na (sem mudança de tela).

## [2026-12-31] orchestrate | coletor-resumo-e-ordem-das-novas
- Entregue [[coletor-resumo-e-ordem-das-novas]] (#207, PR #257, cycle 1, ci_retries 0): Resumo curto e ordem explicada para as vagas novas. Wiki delta: [[resumo-e-ordem-das-novas]] [[modelo-de-dominio]] [[integracoes-e-mcp]]. UI: na (sem mudança de tela).

## [2027-01-01] orchestrate | ui-decidir-opiniao-primeiro
- Entregue [[ui-decidir-opiniao-primeiro]] (#212, PR #252, cycle 4, ci_retries 0): Decidir com a opinião primeiro e grupos simples. Wiki delta: [[tela-para-decidir]] [[tela-abaixo-do-minimo]] [[modelo-de-dominio]] [[integracoes-e-mcp]]. UI: pass.

## [2027-01-01] orchestrate | ui-decidir-abaixo-do-minimo
- Entregue [[ui-decidir-abaixo-do-minimo]] (#213, PR #252, cycle 4, ci_retries 0): Decidir as vagas de empresas abaixo do mínimo dentro de Decidir. Wiki delta: [[tela-para-decidir]] [[tela-abaixo-do-minimo]] [[modelo-de-dominio]] [[integracoes-e-mcp]]. UI: pass.

## [2027-01-01] orchestrate | vagas-novas-interesse-e-nao-serve
- Entregue [[vagas-novas-interesse-e-nao-serve]] (#218, PR #258, cycle 2, ci_retries 0): Interesse, e vagas que o Claude acha que não servem. Wiki delta: [[br-053-agente-nao-encerra-vaga-nova]] [[modelo-de-dominio]] [[integracoes-e-mcp]] [[criterios-de-corte]] [[resumo-e-ordem-das-novas]]. UI: na (sem mudança de tela).

## [2027-01-01] orchestrate | mcp-busca-vagas-para-mim
- Entregue [[mcp-busca-vagas-para-mim]] (#220, PR #259, cycle 1, ci_retries 0): "Busca vagas para mim" em poucas chamadas curtas. Wiki delta: [[req-011-receber-as-melhores-vagas-novas]] [[integracoes-e-mcp]] [[modelo-de-dominio]] [[pipeline-de-vagas]] [[resumo-e-ordem-das-novas]]. UI: na (sem mudança de tela).

## [2027-01-01] orchestrate | ui-empresa-minha-nota-no-topo
- Entregue [[ui-empresa-minha-nota-no-topo]] (#214, PR #260, cycle 1, ci_retries 0): Página da empresa com a minha nota no topo e um formato só para links. Wiki delta: [[tela-empresa]] [[tela-adicionar-pagina]] [[integracoes-e-mcp]] [[leitor-de-pagina]]. UI: pass.

## [2027-01-01] orchestrate | ui-adicionar-pagina-passo-a-passo
- Entregue [[ui-adicionar-pagina-passo-a-passo]] (#215, PR #260, cycle 1, ci_retries 0): Adicionar uma página de vagas passo a passo. Wiki delta: [[tela-empresa]] [[tela-adicionar-pagina]] [[integracoes-e-mcp]] [[leitor-de-pagina]]. UI: pass.

## [2027-01-01] orchestrate | ui-criterios-com-efeito
- Entregue [[ui-criterios-com-efeito]] (#217, PR #261, cycle 2, ci_retries 0): Escolher o que quero ver, com o efeito antes de salvar. Wiki delta: [[tela-criterios]] [[criterios-de-corte]]. UI: pass.

## [2027-01-01] orchestrate | ui-acompanhadas-e-todas
- Entregue [[ui-acompanhadas-e-todas]] (#216, PR #262, cycle 2, ci_retries 0): Acompanhadas, Todas e adicionar empresa. Wiki delta: [[tela-acompanhadas]] [[tela-adicionar-pagina]] [[modelo-de-dominio]] [[integracoes-e-mcp]]. UI: pass.

## [2027-01-01] orchestrate | ui-novas
- Entregue [[ui-novas]] (#219, PR #263, cycle 1, ci_retries 0): Novas: o que chegou e ainda não tem nota. Wiki delta: [[tela-novas]] [[resumo-e-ordem-das-novas]] [[integracoes-e-mcp]]. UI: pass.

## [2027-01-01] orchestrate | empresas-sugeridas-pelo-claude
- Entregue [[empresas-sugeridas-pelo-claude]] (#224, PR #264, cycle 2, ci_retries 0): Empresas sugeridas pelo Claude e escolhidas pelo usuário. Wiki delta: [[modelo-de-dominio]] [[integracoes-e-mcp]] [[tela-sugeridas]] [[tela-nomes-e-enderecos]] [[tela-acompanhadas]]. UI: pass.

## [2027-01-01] orchestrate | ui-sugeridas
- Entregue [[ui-sugeridas]] (#225, PR #264, cycle 2, ci_retries 0): Escolher entre as empresas que o Claude sugeriu. Wiki delta: [[modelo-de-dominio]] [[integracoes-e-mcp]] [[tela-sugeridas]] [[tela-nomes-e-enderecos]] [[tela-acompanhadas]]. UI: pass.

## [2027-01-01] orchestrate | ui-buscas
- Entregue [[ui-buscas]] (#221, PR #265, cycle 1, ci_retries 0): Buscas mostra o que foi lido e por que o resto saiu. Wiki delta: [[tela-buscas]] [[tela-cortadas]] [[tela-novas]] [[tela-acompanhadas]] [[tela-nomes-e-enderecos]] [[integracoes-e-mcp]] [[leitura-diaria]] [[modelo-de-dominio]]. UI: pass.

## [2027-01-01] orchestrate | ui-cortadas
- Entregue [[ui-cortadas]] (#222, PR #265, cycle 1, ci_retries 0): Ver as vagas cortadas e trazer uma de volta. Wiki delta: [[tela-buscas]] [[tela-cortadas]] [[tela-novas]] [[tela-acompanhadas]] [[tela-nomes-e-enderecos]] [[integracoes-e-mcp]] [[leitura-diaria]] [[modelo-de-dominio]]. UI: pass.

## [2027-01-01] orchestrate | mcp-varrida-nas-empresas
- Entregue [[mcp-varrida-nas-empresas]] (#228, PR #266, cycle 2, ci_retries 0): "Dá uma varrida nas empresas" e adicionar uma empresa citada. Wiki delta: [[integracoes-e-mcp]] [[modelo-de-dominio]] [[req-012-descobrir-e-acompanhar-empresas]]. UI: pass.

## [2027-01-01] orchestrate | ui-conferir-cortes
- Entregue [[ui-conferir-cortes]] (#223, PR #267, cycle 3, ci_retries 1): Conferir 10 vagas cortadas por semana. Wiki delta: [[tela-conferir-cortes]] [[tela-buscas]] [[modelo-de-dominio]] [[integracoes-e-mcp]]. UI: pass.

## [2027-01-01] ticket:new | Busca a pedido e horário da busca
- Criadas 3 tarefas das issues #238 a #240, na ordem de [[plano-da-busca]]: [[coletor-busca-a-pedido]], [[coletor-horario-da-busca]], [[ui-buscar-agora]].

## [2027-01-01] orchestrate | coletor-busca-a-pedido
- Entregue [[coletor-busca-a-pedido]] (#238, PR #270, cycle 1, ci_retries 0): Buscar vagas agora, pelo hub ou pelo Claude. Wiki delta: [[busca-a-pedido]] [[leitura-diaria]] [[integracoes-e-mcp]] [[modelo-de-dominio]]. UI: na (no screen).

## [2027-01-01] orchestrate | coletor-horario-da-busca
- Entregue [[coletor-horario-da-busca]] (#239, PR #270, cycle 1, ci_retries 0): Escolher a que horas o hub busca. Wiki delta: [[busca-a-pedido]] [[leitura-diaria]] [[integracoes-e-mcp]] [[modelo-de-dominio]]. UI: na (no screen).

## [2027-01-01] orchestrate | ui-mais-e-limpeza
- Entregue [[ui-mais-e-limpeza]] (#226, PR #268, cycle 2, ci_retries 0): Terminar Mais e remover as telas substituídas. Wiki delta: [[tela-mais]] [[tela-estados]] [[tela-novas]] [[tela-buscas]] [[tela-nomes-e-enderecos]] [[integracoes-e-mcp]]. UI: pass.

## [2027-01-01] orchestrate | ui-estados-verdadeiros
- Entregue [[ui-estados-verdadeiros]] (#227, PR #268, cycle 2, ci_retries 0): Dizer a verdade quando está vazio, carregando, com erro ou pronto. Wiki delta: [[tela-mais]] [[tela-estados]] [[tela-novas]] [[tela-buscas]] [[tela-nomes-e-enderecos]] [[integracoes-e-mcp]]. UI: pass.

## [2027-01-01] fix | Consulta de empresa acha nome parecido (BR-005)
- `consultar_empresa` por nome dizia "não encontrado" quando o nome gravado tinha uma palavra a mais. Agora devolve a parecida com aviso, ou lista as candidatas; o registro e os dados não mudam. Wiki delta: [[integracoes-e-mcp]]

## [2027-01-01] orchestrate | ui-buscar-agora
- Entregue [[ui-buscar-agora]] (#240, PR #272, cycle 1, ci_retries 1): Buscar agora e mudar o horário, em Buscas. Wiki delta: [[tela-buscar-agora]] [[tela-buscas]] [[tela-estados]] [[integracoes-e-mcp]]. UI: pass.

## [2027-01-02] grill-design | Alertas por e-mail
- Planejado, sem código: receber as vagas dos alertas por e-mail por um código no Apps Script do usuário.
- Criados: [[2027-01-02-alertas-por-email-no-apps-script]], [[alertas-por-email]], [[codigo-do-apps-script]], [[plano-dos-alertas-por-email]], [[tela-alertas]], [[tela-alertas-instalar]], [[tela-alertas-avisos]], [[req-013-receber-as-vagas-dos-alertas-por-email]], [[br-059-alerta-so-vale-depois-de-conferido]], [[br-060-email-so-sai-da-entrada-depois-de-recebido]], [[br-061-email-sem-vaga-nao-e-mexido]], [[br-062-alerta-que-falha-nao-para-os-outros]], [[br-063-vaga-de-email-passa-pelos-mesmos-cortes]], e o desenho em `docs/design/alertas/`.
- Atualizados: [[overview]], [[catalog]], [[glossary]], [[integracoes-e-mcp]], [[2026-12-21-claude-como-cerebro-hub-como-mcp]], [[index]]. A contagem de páginas do índice foi corrigida.

## [2027-01-02] task | alertas-dados-e-situacao
- Entregue [[alertas-dados-e-situacao]] (#277): tabelas dos alertas por e-mail, gravação e situação, sem rota nem tela. Segue o contrato [[alertas-por-email]]: "desde quando" vazio em parado.

## [2027-01-02] task | alertas-chave
- Entregue [[alertas-chave]] (#280): chave própria dos alertas por e-mail, porta `/ingest/email/` e troca sem cortar a chave em uso. Segue o contrato [[alertas-por-email]].

## [2027-01-02] orchestrate | alertas-leitor-checagem-e-teste
- Entregue [[alertas-leitor-checagem-e-teste]] (#278): conferir e testar um leitor de alerta. Fechados três desvios da checagem (valor padrão com `var` no corpo; valor em `for (var … in …)`; `{ a = valor }` fora de padrão). Wiki delta: [[index]]. UI: na (no screen).

## [2027-01-02] fix | alertas-leitor-checagem-e-teste (revisão de segurança)
- Fechado: o goja engolia o nome depois de uma expressão regular com comentário, e o leitor alcançava o Gmail. Fechadas também a escrita no que é de todos, a leitura do texto do leitor anterior por `RegExp.input` e três falhas de limite no teste. Wiki delta: [[codigo-do-apps-script]] [[alertas-leitor-checagem-e-teste]] [[index]]

## [2027-01-02] implement | alertas-parte-fixa
- Feita [[alertas-parte-fixa]] (#279): a parte fixa do código do Apps Script, testada em Node com um Gmail de mentira. [[codigo-do-apps-script]] e BR-060 a BR-062 continuam em `draft`. Atualizado: [[index]].

## [2027-01-02] fix | Parte fixa: um e-mail ou alerta com problema não para os outros
- Revisão do PR #292 (#279): resultado recusado pelo hub, e-mail que o Gmail não abre, alerta pausado no meio e falha do Gmail ao arquivar paravam a execução; a marca do e-mail que derrubou saía antes da resposta do hub. Atualizados: [[codigo-do-apps-script]].

## [2027-01-02] fix | Um só `protege()`, em common.js
- Ao juntar a parte fixa (#279) com a revisão de segurança (#278), o `protege()` antigo de `fixed.js` substituía o novo no código montado. Ficou só o de `common.js`, que o teste em V8 agora confere com a parte fixa inteira. Atualizados: [[codigo-do-apps-script]] [[index]]

## [2027-01-02] implement | alertas-montar-o-codigo
- Feita [[alertas-montar-o-codigo]] (#281): conferir um alerta monta o código inteiro com versão. A checagem passou a recusar o que o V8 não lê. Atualizados: [[codigo-do-apps-script]] [[index]]

## [2027-01-02] fix | alertas-montar-o-codigo (revisão)
- A falha ao montar o código ao subir não derruba mais o hub. A montagem ao subir lê e guarda na mesma transação, e o endereço é conferido só no cabeçalho. Atualizados: [[codigo-do-apps-script]] [[alertas-montar-o-codigo]]

## [2027-01-02] implement | alertas-receber-vagas
- Feita [[alertas-receber-vagas]] (#282): as quatro rotas do código do Google, com a busca por e-mail do dia. A chave nova só troca a antiga num pedido aceito. Atualizados: [[alertas-por-email]] [[alertas-chave]] [[index]]

## [2027-01-02] fix | alertas-receber-vagas (revisão)
- A empresa de e-mail sugerida e depois recusada não aparece mais nas listas, e o limite do corpo vale para o pedido inteiro. Atualizados: [[alertas-receber-vagas]]

## [2027-01-02] implement | alertas-rotas-da-tela
- Feita [[alertas-rotas-da-tela]] (#283): as sete rotas de `/api/email-alerts` e `alert_name` em Novas. A migração 0046 guarda a modalidade de cada vaga de e-mail. Atualizados: [[alertas-por-email]] [[index]]

## [2027-01-02] implement | alertas-ferramentas-do-claude
- Feita [[alertas-ferramentas-do-claude]] (#284): consultar, testar e salvar um alerta por e-mail pelo MCP. A amostra usa o e-mail com mais vagas (no empate, o mais novo), como diz o contrato. Atualizados: [[alertas-por-email]] [[index]]

## [2027-01-02] implement | alertas-lista-da-tela
- Feita [[alertas-lista-da-tela]] (#285): o item em Mais, a lista de alertas, a ajuda e o primeiro uso. Atualizados: [[tela-alertas]] [[tela-mais]] [[index]]

## [2027-01-02] implement | alertas-alerta-aberto
- Feita [[alertas-alerta-aberto]] (#286): o alerta aberto, com a conferência, a última leitura, o arquivamento e o menu. [[tela-alertas]] passa para `active`. Atualizados: [[tela-alertas]] [[alertas-lista-da-tela]] [[index]]

## [2027-01-02] fix | alertas-alerta-aberto
- Na revisão do #286: "Vagas achadas" diz de que e-mail são as vagas quando mais de um trouxe vaga, e o alerta aberto é lido de novo quando a aba volta. Atualizados: [[tela-alertas]]

## [2027-01-02] implement | alertas-novas-e-acesso
- Feita [[alertas-novas-e-acesso]] (#288): o aviso dos alertas em Novas, o alerta de cada vaga de e-mail e o nome da permissão em Acesso. Atualizados: [[tela-alertas-avisos]] [[tela-novas]] [[index]]

## [2027-01-02] implement | alertas-em-buscas
- Feita [[alertas-em-buscas]] (#289): o dia de e-mail em Buscas, que antes aparecia como pedido ao Claude. Um nome de alerta sem espaço quebra a linha no link. Atualizados: [[tela-buscas]] [[tela-alertas-avisos]] [[index]]

## [2027-01-02] status | tela-alertas-avisos
- Com a A3.4 e a A3.5 feitas, [[tela-alertas-avisos]] passa para `active`, com a rastreabilidade de T1 a T14. Atualizados: [[alertas-em-buscas]] [[alertas-novas-e-acesso]] [[index]]

## [2027-01-02] implement | alertas-instalar
- Feita [[alertas-instalar]] (#287): instalar e atualizar o código, ligar o que parou e trocar a chave. [[tela-alertas-instalar]] passa para `active` e diz como reconhecer a chave criada que o hub não dá em `next`. Atualizados: [[tela-alertas-instalar]] [[index]]

## [2027-01-02] fix | alertas-instalar
- Na revisão do #287: "Não falta fazer nada" só aparece quando não falta nada (chave vencida, revogada, vencendo ou não colada e código parado mudam a frase e levam a quem resolve), a versão nova com a chave morta leva à troca, e a troca não diz que a chave revogada ainda vale. Atualizados: [[tela-alertas-instalar]]

## [2027-01-02] fix | alertas-instalar
- No teste de ponta a ponta com o hub real: com o código parado e uma chave nova por colar, a tela de religar diz que falta colar a chave e leva à troca. Atualizados: [[tela-alertas-instalar]]
