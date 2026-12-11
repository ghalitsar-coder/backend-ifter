DO $$
BEGIN
    IF EXISTS (SELECT nis FROM students WHERE nis IS NOT NULL GROUP BY nis HAVING count(*) > 1)
       OR EXISTS (SELECT nisn FROM students WHERE nisn IS NOT NULL GROUP BY nisn HAVING count(*) > 1) THEN
        RAISE EXCEPTION 'Cannot restore global NIS/NISN uniqueness while duplicate identifiers exist';
    END IF;
END
$$;

ALTER TABLE students
    DROP CONSTRAINT chk_students_school_known,
    DROP CONSTRAINT uq_students_school_nis,
    DROP CONSTRAINT uq_students_school_nisn,
    ADD CONSTRAINT uq_students_nis UNIQUE (nis),
    ADD CONSTRAINT uq_students_nisn UNIQUE (nisn),
    DROP COLUMN school_id;
