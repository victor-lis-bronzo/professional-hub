-- Papel do critério (BR-033, BR-034): "obrigatorio" barra e pode ter nota mínima em cada
-- ponto da empresa; "tamanho" só ordena. NULL = ponto sem mínimo.
ALTER TABLE search_criteria ADD COLUMN role TEXT NOT NULL DEFAULT 'obrigatorio' CHECK (role IN ('obrigatorio', 'tamanho'));
ALTER TABLE search_criteria ADD COLUMN min_hours INTEGER CHECK (min_hours IS NULL OR min_hours BETWEEN 0 AND 10);
ALTER TABLE search_criteria ADD COLUMN min_benefits INTEGER CHECK (min_benefits IS NULL OR min_benefits BETWEEN 0 AND 10);
ALTER TABLE search_criteria ADD COLUMN min_reputation INTEGER CHECK (min_reputation IS NULL OR min_reputation BETWEEN 0 AND 10);
ALTER TABLE search_criteria ADD COLUMN shows_first INTEGER NOT NULL DEFAULT 0 CHECK (shows_first IN (0, 1));

-- O histórico passa a guardar o critério inteiro, quem mudou e por quê (BR-035), para dar para
-- desfazer. O SQLite não altera um CHECK no lugar: a tabela é refeita (nada aponta para ela).
-- active é NULL nas linhas antigas, que não guardavam esse dado.
CREATE TABLE search_criteria_history_new (
    id             TEXT PRIMARY KEY,
    owner_id       TEXT NOT NULL,
    criteria_id    TEXT NOT NULL,
    action         TEXT NOT NULL CHECK (action IN ('criado', 'editado', 'ativado', 'ocultado', 'desfeito')),
    name           TEXT NOT NULL,
    description    TEXT NOT NULL,
    params         TEXT NOT NULL,
    role           TEXT NOT NULL DEFAULT 'obrigatorio',
    min_hours      INTEGER,
    min_benefits   INTEGER,
    min_reputation INTEGER,
    shows_first    INTEGER NOT NULL DEFAULT 0,
    active         INTEGER,
    actor          TEXT NOT NULL DEFAULT 'usuario' CHECK (actor IN ('agente', 'usuario', 'sistema')),
    reason         TEXT NOT NULL DEFAULT '',
    created_at     TEXT NOT NULL,
    FOREIGN KEY (owner_id, criteria_id) REFERENCES search_criteria (owner_id, id)
) STRICT;
INSERT INTO search_criteria_history_new (id, owner_id, criteria_id, action, name, description, params, created_at)
    SELECT id, owner_id, criteria_id, action, name, description, params, created_at FROM search_criteria_history;
-- A última linha de cada critério é o estado atual dele: aí dá para saber se estava em uso.
UPDATE search_criteria_history_new SET active = (SELECT c.active FROM search_criteria c WHERE c.id = criteria_id)
    WHERE id IN (SELECT MAX(id) FROM search_criteria_history_new GROUP BY owner_id, criteria_id);
DROP TABLE search_criteria_history;
ALTER TABLE search_criteria_history_new RENAME TO search_criteria_history;
CREATE INDEX search_criteria_history_crit ON search_criteria_history (owner_id, criteria_id, id);

-- Notas de horário e benefícios. A de reputação é a quality_* que já existia. Sem nota e com
-- texto quer dizer "sem dado": o agente procurou e não achou.
ALTER TABLE jobs ADD COLUMN hours_score INTEGER CHECK (hours_score IS NULL OR hours_score BETWEEN 0 AND 10);
ALTER TABLE jobs ADD COLUMN hours_note TEXT NOT NULL DEFAULT '';
ALTER TABLE jobs ADD COLUMN hours_origin TEXT NOT NULL DEFAULT '';
ALTER TABLE jobs ADD COLUMN benefits_score INTEGER CHECK (benefits_score IS NULL OR benefits_score BETWEEN 0 AND 10);
ALTER TABLE jobs ADD COLUMN benefits_note TEXT NOT NULL DEFAULT '';
ALTER TABLE jobs ADD COLUMN benefits_origin TEXT NOT NULL DEFAULT '';
-- Critério de tamanho em que a empresa se encaixa: id do critério, 'outro' ou '' (não se sabe).
ALTER TABLE jobs ADD COLUMN company_size TEXT NOT NULL DEFAULT '';
ALTER TABLE jobs ADD COLUMN company_size_origin TEXT NOT NULL DEFAULT ''; -- quem informou
-- Notas e mínimos do dia em que a vaga entrou (JSON). Gravado uma vez, nunca reescrito.
ALTER TABLE jobs ADD COLUMN entry_decision TEXT NOT NULL DEFAULT '';
