-- migrate:up
CREATE TABLE traces (
    id BIGSERIAL PRIMARY KEY,
    isolate BIGINT NOT NULL,
    key TEXT NOT NULL,
    before_pc INT NOT NULL,
    after_pc INT NOT NULL,
    line_before INT NOT NULL,
    line_after INT NOT NULL,
    before_program TEXT NOT NULL,
    after_program TEXT NOT NULL,
    before_source TEXT NOT NULL,
    after_source TEXT NOT NULL,
    before_ctx JSONB NOT NULL,
    after_ctx JSONB NOT NULL,
    arrival BIGINT NOT NULL,
    updated BIGINT NOT NULL,
    terminated BOOLEAN NOT NULL
);

CREATE INDEX idx_traces_isolate_updated ON traces (isolate, updated);

-- migrate:down
DROP INDEX idx_traces_isolate_updated;

DROP TABLE traces;
