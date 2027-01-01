---
title: Índice
type: index
updated: 2026-12-31
---

# Índice

> Última atualização: 2026-12-31 · 198 páginas · 11 fontes

## Visão geral
- [[overview]] — Plataforma 24/7 de vagas e candidaturas com servidor MCP; o Claude é o agente.

## Negócio
- [[catalog]] — Porta de entrada do negócio: objetivo, escopo, atores, processos, regras e requisitos
- [[glossary]] — Termos oficiais do negócio
- [[usuario]] — Ator: quem procura emprego e decide
- [[agente-de-ia]] — Ator: assistente que busca e monta
- [[empresa-contratante]] — Ator: quem oferece a vaga e responde
- [[curadoria-de-vagas]] — Processo: busca e revisão das vagas
- [[candidatura-direta]] — Processo: da vaga escolhida à candidatura pendente
- [[acompanhamento-de-candidaturas]] — Processo: do envio à resposta da empresa
- [[montagem-do-curriculo]] — Processo: do dossiê ao currículo pronto
- [[br-001-candidatura-sempre-tem-vaga]] — Uma candidatura deve estar sempre ligada a uma vaga · BR-001 · status: active
- [[br-002-vaga-sempre-tem-empresa]] — Uma vaga deve estar sempre ligada a uma empresa · BR-002 · status: active
- [[br-003-vaga-aceita-varias-candidaturas]] — Uma vaga pode ter mais de uma candidatura quando a empresa permitir nova candidatura · BR-003 · status: active
- [[br-004-candidatura-cria-vaga-desconhecida]] — Ao registrar uma candidatura a uma vaga que o hub não conhece, o hub deve registrar também a vaga e, se faltar, a empresa, a partir do endereço da vaga · BR-004 · status: active
- [[br-005-empresa-igual-por-nome-site-links]] — Duas empresas devem ser tratadas como a mesma quando o nome é parecido, o site é o mesmo ou os endereços de divulgação coincidem · BR-005 · status: active
- [[br-006-repeticao-so-avisa]] — O hub não pode impedir o registro de vaga, empresa ou candidatura que pareça repetida; deve apenas avisar · BR-006 · status: active
- [[br-007-agente-so-envia-vagas-que-cumprem-criterio]] — O agente deve enviar ao hub apenas vagas que cumprem o critério de busca ativo (informação ausente vai como "A confirmar") · BR-007 · status: active
- [[br-008-um-criterio-ativo-por-vez]] — Deve existir um único critério de busca ativo por vez · BR-008 · status: deprecated (substituída pela BR-022)
- [[br-009-agente-confere-se-vaga-ja-existe]] — O agente deve conferir se a vaga já existe no hub antes de enviá-la · BR-009 · status: active
- [[br-010-agente-marca-candidatura-enviada]] — O agente pode marcar uma candidatura como enviada quando o usuário disser que a enviou · BR-010 · status: active
- [[br-011-descarte-sugerido-exige-motivo-e-confirmacao]] — O agente que sugere o descarte de uma vaga deve informar o motivo, e o descarte só vale depois da confirmação do usuário · BR-011 · status: active
- [[br-012-vaga-nova-comeca-para-revisar]] — Toda vaga enviada pelo agente deve começar na situação "para revisar · BR-012 · status: active
- [[br-013-candidatura-nova-comeca-pendente]] — Toda candidatura registrada com o currículo pronto deve começar na situação "pendente · BR-013 · status: active
- [[br-014-curriculo-exige-informacoes-minimas]] — Um currículo só pode ser registrado com nome, e-mail e ao menos uma experiência ou formação · BR-014 · status: active
- [[br-015-agente-nao-inventa-informacao]] — O agente não pode inventar nem completar com texto de enchimento uma informação que falte no currículo; deve perguntar ao usuário · BR-015 · status: active
- [[br-016-curriculo-sem-titulo-vazio]] — O currículo não pode mostrar título, rótulo ou marcador de uma informação sem conteúdo · BR-016 · status: active
- [[br-017-curriculo-so-com-fatos-do-dossie]] — O currículo deve conter apenas fatos do dossiê e respeitar as regras de publicação do dossiê · BR-017 · status: active
- [[br-018-curriculo-legivel-por-triagem-automatica]] — O currículo deve ser organizado de forma que a triagem automática o leia por inteiro e na ordem certa · BR-018 · status: active
- [[br-019-curriculo-enviado-nao-muda]] — O currículo de uma candidatura já enviada não pode mudar de aparência nem de conteúdo · BR-019 · status: deprecated (substituída pela BR-032)
- [[br-020-agente-nao-apaga-nem-exporta-tudo]] — O agente não pode apagar em definitivo nem exportar todos os dados do usuário; essas ações são do usuário, com confirmação reforçada · BR-020 · status: active
- [[br-021-so-o-usuario-acessa-seus-dados]] — Os dados do usuário só podem ser vistos por ele e pelos agentes que ele autorizou · BR-021 · status: active
- [[br-022-criterios-em-uso-ligados-ou-ocultos]] — O usuário deve poder ligar ou ocultar cada critério de busca, e o agente deve considerar todos os ligados juntos · BR-022 · status: active
- [[br-023-idioma-do-curriculo-segue-a-vaga]] — O currículo deve ser escrito em inglês quando o anúncio está em inglês ou pede inglês, e em português nos outros casos · BR-023 · status: active
- [[br-024-curriculo-destaca-o-que-a-vaga-pede]] — O currículo deve destacar o que a vaga pede e o dossiê comprova · BR-024 · status: active
- [[br-025-agente-acessa-o-perfil-inteiro]] — O agente autorizado pode ler, editar, importar e exportar o perfil inteiro sem pedir liberação · BR-025 · status: active
- [[br-026-agente-pergunta-antes-de-mudar-o-perfil]] — O agente deve perguntar ao usuário antes de mudar no perfil o que o usuário escreveu, de tornar um item mais visível ou de guardar um número sem origem · BR-026 · status: active
- [[br-027-perfil-nao-guarda-conteudo-sigiloso]] — O perfil não pode guardar contratos, notas fiscais nem nomes sob sigilo · BR-027 · status: active
- [[br-028-usuario-define-categorias-do-perfil]] — Só o usuário pode criar, renomear ou esconder uma categoria do perfil · BR-028 · status: active
- [[br-029-uma-candidatura-so-e-enviada-com-revisao-aprovada]] — Uma candidatura só é enviada com a revisão do currículo aprovada · BR-029 · status: active
- [[br-030-so-o-usuario-aceita-lacuna]] — Só o usuário aceita uma lacuna · BR-030 · status: active
- [[br-031-curriculo-alterado-perde-a-revisao]] — A revisão vale só para a versão revisada · BR-031 · status: active
- [[br-032-conteudo-do-curriculo-enviado-nao-muda]] — O conteúdo do currículo de uma candidatura já enviada não pode mudar · BR-032 · status: active
- [[br-033-nota-minima-em-cada-ponto]] — O agente não pode enviar uma vaga cuja empresa fica abaixo da nota mínima em horário, benefícios ou reputação · BR-033 · status: active
- [[br-034-tamanho-so-ordena]] — O tamanho da empresa deve apenas ordenar as vagas que passaram · BR-034 · status: active
- [[br-035-agente-muda-criterio-so-a-pedido]] — O agente só pode mudar um critério de busca quando o usuário pede na conversa · BR-035 · status: active
- [[br-036-nota-da-empresa-e-excecao-da-vaga]] — Notas de horário, benefícios, reputação e porte ficam na empresa; a vaga só tem exceção · BR-036 · status: active
- [[br-037-critica-de-outro-setor-nao-barra]] — Crítica de outro setor não barra a vaga · BR-037 · status: active
- [[br-038-so-o-usuario-libera-vaga-barrada]] — Só o usuário libera uma vaga barrada pela nota da empresa · BR-038 · status: active
- [[br-039-so-o-usuario-decide-a-vaga]] — Só o usuário pode aprovar ou descartar uma vaga · BR-039 · status: active
- [[br-040-vaga-so-vira-candidatada-no-envio]] — Uma vaga só deve passar a "candidatada" quando uma candidatura a ela é marcada como enviada · BR-040 · status: active
- [[br-041-coletor-nao-inventa-fato]] — O coletor não pode completar uma informação que o anúncio não traz · BR-041 · status: active
- [[br-042-vaga-filtrada-pode-ser-recuperada]] — Uma vaga filtrada pelo coletor deve continuar disponível para o usuário recuperar · BR-042 · status: active
- [[br-043-falha-de-leitura-fica-visivel]] — Uma falha na leitura de uma fonte de vagas deve ficar visível para o usuário · BR-043 · status: active
- [[br-044-aceite-vale-para-o-que-o-usuario-viu]] — O aceite do que falta em um currículo só pode valer para os itens que o usuário viu · BR-044 · status: active
- [[br-045-afirmacao-do-curriculo-aponta-a-origem]] — Toda experiência, habilidade ou resultado escrito no currículo deve apontar o item do perfil que o comprova · BR-045 · status: active
- [[br-046-curriculo-que-nao-terminou-aparece-com-motivo]] — Um currículo pedido que não ficou pronto deve aparecer para o usuário com o motivo · BR-046 · status: active
- [[br-047-anuncio-com-opcao-desmarcada-e-cortado]] — Uma vaga lida pelo hub deve ser cortada quando o anúncio diz uma área, um nível, um contrato ou um lugar que o usuário não marcou · BR-047 · status: active
- [[br-048-titulo-em-duvida-fica-visivel]] — Uma vaga cujo título não diz a área não pode ser cortada pela área · BR-048 · status: active
- [[br-049-toda-busca-mostra-o-que-leu-e-o-que-saiu]] — Toda busca deve mostrar quantas vagas foram lidas, quantas ficaram e por que as outras saíram · BR-049 · status: active
- [[br-050-mudanca-de-criterio-nao-desfaz-decisao]] — Uma mudança no que o usuário quer ver não pode mexer em vaga que ele já marcou ou decidiu · BR-050 · status: active
- [[br-051-leitura-incompleta-nao-parece-completa]] — Uma leitura que não chegou ao fim da lista de vagas não pode aparecer como completa · BR-051 · status: active
- [[br-052-mesma-vaga-aparece-uma-vez]] — A mesma vaga não pode aparecer duas vezes entre as novas · BR-052 · status: active
- [[br-053-agente-nao-encerra-vaga-nova]] — O agente não pode encerrar uma vaga nova que avaliou e achou ruim · BR-053 · status: active
- [[br-054-so-o-usuario-escolhe-empresa-sugerida]] — Só o usuário pode passar a acompanhar uma empresa que o agente sugeriu · BR-054 · status: active
- [[br-055-empresa-recusada-nao-volta]] — Uma empresa sugerida que o usuário recusou não pode ser sugerida de novo · BR-055 · status: active
- [[br-056-falha-na-triagem-de-titulo-nao-corta]] — Uma falha na leitura dos títulos por inteligência artificial não pode cortar uma vaga · BR-056 · status: draft
- [[br-057-usuario-pode-buscar-a-qualquer-momento]] — O usuário pode pedir ao hub uma busca em todas as páginas de vagas a qualquer momento · BR-057 · status: active
- [[br-058-usuario-escolhe-o-horario-da-busca]] — O usuário pode escolher um ou dois horários por dia para o hub buscar vagas · BR-058 · status: active
- [[req-001-revisar-vagas-encontradas]] — Revisar com facilidade as vagas que o agente encontrou · REQ-001 · prioridade: must · status: active
- [[req-002-acompanhar-candidaturas]] — Acompanhar cada candidatura do envio até o resultado · REQ-002 · prioridade: must · status: active
- [[req-003-manter-criterio-de-busca]] — Definir e mudar o critério de busca quando quiser · REQ-003 · prioridade: must · status: active
- [[req-004-consultar-pesquisa-da-empresa]] — Guardar a pesquisa sobre cada empresa junto das vagas · REQ-004 · prioridade: should · status: active
- [[req-005-registrar-candidatura-de-vaga-externa]] — Registrar uma candidatura a uma vaga que achei fora do hub · REQ-005 · prioridade: must · status: active
- [[req-006-gerar-curriculo-adequado-a-triagem]] — Ter um currículo bem lido pela triagem automática, montado por qualquer agente · REQ-006 · prioridade: must · status: active
- [[req-007-proteger-meus-dados-e-limitar-o-agente]] — Manter meus dados seguros e limitar o que um agente pode fazer · REQ-007 · prioridade: must · status: active
- [[req-008-manter-meu-perfil-no-hub]] — Manter meu perfil profissional no hub e poder levá-lo embora · REQ-008 · prioridade: must · status: active
- [[req-009-so-enviar-curriculo-revisado]] — Só enviar um currículo que passou pela revisão de ATS · REQ-009 · prioridade: must · status: active
- [[req-010-ter-os-curriculos-das-aprovadas-de-uma-vez]] — Ter de uma vez os currículos de todas as vagas que aprovei · REQ-010 · prioridade: must · status: active
- [[req-011-receber-as-melhores-vagas-novas]] — Receber as melhores vagas novas já com nota e opinião · REQ-011 · prioridade: must · status: active
- [[req-012-descobrir-e-acompanhar-empresas]] — Descobrir empresas boas e acompanhar as vagas delas · REQ-012 · prioridade: must · status: active

