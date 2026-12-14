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

-- Times are Unix seconds, 0 means it has not happened.
CREATE TABLE IF NOT EXISTS todos (
    id          INTEGER PRIMARY KEY AUTOINCREMENT, -- Never reused, also after a delete.
    space_id    INTEGER NOT NULL REFERENCES spaces (id),
    parent_id   INTEGER REFERENCES todos (id) ON DELETE CASCADE, -- Only one level deep.
    title       TEXT    NOT NULL,
    description TEXT    NOT NULL,
    position    INTEGER NOT NULL,
    created     INTEGER NOT NULL,
    created_by  INTEGER NOT NULL REFERENCES users (id),
    updated     INTEGER NOT NULL, -- The last change of the text.
    updated_by  INTEGER NOT NULL REFERENCES users (id),
    done        INTEGER NOT NULL DEFAULT 0,
    done_by     INTEGER REFERENCES users (id),
    archived    INTEGER NOT NULL DEFAULT 0,
    archived_by INTEGER REFERENCES users (id),
    opened      INTEGER NOT NULL DEFAULT 0 -- The last time it was read.
);

-- What the text of a to-do was before an edit.
CREATE TABLE IF NOT EXISTS versions (
    id          INTEGER PRIMARY KEY,
    todo_id     INTEGER NOT NULL REFERENCES todos (id) ON DELETE CASCADE,
    title       TEXT    NOT NULL,
    description TEXT    NOT NULL,
    replaced    INTEGER NOT NULL,
    replaced_by INTEGER NOT NULL REFERENCES users (id)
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
