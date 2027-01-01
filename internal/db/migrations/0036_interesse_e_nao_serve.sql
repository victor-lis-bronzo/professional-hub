-- Marcas da vaga nova (issue #218, BR-053): o interesse do usuário e o "o Claude acha que
-- não serve", com o motivo em reason. Nos dois casos a vaga continua 'nova' na coluna state:
-- o agente não a encerra. Vazio, a vaga não tem a marca.
ALTER TABLE found_jobs ADD COLUMN interest_at TEXT NOT NULL DEFAULT '';
ALTER TABLE found_jobs ADD COLUMN unfit_at TEXT NOT NULL DEFAULT '';

-- Quem mudou a situação de uma vaga nova, de qual para qual, e por quê.
CREATE TABLE found_job_events (
    id         TEXT PRIMARY KEY,
    owner_id   TEXT NOT NULL,
    found_id   TEXT NOT NULL,
    from_state TEXT NOT NULL,
    to_state   TEXT NOT NULL,
    actor      TEXT NOT NULL CHECK (actor IN ('agente', 'usuario')),
    reason     TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL,
    FOREIGN KEY (owner_id, found_id) REFERENCES found_jobs (owner_id, id)
) STRICT;
CREATE INDEX found_job_events_found ON found_job_events (owner_id, found_id, id);
