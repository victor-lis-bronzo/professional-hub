![Professional Hub: fila de vagas para decidir no computador e candidaturas no celular](docs/banner.png)

# Professional Hub

[![ci](https://github.com/victor-lis-bronzo/professional-hub/actions/workflows/ci.yml/badge.svg)](https://github.com/victor-lis-bronzo/professional-hub/actions/workflows/ci.yml)
![Go](https://img.shields.io/badge/Go-1.27-00ADD8?logo=go&logoColor=white)
![React](https://img.shields.io/badge/React-19-61DAFB?logo=react&logoColor=black)
![SQLite](https://img.shields.io/badge/SQLite-003B57?logo=sqlite&logoColor=white)
![AWS](https://img.shields.io/badge/AWS-EC2%20t4g.micro-FF9900)
![MCP](https://img.shields.io/badge/MCP-47%20ferramentas-6b4f3a)

Um lugar só para acompanhar vagas e candidaturas. O agente de IA (Claude ou outro cliente MCP) procura vagas pelos critérios que eu defino e envia para o hub. Eu aprovo ou descarto, e acompanho cada candidatura até a resposta da empresa.

Está no ar desde dezembro de 2026, em uma única EC2 `t4g.micro`, e é a ferramenta que uso na minha busca. As telas abaixo usam dados inventados.

[Por que existe](#por-que-este-projeto-existe) · [O que faz](#o-que-faz) · [Telas](#telas) · [Arquitetura](#como-funciona) · [Ferramentas MCP](#ferramentas-mcp) · [1 GiB](#feito-para-caber-em-1-gib) · [AWS](#aws) · [Segurança](#segurança) · [Rodar](#rodar-na-sua-máquina) · [Documentação](#documentação)

## Por que este projeto existe

**É um projeto de estudo de AWS.** Eu queria aprender colocando algo real no ar: rede, permissões, login, deploy, backup e controle de custo. Os recursos na AWS foram criados por mim, à mão, pelo console.

**O código foi escrito majoritariamente por IA.** Eu defini o produto, as regras e as restrições, tomei as decisões de arquitetura e revisei o resultado.

**A restrição principal era o tamanho da máquina.** Escolhi trabalhar com uma das menores instâncias da AWS (2 vCPUs ARM e 1 GiB de memória), e quase toda decisão técnica saiu daí.

## O que faz

1. **Busca.** O agente lê os critérios ativos, checa se a vaga já está no hub, registra as novas e dá as notas, cada uma com justificativa: compatibilidade e três da empresa (horário, benefícios e reputação). Cada ponto da empresa tem uma nota mínima, sem média: um abaixo dela e a vaga não entra.
2. **Empresas.** Cada empresa tem uma ficha com as notas, a pesquisa, o histórico de vagas e candidaturas e as minhas anotações. Dá para cadastrar uma empresa sem vaga, pela tela ou pelo agente. Se duas fichas são a mesma empresa, eu as uno na tela, em **Unir duplicada**, com login recente.
3. **Acompanhadas.** Em qualquer empresa, vaga ou candidatura, a chave **Acompanhar** a coloca na aba Acompanhadas de Empresas. O hub lê as páginas de vagas ativas (Greenhouse, Lever e Ashby), e o agente cuida das que o hub não lê. A tela **Buscas**, dentro de Mais, mostra o que cada busca leu, o que ficou, por que o resto saiu e quais páginas não foram lidas.
4. **Decisão.** As vagas entram em uma fila, com as empresas do tamanho que prefiro primeiro. Cada uma mostra por que entrou. Vagas novas, ainda sem nota, esperam em **Novas**, e as boas vagas de empresas barradas esperam em Decidir, no grupo **Empresa abaixo do seu mínimo**, onde só eu posso liberar uma exceção. Eu aprovo ou descarto uma por vez, no computador ou no celular.
5. **Perfil.** Meus fatos profissionais ficam em um lugar só, com situação e visibilidade por item. Quando o agente não tem certeza de uma mudança, ela vira uma dúvida para mim.
6. **Currículo.** O agente monta o currículo de cada vaga só com o que está no perfil. O PDF é compilado no navegador; o agente também pode pedir para vê-lo. Na fila, a vaga com currículo pronto aparece no topo, em **Já tem currículo**.
7. **Revisão de ATS.** O hub confere se o PDF é legível por um programa, dá uma nota de leitura de 0 a 100, e o agente compara o conteúdo com o anúncio: o que deveria estar, o que poderia estar e o que falta. A candidatura só é marcada como enviada com a revisão aprovada: correções são resolvidas no currículo, e o que falta só eu aceito.
8. **Acompanhamento.** Cada candidatura tem situação, histórico e anotações das etapas, até a resposta da empresa. A vaga só passa a candidatada quando a candidatura é marcada como enviada: por mim, na tela, ou pelo agente, quando eu aviso que enviei o currículo.

O agente procura, cadastra e avalia. Aprovar ou descartar uma vaga e enviar o currículo são decisões minhas.

## Telas

| Decidir vagas | Acompanhar candidaturas |
|---|---|
| ![Fila de vagas em grupos, com as três notas da empresa e a compatibilidade](docs/ui/02-decidir.png) | ![Candidatura com entrevista marcada e linha do tempo](docs/ui/05-candidaturas.png) |
| **Currículo em PDF, gerado no navegador** | **Descarte sugerido pelo agente, com motivo** |
| ![Currículo fictício compilado na tela](docs/ui/06-candidatura-pdf.png) | ![Vaga com sugestão de descarte à espera de confirmação](docs/ui/03-descarte-sugerido.png) |

| Revisão de ATS do currículo | Perfil, com as dúvidas do agente |
|---|---|
| ![Nota de leitura da revisão de ATS, com os pontos de cada parte](docs/ui/18-revisao-ats.png) | ![Aba Perfil com uma dúvida do agente à espera de resposta](docs/ui/19-perfil.png) |

| Fila no celular | Vaga no celular | Candidatura no celular |
|---|---|---|
| ![Fila no celular](docs/ui/12-celular-decidir.png) | ![Vaga no celular](docs/ui/13-celular-vaga.png) | ![Candidatura no celular](docs/ui/15-celular-candidatura.png) |

| Revisão de ATS no celular | Perfil no celular |
|---|---|
| <img src="docs/ui/20-celular-revisao-ats.png" alt="Revisão de ATS no celular" width="300"> | <img src="docs/ui/21-celular-perfil.png" alt="Perfil no celular" width="300"> |

| Empresas, com a ficha da empresa | Empresa sem vaga ainda |
|---|---|
| ![Lista de empresas e a ficha de uma empresa com notas, vagas e pesquisa](docs/ui/24-empresas.png) | ![Ficha de uma empresa cadastrada sem vaga](docs/ui/26-empresa-sem-vaga.png) |
| **Páginas de vagas e a chave Acompanhar** | **Acompanhadas, com a página que deu erro** |
| ![Páginas de vagas de uma empresa e a chave Acompanhar](docs/ui/25-empresa.png) | ![Empresas acompanhadas, com uma página com erro](docs/ui/27-watchlist.png) |
| **Novas: vagas que o hub leu** | **Alcance da busca** |
| ![Vaga nova ainda sem nota, com os botões Não serve e Tenho interesse](docs/ui/29-coletadas.png) | ![De onde vieram as vagas registradas e aprovadas nos últimos 30 dias](docs/ui/30-cobertura.png) |

| Currículo pronto, falta enviar |
|---|
| ![Vaga com o currículo pronto no topo da fila](docs/ui/31-curriculo-pronto.png) |

| Empresas no celular | Empresa no celular | Acompanhadas no celular |
|---|---|---|
| ![Empresas no celular](docs/ui/32-celular-empresas.png) | ![Empresa no celular](docs/ui/33-celular-empresa.png) | ![Acompanhadas no celular](docs/ui/34-celular-watchlist.png) |

| Novas no celular | Alcance da busca no celular |
|---|---|
| ![Novas no celular](docs/ui/36-celular-coletadas.png) | ![Alcance da busca no celular](docs/ui/37-celular-cobertura.png) |

| Currículo pronto no celular |
|---|
| <img src="docs/ui/38-celular-curriculo-pronto.png" alt="Vaga com o aviso Currículo pronto, falta enviar, no celular" width="300"> |

O desenho da interface está em [docs/design.md](docs/design.md).

## Como funciona

```mermaid
flowchart LR
    A[Agente de IA] -->|MCP, com token ou OAuth| C
    U[Navegador] -->|HTTPS| C
    subgraph EC2[EC2 t4g.micro]
        C[Caddy] --> H[hub: API, MCP e interface]
        H --> DB[(SQLite e anexos)]
        H --> L[coletor de vagas]
    end
    L -->|lê as páginas de vagas| J[Greenhouse, Lever e Ashby]
    U -.->|login com MFA| K[Amazon Cognito]
    H -.->|confere o login| K
    DB -->|backup a cada 6 h| S[(S3)]
    G[GitHub Actions] -->|OIDC, S3 e SSM| EC2
```

O fluxo de uma candidatura. A vaga só vira candidatada quando a candidatura é marcada como enviada, e isso acontece por um de dois caminhos:

```mermaid
sequenceDiagram
    actor Eu
    participant A as Agente
    participant H as Hub
    A->>H: lê os critérios e o perfil
    A->>H: registra e avalia vagas
    Eu->>H: aprovo ou descarto
    A->>H: valida o currículo e registra a candidatura (pendente)
    A->>H: grava a revisão de ATS
    Eu->>H: confiro o PDF e envio pelo anúncio da vaga
    alt marco na tela
        Eu->>H: Marcar como enviada
    else peço ao agente
        Eu->>A: aviso que enviei
        A->>H: marca como enviada
    end
    Note over H: exige a revisão de ATS apta (na tela, dá para registrar o envio sem ela, com um motivo)
    H->>H: guarda o currículo como foi enviado e a vaga vira candidatada
```

De onde vêm as vagas, desde as empresas acompanhadas até a fila:

```mermaid
flowchart TD
    W[Empresa acompanhada] --> F{Tem página de vagas ativa?}
    F -->|sim| K[Hub lê Greenhouse, Lever ou Ashby]
    F -->|não| G[Agente confere a página da empresa e registra a verificação]
    B[Busca aberta do agente, só a pedido] --> V
    K --> Q[Novas]
    Q -->|na busca ou quando eu peço| V[Agente dá as notas]
    G --> V
    V --> N{Notas mínimas da empresa}
    N -->|todas passam| D[Fila Decidir]
    N -->|alguma abaixo e compatibilidade alta| R[Decidir: abaixo do seu mínimo]
    N -->|alguma abaixo| X[Não entra]
    R -->|eu libero, com motivo| D
```

Como a vaga muda de situação. A candidatura tem as suas próprias etapas (pendente, enviada, entrevista, oferta, reprovada e arquivada):

```mermaid
stateDiagram-v2
    [*] --> para_revisar: o agente registra
    para_revisar --> aprovada: eu aprovo
    para_revisar --> descartada: eu descarto
    aprovada --> descartada: eu descarto
    aprovada --> para_revisar: volta para a fila
    descartada --> para_revisar: volta para a fila
    aprovada --> candidatada: candidatura marcada como enviada
    para_revisar --> candidatada: candidatura marcada como enviada
    descartada --> candidatada: candidatura marcada como enviada
```

O envio leva a vaga a candidatada a partir de qualquer situação. Depois disso ela não muda mais.

### O código

| Pasta | Conteúdo |
|---|---|
| `cmd/hub` | O único binário: servidor e comandos de administração |
| `internal/` | API, servidor MCP, login, limite de requisições, auditoria e acesso ao SQLite |
| `web/` | Interface em React e TypeScript, embutida no binário |
| `templates/cv` | Modelo do currículo em Typst, com o contrato dos dados e testes |
| `deploy/` | Instalação, systemd, Caddy, backup e políticas de IAM |
| `wiki/` e `schema/` | Regras de negócio, decisões e tarefas |

## Ferramentas MCP

São 47 ferramentas, lidas de uma chamada real a `tools/list`.

| Assunto | Ferramentas |
|---|---|
| Critérios | `ler_criterio_ativo`, `consultar_criterios`, `salvar_criterio` |
| Vagas | `proximas_vagas`, `responder_vagas`, `checar_vaga`, `registrar_vaga`, `avaliar_vaga`, `editar_vaga`, `consultar_vaga`, `consultar_vagas`, `sugerir_descarte_vaga` |
| Empresas | `registrar_empresa`, `sugerir_empresas`, `adicionar_empresa`, `registrar_pesquisa_empresa`, `consultar_empresa`, `avaliar_empresa` |
| Watchlist e coletor | `consultar_watchlist`, `observar_empresa`, `ativar_fonte`, `sugerir_fonte`, `registrar_verificacao_fonte`, `consultar_coletadas`, `dispensar_coletada`, `buscar_agora`, `consultar_busca`, `mudar_horario_da_busca`, `paginas_para_varrer`, `registrar_varrida` |
| Currículo | `obter_template_cv`, `validar_curriculo`, `revisar_curriculo_ats`, `ver_pdf_curriculo` |
| Candidaturas | `registrar_candidatura`, `editar_candidatura`, `consultar_candidatura`, `consultar_candidaturas`, `contexto_candidatura`, `registrar_anotacao_candidatura`, `marcar_candidatura_enviada`, `consultar_aprovadas_sem_curriculo`, `registrar_andamento_curriculo` |
| Perfil | `ler_perfil`, `salvar_no_perfil`, `responder_duvida_do_perfil`, `descartar_item_do_perfil` |

`marcar_candidatura_enviada` só vale quando eu aviso o agente de que enviei o currículo, e exige a revisão de ATS apta. Ela guarda o currículo como foi enviado e passa a vaga para candidatada. Repetir a chamada não faz mal.

Cada credencial recebe só os escopos de que precisa (`vagas`, `candidaturas` e `perfil`, cada um com `ler` e `escrever`). Mudar os critérios de busca é um escopo à parte e opcional (`criterios:escrever`): o agente só muda a meu pedido, e eu posso desfazer. O agente não apaga nada de vez: ele sugere o descarte de uma vaga, ou manda um item do perfil para a lixeira quando eu peço.

## Feito para caber em 1 GiB

| Decisão | O que ela evita |
|---|---|
| Backend em Go, em um único binário com API, MCP e interface | Um runtime e vários processos no servidor |
| SQLite dentro do processo | Um servidor de banco separado, com sua memória e sua porta de rede |
| PDF do currículo compilado no navegador, com Typst em WebAssembly; no servidor, só quando o agente pede, um por vez | Gastar CPU e memória do servidor a cada PDF |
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
| S3 | Pacotes de versão e backup a cada 6 horas |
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

Precisa de Go 1.27, Node 26 e um user pool do Amazon Cognito para entrar na interface. Sem o Cognito, só o MCP funciona.

1. Gere o `.env` com `scripts/preparar-local.sh` e preencha as variáveis `HUB_COGNITO_*` ([.env.example](.env.example)). O app client precisa aceitar `http://localhost:8080/auth/callback`.
2. Rode `make run` e abra `http://localhost:8080`.
3. Crie uma chave em **Mais > Acesso do Claude** e registre `http://127.0.0.1:8080/mcp` no seu agente, com o cabeçalho `Authorization: Bearer <token>`. Aplicativos que pedem client ID e segredo, como o Gemini, usam a seção **Conexão por login (OAuth)** da mesma tela.

Os testes rodam com `make test`. Para ver um agente percorrer o fluxo inteiro com dados fictícios, use `scripts/testar-mcp.sh claude`.

## Documentação

As decisões ficam registradas no repositório, com o contexto e as alternativas descartadas:

- [Visão geral](wiki/overview.md) e [índice](wiki/index.md)
- [Regras de negócio](wiki/business/catalog.md), sem jargão técnico
- [Por que EC2](wiki/decisions/2026-12-21-hospedar-em-ec2.md), [por que SQLite](wiki/decisions/2026-12-21-sqlite-no-inicio.md), [por que Go e React](wiki/decisions/2026-12-21-go-e-spa-react.md) e [deploy por tag](wiki/decisions/2026-12-25-deploy-por-tag.md)
