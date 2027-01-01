-- Última leitura boa de cada página de vagas (tela-acompanhadas): a falha não a apaga.
-- Nas páginas já lidas, só a que deu certo e foi até o fim na última vez ganha a data.
ALTER TABLE company_sources ADD COLUMN last_ok_at TEXT NOT NULL DEFAULT '';
UPDATE company_sources SET last_ok_at = last_checked_at WHERE last_result = 'ok' AND partial = 0;
