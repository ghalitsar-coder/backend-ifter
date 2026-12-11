CREATE TABLE school_audit_events (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    school_id bigint NOT NULL REFERENCES schools(id),
    actor_id bigint NOT NULL,
    action text NOT NULL,
    resource_id bigint,
    request_id text NOT NULL,
    status integer CHECK (status BETWEEN 100 AND 599),
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX school_audit_events_school_page ON school_audit_events (school_id, id DESC);
