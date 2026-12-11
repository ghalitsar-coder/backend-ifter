-- A downgrade requires compatible data. Keep the constraints strict rather
-- than dropping upper grades or silently merging distinct school subjects.
ALTER TABLE subjects ADD CONSTRAINT uq_subjects_kode UNIQUE (kode);
DROP INDEX uq_subjects_shared_kode;
ALTER TABLE subjects DROP CONSTRAINT uq_subjects_school_kode;
ALTER TABLE subjects DROP COLUMN school_id;

ALTER TABLE classes DROP CONSTRAINT chk_classes_tingkat;
ALTER TABLE classes ADD CONSTRAINT chk_classes_tingkat CHECK (tingkat BETWEEN 1 AND 6);
