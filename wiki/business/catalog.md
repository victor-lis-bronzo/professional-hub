---
title: "Catálogo de negócio — Professional Hub"
type: business-catalog
status: active
tags: [business]
sources: [raw/2026-12-21-pivot-claude-como-cerebro.md, raw/2026-12-21-respostas-dominio-e-seguranca.md, raw/2026-12-21-cv-sob-demanda-e-campos-vazios.md]
related: ["[[glossary]]"]
created: 2026-12-21
updated: 2027-01-02
---

# Catálogo de negócio — Professional Hub

> Porta de entrada para quem não é técnico. Tudo aqui está em linguagem de negócio (ver `schema/business-rules.md`) e usa os termos do [[glossary]].

## Objetivo do negócio
Acompanhar as vagas e candidaturas do usuário sem perder o histórico, receber só vagas que valem a pena (já com pesquisa sobre a empresa) e ter um currículo bem lido pelas triagens automáticas. O trabalho de busca e montagem fica com agentes de IA, de onde o usuário estiver; as decisões ficam com o usuário.

## Escopo
### Dentro do escopo
- Vagas, empresas e candidaturas, com situação e histórico.
- Critério de busca editável pelo usuário e, a pedido dele, pelo agente.
- Pesquisa sobre a empresa guardada com a vaga.
- Currículo montado por qualquer agente a partir de um modelo único.
- Perfil profissional do usuário, editável por ele e pelo agente.
- Vagas dos alertas que o usuário recebe por e-mail (previsto, ainda não existe).

### Fora do escopo
- Posts e comunicação em redes sociais.
- Leitura de e-mails para atualizar situações. (As **vagas** que chegam por e-mail entram no escopo: [[req-013-receber-as-vagas-dos-alertas-por-email]].)
- Uso por mais de uma pessoa (por ora).

## Atores
- [[usuario]] — a pessoa que procura emprego e decide.
- [[agente-de-ia]] — assistente que busca e monta.
- [[empresa-contratante]] — quem oferece a vaga e responde.

## Processos
- [[curadoria-de-vagas]] — pedido de busca → vagas "para revisar" revisadas.
- [[candidatura-direta]] — vaga escolhida → candidatura pendente.
- [[acompanhamento-de-candidaturas]] — envio → resposta da empresa.
- [[montagem-do-curriculo]] — fatos do dossiê → currículo pronto.

## Políticas
- Nenhuma política formal ainda.

