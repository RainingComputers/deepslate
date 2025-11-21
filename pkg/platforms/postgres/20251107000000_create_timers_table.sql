-- migrate:up
CREATE TABLE timers (
    id TEXT PRIMARY KEY,
    expire BIGINT NOT NULL,
    fired BOOLEAN NOT NULL DEFAULT false,
    lock BOOLEAN NOT NULL DEFAULT false
);

CREATE INDEX idx_timers_active ON timers(expire) WHERE fired = false AND lock = false;

-- migrate:down
DROP INDEX idx_timers_active;
DROP TABLE timers;
