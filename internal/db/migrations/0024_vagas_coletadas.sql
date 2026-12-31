-- Vagas lidas pelo coletor (issue #107): de qual fonte vieram e a ficha do anúncio.
-- source_id é nulo para as vagas que não vieram dele, e volta a ser nulo se a fonte for
-- apagada: a vaga continua valendo. facts é o JSON da ficha, ou vazio.
ALTER TABLE found_jobs ADD COLUMN source_id TEXT REFERENCES company_sources (id) ON DELETE SET NULL;
ALTER TABLE found_jobs ADD COLUMN facts TEXT NOT NULL DEFAULT '';
