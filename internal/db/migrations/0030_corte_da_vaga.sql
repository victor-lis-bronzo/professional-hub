-- Corte como dado (issue #202): o tipo do corte e se o título não diz a área (BR-047, BR-048).
-- Vagas já cortadas ficam sem tipo: o hub não adivinha.
ALTER TABLE found_jobs ADD COLUMN cut_kind TEXT NOT NULL DEFAULT '' CHECK (cut_kind IN ('', 'area', 'nivel', 'contrato', 'lugar'));
ALTER TABLE found_jobs ADD COLUMN in_doubt INTEGER NOT NULL DEFAULT 0 CHECK (in_doubt IN (0, 1));