## Entidades
- [[dossie-linkedin-skill]] — Repo privado com os fatos profissionais; origem e destino do perfil do hub · fontes: 2
- [[my-job-search]] — Framework de busca e candidatura a vagas sobre Claude Code · fontes: 1

## Conceitos
- [[modelo-de-dominio]] — Candidatura → vaga → empresa, critério, anexos e eventos · fontes: 1
- [[pipeline-de-vagas]] — Fluxos de curadoria e candidatura direta, estados e regras · fontes: 2
- [[integracoes-e-mcp]] — Servidor MCP do hub e o que ficou fora do escopo · fontes: 1
- [[regras-de-publicacao]] — O que nunca vai no CV e nas candidaturas · fontes: 1
- [[contencao-de-dano]] — Privilégio mínimo para limitar o estrago de uma invasão · fontes: 1 (inclui o desenho de rede do servidor)
- [[guardrails-de-custo-aws]] — Camadas contra fatura inesperada na AWS · fontes: 1
- [[criterios-de-corte]] — As quatro escolhas que decidem o que o hub corta: área, nível, contrato e onde · status: active
- [[leitura-diaria]] — Toda página de vagas de empresa acompanhada é lida em cada horário da busca (um ou dois por dia), sem prioridade · status: active
- [[resumo-e-ordem-das-novas]] — O hub monta um resumo curto de cada vaga nova e explica a posição dela na lista, tudo por regra · status: active
- [[busca-a-pedido]] — Como o hub começa uma busca pedida pelo usuário e como guarda os horários · status: active
- [[leitor-de-pagina]] — O hub lê qualquer página que publique vagas no formato padrão `JobPosting` (schema.org), e testa antes de salvar · status: active

