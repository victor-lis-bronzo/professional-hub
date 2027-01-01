-- A busca do dia guarda se cada página chegou a ser lida nela (tela-buscas): uma falha depois,
-- no mesmo dia, marca o problema sem transformar a busca em uma que não leu nada.
ALTER TABLE search_pages ADD COLUMN read_ok INTEGER NOT NULL DEFAULT 0 CHECK (read_ok IN (0, 1));
UPDATE search_pages SET read_ok = 1 WHERE problem <> 'failed' OR read_count > 0;
