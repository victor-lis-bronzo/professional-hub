![Professional Hub: fila de vagas para decidir no computador e candidaturas no celular](docs/banner.png)

# Professional Hub

Um lugar só para acompanhar vagas e candidaturas. O agente de IA (Claude ou outro cliente MCP) procura vagas pelos critérios que eu defino e envia para o hub. Eu aprovo ou descarto, e acompanho cada candidatura até a resposta da empresa.

Está no ar desde dezembro de 2026, em uma única EC2 `t4g.micro`, e é a ferramenta que uso na minha busca. As telas abaixo usam dados inventados.

## Por que este projeto existe

**É um projeto de estudo de AWS.** Eu queria aprender colocando algo real no ar: rede, permissões, login, deploy, backup e controle de custo. Os recursos na AWS foram criados por mim, à mão, pelo console.

**O código foi escrito majoritariamente por IA.** Eu defini o produto, as regras e as restrições, tomei as decisões de arquitetura e revisei o resultado.

**A restrição principal era o tamanho da máquina.** Escolhi trabalhar com uma das menores instâncias da AWS (2 vCPUs ARM e 1 GiB de memória), e quase toda decisão técnica saiu daí.

## Telas

| Decidir vagas | Acompanhar candidaturas |
|---|---|
| ![Fila de vagas com notas de compatibilidade e de qualidade da empresa](docs/ui/02-decidir.png) | ![Candidatura com entrevista marcada e linha do tempo](docs/ui/05-candidaturas.png) |
| **Currículo em PDF, gerado no navegador** | **Descarte sugerido pelo agente, com motivo** |
| ![Currículo fictício compilado na tela](docs/ui/06-candidatura-pdf.png) | ![Vaga com sugestão de descarte à espera de confirmação](docs/ui/03-descarte-sugerido.png) |

| Fila no celular | Vaga no celular | Candidatura no celular |
|---|---|---|
| ![Fila no celular](docs/ui/12-celular-decidir.png) | ![Vaga no celular](docs/ui/13-celular-vaga.png) | ![Candidatura no celular](docs/ui/15-celular-candidatura.png) |

O desenho da interface está em [docs/design.md](docs/design.md).

## Como funciona

```mermaid
flowchart LR
    A[Agente de IA] -->|MCP, com token ou OAuth| C
    U[Navegador] -->|HTTPS| C
    subgraph EC2[EC2 t4g.micro]
        C[Caddy] --> H[hub: API, MCP e interface]
        H --> DB[(SQLite e anexos)]
    end
    U -.->|login com MFA| K[Amazon Cognito]
    H -.->|confere o login| K
    DB -->|backup diário| S[(S3)]
    G[GitHub Actions] -->|OIDC, S3 e SSM| EC2
```

O servidor MCP tem 22 ferramentas: ler os critérios e o perfil profissional, checar se uma vaga já existe, registrar e avaliar vagas, validar o currículo, registrar a candidatura e outras. O agente não apaga nada de vez: ele sugere o descarte de uma vaga com um motivo, e a decisão é minha.

## Feito para caber em 1 GiB

| Decisão | O que ela evita |
|---|---|
| Backend em Go, em um único binário com API, MCP e interface | Um runtime e vários processos no servidor |
| SQLite dentro do processo | Um servidor de banco separado, com sua memória e sua porta de rede |
| PDF do currículo compilado no navegador, com Typst em WebAssembly | Gastar CPU e memória do servidor a cada PDF |
| Interface estática em React, já comprimida no build | Node em produção e compressão a cada requisição |
| systemd, sem Docker | O daemon do Docker |
| Caddy na própria máquina | O custo de um load balancer |

### Medição

| Situação | Memória do processo (RSS) | Vazão | p99 |
|---|---|---|---|
| Parado, logo depois de iniciar | 18 MiB | | |
| Registrar vagas pelo MCP, 8 chamadas simultâneas | 29 MiB | 568 por segundo | 45 ms |
| Listar vagas pelo MCP com 500 no banco, 16 simultâneas | 29 MiB | 1.116 por segundo | 36 ms |

O pico foi de 33 MiB, e o hub respondeu 22 ms depois de iniciado, já com o banco criado.

Medido em 25/12/2026 no meu notebook (Intel Core Ultra 7 255H), com o processo limitado a 2 CPUs e o limite de requisições desligado. A memória dá uma boa ideia do uso na EC2; a vazão na `t4g.micro` será menor, porque a CPU é outra.

## AWS

| Serviço | Uso |
|---|---|
| EC2 e EBS | Instância Graviton (ARM) com disco criptografado, IMDSv2 obrigatório e créditos de CPU `standard`, que não geram cobrança extra |
| Cognito | Login com senha ou passkey e MFA obrigatório |
| IAM | Permissões mínimas para a instância e para o deploy |
| Systems Manager | Acesso administrativo sem SSH e deploy por um documento fixo |
| S3 | Pacotes de versão e backup diário |
| Budgets | Alertas de gasto e ação que bloqueia a criação de recursos caros |

- **Deploy:** uma tag `vX.Y.Z` testa, empacota e publica. A credencial é temporária (OIDC), e a versão anterior volta se a nova não responder. [Como funciona](docs/deploy.md)
- **Rede:** só as portas 80 e 443 abertas. [Detalhes](docs/seguranca/rede.md)
- **Custo:** orçamento, alertas e limites conhecidos. [Detalhes](docs/seguranca/aws.md)

## Segurança

- Um token por agente, com escopos e validade; no banco fica só o hash.
- Apagar de vez exige login recente. O que é apagado passa antes pela lixeira.
- Limite de requisições, registro de auditoria e um interruptor que derruba todos os acessos.
- Todo acesso aos dados passa por uma camada que filtra por dono, com testes de isolamento.
- Dados pessoais e segredos ficam fora do repositório.

## Rodar na sua máquina

Precisa de Go, Node e um user pool do Amazon Cognito para entrar na interface. Sem o Cognito, só o MCP funciona.

1. Gere o `.env` com `scripts/preparar-local.sh` e preencha as variáveis `HUB_COGNITO_*` ([.env.example](.env.example)). O app client precisa aceitar `http://localhost:8080/auth/callback`.
2. Rode `make run` e abra `http://localhost:8080`.
3. Crie um token em **Mais > Acesso do MCP** e registre `http://127.0.0.1:8080/mcp` no seu agente, com o cabeçalho `Authorization: Bearer <token>`. Aplicativos que pedem client ID e segredo, como o Gemini, usam a seção **Conexão por login (OAuth)** da mesma tela.

Os testes rodam com `make test`. Para ver um agente percorrer o fluxo inteiro com dados fictícios, use `scripts/testar-mcp.sh claude`.

## Documentação

As decisões ficam registradas no repositório, com o contexto e as alternativas descartadas:

- [Visão geral](wiki/overview.md) e [índice](wiki/index.md)
- [Regras de negócio](wiki/business/catalog.md), sem jargão técnico
- [Por que EC2](wiki/decisions/2026-12-21-hospedar-em-ec2.md), [por que SQLite](wiki/decisions/2026-12-21-sqlite-no-inicio.md), [por que Go e React](wiki/decisions/2026-12-21-go-e-spa-react.md) e [deploy por tag](wiki/decisions/2026-12-25-deploy-por-tag.md)
