-- Varrida nas empresas (issue #228). found_by diz quem achou a vaga lida: vazio, o hub;
-- 'claude', o agente, em uma varrida. search_companies são as empresas sugeridas em cada
-- varrida; company_id não é chave estrangeira, porque a empresa pode ser unida a outra.
ALTER TABLE found_jobs ADD COLUMN found_by TEXT NOT NULL DEFAULT '' CHECK (found_by IN ('', 'claude'));

CREATE TABLE search_companies (
    owner_id   TEXT NOT NULL,
    search_id  TEXT NOT NULL,
    company_id TEXT NOT NULL,
    PRIMARY KEY (owner_id, search_id, company_id),
    FOREIGN KEY (owner_id, search_id) REFERENCES searches (owner_id, id)
) STRICT;
