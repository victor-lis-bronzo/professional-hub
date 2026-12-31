-- O que o usuário quer ver (issue #201): um registro por dono, criado no primeiro salvamento.
-- Sem linha, o hub responde o equivalente dos cortes de hoje. data é o registro em JSON.
CREATE TABLE preferences (
    owner_id TEXT PRIMARY KEY,
    data     TEXT NOT NULL
) STRICT;

-- Cada mudança guarda antes, depois, autor, motivo e data, para dar para desfazer.
CREATE TABLE preferences_history (
    id          TEXT PRIMARY KEY,
    owner_id    TEXT NOT NULL REFERENCES preferences (owner_id),
    action      TEXT NOT NULL CHECK (action IN ('salvo', 'desfeito')),
    before_data TEXT NOT NULL,
    after_data  TEXT NOT NULL,
    actor       TEXT NOT NULL CHECK (actor IN ('agente', 'usuario', 'sistema')),
    reason      TEXT NOT NULL DEFAULT '',
    created_at  TEXT NOT NULL
) STRICT;
CREATE INDEX preferences_history_owner ON preferences_history (owner_id, id);
