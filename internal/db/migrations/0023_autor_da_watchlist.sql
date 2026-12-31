-- Quem mudou por último a observação da empresa e a ativação da fonte (issue #137).
-- Vazio: mudança anterior a esta versão, autor desconhecido.
ALTER TABLE companies ADD COLUMN watch_changed_by TEXT NOT NULL DEFAULT '' CHECK (watch_changed_by IN ('', 'agente', 'usuario'));
ALTER TABLE company_sources ADD COLUMN active_changed_by TEXT NOT NULL DEFAULT '' CHECK (active_changed_by IN ('', 'agente', 'usuario'));
