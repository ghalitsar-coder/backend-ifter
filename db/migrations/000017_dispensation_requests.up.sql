CREATE TABLE dispensation_requests (
    id               BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    school_id        BIGINT NOT NULL REFERENCES schools (id) ON DELETE RESTRICT,
    class_id         BIGINT NOT NULL REFERENCES classes(id),
    student_id       BIGINT NOT NULL,
    submitted_by     BIGINT NOT NULL,
    request_id       UUID NOT NULL,
    category         VARCHAR(5) NOT NULL CHECK (category IN ('izin', 'sakit')),
    starts_on        DATE NOT NULL,
    ends_on          DATE NOT NULL CHECK (ends_on >= starts_on),
    note             VARCHAR(1000) NOT NULL DEFAULT '',
    filename         VARCHAR(255) NOT NULL,
    mime_type        VARCHAR(30) NOT NULL CHECK (mime_type IN ('application/pdf', 'image/jpeg', 'image/png')),
    document_hash    VARCHAR(64) NOT NULL,
    document         BYTEA NOT NULL CHECK (octet_length(document) BETWEEN 1 AND 5242880),
    status           VARCHAR(8) NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'approved', 'rejected')),
    decided_by       BIGINT,
    decided_at       TIMESTAMPTZ,
    decision_reason  VARCHAR(1000),
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (school_id, submitted_by, request_id),
    FOREIGN KEY (student_id) REFERENCES students(id),
    FOREIGN KEY (submitted_by, school_id) REFERENCES users (id, school_id),
    FOREIGN KEY (decided_by, school_id) REFERENCES users (id, school_id),
    CHECK ((status = 'pending' AND decided_by IS NULL AND decided_at IS NULL AND decision_reason IS NULL)
        OR (status IN ('approved', 'rejected') AND decided_by IS NOT NULL AND decided_at IS NOT NULL)),
    CHECK (status <> 'rejected' OR NULLIF(btrim(COALESCE(decision_reason, '')), '') IS NOT NULL)
);

CREATE INDEX idx_dispensations_school_status ON dispensation_requests (school_id, status, id DESC);
CREATE INDEX idx_dispensations_school_student ON dispensation_requests (school_id, student_id, starts_on, ends_on);

CREATE VIEW dispensation_metadata AS
SELECT d.id, d.school_id, d.student_id, st.nama AS student_name,
       c.id AS class_id, c.nama_kelas AS class_name, d.submitted_by, d.request_id,
       d.category, d.starts_on, d.ends_on, d.note, d.filename, d.mime_type,
       d.document_hash, octet_length(d.document)::integer AS document_size, d.status,
       d.decided_by, d.decided_at, d.decision_reason, d.created_at
FROM dispensation_requests d
JOIN classes c ON c.id = d.class_id
JOIN academic_years ay ON ay.id = c.academic_year_id AND ay.school_id = d.school_id
JOIN students st ON st.id = d.student_id AND st.school_id = d.school_id;
