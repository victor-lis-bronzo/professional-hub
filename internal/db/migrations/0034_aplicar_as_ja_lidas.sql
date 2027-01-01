-- Aplicar a mudança das escolhas nas vagas já lidas (issue #204, BR-050).
-- brought_back_at: o usuário devolveu a vaga cortada às novas, e o hub não a corta de novo.
-- cut_at: quando o hub cortou uma vaga já lida (vazio: cortada na leitura, em created_at).
-- posting: o que a plataforma informou em campo próprio, para o filtro ler a vaga de novo.
ALTER TABLE found_jobs ADD COLUMN brought_back_at TEXT NOT NULL DEFAULT '';
ALTER TABLE found_jobs ADD COLUMN cut_at TEXT NOT NULL DEFAULT '';
ALTER TABLE found_jobs ADD COLUMN posting TEXT NOT NULL DEFAULT '';

-- Nova que mudou depois de lida foi devolvida pelo usuário, com ou sem tipo de corte.
UPDATE found_jobs SET brought_back_at = updated_at WHERE state = 'nova' AND facts <> '' AND updated_at <> created_at;

-- achar a vaga lida de uma registrada sem varrer todas as do dono (issue #210)
CREATE INDEX found_jobs_owner_job ON found_jobs (owner_id, job_id);
