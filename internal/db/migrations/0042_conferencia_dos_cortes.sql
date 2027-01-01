-- Conferir 10 cortes (tela-conferir-cortes): o sorteio é feito uma vez por semana e guardado, com a
-- resposta de cada vaga. week é a segunda-feira da semana, no horário de São Paulo.
CREATE TABLE cut_checks (
    id          TEXT PRIMARY KEY,
    owner_id    TEXT NOT NULL,
    week        TEXT NOT NULL,
    created_at  TEXT NOT NULL,
    finished_at TEXT NOT NULL DEFAULT '', -- terminada: o convite só volta na semana seguinte
    UNIQUE (owner_id, week),
    UNIQUE (owner_id, id)
) STRICT;

CREATE TABLE cut_check_jobs (
    owner_id    TEXT NOT NULL,
    check_id    TEXT NOT NULL,
    found_id    TEXT NOT NULL,
    position    INTEGER NOT NULL,
    cut_kind    TEXT NOT NULL CHECK (cut_kind IN ('area', 'nivel', 'contrato', 'lugar')), -- o corte no sorteio
    answer      TEXT NOT NULL DEFAULT '' CHECK (answer IN ('', 'certo', 'errado')),
    answered_at TEXT NOT NULL DEFAULT '',
    PRIMARY KEY (owner_id, check_id, found_id),
    FOREIGN KEY (owner_id, check_id) REFERENCES cut_checks (owner_id, id),
    FOREIGN KEY (owner_id, found_id) REFERENCES found_jobs (owner_id, id)
) STRICT;
