-- Registro de cada busca (issue #203, BR-049): o que foi lido, o que ficou e por que o resto
-- saiu. Os totais saem destas linhas, que guardam o que aconteceu na busca: a vaga em
-- found_jobs muda depois (trazida de volta, recusada), o registro não. day é o dia do hub
-- (começa às 6h de São Paulo) da leitura diária.
CREATE TABLE searches (
    id         TEXT PRIMARY KEY,
    owner_id   TEXT NOT NULL,
    kind       TEXT NOT NULL CHECK (kind IN ('hub', 'claude', 'varrida')),
    phrase     TEXT NOT NULL DEFAULT '',
    day        TEXT NOT NULL DEFAULT '',
    started_at TEXT NOT NULL,
    ended_at   TEXT NOT NULL,
    UNIQUE (owner_id, id)
) STRICT;
CREATE UNIQUE INDEX searches_owner_day ON searches (owner_id, day) WHERE kind = 'hub' AND day <> '';

-- Uma linha por página de vagas lida na busca. source_id não é chave estrangeira: a página
-- pode ser removida, e a busca continua contando o que leu nela.
CREATE TABLE search_pages (
    owner_id     TEXT NOT NULL,
    search_id    TEXT NOT NULL,
    source_id    TEXT NOT NULL,
    company_name TEXT NOT NULL,
    url          TEXT NOT NULL,
    read_count   INTEGER NOT NULL CHECK (read_count >= 0),
    problem      TEXT NOT NULL DEFAULT '' CHECK (problem IN ('', 'failed', 'partial')),
    error_text   TEXT NOT NULL DEFAULT '',
    PRIMARY KEY (owner_id, search_id, source_id),
    FOREIGN KEY (owner_id, search_id) REFERENCES searches (owner_id, id)
) STRICT;

-- Cada vaga lida pela primeira vez, na busca que a leu, com o corte daquele dia.
CREATE TABLE search_jobs (
    owner_id        TEXT NOT NULL,
    found_id        TEXT NOT NULL,
    search_id       TEXT NOT NULL,
    title           TEXT NOT NULL,
    url             TEXT NOT NULL,
    cut_kind        TEXT NOT NULL DEFAULT '' CHECK (cut_kind IN ('', 'area', 'nivel', 'contrato', 'lugar')),
    reason          TEXT NOT NULL DEFAULT '',
    in_doubt        INTEGER NOT NULL DEFAULT 0 CHECK (in_doubt IN (0, 1)),
    brought_back_at TEXT NOT NULL DEFAULT '',
    PRIMARY KEY (owner_id, found_id),
    FOREIGN KEY (owner_id, found_id) REFERENCES found_jobs (owner_id, id),
    FOREIGN KEY (owner_id, search_id) REFERENCES searches (owner_id, id)
) STRICT;
CREATE INDEX search_jobs_owner_search ON search_jobs (owner_id, search_id, cut_kind);