## Decisões
- [[2026-12-21-sqlite-no-inicio]] — SQLite no início; migra para Postgres só com mais usuários; RLS adiado · fontes: 1
- [[2026-12-21-go-e-spa-react]] — Backend em Go; front-end React como SPA estática; sem Node em produção · fontes: 1
- [[2026-12-21-cv-em-typst]] — CV em Typst, com verificação de extração de texto para ATS · fontes: 1
- [[2026-12-21-autenticacao-cognito]] — Cognito na UI; no MCP, token de API ou login OAuth emitido pelo hub · fontes: 3
- [[2026-12-21-template-de-cv-no-mcp]] — Hub guarda só os dados do CV (JSON); PDF compilado no navegador; template adaptável a campos vazios · fontes: 3
- [[2026-12-21-claude-como-cerebro-hub-como-mcp]] — Claude é o agente; hub é plataforma MCP 24/7; só vagas · fontes: 1
- [[2026-12-21-hospedar-em-ec2]] — EC2 t4g.nano com SQLite (~US$ 9/mês); sobe se faltar memória · fontes: 3
- [[2026-12-25-deploy-por-tag]] — Tag publica a versão por GitHub Actions com OIDC e documento SSM fixo · fontes: 1
- [[2026-12-25-design-balcao]] — Interface no desenho Balcão (opção A de cinco): fila de decisões, uma vaga por vez · fontes: 1
- [[2026-12-26-perfil-no-hub]] — O hub guarda o perfil; o agente lê, edita, importa e exporta sem prazo · fontes: conversa
- [[2026-12-26-nota-de-leitura-ats]] — Revisão de ATS em duas etapas; o hub calcula a nota de leitura e ela não bloqueia · fontes: conversa
- [[2026-12-26-agente-ve-o-pdf]] — O servidor compila o PDF só quando um agente pede para ver; modelo v2 do currículo · fontes: conversa
- [[2026-12-27-criterios-por-nota-minima]] — Nota mínima por ponto, tamanho só ordena, encaixe calculado pelo hub · fontes: conversa
- [[2026-12-30-empresas-watchlist-coletor]] — Nota na empresa, watchlist de fontes e coletor no hub · fontes: conversa
- [[2026-12-31-busca-em-lotes-auditaveis]] — Aprovada: o hub corta só o que não está marcado, guarda cada busca, e o Claude trabalha com três frases · fontes: conversa

