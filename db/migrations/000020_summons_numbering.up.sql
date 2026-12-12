CREATE TABLE summons_counters (
    school_id BIGINT NOT NULL REFERENCES schools(id) ON DELETE CASCADE,
    period DATE NOT NULL,
    last_number BIGINT NOT NULL,
    PRIMARY KEY (school_id, period)
);

ALTER TABLE parent_summons
    ADD COLUMN request_key VARCHAR(36),
    ADD COLUMN request_hash TEXT,
    ADD CONSTRAINT uq_summons_school_request UNIQUE (school_id, request_key);
