# Professional Hub

Plataforma para acompanhar vagas e candidaturas. Roda 24/7 e expõe um servidor MCP: o Claude, em qualquer lugar (desktop, celular, remoto, terminal), busca vagas, confere o critério guardado no hub e envia vagas e candidaturas (com o CV em Typst e PDF). No hub eu reviso, aprovo ou descarto vagas e acompanho o estado de cada candidatura.

O código é público; os dados pessoais nunca entram no repositório.

## Status
Em implementação: scaffold, modelo de vagas e servidor MCP prontos (UI de revisão e acompanhamento ainda não). Para rodar: `cp .env.example .env`, preencher `HUB_MOCK_USER`, `HUB_MOCK_PASSWORD` (12+ caracteres) e `HUB_MOCK_TOTP_SECRET` (gere com `bin/hub mfa-secret` e cadastre no app autenticador), depois `make run`; o token de um cliente MCP sai de `bin/hub token -name claude` ou da tela "Acesso do MCP" (precisa de Go e Node). O contexto do projeto (decisões, conceitos, regras) está na base de conhecimento RWS:

- [`wiki/overview.md`](wiki/overview.md): visão geral
- [`wiki/index.md`](wiki/index.md): índice
- [`schema/schema.md`](schema/schema.md): regras do projeto

O backlog está nas issues e no GitHub Project deste repositório.

## Onde ler primeiro
- Negócio (sem jargão técnico): `wiki/business/catalog.md`.
- Visão geral e decisões técnicas: `wiki/overview.md` e `wiki/index.md`.
- Regras do projeto: `schema/schema.md` e `schema/business-rules.md`.
