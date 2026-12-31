-- Leitura que não chegou ao fim da lista (BR-051, issue #206). Fica em colunas novas porque
-- o CHECK de last_result não aceita outro valor, e recriar a tabela soltaria as vagas da
-- fonte. announced_count é quantas vagas a página anuncia; 0, não se sabe.
ALTER TABLE company_sources ADD COLUMN partial INTEGER NOT NULL DEFAULT 0 CHECK (partial IN (0, 1));
ALTER TABLE company_sources ADD COLUMN announced_count INTEGER NOT NULL DEFAULT 0 CHECK (announced_count >= 0);
