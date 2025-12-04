-- migrate:up
CREATE TYPE isolate_status AS ENUM('awaiting', 'done', 'error');

CREATE SEQUENCE isolate_id_seq START 1;

CREATE FUNCTION array_make_bool (arr TEXT[]) RETURNS BOOLEAN[] AS $$
    SELECT ARRAY_FILL(false, ARRAY[COALESCE(array_length(arr, 1), 0)])::BOOLEAN[];
$$ LANGUAGE SQL IMMUTABLE;

CREATE FUNCTION array_make_int (arr TEXT[]) RETURNS INT[] AS $$
    SELECT ARRAY_FILL(-1, ARRAY[COALESCE(array_length(arr, 1), 0)])::INT[];
$$ LANGUAGE SQL IMMUTABLE;

CREATE TABLE isolates (
    id BIGINT PRIMARY KEY,
    name TEXT NOT NULL UNIQUE,
    program TEXT NOT NULL,
    source TEXT NOT NULL,
    lang TEXT NOT NULL,
    pc INT NOT NULL,
    line INT NOT NULL,
    tick INT NOT NULL CHECK (tick >= 0),
    await TEXT[] NOT NULL,
    events BYTEA NOT NULL,
    status isolate_status NOT NULL,
    error TEXT NOT NULL,
    subscribed BOOLEAN[] NOT NULL,
    lock INT[] NOT NULL,
    attempt INT[] NOT NULL,
    context BYTEA NOT NULL,
    created_at BIGINT NOT NULL,
    updated_at BIGINT NOT NULL,
    CONSTRAINT await_only_for_awaiting CHECK (
        (
            status IN ('done', 'error')
            AND array_length(await, 1) IS NULL
            AND events = ''::BYTEA
        )
        OR (status = 'awaiting')
    ),
    CONSTRAINT error_empty_for_non_error_status CHECK (
        (
            status IN ('awaiting', 'done')
            AND error = ''
        )
        OR (status = 'error')
    ),
    CONSTRAINT arrays_equal_length CHECK (
        array_length(subscribed, 1) = array_length(
            lock,
            1
        )
        AND array_length(
            lock,
            1
        ) = array_length(attempt, 1)
    )
);

CREATE INDEX idx_isolates_status ON isolates (status);

CREATE INDEX idx_isolates_await ON isolates USING GIN (await);

CREATE INDEX idx_isolates_lock ON isolates USING GIN (
    lock
);

CREATE INDEX idx_isolates_subscribed ON isolates USING GIN (subscribed);

CREATE INDEX idx_isolates_poll ON isolates (id)
WHERE
    status = 'awaiting';

-- migrate:down
DROP INDEX idx_isolates_poll;

DROP INDEX idx_isolates_subscribed;

DROP INDEX idx_isolates_lock;

DROP INDEX idx_isolates_await;

DROP INDEX idx_isolates_status;

DROP TABLE isolates;

DROP FUNCTION array_make_int;

DROP FUNCTION array_make_bool;

DROP SEQUENCE isolate_id_seq;

DROP TYPE isolate_status;
