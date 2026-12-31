---
title: "Modelar empresa, vaga e candidatura"
type: task
status: completed
vertical: "vagas"
priority: high
depends_on: ["[[scaffold-projeto]]"]
implements: [BR-001, BR-002, BR-003, BR-004, BR-005, BR-006, REQ-005]
github_issue: 8
sources: [raw/2026-12-21-pivot-claude-como-cerebro.md]
related: ["[[modelo-de-dominio]]", "[[pipeline-de-vagas]]"]
created: 2026-12-21
updated: 2026-12-30
---

# Modelar empresa, vaga e candidatura

## Contexto e Objetivo
Base de dados do hub. Ver [[modelo-de-dominio]] e [[pipeline-de-vagas]].

## Critérios de Aceite
- [x] Entidades: empresa, vaga, candidatura, evento de status, critério de busca, anexo/link
- [x] Candidatura sempre tem uma vaga; vaga sempre tem uma empresa
- [x] Criar candidatura sem vaga existente cria a vaga (e a empresa) a partir do link
- [x] Estados da vaga: para revisar, aprovada, descartada, candidatada
- [x] Estados da candidatura: pendente, enviada, entrevista, oferta, reprovada, arquivada
- [x] Mudança de estado registra evento com data
- [x] Candidatura guarda os dados do CV em JSON e a versão do template e do compilador; sem PDF guardado
- [x] Ao marcar `enviada`, congelar a versão do template e do compilador e gravar o hash do JSON
- [x] `owner_id` em toda tabela; esquema portável para Postgres (tipos estritos, ids em texto)
- [x] Detecção de possível duplicata (vaga e empresa)

## Casos de Borda e Erros (Alvos do TDD)
- [x] Falha de serviço externo (banco, armazenamento) tem mensagem clara e não corrompe dados.
- [x] Nenhum dado pessoal ou segredo é gravado no repositório (schema R1, R2).

## Entrega
- Migração `internal/db/migrations/0002_modelo_de_vagas.sql`: `companies`, `jobs`, `applications`, `status_events`, `search_criteria`, `attachments`. Toda tabela tem `owner_id`; as chaves estrangeiras são **compostas** `(owner_id, id)`, então o próprio banco impede ligar dados de donos diferentes. Candidatura sem vaga e vaga sem empresa são recusadas pelo banco (BR-001, BR-002). Um critério ativo por dono é garantido por índice único parcial (BR-008).
- Camada de dados única em `internal/store` (`Store.ForOwner(id)` devolve um `Repo` restrito ao dono; dono vazio é recusado). Funções puras de comparação em `internal/norm`; validação do currículo em `internal/cv`.
- **BR-004:** `CreateApplication` cria vaga e empresa a partir do endereço (empresa deduzida do domínio ou do sistema de recrutamento, como Gupy e Greenhouse); em site de vagas genérico (LinkedIn etc.) exige o nome da empresa. Tudo em uma transação.
- **BR-005/006:** empresa igual por site, endereço de divulgação ou nome normalizado (sem acento nem "Ltda"); nome parecido com site diferente cria a empresa e **avisa**. Repetição de vaga ou candidatura registra e devolve avisos (`vaga_repetida`, `vaga_parecida`, `candidatura_repetida`, `empresa_parecida`).
- **CV:** a candidatura guarda o JSON canônico, a versão do template e do compilador, sem PDF. `MarkSent` grava `sent_at` e o hash SHA-256 e congela: `UpdateCV` depois disso retorna `ErrFrozen`.
- Eventos de situação datados (ULID monotônico) para vaga e candidatura; transições validadas por matriz.
- Testes cobrem BR-001 a BR-006, BR-008, BR-010 a BR-013, isolamento entre dois donos (inclusive por SQL direto), atomicidade e ordenação de ids.
- **Portabilidade:** esquema com tipos estritos, ids em texto e sem recursos exclusivos do SQLite (teste-guarda). **Não foi executado em Postgres** (indisponível no ambiente); a palavra `STRICT` precisa ser removida na migração futura.
- Decisões tomadas aqui, a confirmar com o usuário: vaga de origem `manual` também começa `para_revisar`; ao registrar candidatura a vaga em qualquer situação, a vaga vira `candidatada` (revisto em 2026-12-30: só no envio, ver [[vaga-candidatada-so-no-envio]]); limiar de nome parecido = 0,85 (pergunta já aberta no catálogo).
