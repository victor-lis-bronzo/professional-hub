-- Modelo de vagas (task #8). SQL portável para Postgres: ids em texto (ULID),
-- datas em UTC como texto ISO, tipos estritos, sem rowid nem funções de JSON.
-- Toda tabela de negócio tem owner_id (schema R6) e as chaves estrangeiras são
-- compostas (owner_id, id): o próprio banco impede ligar dados de donos diferentes.

CREATE TABLE companies (
    id             TEXT PRIMARY KEY,
    owner_id       TEXT NOT NULL,
    name           TEXT NOT NULL,
    name_key       TEXT NOT NULL,                -- nome normalizado, para comparar (BR-005)
    website        TEXT NOT NULL DEFAULT '',
    website_domain TEXT NOT NULL DEFAULT '',
    notes          TEXT NOT NULL DEFAULT '',
    created_at     TEXT NOT NULL,
    updated_at     TEXT NOT NULL,
    UNIQUE (owner_id, id)
) STRICT;
CREATE INDEX companies_owner_name   ON companies (owner_id, name_key);
CREATE INDEX companies_owner_domain ON companies (owner_id, website_domain);

-- Critério de busca: um ativo por vez por dono (BR-008).
CREATE TABLE search_criteria (
    id          TEXT PRIMARY KEY,
    owner_id    TEXT NOT NULL,
    name        TEXT NOT NULL,
    description TEXT NOT NULL,                   -- texto que o agente lê
    params      TEXT NOT NULL DEFAULT '{}',      -- condições estruturadas (JSON como texto)
    active      INTEGER NOT NULL DEFAULT 0 CHECK (active IN (0, 1)),
    created_at  TEXT NOT NULL,
    updated_at  TEXT NOT NULL,
    UNIQUE (owner_id, id)
) STRICT;
CREATE UNIQUE INDEX search_criteria_one_active ON search_criteria (owner_id) WHERE active = 1;

-- Vaga sempre tem empresa (BR-002).
CREATE TABLE jobs (
    id                       TEXT PRIMARY KEY,
    owner_id                 TEXT NOT NULL,
    company_id               TEXT NOT NULL,
    title                    TEXT NOT NULL,
    title_key                TEXT NOT NULL,
    url                      TEXT NOT NULL,
    url_key                  TEXT NOT NULL,      -- endereço normalizado (BR-006, BR-009)
    publish_address          TEXT NOT NULL DEFAULT '', -- endereço de divulgação da empresa (BR-005)
    description              TEXT NOT NULL DEFAULT '',
    origin                   TEXT NOT NULL CHECK (origin IN ('agente', 'manual', 'candidatura')),
    status                   TEXT NOT NULL CHECK (status IN ('para_revisar', 'aprovada', 'descartada', 'candidatada')),
    discard_suggested_reason TEXT NOT NULL DEFAULT '', -- descarte sugerido pelo agente (BR-011)
    discard_suggested_at     TEXT NOT NULL DEFAULT '',
    discard_reason           TEXT NOT NULL DEFAULT '',
    created_at               TEXT NOT NULL,
    updated_at               TEXT NOT NULL,
    UNIQUE (owner_id, id),
    FOREIGN KEY (owner_id, company_id) REFERENCES companies (owner_id, id)
) STRICT;
CREATE INDEX jobs_owner_status  ON jobs (owner_id, status);
CREATE INDEX jobs_owner_url     ON jobs (owner_id, url_key);
CREATE INDEX jobs_owner_company ON jobs (owner_id, company_id);

-- Candidatura sempre tem vaga (BR-001); sem UNIQUE em job_id: uma vaga pode ter
-- várias candidaturas (BR-003). Guarda só os dados do CV em JSON; sem PDF.
CREATE TABLE applications (
    id                  TEXT PRIMARY KEY,
    owner_id            TEXT NOT NULL,
    job_id              TEXT NOT NULL,
    status              TEXT NOT NULL CHECK (status IN ('pendente', 'enviada', 'entrevista', 'oferta', 'reprovada', 'arquivada')),
    cv_data             TEXT NOT NULL,           -- JSON canônico do currículo
    cv_template_version TEXT NOT NULL,
    cv_compiler_version TEXT NOT NULL,
    cv_hash             TEXT NOT NULL DEFAULT '', -- SHA-256 do JSON, gravado ao enviar
    sent_at             TEXT NOT NULL DEFAULT '', -- preenchido = currículo congelado
    notes               TEXT NOT NULL DEFAULT '',
    created_at          TEXT NOT NULL,
    updated_at          TEXT NOT NULL,
    UNIQUE (owner_id, id),
    FOREIGN KEY (owner_id, job_id) REFERENCES jobs (owner_id, id)
) STRICT;
CREATE INDEX applications_owner_job    ON applications (owner_id, job_id);
CREATE INDEX applications_owner_status ON applications (owner_id, status);

-- Histórico datado de mudanças de situação de vagas e candidaturas.
CREATE TABLE status_events (
    id          TEXT PRIMARY KEY,                -- ULID monotônico: ordena por criação
    owner_id    TEXT NOT NULL,
    entity_type TEXT NOT NULL CHECK (entity_type IN ('vaga', 'candidatura')),
    entity_id   TEXT NOT NULL,
    kind        TEXT NOT NULL CHECK (kind IN ('situacao', 'descarte_sugerido', 'descarte_recusado')),
    from_status TEXT NOT NULL DEFAULT '',
    to_status   TEXT NOT NULL,
    actor       TEXT NOT NULL CHECK (actor IN ('agente', 'usuario', 'sistema')),
    note        TEXT NOT NULL DEFAULT '',
    created_at  TEXT NOT NULL
) STRICT;
CREATE INDEX status_events_entity ON status_events (owner_id, entity_type, entity_id, id);

-- Anexo ou link, da empresa (pesquisa, endereço de divulgação) ou da candidatura.
CREATE TABLE attachments (
    id             TEXT PRIMARY KEY,
    owner_id       TEXT NOT NULL,
    company_id     TEXT,
    application_id TEXT,
    kind           TEXT NOT NULL CHECK (kind IN ('link', 'arquivo')),
    purpose        TEXT NOT NULL DEFAULT 'pesquisa' CHECK (purpose IN ('pesquisa', 'divulgacao')),
    label          TEXT NOT NULL,
    url            TEXT NOT NULL DEFAULT '',
    filename       TEXT NOT NULL DEFAULT '',
    mime_type      TEXT NOT NULL DEFAULT '',
    size_bytes     INTEGER NOT NULL DEFAULT 0,
    storage_key    TEXT NOT NULL DEFAULT '',     -- arquivo guardado fora do git (schema R1)
    created_at     TEXT NOT NULL,
    CHECK ((company_id IS NULL) <> (application_id IS NULL)),
    CHECK ((kind = 'link' AND url <> '') OR (kind = 'arquivo' AND storage_key <> '')),
    FOREIGN KEY (owner_id, company_id)     REFERENCES companies (owner_id, id),
    FOREIGN KEY (owner_id, application_id) REFERENCES applications (owner_id, id)
) STRICT;
CREATE INDEX attachments_owner_company     ON attachments (owner_id, company_id);
CREATE INDEX attachments_owner_application ON attachments (owner_id, application_id);
