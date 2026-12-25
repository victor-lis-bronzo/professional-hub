# Professional Hub

Plataforma para acompanhar vagas e candidaturas. Roda 24/7 e expõe um servidor MCP: o Claude, em qualquer lugar (desktop, celular, remoto, terminal), busca vagas, confere o critério guardado no hub e envia vagas e candidaturas (com o CV em Typst e PDF). No hub eu reviso, aprovo ou descarto vagas e acompanho o estado de cada candidatura.

O código é público; os dados pessoais nunca entram no repositório.

## Status
Funciona localmente: servidor MCP, interface web (fila de decisões, candidaturas, critérios, lixeira, acesso do MCP), anexos, auditoria e contenção. A interface entra pelo Amazon Cognito (senha ou passkey, com MFA obrigatório). No ar no EC2 desde 2026-12-25; uma tag `vX.Y.Z` publica a versão ([como funciona](docs/deploy.md)).

Para rodar na sua máquina (precisa de Go e Node):
1. `scripts/preparar-local.sh` gera o `.env`. Preencha as variáveis `HUB_COGNITO_*` (ver `.env.example`); o app client precisa aceitar `http://localhost:8080/auth/callback`.
2. `make run` e abra `http://localhost:8080`.
3. Com o hub no ar, crie o token de um cliente MCP na tela "Mais > Acesso do MCP" ou com `bin/hub token -name claude -scopes vagas:ler,vagas:escrever,candidaturas:ler,candidaturas:escrever`. Registre `http://127.0.0.1:8080/mcp` no cliente com o cabeçalho `Authorization: Bearer <token>`.
4. Para conferir o MCP num cliente de verdade, sem tocar nos seus dados: `scripts/testar-mcp.sh claude` ou `scripts/testar-mcp.sh agy`.

O contexto do projeto (decisões, conceitos, regras) está na base de conhecimento RWS:

- [`wiki/overview.md`](wiki/overview.md): visão geral
- [`wiki/index.md`](wiki/index.md): índice
- [`schema/schema.md`](schema/schema.md): regras do projeto

O desenho da interface (paleta, tipografia, componentes e navegação) está em [`docs/design.md`](docs/design.md).

O backlog está nas issues e no GitHub Project deste repositório.

## Onde ler primeiro
- Negócio (sem jargão técnico): `wiki/business/catalog.md`.
- Visão geral e decisões técnicas: `wiki/overview.md` e `wiki/index.md`.
- Regras do projeto: `schema/schema.md` e `schema/business-rules.md`.
