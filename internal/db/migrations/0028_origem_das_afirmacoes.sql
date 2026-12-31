-- Origem das afirmações do currículo (issue #196, BR-045): de onde cada frase saiu no
-- Perfil e o que mudou em relação ao currículo base. Candidaturas já existentes ficam
-- com as duas listas vazias.
ALTER TABLE applications ADD COLUMN cv_origins TEXT NOT NULL DEFAULT '[]';
ALTER TABLE applications ADD COLUMN cv_changes TEXT NOT NULL DEFAULT '[]';
