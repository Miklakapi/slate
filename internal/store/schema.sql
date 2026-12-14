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
    starred     INTEGER NOT NULL DEFAULT 0,
    position    INTEGER NOT NULL,
    created     INTEGER NOT NULL,
    updated     INTEGER NOT NULL, -- The last change of the text.
    done        INTEGER NOT NULL DEFAULT 0,
    archived    INTEGER NOT NULL DEFAULT 0,
    opened      INTEGER NOT NULL DEFAULT 0 -- The last time it was read.
);

-- What the text of a to-do was before an edit.
CREATE TABLE IF NOT EXISTS versions (
    id          INTEGER PRIMARY KEY,
    todo_id     INTEGER NOT NULL REFERENCES todos (id) ON DELETE CASCADE,
    title       TEXT    NOT NULL,
    description TEXT    NOT NULL,
    replaced    INTEGER NOT NULL
);

-- There is one user, created on the first visit.
CREATE TABLE IF NOT EXISTS account (
    id            INTEGER PRIMARY KEY CHECK (id = 1),
    username      TEXT    NOT NULL,
    password_hash BLOB    NOT NULL
);

CREATE TABLE IF NOT EXISTS secret (
    id    INTEGER PRIMARY KEY CHECK (id = 1),
    value BLOB    NOT NULL
);

-- Refresh tokens that still work.
CREATE TABLE IF NOT EXISTS tokens (
    id      TEXT    PRIMARY KEY,
    expires INTEGER NOT NULL
);
