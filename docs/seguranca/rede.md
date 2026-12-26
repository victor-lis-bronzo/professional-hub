# Rede do servidor do hub

Situação em 2026-12-25: grupo de segurança e instância **criados e conferidos** na conta. IP fixo associado e registro DNS criado. Caddy e hub instalados (ver [deploy](../deploy.md)).

## Instância

Amazon Linux 2023 ARM64, `t4g.micro`, disco gp3 de 10 GiB criptografado, sem par de chaves, IMDSv2 obrigatório, créditos de CPU `standard`, proteção contra término e função IAM mínima. Acesso pelo Session Manager.

Versão interativa: [aws-grupo-de-seguranca.html](aws-grupo-de-seguranca.html) (baixe e abra no navegador).

## Grupo de segurança

É um firewall fora da máquina. Só entra o que está na lista, e a resposta de uma conexão permitida volta sozinha.

Nome: `professional-hub-web`.

| Sentido | Porta | Origem | Para quê |
|---|---|---|---|
| Entrada | 80 (HTTP) | qualquer IPv4 | Redirecionar para HTTPS e emitir o certificado |
| Entrada | 443 (HTTPS) | qualquer IPv4 | Acesso ao hub e ao MCP |
| Saída | todas | — | Atualizações, backup no S3, alertas, Session Manager |

Não há regra para SSH (22).

## Caminho de uma requisição

```mermaid
flowchart LR
    U[Navegador ou agente] -->|443| SG{Grupo de segurança}
    R[Robô em outra porta] -.->|descartado| SG
    SG --> C[Caddy :80 e :443]
    C -->|127.0.0.1:8080| H[hub]
    A[Administrador no console AWS] --> SSM[Session Manager]
    AG[Agente SSM na instância] -->|conexão de saída| SSM
```

## Limites

O grupo de segurança não filtra o que chega pelas portas abertas. Na 443, a proteção é o login, os tokens do MCP (fixos ou de OAuth) e o limite de requisições.

## Cabeçalhos do site

O hub manda em toda resposta (`internal/httpserver`):

| Cabeçalho | Para quê |
|---|---|
| `Content-Security-Policy` | Só carrega arquivos do próprio hub, sem script embutido; nenhum site pode exibir o hub num quadro |
| `X-Frame-Options: DENY` | O mesmo bloqueio de quadro, para navegadores antigos |
| `X-Content-Type-Options: nosniff` | O navegador não adivinha o tipo de um arquivo |
| `Referrer-Policy: same-origin` | O endereço da página não vai para outros sites |

A política aceita `'unsafe-eval'` porque o compilador do currículo (typst.ts) cria funções a partir de texto; sem isso o PDF não é gerado. O HSTS é enviado pelo Caddy.
