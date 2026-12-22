-- Credenciais (task #18): tokens de API dos clientes MCP e sessões da UI.
-- Só o hash SHA-256 do segredo é guardado; o segredo aparece uma única vez.
CREATE TABLE api_tokens (
    id           TEXT PRIMARY KEY,
    owner_id     TEXT NOT NULL,
    kind         TEXT NOT NULL CHECK (kind IN ('api', 'sessao')),
    name         TEXT NOT NULL,
    scopes       TEXT NOT NULL DEFAULT '',   -- separados por espaço
    token_hash   TEXT NOT NULL UNIQUE,
    created_at   TEXT NOT NULL,
    expires_at   TEXT NOT NULL,
    revoked_at   TEXT,
    last_used_at TEXT,
    mfa_at       TEXT                        -- último MFA confirmado (sessões)
) STRICT;
CREATE INDEX api_tokens_owner ON api_tokens (owner_id, id);
