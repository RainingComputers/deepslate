-- migrate:up
CREATE TABLE traces (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    isolate BIGINT NOT NULL,
    key TEXT NOT NULL,
    before_pc INT NOT NULL,
    after_pc INT NOT NULL,
    line_before INT NOT NULL DEFAULT 0,
    line_after INT NOT NULL DEFAULT 0,
    before_source TEXT NOT NULL,
    after_source TEXT NOT NULL,
    before_ctx BYTEA,
    after_ctx BYTEA,
    arrival BIGINT NOT NULL,
    updated BIGINT NOT NULL,
    terminated BOOLEAN NOT NULL
);

CREATE INDEX idx_traces_isolate_updated ON traces(isolate, updated);

-- migrate:down
DROP INDEX idx_traces_isolate_updated;
DROP TABLE traces;
