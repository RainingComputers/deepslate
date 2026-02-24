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
    events JSONB NOT NULL,
    status isolate_status NOT NULL,
    error TEXT NOT NULL,
    context JSONB NOT NULL,
    lock INT NOT NULL DEFAULT -1,
    created_at BIGINT NOT NULL,
    updated_at BIGINT NOT NULL,
    CONSTRAINT await_only_for_awaiting CHECK (
        (
            status IN ('done', 'error')
            AND jsonb_array_length(events) = 0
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

-- Used by: clean() to find and reset orphaned locks
-- Query: WHERE lock = $1 (where lock is a specific worker ID, not -1)
CREATE INDEX idx_isolates_lock ON isolates (
    lock
)
WHERE
lock != -1;

-- Used by: timers(), requests(), serveRequest() with events @> containment
-- GIN index on events JSONB array for fast containment queries
CREATE INDEX idx_isolates_events ON isolates USING GIN (events)
WHERE
    status = 'awaiting';

-- Used by: channelSends, channelRecvs, waitGroupAdds, waitGroupDones,
--          waitGroupWaits, mutexAcquires, mutexReleases
-- Query: candidates CTE filters WHERE status = 'awaiting' AND lock = -1
CREATE INDEX idx_isolates_awaiting_unlocked ON isolates (id)
WHERE
    status = 'awaiting'
    AND
lock = -1;

-- migrate:down
DROP INDEX idx_isolates_awaiting_unlocked;

DROP INDEX idx_isolates_events;

DROP INDEX idx_isolates_lock;

DROP TABLE isolates;

DROP SEQUENCE isolate_id_seq;

DROP TYPE isolate_status;
