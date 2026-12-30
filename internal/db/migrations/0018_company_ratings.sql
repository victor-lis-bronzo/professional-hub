-- Notas na empresa (decisão 2026-12-30): horário, benefícios e reputação passam
-- da vaga para a empresa (histórico append-only em company_ratings). As colunas
-- correspondentes em jobs ficam como exceção daquela vaga quando o usuário deu
-- uma nota diferente da nota da empresa.
ALTER TABLE companies ADD COLUMN size TEXT NOT NULL DEFAULT '';
ALTER TABLE companies ADD COLUMN size_origin TEXT NOT NULL DEFAULT '';
ALTER TABLE companies ADD COLUMN my_score INTEGER CHECK (my_score IS NULL OR my_score BETWEEN 0 AND 10);
ALTER TABLE companies ADD COLUMN my_note TEXT NOT NULL DEFAULT '';
ALTER TABLE companies ADD COLUMN is_target INTEGER NOT NULL DEFAULT 0 CHECK (is_target IN (0, 1));

-- Histórico append-only das notas da empresa por ponto (horário, benefícios, reputação).
CREATE TABLE company_ratings (
    id         TEXT PRIMARY KEY,
    owner_id   TEXT NOT NULL,
    company_id TEXT NOT NULL,
    kind       TEXT NOT NULL CHECK (kind IN ('horario', 'beneficios', 'qualidade')),
    score      INTEGER CHECK (score IS NULL OR score BETWEEN 0 AND 10),
    note       TEXT NOT NULL DEFAULT '',
    origin     TEXT NOT NULL CHECK (origin IN ('agente', 'usuario')),
    scope      TEXT NOT NULL CHECK (scope IN ('geral', 'ti', 'outro_setor', 'nao_se_sabe')),
    created_at TEXT NOT NULL,
    UNIQUE (owner_id, id),
    FOREIGN KEY (owner_id, company_id) REFERENCES companies (owner_id, id)
) STRICT;
CREATE INDEX company_ratings_owner_company_kind ON company_ratings (owner_id, company_id, kind, created_at);

-- Migração de dados: por empresa e ponto, prefere nota de origem 'usuario' (vaga
-- criada mais recentemente); senão, a nota da vaga criada mais recentemente que
-- tenha score ou note. Vagas na lixeira (deleted_at) são ignoradas.

-- Horário
INSERT INTO company_ratings (id, owner_id, company_id, kind, score, note, origin, scope, created_at)
SELECT 'mig-' || id || '-horario',
       owner_id,
       company_id,
       'horario',
       hours_score,
       hours_note,
       CASE WHEN hours_origin = 'usuario' THEN 'usuario' ELSE 'agente' END,
       'nao_se_sabe',
       updated_at
FROM (
    SELECT id, owner_id, company_id, hours_score, hours_note, hours_origin, updated_at,
           ROW_NUMBER() OVER (
               PARTITION BY owner_id, company_id
               ORDER BY CASE WHEN hours_origin = 'usuario' THEN 0 ELSE 1 END,
                        created_at DESC,
                        id DESC
           ) AS rn
    FROM jobs
    WHERE deleted_at IS NULL
      AND (hours_score IS NOT NULL OR hours_note <> '')
) AS chosen
WHERE rn = 1;

-- Benefícios
INSERT INTO company_ratings (id, owner_id, company_id, kind, score, note, origin, scope, created_at)
SELECT 'mig-' || id || '-beneficios',
       owner_id,
       company_id,
       'beneficios',
       benefits_score,
       benefits_note,
       CASE WHEN benefits_origin = 'usuario' THEN 'usuario' ELSE 'agente' END,
       'nao_se_sabe',
       updated_at
FROM (
    SELECT id, owner_id, company_id, benefits_score, benefits_note, benefits_origin, updated_at,
           ROW_NUMBER() OVER (
               PARTITION BY owner_id, company_id
               ORDER BY CASE WHEN benefits_origin = 'usuario' THEN 0 ELSE 1 END,
                        created_at DESC,
                        id DESC
           ) AS rn
    FROM jobs
    WHERE deleted_at IS NULL
      AND (benefits_score IS NOT NULL OR benefits_note <> '')
) AS chosen
WHERE rn = 1;

