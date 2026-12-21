-- Lixeira (task #25): apagar pela UI esconde o item; ele só some de vez depois
-- da retenção (HUB_TRASH_RETENTION_DAYS) e pode ser restaurado até lá.
ALTER TABLE jobs ADD COLUMN deleted_at TEXT;
ALTER TABLE attachments ADD COLUMN deleted_at TEXT;