## UI Specs
- [[tela-candidaturas]] — O usuário vê o que falta enviar e o que ainda espera currículo · status: active
- [[tela-curriculo]] — O usuário decide sobre o que falta, vê o que mudou, baixa o PDF e marca como enviada · status: active
- [[tela-nomes-e-enderecos]] — Uma palavra para cada coisa em toda tela, e os endereços novos · status: active
- [[tela-para-decidir]] — O usuário lê a opinião e as notas, e aprova ou descarta · status: active
- [[tela-abaixo-do-minimo]] — O usuário libera uma vaga boa de empresa barrada, ou a descarta · status: active
- [[tela-novas]] — O usuário vê o que chegou sem nota e, se quiser, diz o que interessa · status: active
- [[tela-acompanhadas]] — O usuário vê o que é lido, o que precisa de atenção e adiciona uma empresa · status: active
- [[tela-empresa]] — Uma página só, com minha nota no topo e as páginas de vagas iguais à pesquisa · status: active
- [[tela-adicionar-pagina]] — O usuário cola o endereço, vê exemplos e só então adiciona · status: active
- [[tela-sugeridas]] — O usuário escolhe quais empresas achadas pelo Claude quer acompanhar · status: active
- [[tela-buscas]] — O usuário confere o que foi lido, o que ficou e por que o resto saiu · status: active
- [[tela-buscar-agora]] — O usuário busca vagas na hora e muda quando o hub busca sozinho · status: active
- [[tela-cortadas]] — O usuário vê o que saiu por um motivo e traz de volta o que quiser · status: active
- [[tela-conferir-cortes]] — Uma vez por semana, o usuário confere 10 vagas cortadas em dois minutos · status: active
- [[tela-criterios]] — O usuário marca o que quer ver e sabe o efeito antes de aplicar · status: active
- [[tela-mais]] — Mais ganha Buscas; Coletadas, Cobertura e Reavaliar deixam de existir · status: active
- [[tela-estados]] — Cada tela diz a verdade quando não há nada, quando falhou e depois de uma ação · status: active
- [[tela-sites]] — O usuário liga ou desliga os sites que o hub lê além das empresas · status: draft
- [[tela-ajuste-avancado]] — Quando o teste não acha as vagas, dá para dizer onde cada informação está · status: draft

