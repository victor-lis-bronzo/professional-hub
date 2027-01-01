-- Vaga liberada pelo usuário apesar do mínimo (BR-038): o motivo fica na vaga, junto com os
-- pontos liberados ("horario beneficios "). Só esses pontos deixam de contar como "abaixo do mínimo".
ALTER TABLE jobs ADD COLUMN release_reason TEXT NOT NULL DEFAULT '';
ALTER TABLE jobs ADD COLUMN released_points TEXT NOT NULL DEFAULT '';

-- As liberadas antes: vieram da lista para reavaliar e nasceram pela mão do usuário. A recusa
-- guardada diz o que barrava ("horário 3, mínimo 7; ..."), e a liberação gravou o mesmo motivo
-- nesses pontos. Nota do usuário fora da recusa veio depois; com motivos diferentes não dá para
-- saber qual é o da liberação, e os pontos continuam barrando.
WITH pontos AS (
    SELECT owner_id, id, 'horario' AS ponto, 'horário' AS nome, hours_score AS nota, hours_note AS motivo, hours_origin AS origem FROM jobs
    UNION ALL
    SELECT owner_id, id, 'beneficios', 'benefícios', benefits_score, benefits_note, benefits_origin FROM jobs
    UNION ALL
    SELECT owner_id, id, 'qualidade', 'reputação', quality_score, quality_note, quality_origin FROM jobs
), liberados AS (
    SELECT p.owner_id, p.id, GROUP_CONCAT(p.ponto || ' ', '') AS pontos, MIN(p.motivo) AS motivo
    FROM pontos p
    JOIN found_jobs f ON f.owner_id = p.owner_id AND f.job_id = p.id AND f.state = 'virou_vaga' AND f.compat_score IS NOT NULL
    WHERE p.origem = 'usuario' AND instr('; ' || f.reason, '; ' || p.nome || ' ' || p.nota || ', mínimo ') > 0
      AND EXISTS (SELECT 1 FROM status_events e WHERE e.owner_id = p.owner_id AND e.entity_type = 'vaga'
                  AND e.entity_id = p.id AND e.kind = 'situacao' AND e.from_status = '' AND e.actor = 'usuario')
    GROUP BY p.owner_id, p.id
    HAVING COUNT(DISTINCT p.motivo) = 1
)
UPDATE jobs SET released_points = l.pontos, release_reason = l.motivo
FROM liberados l
WHERE jobs.owner_id = l.owner_id AND jobs.id = l.id AND jobs.origin = 'agente';
