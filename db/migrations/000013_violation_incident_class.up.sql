ALTER TABLE student_violations
    ADD COLUMN incident_class_id BIGINT REFERENCES classes (id) ON DELETE RESTRICT;

-- Old direct records have no enrollment end date. Backfill only where their
-- school, academic period and enrollment start identify exactly one class.
WITH known_class AS (
    SELECT sv.id, min(c.id) AS class_id
    FROM student_violations sv
    JOIN class_enrollments ce ON ce.student_id = sv.student_id AND ce.tgl_masuk <= sv.tanggal
    JOIN classes c ON c.id = ce.class_id
    JOIN academic_years ay ON ay.id = c.academic_year_id AND ay.school_id = sv.school_id
    WHERE sv.inspection_id IS NULL
      AND sv.tanggal BETWEEN ay.tgl_mulai AND ay.tgl_selesai
    GROUP BY sv.id
    HAVING count(*) = 1
)
UPDATE student_violations sv
SET incident_class_id = known_class.class_id
FROM known_class
WHERE sv.id = known_class.id;
