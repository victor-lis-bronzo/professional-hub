-- Vaga liberada pelo usuário apesar do mínimo (BR-038): o motivo fica na vaga, e ela deixa de
-- contar como "abaixo do mínimo". Vazio = não liberada.
ALTER TABLE jobs ADD COLUMN release_reason TEXT NOT NULL DEFAULT '';

-- As liberadas antes: vieram da lista para reavaliar e nasceram pela mão do usuário.
UPDATE jobs SET release_reason = COALESCE(
        NULLIF(CASE WHEN hours_origin = 'usuario' THEN hours_note END, ''),
        NULLIF(CASE WHEN benefits_origin = 'usuario' THEN benefits_note END, ''),
        NULLIF(CASE WHEN quality_origin = 'usuario' THEN quality_note END, ''),
        'liberada por você')
WHERE origin = 'agente'
  AND EXISTS (SELECT 1 FROM found_jobs f WHERE f.owner_id = jobs.owner_id AND f.job_id = jobs.id
              AND f.state = 'virou_vaga' AND f.compat_score IS NOT NULL)
  AND EXISTS (SELECT 1 FROM status_events e WHERE e.owner_id = jobs.owner_id AND e.entity_type = 'vaga'
              AND e.entity_id = jobs.id AND e.kind = 'situacao' AND e.from_status = '' AND e.actor = 'usuario');
