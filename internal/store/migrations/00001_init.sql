-- +goose Up
CREATE TABLE accounts (
    id          INTEGER PRIMARY KEY,
    provider    TEXT     NOT NULL CHECK (provider IN ('gmail', 'outlook')),
    email       TEXT     NOT NULL,
    token_blob  BLOB     NOT NULL,           -- oauth2.Token JSON, AES-256-GCM
    scopes      TEXT     NOT NULL DEFAULT '',
    created_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (provider, email)
);

CREATE TABLE sync_state (
    account_id     INTEGER  PRIMARY KEY REFERENCES accounts (id) ON DELETE CASCADE,
    cursor         TEXT,                     -- Gmail historyId | Outlook JSON {folderId: deltaLink}
    status         TEXT     NOT NULL DEFAULT 'idle' CHECK (status IN ('idle', 'running', 'error')),
    progress       INTEGER  NOT NULL DEFAULT 0,
    total          INTEGER  NOT NULL DEFAULT 0,
    last_error     TEXT,
    last_synced_at DATETIME
);

CREATE TABLE senders (
    id                 INTEGER PRIMARY KEY,
    account_id         INTEGER NOT NULL REFERENCES accounts (id) ON DELETE CASCADE,
    address            TEXT    NOT NULL,     -- lower-cased
    display_name       TEXT,
    domain             TEXT    NOT NULL,
    list_id            TEXT,
    unsubscribe_http   TEXT,
    unsubscribe_mailto TEXT,
    one_click          BOOLEAN NOT NULL DEFAULT 0,
    newsletter_score   REAL    NOT NULL DEFAULT 0,
    is_newsletter      BOOLEAN NOT NULL DEFAULT 0,
    user_override      TEXT CHECK (user_override IN ('newsletter', 'not_newsletter')),
    status             TEXT    NOT NULL DEFAULT 'active'
        CHECK (status IN ('active', 'unsubscribed', 'kept', 'ignored')),
    unsubscribed_at    DATETIME,
    UNIQUE (account_id, address)
);
CREATE INDEX idx_senders_domain ON senders (account_id, domain);

CREATE TABLE messages (
    id          INTEGER PRIMARY KEY,
    account_id  INTEGER  NOT NULL REFERENCES accounts (id) ON DELETE CASCADE,
    provider_id TEXT     NOT NULL,
    thread_id   TEXT,
    sender_id   INTEGER REFERENCES senders (id) ON DELETE SET NULL,
    subject     TEXT,
    date        DATETIME NOT NULL,
    size_bytes  INTEGER,
    is_read     BOOLEAN  NOT NULL,
    location    TEXT     NOT NULL CHECK (location IN ('inbox', 'archive', 'sent', 'trash', 'other')),
    category    TEXT,
    auth_fail   BOOLEAN  NOT NULL DEFAULT 0,
    UNIQUE (account_id, provider_id)
);
CREATE INDEX idx_messages_sender ON messages (account_id, sender_id);
CREATE INDEX idx_messages_date ON messages (account_id, date);

CREATE TABLE actions_log (
    id          INTEGER PRIMARY KEY,
    account_id  INTEGER  NOT NULL REFERENCES accounts (id) ON DELETE CASCADE,
    type        TEXT     NOT NULL CHECK (type IN ('trash', 'untrash', 'archive', 'mark_read', 'unsubscribe')),
    target      TEXT     NOT NULL,           -- JSON: criteria or sender ids
    message_ids TEXT,                        -- JSON: provider ids, for undo
    status      TEXT     NOT NULL DEFAULT 'pending'
        CHECK (status IN ('pending', 'running', 'ok', 'partial', 'error')),
    detail      TEXT,
    created_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    undone_at   DATETIME
);
CREATE INDEX idx_actions_account ON actions_log (account_id, created_at);

-- +goose Down
DROP TABLE actions_log;
DROP TABLE messages;
DROP TABLE senders;
DROP TABLE sync_state;
DROP TABLE accounts;
