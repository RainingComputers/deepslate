-- migrate:up
CREATE TABLE traces (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    isolate BIGINT NOT NULL,
    key TEXT NOT NULL,
    pc INT NOT NULL,
    arrival BIGINT NOT NULL,
    updated BIGINT NOT NULL,
    terminated BOOLEAN NOT NULL
);

CREATE INDEX idx_traces_isolate ON traces(isolate);

-- migrate:down
DROP INDEX idx_traces_isolate;
DROP TABLE traces;
