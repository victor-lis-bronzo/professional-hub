-- Termos que "poderiam estar" no currículo (a vaga pede e o usuário está
-- estudando): o usuário escolhe incluir ou deixar fora. Como a lacuna aceita,
-- a escolha segue valendo quando o currículo muda.
CREATE TABLE ats_term_choices (
    owner_id       TEXT NOT NULL,
    application_id TEXT NOT NULL,
    term_key       TEXT NOT NULL,
    choice         TEXT NOT NULL CHECK (choice IN ('incluir', 'fora')),
    chosen_at      TEXT NOT NULL,
    PRIMARY KEY (owner_id, application_id, term_key),
    FOREIGN KEY (owner_id, application_id) REFERENCES applications (owner_id, id) ON DELETE CASCADE
) STRICT;
