-- Alertas por e-mail. code é a proposta do Claude; approved_code, o que o usuário conferiu e vai
-- no código montado. Os dois podem ser diferentes: a correção espera a conferência, e a leitura
-- antiga continua.
CREATE TABLE email_alerts (
    id               TEXT PRIMARY KEY,
    owner_id         TEXT NOT NULL,
    name             TEXT NOT NULL,
    senders          TEXT NOT NULL,                -- JSON: ["jobs-noreply@linkedin.com"], em minúsculas
    code             TEXT NOT NULL,
    sample           TEXT NOT NULL,                -- JSON: as vagas que o leitor achou no teste
    approved_code    TEXT NOT NULL DEFAULT '',
    approved_senders TEXT NOT NULL DEFAULT '',     -- JSON: os remetentes que o usuário conferiu
    approved_version INTEGER NOT NULL DEFAULT 0,   -- versão do código em que approved_code entrou
    first_approved_at TEXT NOT NULL DEFAULT '',
    approved_at      TEXT NOT NULL DEFAULT '',
    archive          INTEGER NOT NULL DEFAULT 1 CHECK (archive IN (0, 1)),
    paused_at        TEXT NOT NULL DEFAULT '',
    created_at       TEXT NOT NULL,
    updated_at       TEXT NOT NULL,
    deleted_at       TEXT NOT NULL DEFAULT '',
    UNIQUE (owner_id, id)
) STRICT;

-- Cada código montado. installed_at é a primeira execução que disse esta versão.
CREATE TABLE email_code_versions (
    owner_id     TEXT NOT NULL,
    version      INTEGER NOT NULL,
    source       TEXT NOT NULL,
    adds         TEXT NOT NULL DEFAULT '[]',       -- JSON: nomes dos alertas que mudaram nela
    created_at   TEXT NOT NULL,
    installed_at TEXT NOT NULL DEFAULT '',
    last_run_at  TEXT NOT NULL DEFAULT '',
    PRIMARY KEY (owner_id, version)
) STRICT;

-- Cada e-mail lido, uma vez só. Não guarda assunto, corpo nem destinatário.
CREATE TABLE email_messages (
    owner_id     TEXT NOT NULL,
    message_id   TEXT NOT NULL,                    -- id do Gmail
    alert_id     TEXT NOT NULL,
    received_at  TEXT NOT NULL,
    outcome      TEXT NOT NULL CHECK (outcome IN ('com_vagas', 'sem_vagas', 'nao_leu')),
    error_text   TEXT NOT NULL DEFAULT '',
    code_version INTEGER NOT NULL,
    archive      INTEGER NOT NULL DEFAULT 0 CHECK (archive IN (0, 1)),
    archived_at  TEXT NOT NULL DEFAULT '',
    search_id    TEXT NOT NULL DEFAULT '',
    created_at   TEXT NOT NULL,
    updated_at   TEXT NOT NULL,
    PRIMARY KEY (owner_id, message_id),
    FOREIGN KEY (owner_id, alert_id) REFERENCES email_alerts (owner_id, id)
) STRICT;
CREATE INDEX email_messages_alert ON email_messages (owner_id, alert_id, received_at);

-- As vagas de cada e-mail, com o que aconteceu com elas naquela leitura.
CREATE TABLE email_message_jobs (
    owner_id     TEXT NOT NULL,
    message_id   TEXT NOT NULL,
    position     INTEGER NOT NULL,
    title        TEXT NOT NULL,
    company_name TEXT NOT NULL,
    location     TEXT NOT NULL DEFAULT '',
    url          TEXT NOT NULL,
    outcome      TEXT NOT NULL CHECK (outcome IN ('nova', 'vista', 'cortada')),
    reason       TEXT NOT NULL DEFAULT '',
    found_id     TEXT NOT NULL DEFAULT '',
    PRIMARY KEY (owner_id, message_id, position),
    FOREIGN KEY (owner_id, message_id) REFERENCES email_messages (owner_id, message_id)
) STRICT;

-- De onde veio a busca. O CHECK de searches.kind não dá para mudar: refazer a tabela quebra as
-- chaves estrangeiras de search_pages e search_jobs. A busca por e-mail é gravada com
-- kind = 'varrida' e channel = 'email', e o Go a devolve como kind "email".
ALTER TABLE searches ADD COLUMN channel TEXT NOT NULL DEFAULT '' CHECK (channel IN ('', 'email'));
CREATE UNIQUE INDEX searches_owner_email_day ON searches (owner_id, day) WHERE channel = 'email';

ALTER TABLE found_jobs ADD COLUMN alert_id TEXT NOT NULL DEFAULT '';
-- Empresa que só apareceu em um e-mail: fica fora da lista de empresas até ter vaga ou ser acompanhada.
ALTER TABLE companies ADD COLUMN from_email INTEGER NOT NULL DEFAULT 0 CHECK (from_email IN (0, 1));
