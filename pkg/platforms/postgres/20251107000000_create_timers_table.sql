-- migrate:up
CREATE TABLE timers (
    id TEXT PRIMARY KEY,
    expire BIGINT NOT NULL,
    fired BOOLEAN NOT NULL DEFAULT false,
    lock INT
);

CREATE INDEX idx_timers_active ON timers(expire) WHERE fired = false AND lock IS NULL;
CREATE INDEX idx_timers_lock ON timers(lock);

-- migrate:down
DROP INDEX idx_timers_lock;
DROP INDEX idx_timers_active;
DROP TABLE timers;
