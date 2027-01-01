-- Horário da busca (issue #239, BR-058): um ou dois por dono, em hora cheia de São Paulo, como
-- "06:00,18:00". Sem linha, 6h. since diz, na mesma ordem, desde quando vale cada hora (vazio,
-- desde sempre): horário anterior a isso não é busca atrasada. changed_at é a última troca.
CREATE TABLE search_times (
    owner_id   TEXT PRIMARY KEY,
    times      TEXT NOT NULL,
    since      TEXT NOT NULL,
    changed_at TEXT NOT NULL,
    changed_by TEXT NOT NULL CHECK (changed_by IN ('usuario', 'agente'))
) STRICT;

-- Cada horário é uma busca: day passa a dizer a hora ('2026-12-30T06'). As que existem são
-- todas das 6h.
UPDATE searches SET day = day || 'T06' WHERE day <> '';