## Regras de negócio
| ID | Regra em uma frase | Tipo | Situação |
|---|---|---|---|
| BR-001 | [[br-001-candidatura-sempre-tem-vaga]] — Uma candidatura deve estar sempre ligada a uma vaga. | constraint | active |
| BR-002 | [[br-002-vaga-sempre-tem-empresa]] — Uma vaga deve estar sempre ligada a uma empresa. | constraint | active |
| BR-003 | [[br-003-vaga-aceita-varias-candidaturas]] — Uma vaga pode ter mais de uma candidatura quando a empresa permitir nova candidatura. | enablement | active |
| BR-004 | [[br-004-candidatura-cria-vaga-desconhecida]] — Ao registrar uma candidatura a uma vaga que o hub não conhece, o hub deve registrar também a vaga e, se faltar, a empresa, a partir do endereço da vaga. | derivation | active |
| BR-005 | [[br-005-empresa-igual-por-nome-site-links]] — Duas empresas devem ser tratadas como a mesma quando o nome é parecido, o site é o mesmo ou os endereços de divulgação coincidem. | inference | active |
| BR-006 | [[br-006-repeticao-so-avisa]] — O hub não pode impedir o registro de vaga, empresa ou candidatura que pareça repetida; deve apenas avisar. | constraint | active |
| BR-007 | [[br-007-agente-so-envia-vagas-que-cumprem-criterio]] — O agente deve enviar ao hub apenas vagas que cumprem o critério de busca ativo. | constraint | active |
| BR-008 | [[br-008-um-criterio-ativo-por-vez]] — Deve existir um único critério de busca ativo por vez. | constraint | deprecated (substituída pela BR-022) |
| BR-009 | [[br-009-agente-confere-se-vaga-ja-existe]] — O agente deve conferir se a vaga já existe no hub antes de enviá-la. | constraint | active |
| BR-010 | [[br-010-agente-marca-candidatura-enviada]] — O agente pode marcar uma candidatura como enviada quando o usuário disser que a enviou. | enablement | active |
| BR-011 | [[br-011-descarte-sugerido-exige-motivo-e-confirmacao]] — O agente que sugere o descarte de uma vaga deve informar o motivo, e o descarte só vale depois da confirmação do usuário. | constraint | active |
| BR-012 | [[br-012-vaga-nova-comeca-para-revisar]] — Toda vaga enviada pelo agente deve começar na situação "para revisar". | constraint | active |
| BR-013 | [[br-013-candidatura-nova-comeca-pendente]] — Toda candidatura registrada com o currículo pronto deve começar na situação "pendente". | constraint | active |
| BR-014 | [[br-014-curriculo-exige-informacoes-minimas]] — Um currículo só pode ser registrado com nome, e-mail e ao menos uma experiência ou formação. | constraint | active |
| BR-015 | [[br-015-agente-nao-inventa-informacao]] — O agente não pode inventar nem completar com texto de enchimento uma informação que falte no currículo; deve perguntar ao usuário. | constraint | active |
| BR-016 | [[br-016-curriculo-sem-titulo-vazio]] — O currículo não pode mostrar título, rótulo ou marcador de uma informação sem conteúdo. | constraint | active |
| BR-017 | [[br-017-curriculo-so-com-fatos-do-dossie]] — O currículo deve conter apenas fatos do dossiê e respeitar as regras de publicação do dossiê. | constraint | active |
| BR-018 | [[br-018-curriculo-legivel-por-triagem-automatica]] — O currículo deve ser organizado de forma que a triagem automática o leia por inteiro e na ordem certa. | constraint | active |
| BR-019 | [[br-019-curriculo-enviado-nao-muda]] — O currículo de uma candidatura já enviada não pode mudar de aparência nem de conteúdo. | constraint | deprecated (substituída pela BR-032) |
| BR-020 | [[br-020-agente-nao-apaga-nem-exporta-tudo]] — O agente não pode apagar em definitivo nem exportar todos os dados do usuário; essas ações são do usuário, com confirmação reforçada. | constraint | active |
| BR-021 | [[br-021-so-o-usuario-acessa-seus-dados]] — Os dados do usuário só podem ser vistos por ele e pelos agentes que ele autorizou. | constraint | active |
| BR-022 | [[br-022-criterios-em-uso-ligados-ou-ocultos]] — O usuário deve poder ligar ou ocultar cada critério de busca, e o agente deve considerar todos os ligados juntos. | constraint | active |
| BR-023 | [[br-023-idioma-do-curriculo-segue-a-vaga]] — O currículo deve ser escrito em inglês quando o anúncio está em inglês ou pede inglês, e em português nos outros casos. | constraint | active |
| BR-024 | [[br-024-curriculo-destaca-o-que-a-vaga-pede]] — O currículo deve destacar o que a vaga pede e o dossiê comprova. | constraint | active |
| BR-025 | [[br-025-agente-acessa-o-perfil-inteiro]] — O agente autorizado pode ler, editar, importar e exportar o perfil inteiro sem pedir liberação. | enablement | active |
| BR-026 | [[br-026-agente-pergunta-antes-de-mudar-o-perfil]] — O agente deve perguntar ao usuário antes de mudar no perfil o que o usuário escreveu, de tornar um item mais visível ou de guardar um número sem origem. | constraint | active |
| BR-027 | [[br-027-perfil-nao-guarda-conteudo-sigiloso]] — O perfil não pode guardar contratos, notas fiscais nem nomes sob sigilo. | constraint | active |
| BR-028 | [[br-028-usuario-define-categorias-do-perfil]] — Só o usuário pode criar, renomear ou esconder uma categoria do perfil. | constraint | active |
| BR-029 | [[br-029-uma-candidatura-so-e-enviada-com-revisao-aprovada]] — Uma candidatura só deve ser marcada como enviada quando a revisão de triagem automática do currículo atual estiver aprovada. | constraint | active |
| BR-030 | [[br-030-so-o-usuario-aceita-lacuna]] — Só o usuário pode aceitar uma lacuna apontada na revisão do currículo. | constraint | active |
| BR-031 | [[br-031-curriculo-alterado-perde-a-revisao]] — Uma revisão de currículo deve valer só para a versão revisada. | constraint | active |
| BR-032 | [[br-032-conteudo-do-curriculo-enviado-nao-muda]] — O conteúdo do currículo de uma candidatura já enviada não pode mudar. | constraint | active |
| BR-033 | [[br-033-nota-minima-em-cada-ponto]] — Uma vaga abaixo da nota mínima não entra na fila de revisão. | constraint | active |
| BR-034 | [[br-034-tamanho-so-ordena]] — O tamanho da empresa deve apenas ordenar as vagas que passaram. | constraint | active |
| BR-035 | [[br-035-agente-muda-criterio-so-a-pedido]] — O agente só pode mudar um critério de busca quando o usuário pede na conversa. | constraint | active |
| BR-036 | [[br-036-nota-da-empresa-e-excecao-da-vaga]] — A nota da empresa deve valer para todas as vagas dela, exceto quando uma vaga tem nota própria para aquele time. | derivation | active |
| BR-037 | [[br-037-critica-de-outro-setor-nao-barra]] — Uma crítica de outro setor não pode barrar uma vaga. | constraint | active |
| BR-038 | [[br-038-so-o-usuario-libera-vaga-barrada]] — Só o usuário pode liberar uma vaga barrada pela nota da empresa. | constraint | active |
| BR-039 | [[br-039-so-o-usuario-decide-a-vaga]] — Só o usuário pode aprovar ou descartar uma vaga. | constraint | active |
| BR-040 | [[br-040-vaga-so-vira-candidatada-no-envio]] — Uma vaga só deve passar a "candidatada" quando uma candidatura a ela é marcada como enviada. | derivation | active |
| BR-041 | [[br-041-coletor-nao-inventa-fato]] — O coletor não pode completar uma informação que o anúncio não traz. | constraint | active |
| BR-042 | [[br-042-vaga-filtrada-pode-ser-recuperada]] — Uma vaga filtrada pelo coletor deve continuar disponível para o usuário recuperar. | enablement | active |
| BR-043 | [[br-043-falha-de-leitura-fica-visivel]] — Uma falha na leitura de uma fonte de vagas deve ficar visível para o usuário. | constraint | active |
| BR-044 | [[br-044-aceite-vale-para-o-que-o-usuario-viu]] — O aceite do que falta em um currículo só pode valer para os itens que o usuário viu. | constraint | active |
| BR-045 | [[br-045-afirmacao-do-curriculo-aponta-a-origem]] — Toda experiência, habilidade ou resultado escrito no currículo deve apontar o item do perfil que o comprova. | constraint | active |
| BR-046 | [[br-046-curriculo-que-nao-terminou-aparece-com-motivo]] — Um currículo pedido que não ficou pronto deve aparecer para o usuário com o motivo. | constraint | active |
| BR-047 | [[br-047-anuncio-com-opcao-desmarcada-e-cortado]] — Uma vaga lida pelo hub deve ser cortada quando o anúncio diz uma área, um nível, um contrato ou um lugar que o usuário não marcou. | derivation | active |
| BR-048 | [[br-048-titulo-em-duvida-fica-visivel]] — Uma vaga cujo título não diz a área não pode ser cortada pela área. | constraint | active |
| BR-049 | [[br-049-toda-busca-mostra-o-que-leu-e-o-que-saiu]] — Toda busca deve mostrar quantas vagas foram lidas, quantas ficaram e por que as outras saíram. | constraint | active |
| BR-050 | [[br-050-mudanca-de-criterio-nao-desfaz-decisao]] — Uma mudança no que o usuário quer ver não pode mexer em vaga que ele já marcou ou decidiu. | constraint | active |
| BR-051 | [[br-051-leitura-incompleta-nao-parece-completa]] — Uma leitura que não chegou ao fim da lista de vagas não pode aparecer como completa. | constraint | active |
| BR-052 | [[br-052-mesma-vaga-aparece-uma-vez]] — A mesma vaga não pode aparecer duas vezes entre as novas. | constraint | active |
| BR-053 | [[br-053-agente-nao-encerra-vaga-nova]] — O agente não pode encerrar uma vaga nova que avaliou e achou ruim. | constraint | active |
| BR-054 | [[br-054-so-o-usuario-escolhe-empresa-sugerida]] — Só o usuário pode passar a acompanhar uma empresa que o agente sugeriu. | constraint | active |
| BR-055 | [[br-055-empresa-recusada-nao-volta]] — Uma empresa sugerida que o usuário recusou não pode ser sugerida de novo. | constraint | active |
| BR-056 | [[br-056-falha-na-triagem-de-titulo-nao-corta]] — Uma falha na leitura dos títulos por inteligência artificial não pode cortar uma vaga. | constraint | draft |
| BR-057 | [[br-057-usuario-pode-buscar-a-qualquer-momento]] — O usuário pode pedir ao hub uma busca em todas as páginas de vagas a qualquer momento. | enablement | active |
| BR-058 | [[br-058-usuario-escolhe-o-horario-da-busca]] — O usuário pode escolher um ou dois horários por dia para o hub buscar vagas. | enablement | active |
| BR-059 | [[br-059-alerta-so-vale-depois-de-conferido]] — Um alerta por e-mail só passa a valer depois que o usuário confere as vagas que o agente leu. | constraint | draft |
| BR-060 | [[br-060-email-so-sai-da-entrada-depois-de-recebido]] — Um e-mail de alerta só pode sair da caixa de entrada depois que o hub confirmar que recebeu as vagas dele. | constraint | draft |
| BR-061 | [[br-061-email-sem-vaga-nao-e-mexido]] — Um e-mail em que nenhuma vaga foi lida não pode ser mexido. | constraint | draft |
| BR-062 | [[br-062-alerta-que-falha-nao-para-os-outros]] — A falha de um alerta por e-mail não pode parar os outros e deve ser mostrada ao usuário. | constraint | draft |
| BR-063 | [[br-063-vaga-de-email-passa-pelos-mesmos-cortes]] — Uma vaga que chega por e-mail deve passar pelos mesmos cortes, pela mesma checagem de repetição e pela mesma decisão do usuário que as outras vagas. | constraint | draft |

