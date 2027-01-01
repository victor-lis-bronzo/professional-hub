-- Resumo da vaga nova, montado por regra quando ela é guardada (resumo-e-ordem-das-novas).
-- Vazio nas vagas lidas antes: o resumo delas é montado na hora de mostrar.
ALTER TABLE found_jobs ADD COLUMN summary TEXT NOT NULL DEFAULT '';
