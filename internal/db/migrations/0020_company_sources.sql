-- Watchlist de empresas e fontes de vagas (decisão 2026-12-30).
ALTER TABLE companies ADD COLUMN watched INTEGER NOT NULL DEFAULT 0 CHECK (watched IN (0, 1));
ALTER TABLE companies ADD COLUMN watch_priority TEXT NOT NULL DEFAULT 'normal' CHECK (watch_priority IN ('alta', 'normal'));

CREATE TABLE company_sources (
    id              TEXT PRIMARY KEY,
    owner_id        TEXT NOT NULL,
    company_id      TEXT NOT NULL,
    url             TEXT NOT NULL,
    platform        TEXT NOT NULL CHECK (platform IN ('greenhouse', 'lever', 'ashby', 'pagina')),
    identifier      TEXT NOT NULL DEFAULT '',
    active          INTEGER NOT NULL DEFAULT 1 CHECK (active IN (0, 1)),
    created_by      TEXT NOT NULL CHECK (created_by IN ('agente', 'usuario')),
    last_checked_at TEXT NOT NULL DEFAULT '',
    last_result     TEXT NOT NULL DEFAULT '' CHECK (last_result IN ('', 'ok', 'erro')),
    last_count      INTEGER NOT NULL DEFAULT 0 CHECK (last_count >= 0),
    usual_count     INTEGER NOT NULL DEFAULT 0 CHECK (usual_count >= 0),
    error_text      TEXT NOT NULL DEFAULT '',
    created_at      TEXT NOT NULL,
    UNIQUE (owner_id, id),
    UNIQUE (owner_id, company_id, url),
    FOREIGN KEY (owner_id, company_id) REFERENCES companies (owner_id, id)
) STRICT;
CREATE INDEX company_sources_owner_company ON company_sources (owner_id, company_id);
