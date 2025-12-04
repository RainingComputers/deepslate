-- migrate:up
CREATE TABLE timers (
    id TEXT PRIMARY KEY,
    expire BIGINT NOT NULL,
    fired BOOLEAN NOT NULL DEFAULT false,
    lock INT NOT NULL DEFAULT -1
);

CREATE INDEX idx_timers_active ON timers (expire)
WHERE
    fired = false
    AND
lock = -1;

CREATE INDEX idx_timers_lock ON timers (
    lock
);

-- migrate:down
DROP INDEX idx_timers_lock;

DROP INDEX idx_timers_active;

DROP TABLE timers;
