-- Andamento do currículo pedido (issue #194, BR-046): uma linha por vaga, com o último
-- aviso do agente. "parou" não é guardado: sai de "fazendo" sem notícia há 30 minutos.
CREATE TABLE resume_progress (
    owner_id   TEXT NOT NULL,
    job_id     TEXT NOT NULL,
    state      TEXT NOT NULL CHECK (state IN ('fazendo', 'nao_deu_certo', 'anuncio_fora_do_ar')),
    reason     TEXT NOT NULL DEFAULT '',
    started_at TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    PRIMARY KEY (owner_id, job_id),
    FOREIGN KEY (owner_id, job_id) REFERENCES jobs (owner_id, id) ON DELETE CASCADE
) STRICT;
