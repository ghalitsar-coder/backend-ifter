ALTER TABLE students ADD COLUMN school_id BIGINT REFERENCES schools (id) ON DELETE RESTRICT;

-- Every durable relation can establish a school for old rows. Leave students
-- without evidence or with conflicting evidence intact for manual resolution.
WITH ownership_evidence AS (
    SELECT e.student_id, ay.school_id
    FROM class_enrollments e
    JOIN classes c ON c.id = e.class_id
    JOIN academic_years ay ON ay.id = c.academic_year_id
    UNION ALL
    SELECT sr.student_id, ay.school_id
    FROM attendance_session_roster sr
    JOIN attendance_sessions se ON se.id = sr.session_id
    JOIN classes c ON c.id = se.class_id
    JOIN academic_years ay ON ay.id = c.academic_year_id
    UNION ALL
    SELECT r.student_id, ay.school_id
    FROM student_attendance_recaps r
    JOIN classes c ON c.id = r.class_id
    JOIN academic_years ay ON ay.id = c.academic_year_id
    UNION ALL
    SELECT student_id, school_id FROM student_violations
    UNION ALL
    SELECT student_id, school_id FROM counseling_records
    UNION ALL
    SELECT student_id, school_id FROM parent_summons
), resolved AS (
    SELECT student_id, min(school_id) AS school_id
    FROM ownership_evidence
    GROUP BY student_id
    HAVING min(school_id) = max(school_id)
)
UPDATE students SET school_id = resolved.school_id
FROM resolved WHERE students.id = resolved.student_id;

ALTER TABLE students
    DROP CONSTRAINT uq_students_nis,
    DROP CONSTRAINT uq_students_nisn,
    ADD CONSTRAINT uq_students_school_nis UNIQUE (school_id, nis),
    ADD CONSTRAINT uq_students_school_nisn UNIQUE (school_id, nisn),
    ADD CONSTRAINT chk_students_school_known CHECK (school_id IS NOT NULL) NOT VALID;
