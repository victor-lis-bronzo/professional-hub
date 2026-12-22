-- Vários critérios de busca podem estar "em uso" ao mesmo tempo (o usuário liga ou oculta
-- cada um). Antes havia um índice único parcial que permitia só um ativo por dono (BR-008).
DROP INDEX search_criteria_one_active;

-- O histórico passa a aceitar também a ação "ocultado". O SQLite não altera um CHECK no lugar,
-- então a tabela é refeita (nada aponta para ela).
CREATE TABLE search_criteria_history_new (
    id          TEXT PRIMARY KEY,
    owner_id    TEXT NOT NULL,
    criteria_id TEXT NOT NULL,
    action      TEXT NOT NULL CHECK (action IN ('criado', 'editado', 'ativado', 'ocultado')),
    name        TEXT NOT NULL,
    description TEXT NOT NULL,
    params      TEXT NOT NULL,
    created_at  TEXT NOT NULL,
    FOREIGN KEY (owner_id, criteria_id) REFERENCES search_criteria (owner_id, id)
) STRICT;
INSERT INTO search_criteria_history_new SELECT id, owner_id, criteria_id, action, name, description, params, created_at FROM search_criteria_history;
DROP TABLE search_criteria_history;
ALTER TABLE search_criteria_history_new RENAME TO search_criteria_history;
CREATE INDEX search_criteria_history_crit ON search_criteria_history (owner_id, criteria_id, id);
