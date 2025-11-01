-- migrate:up
CREATE TYPE isolate_status AS ENUM ('awaiting', 'done', 'error');

CREATE SEQUENCE isolate_id_seq START 1;

CREATE FUNCTION array_make_bool(length INT) RETURNS BOOLEAN[] AS $$
    SELECT ARRAY_FILL(false, ARRAY[COALESCE(length, 0)])::BOOLEAN[];
$$ LANGUAGE SQL IMMUTABLE;

CREATE FUNCTION array_make_int(length INT) RETURNS INT[] AS $$
    SELECT ARRAY_FILL(0, ARRAY[COALESCE(length, 0)])::INT[];
$$ LANGUAGE SQL IMMUTABLE;

CREATE TABLE isolates (
    id BIGINT PRIMARY KEY,  
    name TEXT NOT NULL UNIQUE, 
    pc INT NOT NULL,
    tick INT NOT NULL CHECK (tick >= 0),
    await TEXT[],
    events JSONB,
    status isolate_status NOT NULL,
    error TEXT,
    subscribed BOOLEAN[] NOT NULL DEFAULT '{}',
    lock BOOLEAN[] NOT NULL DEFAULT '{}',
    attempt INT[] NOT NULL DEFAULT '{}',
    context JSONB,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    
    CONSTRAINT await_only_for_awaiting CHECK (
        (status IN ('done', 'error') AND await IS NULL AND events IS NULL) OR
        (status = 'awaiting')
    ),
    
    CONSTRAINT error_null_for_non_error_status CHECK (
        (status IN ('awaiting', 'done') AND error IS NULL) OR
        (status = 'error')
    )
);

CREATE INDEX idx_isolates_status ON isolates(status);
CREATE INDEX idx_isolates_subscribed ON isolates USING GIN(subscribed);
CREATE INDEX idx_isolates_tick ON isolates(tick);

-- migrate:down
DROP TABLE isolates;
DROP FUNCTION array_make_int;
DROP FUNCTION array_make_bool;
DROP SEQUENCE isolate_id_seq;
DROP TYPE isolate_status;
