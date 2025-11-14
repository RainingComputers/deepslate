-- migrate:up
CREATE TABLE timers (
    id TEXT PRIMARY KEY,
    expire BIGINT NOT NULL,
    fired BOOLEAN NOT NULL DEFAULT false
);

CREATE INDEX idx_timers_fired_expire ON timers(fired, expire);

-- migrate:down
DROP TABLE timers;
