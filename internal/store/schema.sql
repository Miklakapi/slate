CREATE TABLE IF NOT EXISTS users (
    id            INTEGER PRIMARY KEY AUTOINCREMENT,
    username      TEXT    NOT NULL UNIQUE COLLATE NOCASE,
    password_hash BLOB    NOT NULL, -- Empty means nobody can log in.
    temporary     INTEGER NOT NULL DEFAULT 0, -- Set by the admin, the user has to change it.
    archived      INTEGER NOT NULL DEFAULT 0
);

-- The admin is there from the start, the first visit sets its password.
INSERT OR IGNORE INTO users (id, username, password_hash) VALUES (1, 'admin', x'');

CREATE TABLE IF NOT EXISTS spaces (
    id       INTEGER PRIMARY KEY AUTOINCREMENT,
    name     TEXT    NOT NULL UNIQUE COLLATE NOCASE,
    color    TEXT    NOT NULL,
    position INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS todos (
    id          INTEGER PRIMARY KEY AUTOINCREMENT, -- Never reused, also after a delete.
    space_id    INTEGER NOT NULL REFERENCES spaces (id),
    parent_id   INTEGER REFERENCES todos (id) ON DELETE CASCADE, -- Only one level deep.
    title       TEXT    NOT NULL,
    description TEXT    NOT NULL,
    position    INTEGER NOT NULL,
    done        INTEGER NOT NULL DEFAULT 0,
    updated     INTEGER NOT NULL, -- When the text was last edited, in Unix seconds, 0 if never.
    archived    INTEGER NOT NULL DEFAULT 0 -- When it was archived, 0 if it was not.
);

-- Everybody sees the same to-dos, but stars their own.
CREATE TABLE IF NOT EXISTS stars (
    user_id INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    todo_id INTEGER NOT NULL REFERENCES todos (id) ON DELETE CASCADE,
    PRIMARY KEY (user_id, todo_id)
);

-- The key that signs the login tokens, made by Slate itself.
CREATE TABLE IF NOT EXISTS secret (
    id    INTEGER PRIMARY KEY CHECK (id = 1),
    value BLOB    NOT NULL
);

-- Refresh tokens that still work.
CREATE TABLE IF NOT EXISTS tokens (
    id      TEXT    PRIMARY KEY,
    expires INTEGER NOT NULL
);

-- The tokens of the AI assistants of a user, kept only as hashes.
CREATE TABLE IF NOT EXISTS mcp_tokens (
    id      INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    name    TEXT    NOT NULL,
    hash    BLOB    NOT NULL UNIQUE
);

-- Who cannot log in any more has no assistants either.
CREATE TRIGGER IF NOT EXISTS archived_user_loses_mcp_tokens AFTER UPDATE OF archived ON users WHEN new.archived = 1
BEGIN
    DELETE FROM mcp_tokens WHERE user_id = new.id;
END;