## Requisitos
| ID | Necessidade | Prioridade | Regras | Situação |
|---|---|---|---|---|
| REQ-001 | [[req-001-revisar-vagas-encontradas]] — Revisar com facilidade as vagas que o agente encontrou | must | BR-007, BR-009, BR-011, BR-012, BR-006, BR-033, BR-034, BR-039, BR-041, BR-042, BR-043 | active |
| REQ-002 | [[req-002-acompanhar-candidaturas]] — Acompanhar cada candidatura do envio até o resultado | must | BR-001, BR-003, BR-010, BR-013, BR-040 | active |
| REQ-003 | [[req-003-manter-criterio-de-busca]] — Definir e mudar o critério de busca quando quiser | must | BR-007, BR-022, BR-035 | active |
| REQ-004 | [[req-004-consultar-pesquisa-da-empresa]] — Guardar a pesquisa sobre cada empresa junto das vagas | should | BR-002, BR-005 | active |
| REQ-005 | [[req-005-registrar-candidatura-de-vaga-externa]] — Registrar uma candidatura a uma vaga que achei fora do hub | must | BR-001, BR-004, BR-005, BR-006 | active |
| REQ-006 | [[req-006-gerar-curriculo-adequado-a-triagem]] — Ter um currículo bem lido pela triagem automática, montado por qualquer agente | must | BR-014, BR-015, BR-016, BR-017, BR-018, BR-023, BR-024, BR-032 | active |
| REQ-007 | [[req-007-proteger-meus-dados-e-limitar-o-agente]] — Manter meus dados seguros e limitar o que um agente pode fazer | must | BR-020, BR-021, BR-035 | active |
| REQ-008 | [[req-008-manter-meu-perfil-no-hub]] — Manter meu perfil profissional no hub e poder levá-lo embora | must | BR-017, BR-025, BR-026, BR-027, BR-028 | active |
| REQ-009 | [[req-009-so-enviar-curriculo-revisado]] — Só enviar um currículo que passou por uma revisão de triagem automática | must | BR-029, BR-030, BR-031 | active |
| REQ-010 | [[req-010-ter-os-curriculos-das-aprovadas-de-uma-vez]] — Ter de uma vez os currículos de todas as vagas que aprovei | must | BR-017, BR-029, BR-030, BR-044, BR-045, BR-046 | active |
| REQ-011 | [[req-011-receber-as-melhores-vagas-novas]] — Receber as melhores vagas novas já com nota e opinião | must | BR-039, BR-047, BR-048, BR-052, BR-053 | active |
| REQ-012 | [[req-012-descobrir-e-acompanhar-empresas]] — Descobrir empresas boas e acompanhar as vagas delas | must | BR-043, BR-051, BR-054, BR-055 | active |
| REQ-013 | [[req-013-receber-as-vagas-dos-alertas-por-email]] — Receber no hub as vagas dos alertas por e-mail | must | BR-059, BR-060, BR-061, BR-062, BR-063 | draft |

## Perguntas em aberto
- [ ] Reenviar o mesmo currículo cria uma nova versão ou mantém a anterior? — dono: usuário
- [ ] Quão parecido deve ser o nome de duas empresas para o hub considerá-las a mesma? — dono: usuário
