-- Histórico simples de alterações do critério de busca (task #14).
CREATE TABLE search_criteria_history (
    id          TEXT PRIMARY KEY,                -- ULID monotônico
    owner_id    TEXT NOT NULL,
    criteria_id TEXT NOT NULL,
    action      TEXT NOT NULL CHECK (action IN ('criado', 'editado', 'ativado')),
    name        TEXT NOT NULL,
    description TEXT NOT NULL,
    params      TEXT NOT NULL,
    created_at  TEXT NOT NULL,
    FOREIGN KEY (owner_id, criteria_id) REFERENCES search_criteria (owner_id, id)
) STRICT;
CREATE INDEX search_criteria_history_crit ON search_criteria_history (owner_id, criteria_id, id);
