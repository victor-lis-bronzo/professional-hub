-- Revisão de ATS do currículo (issue #67). Regras: BR-029 a BR-031.
-- Cada parte vale só para a versão do currículo (cv_version) em que foi feita.
CREATE TABLE ats_reviews (
    owner_id       TEXT NOT NULL,
    application_id TEXT NOT NULL,
    author         TEXT NOT NULL DEFAULT '', -- credencial que gravou o currículo atual
    agent_version  TEXT NOT NULL DEFAULT '',
    agent_data     TEXT NOT NULL DEFAULT '', -- JSON do que o agente achou
    agent_by       TEXT NOT NULL DEFAULT '',
    agent_at       TEXT NOT NULL DEFAULT '',
    file_version   TEXT NOT NULL DEFAULT '',
    file_data      TEXT NOT NULL DEFAULT '', -- JSON do que o navegador conferiu no PDF
    file_at        TEXT NOT NULL DEFAULT '',
    PRIMARY KEY (owner_id, application_id),
    FOREIGN KEY (owner_id, application_id) REFERENCES applications (owner_id, id) ON DELETE CASCADE
) STRICT;

-- Lacunas que o usuário aceitou. É um fato sobre ele naquela vaga: segue valendo
-- quando o currículo muda e é revisado de novo.
CREATE TABLE ats_accepted_gaps (
    owner_id       TEXT NOT NULL,
    application_id TEXT NOT NULL,
    criterion      TEXT NOT NULL,
    term_key       TEXT NOT NULL,
    accepted_at    TEXT NOT NULL,
    PRIMARY KEY (owner_id, application_id, criterion, term_key),
    FOREIGN KEY (owner_id, application_id) REFERENCES applications (owner_id, id) ON DELETE CASCADE
) STRICT;
