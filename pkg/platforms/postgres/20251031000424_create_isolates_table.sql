-- migrate:up
CREATE TYPE isolate_status AS ENUM('awaiting', 'done', 'error');

CREATE SEQUENCE isolate_id_seq START 1;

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
    events JSONB NOT NULL,
    status isolate_status NOT NULL,
    error TEXT NOT NULL,
    context JSONB NOT NULL,
    created_at BIGINT NOT NULL,
    updated_at BIGINT NOT NULL,
    CONSTRAINT await_only_for_awaiting CHECK (
        (
            status IN ('done', 'error')
            AND array_length(await, 1) IS NULL
            AND events = '[]'::JSONB
        )
        OR (status = 'awaiting')
    ),
    CONSTRAINT error_empty_for_non_error_status CHECK (
        (
            status IN ('awaiting', 'done')
            AND error = ''
        )
        OR (status = 'error')
    )
);

CREATE INDEX idx_isolates_status ON isolates (status);

CREATE INDEX idx_isolates_await ON isolates USING GIN (await);

CREATE INDEX idx_isolates_poll ON isolates (id)
WHERE
    status = 'awaiting';

-- migrate:down
DROP INDEX idx_isolates_poll;

DROP INDEX idx_isolates_await;

DROP INDEX idx_isolates_status;

DROP TABLE isolates;

DROP SEQUENCE isolate_id_seq;

DROP TYPE isolate_status;
