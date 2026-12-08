DROP VIEW discipline_scoped_violations;
DROP VIEW discipline_school_students;

ALTER TABLE student_violations
    DROP CONSTRAINT fk_student_violations_inspection_school,
    DROP CONSTRAINT fk_student_violations_type_school,
    ADD CONSTRAINT student_violations_inspection_id_fkey
        FOREIGN KEY (inspection_id) REFERENCES discipline_inspections (id) ON DELETE CASCADE NOT VALID;

ALTER TABLE violation_types DROP CONSTRAINT uq_violation_types_id_school;
ALTER TABLE discipline_inspections DROP CONSTRAINT uq_discipline_inspections_id_school;
