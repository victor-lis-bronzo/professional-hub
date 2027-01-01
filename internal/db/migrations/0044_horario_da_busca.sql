-- Horário da busca (issue #239, BR-058): um ou dois por dono, em hora cheia de São Paulo, como
-- "06:00,18:00". Sem linha, 6h. changed_at é de quando vale a escolha: horário anterior a ele não
-- é busca atrasada.
CREATE TABLE search_times (
    owner_id   TEXT PRIMARY KEY,
    times      TEXT NOT NULL,
    changed_at TEXT NOT NULL,
    changed_by TEXT NOT NULL CHECK (changed_by IN ('usuario', 'agente'))
) STRICT;

-- Cada horário é uma busca: day passa a dizer a hora ('2026-12-30T06'). As que existem são
-- todas das 6h.
UPDATE searches SET day = day || 'T06' WHERE day <> '';
