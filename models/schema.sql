CREATE TABLE IF NOT EXISTS definitions (
    id         INTEGER PRIMARY KEY,
    word       TEXT    NOT NULL UNIQUE,
    definition TEXT    NOT NULL UNIQUE
);
