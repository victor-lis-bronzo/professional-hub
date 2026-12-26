-- Login OAuth no MCP (issue #54), para clientes que não aceitam token fixo.
-- Segredos, códigos e tokens são guardados só como hash SHA-256.
CREATE TABLE oauth_clients (
    id           TEXT PRIMARY KEY,   -- client_id
    owner_id     TEXT NOT NULL,
    name         TEXT NOT NULL,
    secret_hash  TEXT NOT NULL,
    redirect_uri TEXT NOT NULL,      -- comparada por igualdade exata
    scopes       TEXT NOT NULL,      -- o máximo que o cliente pode receber
    created_at   TEXT NOT NULL,
    revoked_at   TEXT
) STRICT;
CREATE INDEX oauth_clients_owner ON oauth_clients (owner_id, id);

-- Uma autorização do usuário. O código, de uso único, nasce com ela; os tokens
-- emitidos a partir dele caem juntos quando ela é revogada.
CREATE TABLE oauth_grants (
    id              TEXT PRIMARY KEY,
    owner_id        TEXT NOT NULL,
    client_id       TEXT NOT NULL REFERENCES oauth_clients (id),
    scopes          TEXT NOT NULL,
    redirect_uri    TEXT NOT NULL,
    challenge       TEXT NOT NULL,   -- PKCE S256
    code_hash       TEXT NOT NULL UNIQUE,
    code_expires_at TEXT NOT NULL,
    code_used_at    TEXT,
    created_at      TEXT NOT NULL,
    revoked_at      TEXT
) STRICT;
CREATE INDEX oauth_grants_client ON oauth_grants (owner_id, client_id);

CREATE TABLE oauth_tokens (
    id           TEXT PRIMARY KEY,
    owner_id     TEXT NOT NULL,
    grant_id     TEXT NOT NULL REFERENCES oauth_grants (id) ON DELETE CASCADE,
    kind         TEXT NOT NULL CHECK (kind IN ('acesso', 'renovacao')),
    scopes       TEXT NOT NULL,
    token_hash   TEXT NOT NULL UNIQUE,
    created_at   TEXT NOT NULL,
    expires_at   TEXT NOT NULL,
    last_used_at TEXT
) STRICT;
CREATE INDEX oauth_tokens_grant ON oauth_tokens (grant_id);
