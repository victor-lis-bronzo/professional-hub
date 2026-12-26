-- Perfil profissional (issue #61): categorias, itens, histórico, importações e
-- dúvidas do agente. Tudo com dono (R6). Regras: BR-025 a BR-028.
CREATE TABLE profile_categories (
    id          TEXT PRIMARY KEY,
    owner_id    TEXT NOT NULL,
    slug        TEXT NOT NULL, -- não muda ao renomear: é por ele que o agente acha a categoria
    name        TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    builtin     INTEGER NOT NULL DEFAULT 0 CHECK (builtin IN (0, 1)),
    hidden      INTEGER NOT NULL DEFAULT 0 CHECK (hidden IN (0, 1)),
    position    INTEGER NOT NULL,
    created_at  TEXT NOT NULL,
    updated_at  TEXT NOT NULL,
    UNIQUE (owner_id, id),
    UNIQUE (owner_id, slug)
) STRICT;

-- Cada gravação do agente pertence a uma importação, que pode ser desfeita inteira.
CREATE TABLE profile_imports (
    id         TEXT PRIMARY KEY,
    owner_id   TEXT NOT NULL,
    label      TEXT NOT NULL,
    created_at TEXT NOT NULL,
    undone_at  TEXT,
    UNIQUE (owner_id, id)
) STRICT;

CREATE TABLE profile_items (
    id          TEXT PRIMARY KEY,
    owner_id    TEXT NOT NULL,
    category_id TEXT NOT NULL,
    ref         TEXT NOT NULL, -- identificação estável: importar de novo não duplica
    ref_hash    TEXT NOT NULL,
    auto_ref    INTEGER NOT NULL DEFAULT 0 CHECK (auto_ref IN (0, 1)), -- a referência saiu do título
    title       TEXT NOT NULL,
    body        TEXT NOT NULL DEFAULT '',
    proof       TEXT NOT NULL DEFAULT '',
    source      TEXT NOT NULL DEFAULT '',
    status      TEXT NOT NULL CHECK (status IN ('confirmado', 'medido', 'falta_confirmar')),
    visibility  TEXT NOT NULL CHECK (visibility IN ('publico', 'curriculo', 'interno')),
    origin      TEXT NOT NULL CHECK (origin IN ('agente', 'usuario')),
    undone      INTEGER NOT NULL DEFAULT 0 CHECK (undone IN (0, 1)), -- na lixeira por importação desfeita
    created_at  TEXT NOT NULL,
    updated_at  TEXT NOT NULL,
    deleted_at  TEXT,
    UNIQUE (owner_id, id),
    UNIQUE (owner_id, ref),
    FOREIGN KEY (owner_id, category_id) REFERENCES profile_categories (owner_id, id)
) STRICT;
CREATE INDEX profile_items_category ON profile_items (owner_id, category_id);

-- Como o item ficou depois de cada mudança.
CREATE TABLE profile_item_history (
    id          TEXT PRIMARY KEY,
    owner_id    TEXT NOT NULL,
    item_id     TEXT NOT NULL,
    import_id   TEXT NOT NULL DEFAULT '',
    action      TEXT NOT NULL CHECK (action IN ('criado', 'editado', 'lixeira', 'restaurado', 'desfeito')),
    actor       TEXT NOT NULL CHECK (actor IN ('agente', 'usuario')),
    category_id TEXT NOT NULL,
    title       TEXT NOT NULL,
    body        TEXT NOT NULL,
    proof       TEXT NOT NULL,
    source      TEXT NOT NULL,
    status      TEXT NOT NULL,
    visibility  TEXT NOT NULL,
    origin      TEXT NOT NULL,
    created_at  TEXT NOT NULL,
    FOREIGN KEY (owner_id, item_id) REFERENCES profile_items (owner_id, id)
) STRICT;
CREATE INDEX profile_item_history_item ON profile_item_history (owner_id, item_id, id);
CREATE INDEX profile_item_history_import ON profile_item_history (owner_id, import_id);

-- O que o agente não muda sozinho (BR-026, BR-028).
CREATE TABLE profile_questions (
    id          TEXT PRIMARY KEY,
    owner_id    TEXT NOT NULL,
    kind        TEXT NOT NULL CHECK (kind IN ('conflito', 'visibilidade', 'numero', 'categoria')),
    subject     TEXT NOT NULL, -- item (ref) ou categoria de que trata
    fingerprint TEXT NOT NULL, -- proposta: recusada, não volta
    item_id     TEXT,
    import_id   TEXT NOT NULL DEFAULT '',
    reason      TEXT NOT NULL DEFAULT '',
    proposal    TEXT NOT NULL, -- esvaziada ao responder: só a marca fica
    state       TEXT NOT NULL CHECK (state IN ('aberta', 'aceita', 'recusada', 'cancelada')),
    created_at  TEXT NOT NULL,
    answered_at TEXT,
    UNIQUE (owner_id, id),
    FOREIGN KEY (owner_id, item_id) REFERENCES profile_items (owner_id, id)
) STRICT;
CREATE INDEX profile_questions_subject ON profile_questions (owner_id, subject, state);

-- Itens que o usuário apagou de vez: só a marca, para uma importação não os trazer de volta.
CREATE TABLE profile_discarded (
    owner_id TEXT NOT NULL,
    ref_hash TEXT NOT NULL,
    PRIMARY KEY (owner_id, ref_hash)
) STRICT;
