-- "Minha nota": a avaliação própria do usuário sobre a vaga (0 a 10), separada das notas
-- do agente (compatibilidade e qualidade da empresa). A justificativa é opcional.
ALTER TABLE jobs ADD COLUMN my_score INTEGER CHECK (my_score IS NULL OR my_score BETWEEN 0 AND 10);
ALTER TABLE jobs ADD COLUMN my_note TEXT NOT NULL DEFAULT '';
