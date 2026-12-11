BEGIN;

ALTER TABLE academic_years
    ADD COLUMN is_demo BOOLEAN NOT NULL DEFAULT FALSE,
    ADD CONSTRAINT chk_demo_academic_year_inactive CHECK (NOT is_demo OR NOT is_active);

-- The local demo and preview seeds used these fixed IDs and dates. Keep
-- their classes, enrollments and attendance intact, outside school operations.
UPDATE academic_years ay
SET is_demo = TRUE, is_active = FALSE
FROM schools s
WHERE ay.school_id = s.id AND s.id = 1 AND s.npsn = '00000000'
  AND (ay.id, ay.nama, ay.semester, ay.tgl_mulai, ay.tgl_selesai) IN (
      (1, '2026/2027', 'ganjil', DATE '2026-07-01', DATE '2026-12-31'),
      (2, '2027/2028', 'genap', DATE '2027-01-01', DATE '2027-06-30'),
      (3, '2025/2026', 'ganjil', DATE '2025-07-01', DATE '2026-06-30')
  );

ALTER TABLE academic_years DROP CONSTRAINT uq_academic_years;
CREATE UNIQUE INDEX uq_academic_years ON academic_years (school_id, nama, semester) WHERE NOT is_demo;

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
WHERE s.class_subject_id IS NULL AND NOT ay.is_demo;

COMMIT;
