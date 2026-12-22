-- Local da vaga como o anúncio informa (cidade/UF, "Remoto"...). Texto livre, opcional.
ALTER TABLE jobs ADD COLUMN location TEXT NOT NULL DEFAULT '';
