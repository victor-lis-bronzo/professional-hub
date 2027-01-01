# Como o hub chega ao servidor

Uma tag `vX.Y.Z` num commit da `main` publica essa versão. Passos da configuração única:
[deploy-aws.md](deploy-aws.md).

```bash
git tag v0.3.0 && git push origin v0.3.0
```

```mermaid
flowchart TD
    T[tag vX.Y.Z] --> B
    subgraph GH[GitHub Actions]
        B[build: confere a tag, testa,<br/>make bundle. Sem acesso à AWS]
        D[deploy: credencial temporária por OIDC]
        R[GitHub Release com notas]
        B --> D
    end
    D -->|PutObject releases/| S[(S3)]
    D -->|SSM: documento professional-hub-deploy<br/>Tag e Sha256| E[servidor: hub-deploy]
    S -->|GetObject releases/| E
    E --> P[backup no S3 e ensaio das<br/>migrações numa cópia do banco]
    P -->|falha| N[deploy recusado, hub segue no ar]
    P -->|passa| X[troca o binário]
    X -->|/healthz responde| OK[versão no ar]
    X -->|não responde| V[volta à anterior]
    OK --> D2[confere o endereço público] --> R
```

## Testes antes do merge

Todo PR e todo push na `main` rodam o `ci.yml`, sem segredos e sem acesso à AWS. Ele tem quatro
camadas, e o merge depende só do job final, **Testes aprovados**:

1. **Base:** a regra de cada item da wiki tem um teste (`scripts/rastreabilidade.mjs`), `go vet`,
   `shellcheck` dos scripts de deploy e lint da interface.
2. **Hub:** os testes em Go, com Typst, poppler e pypdf instalados, e a conferência de que as
   regras da wiki rodaram e passaram.
3. **Telas:** a interface é compilada e as telas são conferidas no Chrome.
4. **Pacote:** o teste do deploy e o pacote ARM64.

O deploy repete os testes em Go e do deploy antes de empacotar a tag.

## Reimplantar uma versão anterior

```bash
gh workflow run release.yml --ref v0.3.0
```

Ou em Actions → release → Run workflow, escolhendo a **tag** no seletor. A versão é recompilada
daquele commit. Só tags a partir da `v0.3.0` têm o workflow.

O banco **não** volta junto: se uma versão mais nova migrou o esquema e a antiga não funciona
com ele, restaure um backup ([deploy/README.md](../deploy/README.md)).

Versões anteriores à `v0.4.0` não conhecem os clientes OAuth (ex.: Gemini): enquanto uma delas
roda, eles ficam sem acesso, mas o **Revogar tudo** feito nela não os revoga. Se você o usou,
clique de novo em **Mais > Acesso do Claude > Revogar tudo** depois de voltar à versão nova.

## Antes de trocar a versão

Com o hub ainda no ar, o `hub-deploy` faz duas conferências. Se uma falhar, o deploy é recusado e
nada muda:

1. **Backup no S3**, do banco e dos anexos, pelo mesmo serviço do backup agendado. Se falhar, também
   sai o [aviso por e-mail](deploy-aws.md#10-avisos-por-e-mail), quando configurado.
2. **Ensaio das migrações:** a versão nova migra uma cópia do banco real (`hub migrate-check`) e
   confere a integridade e as chaves estrangeiras. A cópia fica no servidor e é apagada em seguida.

O log do Actions mostra só o nome de cada migração e o resultado. O detalhe do erro fica no servidor:

```bash
sudo journalctl -t hub-deploy -n 30 --no-pager
```

```bash
sudo journalctl -u hub-backup -n 30 --no-pager
```

O ensaio pega a migração que quebra, não a que grava um valor errado sem dar erro: para essa, há o
backup. Reimplantar o binário já instalado pula as duas conferências, e uma tag sem o comando
`migrate-check` (até a `v0.10.0`) segue sem o ensaio, com um `AVISO`.

## O que o deploy troca

Só o binário. Antes de trocar, o `hub-deploy` para o hub e copia o banco; se a versão nova não
responder, volta o binário e, se ela migrou o banco, a cópia (perde só o que foi gravado durante
a verificação). A cópia é apagada no fim. Se a restauração falhar, o hub fica parado, a cópia é
mantida e novos deploys são recusados até você resolver no servidor.

Se só a conferência do endereço público falhar, a versão nova **continua no ar** e o GitHub
Release não é criado: o problema está no Caddy, no DNS ou na rede.

Serviços systemd, `Caddyfile`, backup, avisos por e-mail e o próprio `hub-deploy` não são aplicados: o log mostra
um `AVISO` quando diferem, e você roda o `install.sh` à mão. O Typst e o poppler, usados pela
ferramenta `ver_pdf_curriculo`, também só entram por ele; sem os dois o resto do hub funciona. Assim nada vindo do pacote roda
como root.

## Segurança com o repositório público

| Risco | O que impede |
|---|---|
| PR de um fork tentar publicar | PR de fork não recebe `id-token` nem segredos, e o `sub` de um PR não é o de uma tag |
| Branch ou workflow novo usar a função da AWS | A confiança exige tag `v*` e o arquivo `deploy.yml` da `main` |
| Alguém criar uma tag | Só quem tem escrita no repositório pode; a regra de tags (passo 9 da configuração) restringe ao dono |
| Tag num commit fora da `main` | O `deploy.yml` recusa |
| Credencial vazada | Não há chave guardada: a credencial vale 30 minutos |
| Função de deploy comprometida | Só grava em `releases/` e roda um documento fixo nesta instância; não lê backups. Um binário trocado rodaria como o usuário `hub`, que lê o banco: o risco não é zero |
| Ação de terceiro alterada | Fixada pelo SHA do commit |
| Identificadores no log público | Ficam em segredos do repositório, que o GitHub mascara |

## Manual (primeira instalação e mudanças de configuração)

Continua valendo o caminho de [deploy/README.md](../deploy/README.md): `make bundle`, endereço
temporário do S3 e `install.sh` pelo Session Manager.

## Em funcionamento

```mermaid
flowchart LR
    U[Navegador ou agente] -->|443| C[Caddy]
    C -->|127.0.0.1:8080| H[hub]
    U -.->|login, só o navegador| K[Amazon Cognito]
    H -->|confere o login| K
    H --> DB[(SQLite e anexos)]
    DB -->|backup a cada 6 h| S[(S3)]
```

### Ligar ou desligar o coletor

O coletor lê as vagas das empresas observadas. `HUB_COLLECTOR` em `/etc/hub/hub.env` vale `1`
(ligado, o padrão) ou `0` (desligado); com outro valor o hub não inicia. A mudança só vale depois
de reiniciar o hub:

```bash
sudo systemctl restart hub
```

Desligado, nenhuma fonte é lida, e "verificar agora" e "testar endereço" são recusados. O que já
foi coletado fica. As fontes passam do prazo: Acompanhadas diz "Leitura atrasada" na linha, e Alcance da busca as mostra com problema.

Portas e instância: [seguranca/rede.md](seguranca/rede.md).
