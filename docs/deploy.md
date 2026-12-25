# Como o hub chega ao servidor

Primeira instalação em 2026-12-25: `https://hub.victorlisbronzo.dev/healthz` responde 200 com HTTPS válido.
O login no endereço público, o backup e a restauração ainda precisam ser conferidos.

Os comandos estão em [deploy/README.md](../deploy/README.md). Aqui está o caminho.

```mermaid
flowchart TD
    subgraph N[No computador]
        A[make bundle<br/>compila e junta num .tar.gz]
        C[aws s3 presign<br/>link válido por 15 minutos]
    end
    subgraph S3[No S3]
        B[(bucket privado)]
    end
    subgraph E[No servidor, pelo Session Manager]
        D[curl + sha256sum<br/>baixa, confere e extrai]
        F[install.sh<br/>instala hub, Caddy e backup]
        G[hub.env<br/>dados do Cognito, à mão]
        H[systemctl<br/>liga e mantém no ar]
    end
    A -->|aws s3 cp| B --> C --> D --> F --> G --> H
```

## Por que assim

- **Nada é compilado no servidor:** 1 GiB de memória é pouco para compilar o front-end.
- **Um pacote só:** o repositório é privado, e o servidor não precisa de credencial do GitHub.
- **Link temporário:** a instância continua sem permissão de ler o bucket.
- **SHA-256:** o arquivo é conferido antes de ser extraído e rodado como administrador.
- **Segredos no servidor:** são digitados em `/etc/hub/hub.env` (root, 0600) e não passam pelo pacote nem pelo git.

## Em funcionamento

```mermaid
flowchart LR
    U[Navegador ou agente] -->|443| C[Caddy]
    C -->|127.0.0.1:8080| H[hub]
    U -.->|login, só o navegador| K[Amazon Cognito]
    H -->|confere o login| K
    H --> DB[(SQLite e anexos)]
    DB -->|backup diário| S[(S3)]
```

Portas e instância: [seguranca/rede.md](seguranca/rede.md).
