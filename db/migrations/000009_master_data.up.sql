-- 000009_master_data.up.sql
-- Master data: school scoping for staff/students + updated_at + covering indexes.
-- Tujuannya menyiapkan CRUD master data (tahun ajaran, kelas, guru, siswa, mapel,
-- penugasan guru, hari libur, enrollment) tanpa mengubah nama kolom yang sudah
-- dipakai frontend/absensi.

-- =========================================================
-- SCHOOL SCOPE: staff & students belum punya school_id
-- =========================================================
ALTER TABLE staff ADD COLUMN school_id BIGINT REFERENCES schools (id) ON DELETE RESTRICT;
-- Backfill dari akun login; staff tanpa akun ikut sekolah tu/admin pertama (data demo).
UPDATE staff s
SET school_id = u.school_id
FROM users u
WHERE u.id = s.user_id;

UPDATE staff
SET school_id = (SELECT id FROM schools ORDER BY id LIMIT 1)
WHERE school_id IS NULL;

ALTER TABLE staff ALTER COLUMN school_id SET NOT NULL;
CREATE INDEX idx_staff_school ON staff (school_id);
-- NIP harus unik per sekolah, bukan global.
ALTER TABLE staff DROP CONSTRAINT uq_staff_nip;
CREATE UNIQUE INDEX uq_staff_school_nip ON staff (school_id, nip) WHERE nip IS NOT NULL;
-- Satu user tidak boleh terhubung ke dua staff.
ALTER TABLE staff DROP CONSTRAINT uq_staff_user_id;
CREATE UNIQUE INDEX uq_staff_user_id ON staff (user_id) WHERE user_id IS NOT NULL;

ALTER TABLE students ADD COLUMN school_id BIGINT REFERENCES schools (id) ON DELETE RESTRICT;
UPDATE students
SET school_id = (SELECT id FROM schools ORDER BY id LIMIT 1)
WHERE school_id IS NULL;
ALTER TABLE students ALTER COLUMN school_id SET NOT NULL;
CREATE INDEX idx_students_school ON students (school_id);
-- NIS/NISN unik per sekolah: dua sekolah boleh punya NIS yang sama.
ALTER TABLE students DROP CONSTRAINT uq_students_nis;
ALTER TABLE students DROP CONSTRAINT uq_students_nisn;
CREATE UNIQUE INDEX uq_students_school_nis ON students (school_id, nis) WHERE nis IS NOT NULL;
CREATE UNIQUE INDEX uq_students_school_nisn ON students (school_id, nisn) WHERE nisn IS NOT NULL;

-- Mapel juga per sekolah supaya tiap sekolah punya daftar mapelnya sendiri.
ALTER TABLE subjects ADD COLUMN school_id BIGINT REFERENCES schools (id) ON DELETE RESTRICT;
UPDATE subjects
SET school_id = (SELECT id FROM schools ORDER BY id LIMIT 1)
WHERE school_id IS NULL;
ALTER TABLE subjects ALTER COLUMN school_id SET NOT NULL;
ALTER TABLE subjects DROP CONSTRAINT uq_subjects_kode;
CREATE UNIQUE INDEX uq_subjects_school_kode ON subjects (school_id, upper(kode));
CREATE INDEX idx_subjects_school ON subjects (school_id);

-- =========================================================
-- UPDATED_AT untuk form optimistik di frontend
-- =========================================================
ALTER TABLE academic_years ADD COLUMN updated_at TIMESTAMPTZ NOT NULL DEFAULT now();
ALTER TABLE classes        ADD COLUMN updated_at TIMESTAMPTZ NOT NULL DEFAULT now();
ALTER TABLE staff          ADD COLUMN updated_at TIMESTAMPTZ NOT NULL DEFAULT now();
ALTER TABLE students       ADD COLUMN updated_at TIMESTAMPTZ NOT NULL DEFAULT now();
ALTER TABLE subjects       ADD COLUMN updated_at TIMESTAMPTZ NOT NULL DEFAULT now();

-- =========================================================
-- COVERING INDEXES untuk list master data
-- =========================================================
CREATE INDEX idx_classes_academic_year ON classes (academic_year_id, tingkat, nama_kelas);
CREATE INDEX idx_students_nama ON students (school_id, nama);
CREATE INDEX idx_students_active ON students (school_id) WHERE is_active;
CREATE INDEX idx_class_enrollments_student_status ON class_enrollments (student_id, status);
CREATE INDEX idx_class_subjects_subject ON class_subjects (subject_id);
CREATE INDEX idx_holidays_tanggal ON holidays (tanggal);
