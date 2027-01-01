-- Busca feita pelo Claude (issue #220, REQ-011): o que o hub entregou em cada pedido e o que o
-- agente respondeu. É por aqui que o limite de 25 por pedido é contado e que a busca sabe
-- quantas foram para decidir e quantas não servem. left_count são as que ficaram para depois,
-- contadas na última chamada do pedido. Vazio, outcome é a vaga sem resposta.
ALTER TABLE searches ADD COLUMN left_count INTEGER NOT NULL DEFAULT 0;

CREATE TABLE search_offers (
    owner_id    TEXT NOT NULL,
    search_id   TEXT NOT NULL,
    found_id    TEXT NOT NULL,
    outcome     TEXT NOT NULL DEFAULT '' CHECK (outcome IN ('', 'sugerida', 'nao_serve')),
    state       TEXT NOT NULL DEFAULT '',
    answered_at TEXT NOT NULL DEFAULT '',
    PRIMARY KEY (owner_id, search_id, found_id),
    FOREIGN KEY (owner_id, found_id) REFERENCES found_jobs (owner_id, id),
    FOREIGN KEY (owner_id, search_id) REFERENCES searches (owner_id, id)
) STRICT;
