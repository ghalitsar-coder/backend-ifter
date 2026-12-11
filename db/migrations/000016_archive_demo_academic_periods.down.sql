BEGIN;

-- The previous constraint cannot represent a real term that shares the
-- archived demo's name and semester. A conflicting downgrade fails atomically.
DROP INDEX uq_academic_years;
ALTER TABLE academic_years ADD CONSTRAINT uq_academic_years UNIQUE (school_id, nama, semester);

CREATE OR REPLACE VIEW student_recap_daily_source AS
SELECT ay.school_id, s.class_id, r.student_id, s.id AS session_id, s.tanggal,
       CASE WHEN s.is_locked THEN a.status END AS status,
       CASE WHEN s.is_locked THEN a.keterangan END AS keterangan,
       s.is_locked, COALESCE(a.revision, 0)::bigint AS attendance_revision
FROM attendance_sessions s
JOIN classes c ON c.id = s.class_id
JOIN academic_years ay ON ay.id = c.academic_year_id
JOIN attendance_session_roster r ON r.session_id = s.id
LEFT JOIN student_attendances a ON a.session_id = r.session_id AND a.student_id = r.student_id
WHERE s.class_subject_id IS NULL;

ALTER TABLE academic_years DROP COLUMN is_demo;

COMMIT;
