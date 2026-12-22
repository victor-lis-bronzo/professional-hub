-- Auditoria de acessos e mudanças (task #24). Nunca guarda corpo de requisição,
-- argumentos de ferramentas, tokens ou conteúdo de documentos.
CREATE TABLE audit_log (
    id       TEXT PRIMARY KEY,
    owner_id TEXT NOT NULL,            -- "_sistema" para falhas de login (dono desconhecido)
    at       TEXT NOT NULL,
    origin   TEXT NOT NULL CHECK (origin IN ('mcp', 'api', 'login')),
    action   TEXT NOT NULL,            -- ferramenta MCP, ou "MÉTODO /caminho" na API
    outcome  TEXT NOT NULL,            -- ok | erro | negado
    remote   TEXT NOT NULL DEFAULT ''  -- endereço de rede de quem chamou
) STRICT;
CREATE INDEX audit_log_at ON audit_log (at);
CREATE INDEX audit_log_owner ON audit_log (owner_id, id);
