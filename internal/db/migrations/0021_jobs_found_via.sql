-- Origem de descoberta da vaga (decisão 2026-12-30).
ALTER TABLE jobs ADD COLUMN found_via TEXT NOT NULL DEFAULT '' CHECK (found_via IN ('', 'coletor', 'watchlist', 'busca_aberta', 'manual', 'candidatura'));
