-- A modalidade de cada vaga de um e-mail, que a tela dos alertas mostra junto do lugar. As vagas
-- recebidas antes ficam sem.
ALTER TABLE email_message_jobs ADD COLUMN work_mode TEXT NOT NULL DEFAULT '';
