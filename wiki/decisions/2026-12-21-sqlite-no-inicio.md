---
title: "Começar com SQLite e migrar para Postgres só se houver mais usuários"
type: decision
status: active
tags: [decisao, integracoes, seguranca]
sources: [raw/2026-12-21-sqlite-e-seguranca-multiusuario.md]
related: [2026-12-21-hospedar-em-ec2, 2026-12-21-go-e-spa-react, contencao-de-dano, isolamento-por-dono]
supersedes: ""
created: 2026-12-21
updated: 2026-12-30
---

# Começar com SQLite e migrar para Postgres só se houver mais usuários

## Contexto
O hub é de um usuário só e roda na menor máquina possível. O Postgres ocupa a maior parte da memória do servidor (estimativa: ~150 a 250 MiB ajustado) e exige processo próprio, porta de rede e ajuste. O isolamento por linha (RLS) só traz ganho quando há mais de um usuário.

## Decisão
- Banco **SQLite** embutido no binário Go (driver em Go puro, sem CGO), em modo WAL, em volume EBS criptografado.
- **Isolamento por dono na camada de dados:** toda tabela de negócio tem `owner_id` desde o primeiro dia, e todo acesso passa por uma camada única que filtra por dono, com teste automático de que um usuário não lê dados de outro ([[isolamento-por-dono]]). **RLS fica adiado** para o dia em que houver migração para Postgres.
- **Preparar a migração desde já**, para ela ser barata (ver abaixo).
- **Backup leve, a cada 6 horas** (diário até 2026-12-30): cópia consistente do arquivo (`VACUUM INTO` ou `.backup`) compactada para S3 versionado e criptografado, por tarefa agendada, sem processo residente (centavos por mês). O usuário aceita o risco de perder até cerca de 6 horas. As cópias expiram após 30 dias por regra de ciclo de vida do S3, para a instância não precisar de permissão de apagar. Backup contínuo (ex.: Litestream, não verificado) só se for medido como leve na t4g.nano. Cortar o backup por completo foi desaconselhado: ele protege contra erro humano e migração ruim, não só contra falha de disco.

## Migrar SQLite para Postgres depois: dá, com cuidados
Não é de graça, mas é um trabalho de dias, não de semanas, se o esquema nascer portável. Existem ferramentas de importação (ex.: pgloader aceita SQLite como origem; a confirmar), ou um script em Go que lê de um e grava no outro.
Pontos de atrito, a evitar desde o início:
- **Tipos:** SQLite aceita qualquer tipo em qualquer coluna. Usar tipos estritos (`STRICT`), ids como texto (UUID ou ULID), datas em UTC como texto ISO ou inteiro, booleanos 0 e 1.
- **Recursos próprios do SQLite:** não usar `rowid` como chave, nem busca de texto FTS5, nem funções de JSON específicas no núcleo do modelo.
- **SQL portável:** consultas simples; migrações em SQL versionado (goose ou similar); acesso por uma camada de dados única, sem SQL espalhado.
- **Chaves estrangeiras:** ligar `PRAGMA foreign_keys = ON` sempre.
- **Diferenças de comportamento** (ordenação, maiúsculas e minúsculas, concorrência) cobertas por testes que rodam nos dois bancos quando a migração chegar.

## Folga de desempenho e memória (estimativas, a medir)
- **Memória:** o banco passa a viver dentro do processo Go, com cache configurável de poucos MiB. Economiza algo como 150 a 250 MiB. O servidor inteiro (sistema, Go, Caddy) deve ficar em ~250 a 350 MiB, o que **cabe na t4g.nano (512 MiB)** com folga razoável, contra o aperto da versão com Postgres.
- **Velocidade:** sem rede e sem processo separado, cada consulta é uma chamada de função; para este volume (um usuário, poucas escritas) fica igual ou melhor que o Postgres.
- **Limite:** uma escrita por vez (WAL permite leitura simultânea). Para um usuário, o MCP e a interface web não chegam perto disso.
- **Custo:** nano ~US$ 3 por mês contra ~US$ 6 da micro; total do hub cerca de US$ 9 por mês.

## Estado real (2026-12-21)
Implementado com `modernc.org/sqlite` v1.64.0 (Go puro), WAL, `foreign_keys` ligadas, uma conexão e migrações SQL embutidas ([[scaffold-projeto]]). O arquivo do banco (e `-wal`/`-shm`) é criado com permissão 0600. Isolamento por dono: chaves estrangeiras compostas `(owner_id, id)` e camada `store.Repo` ([[modelo-de-vagas]]).

## Backup (2026-12-30)
O usuário trocou o backup diário por um a cada 6 horas e escolheu guardar as cópias por 30 dias. Descartado o prazo de 7 dias: o hub sobrescreve e apaga dados (edições, união de empresas, lixeira), e um backup parado sem aviso levaria todas as cópias em uma semana. Regra em `docs/deploy-aws.md`, passo 5. A restauração foi testada em 2026-12-30, fora da produção: banco íntegro, aberto pela v0.9.0 e migrado até a 0021. Anexos em arquivo não foram testados, porque o backup não tinha nenhum.

## Segurança com SQLite
- ✅ Sem serviço de banco na rede: some uma porta e uma credencial de banco. O arquivo fica com permissão `0600`, dono único, em disco criptografado.
- ⚠️ Sem RLS: um erro na camada de dados poderia misturar usuários; hoje só há um, e o teste de isolamento cobre o futuro.
- Proteções contra invasão que não dependem do banco continuam valendo ([[contencao-de-dano]]): escopos mínimos, tokens por cliente, limites, lixeira e backups.

## Alternativas consideradas
| Alternativa | Por que não agora |
|---|---|
| Postgres na própria instância | Mais memória e uma porta de rede; só compensa com vários usuários |
| RDS | Custo adicional de cerca de US$ 12 por mês |

## Consequências
- ✅ Menor instância possível; menos peças para operar; backup simples. ⚠️ Migração futura exige disciplina de esquema portável. ⚠️ Uma instância só (sem alta disponibilidade), aceitável para uso pessoal.

## Origem
- Conversa de 2026-12-21.
