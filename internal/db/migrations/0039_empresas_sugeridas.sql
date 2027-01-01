-- Empresas sugeridas pelo Claude (BR-054 e BR-055). suggestion: vazio, 'sugerida', 'aceita' ou
-- 'recusada'. refused_at fica mesmo se o usuário adicionar a empresa depois: ela não volta a ser
-- sugerida. suggestion_new: a sugestão criou o cadastro. suggestion_choice identifica a última
-- escolha, para o desfazer não apagar outra; suggestion_source é a página ligada por ela.
ALTER TABLE companies ADD COLUMN suggestion TEXT NOT NULL DEFAULT '';
ALTER TABLE companies ADD COLUMN suggestion_reason TEXT NOT NULL DEFAULT '';
ALTER TABLE companies ADD COLUMN suggestion_page TEXT NOT NULL DEFAULT '';
ALTER TABLE companies ADD COLUMN suggested_at TEXT NOT NULL DEFAULT '';
ALTER TABLE companies ADD COLUMN suggestion_new INTEGER NOT NULL DEFAULT 0;
ALTER TABLE companies ADD COLUMN suggestion_choice TEXT NOT NULL DEFAULT '';
ALTER TABLE companies ADD COLUMN suggestion_source TEXT NOT NULL DEFAULT '';
ALTER TABLE companies ADD COLUMN refused_at TEXT NOT NULL DEFAULT '';
