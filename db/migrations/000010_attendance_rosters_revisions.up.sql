CREATE TABLE attendance_session_roster (
    session_id BIGINT NOT NULL REFERENCES attendance_sessions (id) ON DELETE CASCADE,
    student_id BIGINT NOT NULL REFERENCES students (id) ON DELETE RESTRICT,
    PRIMARY KEY (session_id, student_id)
);

-- Legacy enrollments do not retain an end date. Preserve every saved record
-- and add today's active memberships that already started on the session date.
INSERT INTO attendance_session_roster (session_id, student_id)
SELECT sa.session_id, sa.student_id FROM student_attendances sa
UNION
SELECT s.id, ce.student_id
FROM attendance_sessions s
JOIN class_enrollments ce ON ce.class_id = s.class_id
JOIN students st ON st.id = ce.student_id
WHERE ce.status = 'aktif' AND st.is_active AND ce.tgl_masuk <= s.tanggal;

CREATE FUNCTION snapshot_attendance_session_roster() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    INSERT INTO attendance_session_roster (session_id, student_id)
    SELECT NEW.id, ce.student_id
    FROM class_enrollments ce
    JOIN students st ON st.id = ce.student_id
    WHERE ce.class_id = NEW.class_id
      AND ce.status = 'aktif'
      AND st.is_active
      AND ce.tgl_masuk <= NEW.tanggal;
    RETURN NULL;
END
$$;

CREATE TRIGGER snapshot_attendance_session_roster
    AFTER INSERT ON attendance_sessions
    FOR EACH ROW EXECUTE FUNCTION snapshot_attendance_session_roster();

ALTER TABLE student_attendances
    ADD COLUMN revision BIGINT NOT NULL DEFAULT 1 CHECK (revision > 0),
    ADD CONSTRAINT fk_student_attendances_roster
        FOREIGN KEY (session_id, student_id)
        REFERENCES attendance_session_roster (session_id, student_id);

CREATE INDEX idx_student_recaps_locked_class_period
    ON student_attendance_recaps (class_id, tahun, bulan)
    WHERE status_kunci = 'dikunci';
