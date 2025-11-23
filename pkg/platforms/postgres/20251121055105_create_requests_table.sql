-- migrate:up
CREATE TABLE
    requests (
        id BIGSERIAL PRIMARY KEY,
        url TEXT NOT NULL,
        request BYTEA NOT NULL,
        response BYTEA,
        received BOOLEAN NOT NULL DEFAULT false,
        lock INT
    );

CREATE INDEX idx_requests_active ON requests (received, lock)
WHERE
    received = false
    AND lock IS NULL;
CREATE INDEX idx_requests_lock ON requests(lock);

-- migrate:down
DROP INDEX idx_requests_lock;
DROP INDEX idx_requests_active;

DROP TABLE requests;