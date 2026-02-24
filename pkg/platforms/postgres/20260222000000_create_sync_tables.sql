-- migrate:up
CREATE TABLE channels (
    id TEXT PRIMARY KEY,
    buffer BYTEA[] DEFAULT '{}',
    lock INT NOT NULL DEFAULT -1
);

CREATE TABLE wait_groups (
    id TEXT PRIMARY KEY,
    value INT NOT NULL,
    lock INT NOT NULL DEFAULT -1
);

CREATE TABLE mutexes (
    id TEXT PRIMARY KEY,
    value BOOLEAN NOT NULL,
    lock INT NOT NULL DEFAULT -1
);

-- migrate:down
DROP TABLE mutexes;

DROP TABLE wait_groups;

DROP TABLE channels;
