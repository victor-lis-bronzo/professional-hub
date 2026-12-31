---
title: Contenção de dano (se alguém invadir)
type: concept
status: active
tags: [seguranca, integracoes]
sources: [raw/2026-12-21-respostas-dominio-e-seguranca.md]
related: [2026-12-21-autenticacao-cognito, guardrails-de-custo-aws, integracoes-e-mcp, limitar-estrago-invasao]
created: 2026-12-21
updated: 2026-12-30
---

# Contenção de dano (se alguém invadir)

Requisito do usuário: mesmo com uma invasão, o atacante não pode fazer tudo. Princípio: privilégio mínimo e várias camadas, para que um acesso comprometido tenha alcance pequeno.

## Medidas
| Camada | Medida |
|---|---|
| Credencial do agente | Um token por cliente (Claude, Codex, Gemini), guardado como hash, com validade; escopos mínimos (ler critério, escrever vagas e candidaturas); sem apagar em massa, sem exportar tudo (exceto o perfil, com escopo próprio), sem mudar critério ou usuários; token de vida curta |
| Cliente OAuth (ex.: Gemini) | Registrado à mão, com MFA recente; retorno exato, PKCE, consentimento explícito; acesso de 1 hora que só abre o MCP; revogar o cliente ou acionar o interruptor derruba tudo na hora |
| Ações destrutivas e exportação | Exceto exportar o perfil ([[2026-12-26-perfil-no-hub]]), só pela UI, com MFA recente (reautenticação); exclusão é lixeira com retenção antes de apagar de vez |
| Limites | Quota e rate limit por credencial (ex.: N escritas por hora); pico dispara alerta |
| Banco | SQLite em arquivo com permissão 0600, em disco criptografado, sem porta de rede; isolamento por dono na camada de dados (RLS se migrar para Postgres) |
| AWS | Conta dedicada ao projeto; instância usa função IAM mínima, sem chaves longas; acesso administrativo por SSM, sem SSH aberto; raiz com MFA e sem chaves |
| Deploy | OIDC com credencial curta; documento SSM fixo; sem acesso aos backups ([[2026-12-25-deploy-por-tag]]) |
| Recuperação | Backups criptografados, versionados e fora da instância (ideal: conta separada e imutável) |
| Detecção e resposta | Auditoria de acessos ([[auditoria-e-logs]]), alerta de comportamento anormal e um "interruptor" que revoga todos os tokens de uma vez |

## Avisos fora do servidor (2026-12-30)
Falhas repetidas de login, backup com falha e memória ou swap altos geram um aviso por SNS ([[alertas-do-servidor]]). O aviso leva só o tipo e os números, sem endereço, e-mail ou trecho do log. Quem verifica é um usuário próprio do sistema, que lê o journal e não alcança os dados do hub; a função da instância só publica naquele tópico. O pico de uso continua só no log. Só vale depois de ativado no servidor (`docs/deploy-aws.md`, passo 10), e não cobre o servidor fora do ar.

## Rede (criada em 2026-12-25)
Grupo de segurança com entrada só em 80 e 443, saída liberada e sem SSH; o hub escuta em `127.0.0.1`, atrás do Caddy. Detalhes em `docs/seguranca/rede.md`.

## Navegador (2026-12-25)
Toda resposta leva Content-Security-Policy e cabeçalhos contra clickjacking. Exceção aceita: `'unsafe-eval'`, exigido pelo compilador do currículo. Tabela em `docs/seguranca/rede.md`.

## Contradições e incertezas
> Ações destrutivas só pela UI significam que o Claude não consegue apagar vaga sozinho; ele só sugere o descarte, o que já combina com a regra R4.

## Testes esperados
- T1: Dado um agente com permissão só de leitura, quando ele tenta registrar uma vaga, então o hub recusa.
- T2: Dado um agente conectado, quando o usuário aciona o interruptor, então a credencial dele para de valer na hora.
- T3: Dado um login sem confirmação recente, quando alguém tenta apagar uma vaga, então o hub recusa.
