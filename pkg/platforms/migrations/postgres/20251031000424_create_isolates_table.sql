-- migrate:up
CREATE TYPE isolate_status AS ENUM ('awaiting', 'done', 'error');

CREATE TABLE isolates (
    id BIGINT PRIMARY KEY,  
    name TEXT NOT NULL UNIQUE, 
    pc INT NOT NULL,
    tick INT NOT NULL CHECK (tick >= 0),
    await JSONB[],
    status isolate_status NOT NULL,
    error TEXT,
    subscribed BOOLEAN[] NOT NULL DEFAULT '{}',
    subscribing BOOLEAN[] NOT NULL DEFAULT '{}',
    attempt INT[] NOT NULL DEFAULT '{}',
    context JSONB,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    
    CONSTRAINT await_only_for_awaiting CHECK (
        (status IN ('done', 'error') AND await IS NULL) OR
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
