ALTER TABLE classes DROP CONSTRAINT chk_classes_tingkat;
ALTER TABLE classes ADD CONSTRAINT chk_classes_tingkat CHECK (tingkat BETWEEN 1 AND 12);

-- Existing subjects remain available as shared references. New subjects
-- belong to the school that adds them, so schools can reuse a subject code.
ALTER TABLE subjects ADD COLUMN school_id BIGINT REFERENCES schools (id) ON DELETE CASCADE;
ALTER TABLE subjects DROP CONSTRAINT uq_subjects_kode;
ALTER TABLE subjects ADD CONSTRAINT uq_subjects_school_kode UNIQUE (school_id, kode);
CREATE UNIQUE INDEX uq_subjects_shared_kode ON subjects (kode) WHERE school_id IS NULL;
