-- Anotações do processo seletivo (task #29): como foi cada etapa de uma candidatura
-- (entrevista, teste, pergunta, retorno, nota). Isoladas por dono e com lixeira.
CREATE TABLE application_notes (
    id             TEXT PRIMARY KEY,
    owner_id       TEXT NOT NULL,
    application_id TEXT NOT NULL,
    kind           TEXT NOT NULL CHECK (kind IN ('entrevista', 'teste', 'pergunta', 'retorno', 'nota')),
    title          TEXT NOT NULL DEFAULT '',
    body           TEXT NOT NULL DEFAULT '',
    happened_at    TEXT NOT NULL,
    origin         TEXT NOT NULL CHECK (origin IN ('agente', 'usuario', 'sistema')),
    created_at     TEXT NOT NULL,
    updated_at     TEXT NOT NULL,
    deleted_at     TEXT,
    UNIQUE (owner_id, id),
    FOREIGN KEY (owner_id, application_id) REFERENCES applications (owner_id, id)
) STRICT;
CREATE INDEX application_notes_owner_app ON application_notes (owner_id, application_id, happened_at);
