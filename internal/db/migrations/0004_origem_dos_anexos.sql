-- Origem dos anexos e links: quem os adicionou (task #15).
ALTER TABLE attachments ADD COLUMN origin TEXT NOT NULL DEFAULT 'usuario' CHECK (origin IN ('agente', 'usuario', 'sistema'));
