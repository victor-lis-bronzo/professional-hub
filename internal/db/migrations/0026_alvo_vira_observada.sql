-- A marca de empresa-alvo saiu (issue #174): quem era alvo passa a ser observada, com a
-- prioridade que já tinha. Só o usuário marcava alvo, então a mudança é dele.
-- A coluna is_target fica sem uso: o deploy que falha volta ao binário anterior, que a lê.
UPDATE companies SET watched = 1, watch_changed_by = 'usuario' WHERE is_target = 1 AND watched = 0;
