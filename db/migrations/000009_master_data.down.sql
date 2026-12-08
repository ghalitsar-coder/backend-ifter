-- 000009_master_data.down.sql
DROP INDEX IF EXISTS idx_holidays_tanggal;
DROP INDEX IF EXISTS idx_class_subjects_subject;
DROP INDEX IF EXISTS idx_class_enrollments_student_status;
DROP INDEX IF EXISTS idx_students_active;
DROP INDEX IF EXISTS idx_students_nama;

ALTER TABLE subjects  DROP COLUMN IF EXISTS updated_at;
ALTER TABLE students  DROP COLUMN IF EXISTS updated_at;
ALTER TABLE staff     DROP COLUMN IF EXISTS updated_at;
ALTER TABLE classes   DROP COLUMN IF EXISTS updated_at;
ALTER TABLE academic_years DROP COLUMN IF EXISTS updated_at;

DROP INDEX IF EXISTS idx_classes_academic_year;

DROP INDEX IF EXISTS uq_subjects_school_kode;
DROP INDEX IF EXISTS idx_subjects_school;
ALTER TABLE subjects ADD CONSTRAINT uq_subjects_kode UNIQUE (kode);
ALTER TABLE subjects DROP COLUMN IF EXISTS school_id;

DROP INDEX IF EXISTS uq_students_school_nisn;
DROP INDEX IF EXISTS uq_students_school_nis;
DROP INDEX IF EXISTS idx_students_school;
ALTER TABLE students ADD CONSTRAINT uq_students_nis UNIQUE (nis);
ALTER TABLE students ADD CONSTRAINT uq_students_nisn UNIQUE (nisn);
ALTER TABLE students DROP COLUMN IF EXISTS school_id;

DROP INDEX IF EXISTS uq_staff_user_id;
DROP INDEX IF EXISTS uq_staff_school_nip;
DROP INDEX IF EXISTS idx_staff_school;
ALTER TABLE staff ADD CONSTRAINT uq_staff_user_id UNIQUE (user_id);
ALTER TABLE staff ADD CONSTRAINT uq_staff_nip UNIQUE (nip);
ALTER TABLE staff DROP COLUMN IF EXISTS school_id;