## Sínteses
- [[coletor-viabilidade]] — Viabilidade do coletor: APIs, cobertura e memória · fontes: documentação das plataformas
- [[plano-da-busca]] — As 45 peças da busca, das empresas e dos currículos: etapas, ordem e páginas de cada uma · fontes: conversa

## Tasks de Implementação
- [[scaffold-projeto]] — Criar scaffold do hub em Go (SQLite) com front-end React estático · vertical: base · status: completed · issue: #1
- [[modelo-de-vagas]] — Modelar empresa, vaga e candidatura · vertical: vagas · status: completed · issue: #8
- [[autenticacao-mcp-e-ui]] — Proteger o MCP e a UI com autenticação · vertical: integracoes · status: completed · issue: #18
- [[oauth-no-mcp]] — Login OAuth no MCP para o app do Gemini · vertical: integracoes · status: completed · issue: #54
- [[servidor-mcp-hub]] — Criar servidor MCP do hub para vagas, candidaturas e critérios · vertical: integracoes · status: completed · issue: #13
- [[criterios-de-busca]] — Perfil de critério de busca editável e exposto por MCP · vertical: vagas · status: completed · issue: #14
- [[anexos-e-links]] — Anexos e links de pesquisa da empresa e arquivos da candidatura · vertical: vagas · status: completed · issue: #15
- [[ui-revisao-de-vagas]] — UI de revisão de vagas (aprovar, descartar, confirmar descarte) · vertical: vagas · status: completed · issue: #16
- [[ui-acompanhamento-candidaturas]] — UI de acompanhamento de candidaturas com histórico de status · vertical: vagas · status: completed · issue: #17
- [[candidatura-pronta-para-enviar]] — Nome do arquivo, currículo em 1 página, anexos claros, contexto copiável e anotações do processo · vertical: vagas · status: completed · issue: #29
- [[notas-da-vaga-e-edicao-de-candidatura]] — Editar candidatura pendente, notas de compatibilidade e qualidade na vaga e instrução de ATS no MCP · vertical: vagas · status: completed · issue: #32
- [[cv-typst-ats]] — Construir template de CV em Typst perfeito para ATS e adaptável a campos vazios · vertical: vagas · status: completed · issue: #20
- [[spike-cognito-oauth-mcp]] — Definir e testar o login do MCP (encerrada: token de API) · vertical: integracoes · status: done · issue: #21
- [[servir-template-cv-mcp]] — Servir template e validar dados do CV pelo MCP; PDF compilado no navegador · vertical: integracoes · status: completed · issue: #26
- [[isolamento-por-dono]] — Isolar dados por dono na camada de dados · vertical: integracoes · status: completed · issue: #22
- [[controles-de-custo-aws]] — Controles de custo na AWS contra fatura inesperada · vertical: base · status: completed · issue: #23
- [[auditoria-e-logs]] — Registrar auditoria de acessos e mudanças · vertical: integracoes · status: completed · issue: #24
- [[limitar-estrago-invasao]] — Limitar o estrago de uma invasão · vertical: integracoes · status: completed · issue: #25
- [[ui-celular-navegacao]] — Menu fixo e cabeçalho compacto no celular · vertical: base · status: completed · issue: #37
- [[ui-celular-lista-e-detalhe]] — Lista e detalhe em telas separadas no celular · vertical: base · status: completed · issue: #38
- [[ui-celular-toques-e-textos]] — Toques, cartões, formulários e textos longos · vertical: base · status: completed · issue: #39
- [[ui-celular-curriculo-pdf]] — PDF no celular e compilador comprimido com cache · vertical: base · status: completed · issue: #40
- [[perfil-dados-e-api]] — Guardar o perfil e servi-lo à interface · vertical: base · status: done · issue: #61
- [[perfil-no-mcp]] — Ler, editar, importar e exportar o perfil pelo MCP · vertical: integracoes · status: done · issue: #62
- [[ui-perfil]] — Aba Perfil na interface · vertical: base · status: done · issue: #63
- [[revisao-ats-interface]] — Mostrar a revisão de ATS e travar o envio · vertical: base · status: completed · issue: #69
- [[nota-de-leitura-ats]] — Revisão de ATS em duas etapas, com nota de leitura · vertical: integracoes · status: completed
- [[criterios-em-fluxo]] — Critérios com nota mínima, fluxo e explicação da entrada · vertical: vagas · status: completed
- [[testes-esperados-da-wiki]] — Um teste para cada regra da wiki e camadas de teste no CI · vertical: integracoes · status: completed
- [[agente-ve-o-pdf]] — Mostrar o PDF do currículo ao agente · vertical: integracoes · status: completed
- [[revisao-ats-mcp]] — Revisar o currículo pelo MCP · vertical: integracoes · status: completed · issue: #68
- [[revisao-ats-dados-e-api]] — Guardar a revisão de ATS e servi-la à interface · vertical: vagas · status: completed · issue: #67
- [[backup-e-ensaio-antes-do-deploy]] — Backup no S3 e ensaio das migrações numa cópia do banco antes de cada versão · vertical: base · status: completed · issues: #133, #134
- [[deploy-24x7]] — Publicar o hub em EC2 t4g.micro rodando 24/7 · vertical: base · status: completed · issue: #19 (fluxo em docs/deploy.md)
- [[empresas-notas-dados-e-migracao]] — feat(db): add company ratings, company profile fields and data migration · vertical: vagas · status: completed · issue: #85
- [[empresas-encaixe-por-nota-da-empresa]] — feat(companies): resolve job fit from company ratings with per-job exceptions · vertical: vagas · status: completed · issue: #86
- [[empresas-preservar-dados-e-promissoras]] — feat(companies): keep company data and promising jobs when a job is refused · vertical: vagas · status: completed · issue: #87
- [[empresas-mcp-ler-e-avaliar]] — feat(mcp): let the agent read and rate companies · vertical: integracoes · status: completed · issue: #88
- [[empresas-api-lista-detalhe-e-reavaliar]] — feat(api): expose company list, detail, ratings, target and review endpoints · vertical: base · status: completed · issue: #89
- [[ui-empresas-lista-e-navegacao]] — feat(web): add the Empresas section with list, filter and navigation · vertical: base · status: completed · issue: #90
- [[ui-empresa-pagina-e-historico]] — feat(web): add the company page with ratings, history and target toggle · vertical: base · status: completed · issue: #91
- [[ui-vaga-notas-da-empresa-e-excecao]] — feat(web): show company ratings, history and exceptions on the job screen · vertical: base · status: completed · issue: #92
- [[ui-reavaliar-vagas-promissoras]] — feat(web): add the Reavaliar screen for refused promising jobs · vertical: base · status: completed · issue: #93
- [[empresas-mesclar-duplicadas]] — feat(companies): merge duplicate companies · vertical: vagas · status: completed · issue: #94
- [[docs-empresas-regras-e-modelo]] — docs(companies): update business rules, domain model and tests for company ratings · vertical: vagas · status: completed · issue: #95
- [[notas-na-empresa]] — Rastreabilidade de testes das regras BR-033, BR-036 a BR-038 · vertical: vagas · status: completed
- [[vaga-candidatada-so-no-envio]] — Preparar um currículo não decide a situação da vaga · vertical: vagas · status: completed · issue: #136
- [[watchlist-dados-e-fontes]] — feat(db): add watched companies and job sources · vertical: vagas · status: completed · issue: #97
- [[watchlist-api-e-fontes]] — feat(api): manage the watchlist and its sources · vertical: base · status: completed · issue: #98
- [[ui-watchlist-e-formulario-de-fonte]] — feat(web): add the Watchlist view and source form · vertical: base · status: completed · issue: #99
- [[watchlist-mcp-leitura-e-registro]] — feat(mcp): give the agent the watchlist and record each check · vertical: integracoes · status: completed · issue: #100
- [[watchlist-mcp-protocolo-de-busca]] — feat(mcp): change the search protocol to start at the watchlist · vertical: integracoes · status: completed · issue: #101
- [[watchlist-mcp-a-pedido-do-usuario]] — feat(mcp): let the agent watch companies and activate job sources on request · vertical: integracoes · status: completed · issue: #137
- [[watchlist-mover-listas-temporarias]] — chore(watchlist): move the temporary watchlists out of the search criteria · vertical: vagas · status: planned · issue: #102
- [[coletor-spike-apis-e-memoria]] — test(collector): spike on platform APIs, coverage and memory · vertical: integracoes · status: completed · issue: #104
- [[coletor-cliente-http-e-adaptadores]] — feat(collector): add a safe HTTP client and platform adapters · vertical: integracoes · status: completed · issue: #105
- [[coletor-extracao-de-fatos-e-filtro]] — feat(collector): extract job facts and filter deterministically · vertical: integracoes · status: completed · issue: #106
- [[coletor-armazenamento-e-agendamento]] — feat(collector): store collected jobs and run on a schedule · vertical: vagas · status: completed · issue: #107
- [[coletor-mcp-entrega-para-avaliacao]] — feat(mcp): hand collected jobs to the agent for evaluation · vertical: integracoes · status: completed · issue: #108
- [[ui-coletadas-e-ficha-de-fatos]] — feat(web): add the Coletadas view and the fact sheet · vertical: base · status: completed · issue: #109
- [[ui-cobertura-e-saude-das-fontes]] — feat(web): add the coverage screen with source health and origin targets · vertical: base · status: completed · issue: #110
- [[docs-coletor-regras-e-limites]] — docs(collector): record rules, limits and tests of the collector · vertical: integracoes · status: completed · issue: #111
- [[ui-adicionar-empresa]] — feat(companies): register a company without a job · vertical: base · status: completed · issue: #180
- [[ui-observar-da-vaga-e-da-candidatura]] — Observar a empresa na página da vaga e da candidatura · vertical: vagas · status: completed · issue: #181
- [[spike-credenciais-de-terceiros]] — docs(security): spike on third-party credentials for agents · vertical: integracoes · status: cancelled · issue: #113
- [[agente-nao-aprova-vaga-no-store]] — Recusar no store a aprovação de vaga pelo agente · vertical: vagas · status: completed · issue: #144
- [[vagas-prioritarias-antes-do-corte]] — Não perder vagas prioritárias no corte de 100 · vertical: vagas · status: completed · issue: #143
- [[alertas-do-servidor]] — Avisar por SNS sobre login, backup, memória e swap · vertical: integracoes · status: completed · issues: #24, #19
- [[ui-ativar-fontes]] — Ativar e desativar fontes de vagas na tela · vertical: base · status: completed · issue: #138
- [[ui-reavaliar-toque-e-volta]] — Um toque por vaga em Reavaliar e volta sempre visível no celular · vertical: base · status: completed · issues: #148, #149
- [[ui-falha-de-carregamento]] — Falha de carregamento visível, com Tentar de novo · vertical: base · status: completed · issue: #150
- [[ui-foco-ao-abrir-e-voltar]] — Foco ao abrir, voltar e fechar diálogos · vertical: base · status: completed · issue: #152
- [[ui-empresas-lista-e-ficha]] — Lista e ficha de Empresas · vertical: base · status: completed · issue: #155
- [[empresas-remover-alvo]] — Remover a marca de empresa-alvo · vertical: vagas · status: completed · issue: #174
- [[ui-buscar-vagas-da-empresa]] — Um controle só para buscar vagas de uma empresa · vertical: vagas · status: completed · issue: #175
- [[ui-textos-da-fila]] — Textos da fila e do histórico em Decidir · vertical: base · status: completed · issue: #141
- [[docs-hub-atual]] — Documentação, diagramas e capturas do hub atual · vertical: base · status: completed · issue: #145
- [[ui-candidaturas-entrevista-e-etiquetas]] — Entrevista na lista de Candidaturas e etiquetas da revisão · vertical: base · status: completed · issue: #153
- [[aprovadas-sem-curriculo]] — Listar as vagas aprovadas que não têm currículo · vertical: vagas · status: completed · issue: #193
- [[andamento-do-curriculo]] — Mostrar o andamento do currículo e por que um não terminou · vertical: vagas · status: completed · issue: #194
- [[aceitar-tudo-o-que-falta]] — Aceitar de uma vez tudo o que falta em uma vaga · vertical: vagas · status: completed · issue: #195
- [[curriculo-aponta-o-perfil]] — Ligar cada afirmação do currículo ao item do Perfil · vertical: vagas · status: completed · issue: #196
- [[ui-candidaturas-falta-enviar]] — Candidaturas mostra o que falta enviar e o que espera currículo · vertical: vagas · status: completed · issue: #197
- [[ui-curriculo-no-celular]] — Conferir e enviar um currículo pelo celular · vertical: vagas · status: completed · issue: #198
- [[mcp-curriculos-das-aprovadas]] — Instruções para fazer todos os currículos aprovados em um pedido · vertical: integracoes · status: completed · issue: #199
- [[criterios-do-que-quero-ver]] — Guardar o que o usuário quer ver · vertical: vagas · status: completed · issue: #201
- [[coletor-corta-so-o-que-o-anuncio-diz]] — Cortar só o que o anúncio diz e o usuário não quer · vertical: integracoes · status: completed · issue: #202
- [[coletor-registro-de-cada-busca]] — Guardar o registro de cada busca · vertical: integracoes · status: completed · issue: #203
- [[coletor-reaplica-criterios]] — Aplicar a mudança das escolhas nas vagas já lidas · vertical: integracoes · status: completed · issue: #204
- [[coletor-leitura-diaria-sem-prioridade]] — Ler toda página uma vez por dia e tirar a prioridade · vertical: integracoes · status: completed · issue: #205
- [[coletor-leitura-parcial-aparece]] — Nunca mostrar uma leitura parcial como completa · vertical: integracoes · status: completed · issue: #206
- [[coletor-resumo-e-ordem-das-novas]] — Resumo curto e ordem explicada para as vagas novas · vertical: integracoes · status: completed · issue: #207
- [[coletor-leitor-de-pagina-com-teste]] — Ler qualquer página com dados padrão de vaga, testando antes · vertical: integracoes · status: completed · issue: #208
- [[coletor-mesma-vaga-uma-vez]] — Contar a mesma vaga uma vez só · vertical: integracoes · status: completed · issue: #210
- [[ui-nomes-e-enderecos]] — Uma palavra para cada coisa, com abas e endereços novos · vertical: base · status: completed · issue: #211
- [[ui-decidir-opiniao-primeiro]] — Decidir com a opinião primeiro e grupos simples · vertical: vagas · status: completed · issue: #212
- [[ui-decidir-abaixo-do-minimo]] — Decidir as vagas de empresas abaixo do mínimo dentro de Decidir · vertical: vagas · status: completed · issue: #213
- [[ui-empresa-minha-nota-no-topo]] — Página da empresa com a minha nota no topo e um formato só para links · vertical: vagas · status: completed · issue: #214
- [[ui-adicionar-pagina-passo-a-passo]] — Adicionar uma página de vagas passo a passo · vertical: vagas · status: completed · issue: #215
- [[ui-acompanhadas-e-todas]] — Acompanhadas, Todas e adicionar empresa · vertical: vagas · status: completed · issue: #216
- [[ui-criterios-com-efeito]] — Escolher o que quero ver, com o efeito antes de salvar · vertical: vagas · status: completed · issue: #217
- [[vagas-novas-interesse-e-nao-serve]] — Interesse, e vagas que o Claude acha que não servem · vertical: vagas · status: completed · issue: #218
- [[ui-novas]] — Novas: o que chegou e ainda não tem nota · vertical: vagas · status: completed · issue: #219
- [[mcp-busca-vagas-para-mim]] — "Busca vagas para mim" em poucas chamadas curtas · vertical: integracoes · status: completed · issue: #220
- [[ui-buscas]] — Buscas mostra o que foi lido e por que o resto saiu · vertical: vagas · status: completed · issue: #221
- [[ui-cortadas]] — Ver as vagas cortadas e trazer uma de volta · vertical: vagas · status: completed · issue: #222
- [[ui-conferir-cortes]] — Conferir 10 vagas cortadas por semana · vertical: vagas · status: completed · issue: #223
- [[empresas-sugeridas-pelo-claude]] — Empresas sugeridas pelo Claude e escolhidas pelo usuário · vertical: vagas · status: completed · issue: #224
- [[ui-sugeridas]] — Escolher entre as empresas que o Claude sugeriu · vertical: vagas · status: completed · issue: #225
- [[ui-mais-e-limpeza]] — Terminar Mais e remover as telas substituídas · vertical: base · status: completed · issue: #226
- [[ui-estados-verdadeiros]] — Dizer a verdade quando está vazio, carregando, com erro ou pronto · vertical: base · status: completed · issue: #227
- [[mcp-varrida-nas-empresas]] — "Dá uma varrida nas empresas" e adicionar uma empresa citada · vertical: integracoes · status: completed · issue: #228
- [[coletor-busca-a-pedido]] — Buscar vagas agora, pelo hub ou pelo Claude · vertical: integracoes · status: completed · issue: #238
- [[coletor-horario-da-busca]] — Escolher a que horas o hub busca · vertical: integracoes · status: completed · issue: #239
- [[ui-buscar-agora]] — Buscar agora e mudar o horário, em Buscas · vertical: vagas · status: in_progress · issue: #240

