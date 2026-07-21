-- migrate:up
CREATE TYPE isolate_status AS ENUM('awaiting', 'done', 'error');

CREATE SEQUENCE isolate_id_seq START 1;

CREATE TABLE isolates (
    id BIGINT PRIMARY KEY,
    name TEXT NOT NULL UNIQUE,
    lang TEXT NOT NULL,
    pc INT[] NOT NULL,
    line INT[] NOT NULL,
    tick INT[] NOT NULL,
    program TEXT[] NOT NULL,
    source TEXT[] NOT NULL,
    context JSONB[] NOT NULL,
    events JSONB NOT NULL,
    status isolate_status NOT NULL,
    error TEXT NOT NULL,
    lock INT NOT NULL DEFAULT -1,
    created_at BIGINT NOT NULL,
    updated_at BIGINT NOT NULL,
    CONSTRAINT tick_valid CHECK (
        array_ndims(tick) = 1
        AND array_length(tick, 1) >= 1
        AND array_position(tick, NULL) IS NULL
        AND 0 <= ALL (tick)
    ),
    CONSTRAINT frames_same_length CHECK (
        array_length(pc, 1) = array_length(line, 1)
        AND array_length(pc, 1) = array_length(tick, 1)
        AND array_length(pc, 1) = array_length(program, 1)
        AND array_length(pc, 1) = array_length(source, 1)
        AND array_length(pc, 1) = array_length(context, 1)
    ),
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
