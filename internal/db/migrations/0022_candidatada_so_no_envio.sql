-- Corrige as vagas que viraram candidatadas ao registrar a candidatura, sem nenhum
-- envio (BR-040): voltam à situação que tinham antes; as que nasceram com a
-- candidatura vão para revisar. O histórico antigo fica, e a correção entra nele.
INSERT INTO status_events (id, owner_id, entity_type, entity_id, kind, from_status, to_status, actor, note, created_at)
SELECT COALESCE((SELECT MAX(e.id) FROM status_events e
                 WHERE e.owner_id = j.owner_id AND e.entity_type = 'vaga' AND e.entity_id = j.id), j.id) || '-0022',
       j.owner_id, 'vaga', j.id, 'situacao', 'candidatada',
       COALESCE((SELECT NULLIF(e.from_status, '') FROM status_events e
                 WHERE e.owner_id = j.owner_id AND e.entity_type = 'vaga' AND e.entity_id = j.id
                   AND e.kind = 'situacao' AND e.to_status = 'candidatada'
                 ORDER BY e.id DESC LIMIT 1), 'para_revisar'),
       'sistema', 'a candidatura ainda não foi enviada',
       REPLACE(SUBSTR(CAST(CURRENT_TIMESTAMP AS TEXT), 1, 19), ' ', 'T') || 'Z'
FROM jobs j
WHERE j.status = 'candidatada'
  AND NOT EXISTS (SELECT 1 FROM applications a
                  WHERE a.owner_id = j.owner_id AND a.job_id = j.id
                    AND (a.sent_at <> '' OR a.status NOT IN ('pendente', 'arquivada')));

-- O motivo do descarte tinha sido apagado junto: volta do histórico (o que o usuário
-- escreveu ou, sem ele, o que o agente sugeriu).
UPDATE jobs SET
    status = (SELECT f.to_status FROM status_events f
              WHERE f.owner_id = jobs.owner_id AND f.entity_type = 'vaga' AND f.entity_id = jobs.id AND f.id LIKE '%-0022'),
    discard_reason = CASE WHEN EXISTS (SELECT 1 FROM status_events f
              WHERE f.owner_id = jobs.owner_id AND f.entity_type = 'vaga' AND f.entity_id = jobs.id AND f.id LIKE '%-0022' AND f.to_status = 'descartada')
        THEN COALESCE(
            (SELECT NULLIF(e.note, '') FROM status_events e
             WHERE e.owner_id = jobs.owner_id AND e.entity_type = 'vaga' AND e.entity_id = jobs.id
               AND e.kind = 'situacao' AND e.to_status = 'descartada' AND e.id NOT LIKE '%-0022' ORDER BY e.id DESC LIMIT 1),
            (SELECT e.note FROM status_events e
             WHERE e.owner_id = jobs.owner_id AND e.entity_type = 'vaga' AND e.entity_id = jobs.id
               AND e.kind = 'descarte_sugerido' ORDER BY e.id DESC LIMIT 1),
            '')
        ELSE discard_reason END,
    updated_at = REPLACE(SUBSTR(CAST(CURRENT_TIMESTAMP AS TEXT), 1, 19), ' ', 'T') || 'Z'
WHERE EXISTS (SELECT 1 FROM status_events f
              WHERE f.owner_id = jobs.owner_id AND f.entity_type = 'vaga' AND f.entity_id = jobs.id AND f.id LIKE '%-0022');