## Fontes
> A pasta `raw/` guarda os pedidos originais e não faz parte do repositório público.

- raw/2026-12-25-escolha-do-design-balcao.md — escolha da opção A entre cinco desenhos de interface.
- raw/2026-12-12-grill-professional-hub.md — respostas do usuário no grill (parte superada em 2026-12-21).
- raw/2026-12-12-pedido-inicial.md — pedido inicial do usuário (ditado).
- raw/2026-12-21-sqlite-e-seguranca-multiusuario.md — SQLite no início e RLS adiado.
- raw/2026-12-21-go-e-frontend-leve.md — linguagem mais leve e front-end enxuto.
- raw/2026-12-21-compilacao-no-navegador-e-free-tier.md — compilação no navegador e dúvida sobre o nível gratuito.
- raw/2026-12-21-ec2-e-decisoes-tecnicas.md — EC2, descarte da stack ADK e decisões técnicas.
- raw/2026-12-21-cv-sob-demanda-e-campos-vazios.md — CV compilado sob demanda e proteção contra campos vazios.
- raw/2026-12-21-login-mcp-e-template-de-cv.md — login do MCP por token e template de CV servido pelo hub.
- raw/2026-12-21-respostas-dominio-e-seguranca.md — respostas sobre domínio, formato do CV e segurança.
- raw/2026-12-21-pivot-claude-como-cerebro.md — mudança de rumo: Claude como agente, hub como plataforma MCP 24/7.

## Lacunas
- Memória medida em dev: 18 MiB RSS em repouso e pico de 33 MiB sob carga (2026-12-25). Falta medir na t4g.micro.
- Backup do SQLite a cada 6 horas, guardado por 30 dias; restauração testada em 2026-12-30, menos a de anexos em arquivo; avaliar backup contínuo (Litestream, não verificado) só se for leve. Confirmar pgloader para a migração futura.
- SDK de MCP em Go ainda instável: fixar a versão e validar o comportamento com Claude, Codex e Gemini.
- Perguntas abertas de domínio: ver [[modelo-de-dominio]].
