-- Base do hub. SQL portável para Postgres (ids em texto, tipos estritos).
-- Cada tabela de negócio tem owner_id (schema R6); ver 0002 em diante.
CREATE TABLE hub_meta (
    key   TEXT PRIMARY KEY,
    value TEXT NOT NULL
) STRICT;
INSERT INTO hub_meta (key, value) VALUES ('created_by', 'professional-hub');
