-- migrate:up
-- monotonic activity counter; a channel's seq is bumped on every send so the
-- recv poller can prioritise the most recently-active channels
CREATE SEQUENCE channel_activity_seq;

CREATE TABLE channels (
    id TEXT PRIMARY KEY,
    buffer BYTEA[] DEFAULT '{}',
    seq BIGINT NOT NULL DEFAULT nextval('channel_activity_seq'),
    lock INT NOT NULL DEFAULT -1
);

CREATE TABLE wait_groups (
    id TEXT PRIMARY KEY,
    value INT NOT NULL,
    lock INT NOT NULL DEFAULT -1
);

CREATE TABLE mutexes (
    id TEXT PRIMARY KEY,
    value BOOLEAN NOT NULL,
    lock INT NOT NULL DEFAULT -1
);

-- Used by: the inverted waiter pollers to drive from the ready side
-- channelRecvs: channels with buffered data; waitGroupWaits: zeroed groups;
-- mutexAcquires: free mutexes
-- channels are ordered by seq DESC (recency) so the recv poller scans the most
-- recently-active channels first and bounds its scan — stale/orphaned channels
-- (buffered but never received) age out and get polled the least
CREATE INDEX idx_channels_ready ON channels (seq DESC) INCLUDE (id)
WHERE
    cardinality(buffer) > 0;

CREATE INDEX idx_wait_groups_ready ON wait_groups (id)
WHERE
    value = 0;

CREATE INDEX idx_mutexes_ready ON mutexes (id)
WHERE
    value = false;

-- migrate:down
DROP INDEX idx_mutexes_ready;

DROP INDEX idx_wait_groups_ready;

DROP INDEX idx_channels_ready;

DROP TABLE mutexes;

DROP TABLE wait_groups;

DROP TABLE channels;

DROP SEQUENCE channel_activity_seq;
