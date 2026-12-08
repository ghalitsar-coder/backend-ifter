ALTER TABLE discipline_inspections
    ADD CONSTRAINT uq_discipline_inspections_id_school UNIQUE (id, school_id);

ALTER TABLE violation_types
    ADD CONSTRAINT uq_violation_types_id_school UNIQUE (id, school_id);

-- Enforce new references while leaving old records available for reconciliation.
ALTER TABLE student_violations
    DROP CONSTRAINT student_violations_inspection_id_fkey,
    ADD CONSTRAINT fk_student_violations_inspection_school
        FOREIGN KEY (inspection_id, school_id)
        REFERENCES discipline_inspections (id, school_id) ON DELETE CASCADE NOT VALID,
    ADD CONSTRAINT fk_student_violations_type_school
        FOREIGN KEY (violation_type_id, school_id)
        REFERENCES violation_types (id, school_id) ON DELETE RESTRICT NOT VALID;

CREATE VIEW discipline_school_students AS
SELECT DISTINCT ce.student_id, ay.school_id
FROM class_enrollments ce
JOIN classes c ON c.id = ce.class_id
JOIN academic_years ay ON ay.id = c.academic_year_id;

CREATE VIEW discipline_scoped_violations AS
SELECT sv.*
FROM student_violations sv
JOIN discipline_school_students ds ON ds.student_id = sv.student_id AND ds.school_id = sv.school_id
JOIN violation_types vt ON vt.id = sv.violation_type_id AND vt.school_id = sv.school_id
WHERE sv.inspection_id IS NULL OR EXISTS (
    SELECT 1
    FROM discipline_inspections di
    JOIN class_enrollments ce ON ce.class_id = di.class_id AND ce.student_id = sv.student_id
    JOIN classes c ON c.id = di.class_id
    JOIN academic_years ay ON ay.id = c.academic_year_id AND ay.school_id = di.school_id
    JOIN staff st ON st.id = di.inspector_id
    JOIN users u ON u.id = st.user_id AND u.school_id = di.school_id
    WHERE di.id = sv.inspection_id AND di.school_id = sv.school_id AND di.tanggal = sv.tanggal
);
