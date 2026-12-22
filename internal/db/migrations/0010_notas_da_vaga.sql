-- Notas da vaga (0 a 10), cada uma com justificativa obrigatória:
--  - compatibilidade: o quanto a vaga bate com o perfil e o critério de busca;
--  - qualidade: o quanto a empresa parece boa de trabalhar, só com base em evidência
--    (avaliações de funcionários, página da vaga, site da empresa).
-- NULL = ainda sem nota. A origem diz quem deu a nota ('agente' ou 'usuario').
ALTER TABLE jobs ADD COLUMN compat_score INTEGER CHECK (compat_score IS NULL OR compat_score BETWEEN 0 AND 10);
ALTER TABLE jobs ADD COLUMN compat_note TEXT NOT NULL DEFAULT '';
ALTER TABLE jobs ADD COLUMN compat_origin TEXT NOT NULL DEFAULT '';
ALTER TABLE jobs ADD COLUMN quality_score INTEGER CHECK (quality_score IS NULL OR quality_score BETWEEN 0 AND 10);
ALTER TABLE jobs ADD COLUMN quality_note TEXT NOT NULL DEFAULT '';
ALTER TABLE jobs ADD COLUMN quality_origin TEXT NOT NULL DEFAULT '';
