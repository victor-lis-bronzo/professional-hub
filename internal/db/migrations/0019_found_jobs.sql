-- Vagas encontradas fora da fila (decisão 2026-12-30): quando uma vaga é
-- barrada pela nota da empresa mas tem compatibilidade >= 7, ela fica guardada
-- aqui para o usuário decidir se libera ou mantém barrada.
CREATE TABLE found_jobs (
    id           TEXT PRIMARY KEY,
    owner_id     TEXT NOT NULL,
    company_id   TEXT NOT NULL,
    title        TEXT NOT NULL,
    url          TEXT NOT NULL,
    url_key      TEXT NOT NULL,
    location     TEXT NOT NULL DEFAULT '',
    description  TEXT NOT NULL DEFAULT '',
    state        TEXT NOT NULL CHECK (state IN ('nova', 'filtrada', 'reavaliar_empresa', 'virou_vaga', 'dispensada')),
    reason       TEXT NOT NULL DEFAULT '',
    compat_score INTEGER CHECK (compat_score IS NULL OR compat_score BETWEEN 0 AND 10),
    compat_note  TEXT NOT NULL DEFAULT '',
    job_id       TEXT,
    created_at   TEXT NOT NULL,
    updated_at   TEXT NOT NULL,
    UNIQUE (owner_id, id),
    UNIQUE (owner_id, url_key),
    FOREIGN KEY (owner_id, company_id) REFERENCES companies (owner_id, id),
    FOREIGN KEY (owner_id, job_id) REFERENCES jobs (owner_id, id)
) STRICT;
CREATE INDEX found_jobs_owner_state ON found_jobs (owner_id, state, created_at);
