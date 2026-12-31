-- O prazo do coletor é só dele (issue #108): collected_at é a última leitura que ele
-- tentou, e collect_failed diz se ela falhou. Sem isso, a verificação que o agente registra
-- em last_checked_at adiaria a próxima leitura do hub.
ALTER TABLE company_sources ADD COLUMN collected_at TEXT NOT NULL DEFAULT '';
ALTER TABLE company_sources ADD COLUMN collect_failed INTEGER NOT NULL DEFAULT 0 CHECK (collect_failed IN (0, 1));
