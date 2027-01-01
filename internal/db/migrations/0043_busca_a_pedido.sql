-- Busca a pedido (issue #238, BR-057). asked_by diz quem pediu ('usuario' ou 'agente'; vazio, a
-- busca do horário ou outro tipo) e a busca a pedido fica com day vazio, fora da busca do dia.
-- state: 'running' enquanto o hub lê, 'stopped' quando parou no meio. finished_at é o fim da
-- última leitura inteira (a do horário ou a pedido), de onde contam os 15 minutos; "Testar
-- agora" não o muda.
ALTER TABLE searches ADD COLUMN asked_by TEXT NOT NULL DEFAULT '' CHECK (asked_by IN ('', 'usuario', 'agente'));
ALTER TABLE searches ADD COLUMN state TEXT NOT NULL DEFAULT '' CHECK (state IN ('', 'running', 'stopped'));
ALTER TABLE searches ADD COLUMN finished_at TEXT NOT NULL DEFAULT '';
UPDATE searches SET finished_at = ended_at WHERE kind = 'hub';
