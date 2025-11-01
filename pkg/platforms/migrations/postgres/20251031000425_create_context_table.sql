CREATE TABLE isolate_context (
    isolate_id BIGINT NOT NULL REFERENCES isolates(id) ON DELETE CASCADE,
    key TEXT NOT NULL,
    value JSONB NOT NULL,
    PRIMARY KEY (isolate_id, key)
);

CREATE INDEX idx_isolate_context_isolate_id ON isolate_context(isolate_id);
