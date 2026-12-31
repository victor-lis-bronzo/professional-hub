---
title: "feat(companies): register a company without a job"
type: task
status: completed
vertical: "base"
priority: high
github_issue: 180
implements: [BR-005, BR-006]
depends_on: ["[[ui-watchlist-e-formulario-de-fonte]]"]
related: ["[[2026-12-30-empresas-watchlist-coletor]]", "[[watchlist-mover-listas-temporarias]]", "[[watchlist-mcp-a-pedido-do-usuario]]"]
created: 2026-12-31
updated: 2026-12-31
---

# feat(companies): register a company without a job

## Contexto
Uma empresa só entrava no hub com uma vaga ou candidatura, então não dava para observar uma empresa nova, e "Pesquisa da empresa" era só leitura. A issue #180 (antes #102 na tela) pede que o usuário e o agente registrem uma empresa sem vaga, guardem as notas dela e escolham onde buscar as vagas.

## O que foi feito
- **API:** `POST /companies` (nome e site opcional) reaproveita `ensureCompany` e devolve `company`, `created` e `warnings`. `PUT /companies/{id}/notes` troca as anotações de pesquisa; os links usam `POST /companies/{id}/links` e `DELETE /attachments/{id}`.
- **MCP:** `registrar_empresa` (nome e site opcional), mesma função e mesma resposta. A descrição aponta `avaliar_empresa`, `registrar_pesquisa_empresa` e `sugerir_fonte`; `observar_empresa` e `ativar_fonte` continuam só a pedido do usuário.
- **Tela:** "Adicionar empresa" em Empresas abre a página da empresa; se já existia, abre a que existe e diz isso; os avisos aparecem. Na página, "Pesquisa da empresa" ganha "Adicionar link", remoção de link e "Editar anotações", com erro visível, botões desabilitados durante o envio e alvos de 44 px no celular. A tela não distingue quem escreveu as anotações.
- **Mesma empresa ([[br-005-empresa-igual-por-nome-site-links]]):** o site é comparado por `norm.CompanySite`, e não só pelo domínio: no sistema de recrutamento vale `dominio/empresa` (como `gupy.io/aurora`); no LinkedIn, `linkedin.com/company/<slug>` em minúsculas, sem query, barra final nem subdomínio de país; em outro site de vagas, o endereço normalizado; no resto, o domínio próprio. Os links de vaga continuam usando `PublishAddress`. A coluna `website_domain` deixa de ser lida: o valor vem do `website`, sem migração, então empresas gravadas com o domínio antigo são reconhecidas.
- **Falha na pesquisa:** o que o usuário digitou (link ou anotações) volta ao reabrir, por empresa, até dar certo. Depois de salvar, o foco volta ao botão que abriu o diálogo; depois de remover um link, vai ao título da pesquisa.

## Critérios de aceite
- [x] Pelo MCP, do banco vazio: registrar, avaliar, pesquisar, sugerir fonte sem leitor, observar e ativar; a fonte aparece em `consultar_watchlist`. `TestEmpresaSemVagaDoRegistroAWatchlist`, em `internal/mcpserver/registrar_empresa_test.go`.
- [x] Na tela, o usuário registra uma empresa sem vaga e a página abre com notas, pesquisa e fontes. `web/checks/empresas-adicionar.mjs`.
- [x] Empresa repetida não duplica e abre a que existe; nome parecido com outro site cria e avisa. `TestAdicionarEmpresaSemVaga`, `internal/store/companies_create_test.go`.
- [x] Nome vazio ou site inválido é recusado com mensagem clara e não cria nada. `TestAdicionarEmpresaSemVaga` (confere a contagem) e o teste do MCP.
- [x] O usuário adiciona e remove um link de pesquisa e edita as anotações na página da empresa. `TestPesquisaDaEmpresaSemVaga` e `web/checks/empresas-pesquisa.mjs`.
- [x] Empresa com zero vagas funciona na lista, na página e na watchlist. `web/checks/empresas-pesquisa.mjs`.
- [x] Empresas de outro dono nunca são casadas nem devolvidas: `TestAdicionarEmpresaSemVaga` (mesmo nome e site em outro dono cria outra, sem aviso).

## Fora do escopo
Quem aprova, descarta ou envia continua sendo só o usuário. O hub não busca avaliações sozinho (o agente faz isso), e o coletor não ganha leitores novos.