-- Qualidade (reputação)
INSERT INTO company_ratings (id, owner_id, company_id, kind, score, note, origin, scope, created_at)
SELECT 'mig-' || id || '-qualidade',
       owner_id,
       company_id,
       'qualidade',
       quality_score,
       quality_note,
       CASE WHEN quality_origin = 'usuario' THEN 'usuario' ELSE 'agente' END,
       'nao_se_sabe',
       updated_at
FROM (
    SELECT id, owner_id, company_id, quality_score, quality_note, quality_origin, updated_at,
           ROW_NUMBER() OVER (
               PARTITION BY owner_id, company_id
               ORDER BY CASE WHEN quality_origin = 'usuario' THEN 0 ELSE 1 END,
                        created_at DESC,
                        id DESC
           ) AS rn
    FROM jobs
    WHERE deleted_at IS NULL
      AND (quality_score IS NOT NULL OR quality_note <> '')
) AS chosen
WHERE rn = 1;

-- Limpa as colunas das vagas, mantendo como exceção apenas notas do usuário cujo
-- score diverge da nota escolhida para a empresa.
UPDATE jobs
SET hours_score = NULL, hours_note = '', hours_origin = ''
WHERE deleted_at IS NULL
  AND (hours_score IS NOT NULL OR hours_note <> '' OR hours_origin <> '')
  AND NOT (
      hours_origin = 'usuario'
      AND EXISTS (
          SELECT 1 FROM company_ratings r
          WHERE r.owner_id = jobs.owner_id
            AND r.company_id = jobs.company_id
            AND r.kind = 'horario'
            AND COALESCE(r.score, -1) <> COALESCE(jobs.hours_score, -1)
      )
  );

UPDATE jobs
SET benefits_score = NULL, benefits_note = '', benefits_origin = ''
WHERE deleted_at IS NULL
  AND (benefits_score IS NOT NULL OR benefits_note <> '' OR benefits_origin <> '')
  AND NOT (
      benefits_origin = 'usuario'
      AND EXISTS (
          SELECT 1 FROM company_ratings r
          WHERE r.owner_id = jobs.owner_id
            AND r.company_id = jobs.company_id
            AND r.kind = 'beneficios'
            AND COALESCE(r.score, -1) <> COALESCE(jobs.benefits_score, -1)
      )
  );

UPDATE jobs
SET quality_score = NULL, quality_note = '', quality_origin = ''
WHERE deleted_at IS NULL
  AND (quality_score IS NOT NULL OR quality_note <> '' OR quality_origin <> '')
  AND NOT (
      quality_origin = 'usuario'
      AND EXISTS (
          SELECT 1 FROM company_ratings r
          WHERE r.owner_id = jobs.owner_id
            AND r.company_id = jobs.company_id
            AND r.kind = 'qualidade'
            AND COALESCE(r.score, -1) <> COALESCE(jobs.quality_score, -1)
      )
  );

-- Copia porte da empresa (company_size / company_size_origin) com a mesma regra.
UPDATE companies
SET size = (
        SELECT j.company_size
        FROM jobs j
        WHERE j.owner_id = companies.owner_id
          AND j.company_id = companies.id
          AND j.deleted_at IS NULL
          AND j.company_size <> ''
        ORDER BY CASE WHEN j.company_size_origin = 'usuario' THEN 0 ELSE 1 END,
                 j.created_at DESC,
                 j.id DESC
        LIMIT 1
    ),
    size_origin = (
        SELECT j.company_size_origin
        FROM jobs j
        WHERE j.owner_id = companies.owner_id
          AND j.company_id = companies.id
          AND j.deleted_at IS NULL
          AND j.company_size <> ''
        ORDER BY CASE WHEN j.company_size_origin = 'usuario' THEN 0 ELSE 1 END,
                 j.created_at DESC,
                 j.id DESC
        LIMIT 1
    )
WHERE EXISTS (
    SELECT 1 FROM jobs j
    WHERE j.owner_id = companies.owner_id
      AND j.company_id = companies.id
      AND j.deleted_at IS NULL
      AND j.company_size <> ''
);
