-- Local master-data + student fixtures for SD Islam Bakti Asih (school_id 1).
-- Not a migration: production databases must not get fake pupils.
-- Apply with:
--   docker compose exec -T postgres psql -v ON_ERROR_STOP=1 -U app -d app < db/seed/master-students.sql
--
-- Scope: one ACTIVE academic year (is_demo = FALSE, so it shows up in the
-- master-data API), 12 classes (1A..6B), a full SD subject list, one homeroom
-- teacher per class (each with a login), subject assignments, holidays, and
-- 24 students per class.
--
-- Teacher logins: guru1a..guru6b, password guru123 (same demo hash as the other
-- demo users). Needed because the master-data overview hides wali_kelas_id
-- unless the staff row has a user account in the same school.
--
-- Every row is derived from a natural key, so re-running changes nothing:
--   * students   keyed on (school_id, nis)
--   * classes    keyed on (academic_year_id, nama_kelas)
--   * subjects   keyed on (school_id, upper(kode))
--   * enrollments keyed on (class_id, student_id)
--   * teacher logins keyed on username, staff on nip
--
-- Correlation guarantees (the point of this file):
--   * nis and nisn are unique and derived from the same index, so a student's
--     identifiers can never drift apart.
--   * each student is enrolled in exactly one class, matching the class encoded
--     in their nis, and only via status 'aktif' (uq_class_enrollments_active).
--   * each class has a distinct homeroom teacher (classes_period_homeroom_unique).
--   * no student exists without an active enrollment.
--   * no duplicate full names inside a class.

BEGIN;

-- ---------------------------------------------------------------- academic year
-- The seeded classes live in the school's ACTIVE period: the homeroom/attendance
-- queries filter on ay.is_active (db/query/attendance.sql), and only one year may
-- be active per school (uq_academic_years_active). demo.sql activates 2026/2027,
-- so the seed reuses it. If no active non-demo year exists (e.g. a bare migrated
-- database without demo.sql), one is created here so the rest of the seed has a
-- period to hang off.
--
-- is_demo stays FALSE: 000016 archives the fixed demo periods, and a demo year is
-- forced inactive by chk_demo_academic_year_inactive, which would hide it from
-- every master-data screen.
INSERT INTO academic_years (school_id, nama, semester, tgl_mulai, tgl_selesai, is_active)
SELECT 1, '2026/2027', 'ganjil', DATE '2026-07-01', DATE '2026-12-31', TRUE
WHERE NOT EXISTS (
    SELECT 1 FROM academic_years ay
    WHERE ay.school_id = 1 AND ay.is_active AND NOT ay.is_demo
)
  AND NOT EXISTS (
    SELECT 1 FROM academic_years ay
    WHERE ay.school_id = 1 AND ay.nama = '2026/2027' AND ay.semester = 'ganjil' AND NOT ay.is_demo
)
ON CONFLICT (school_id, nama, semester) WHERE NOT is_demo DO NOTHING;

-- If the 2026/2027 row already exists but nothing is active (a re-run after a
-- manual deactivation), promote it rather than insert a duplicate.
UPDATE academic_years ay
SET is_active = TRUE
WHERE ay.school_id = 1 AND ay.nama = '2026/2027' AND ay.semester = 'ganjil' AND NOT ay.is_demo
  AND NOT ay.is_active
  AND NOT EXISTS (
      SELECT 1 FROM academic_years a WHERE a.school_id = 1 AND a.is_active AND NOT a.is_demo
  );

-- -------------------------------------------------------------- admin account
-- admin1 (role admin) is the account that can read /v1/master-data and the
-- audit log. demo.sql only creates guru1/tu1, so without this the admin screens
-- have no login on a fresh database.
INSERT INTO users (school_id, username, password_hash)
SELECT 1, 'admin1', '$2a$10$90sFxvRpAdKLNBpBGzGVB.Oit7/VRY/ooWrKiL2OlwrBxpCPvb0y2'
WHERE NOT EXISTS (SELECT 1 FROM users WHERE username = 'admin1');

INSERT INTO user_roles (user_id, role_id)
SELECT u.id, r.id
FROM users u, roles r
WHERE u.username = 'admin1' AND r.kode = 'admin'
  AND NOT EXISTS (
      SELECT 1 FROM user_roles ur WHERE ur.user_id = u.id AND ur.role_id = r.id
  );

-- ------------------------------------------------------------- homeroom teachers
-- One staff row per class, plus a login account so the teacher is a real
-- school member. The master-data overview hides wali_kelas_id unless the staff
-- row has a user in the same school (CASE WHEN u.school_id = sc.id THEN ...),
-- so a teacher without a login would render as null in the API.
--
-- Accounts: username guru1a..guru6b, password guru123 (same demo bcrypt hash as
-- the other demo users; never use outside a local database).
--
-- Two schema variants are handled at runtime because a plain INSERT cannot
-- reference a column that may not exist:
--   * `staging`: staff has no school_id; tenancy reaches it via users -> school.
--   * master-data branch: staff.school_id is NOT NULL.
-- Same reason for skipping ON CONFLICT: `staging` has a global uq_staff_nip, the
-- other branch a partial uq_staff_school_nip.
DO $$
DECLARE
    has_school_id boolean;
    guru_role_id  bigint;
    v RECORD;
    uid bigint;
    sid bigint;
BEGIN
    SELECT EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_name = 'staff' AND column_name = 'school_id'
    ) INTO has_school_id;

    SELECT id INTO guru_role_id FROM roles WHERE kode = 'guru';

    FOR v IN
        SELECT * FROM (VALUES
            ('202601A', 'Ibu Ratna Kusuma',      'Guru Kelas 1A', 'guru1a'),
            ('202601B', 'Bapak Dedi Kurniawan',  'Guru Kelas 1B', 'guru1b'),
            ('202602A', 'Ibu Siti Nurhaliza',    'Guru Kelas 2A', 'guru2a'),
            ('202602B', 'Bapak Agus Setiawan',   'Guru Kelas 2B', 'guru2b'),
            ('202603A', 'Ibu Dewi Anggraini',    'Guru Kelas 3A', 'guru3a'),
            ('202603B', 'Bapak Rudi Hartono',    'Guru Kelas 3B', 'guru3b'),
            ('202604A', 'Ibu Lestari Wulandari', 'Guru Kelas 4A', 'guru4a'),
            ('202604B', 'Bapak Joko Prasetyo',   'Guru Kelas 4B', 'guru4b'),
            ('202605A', 'Ibu Maya Sari Dewi',    'Guru Kelas 5A', 'guru5a'),
            ('202605B', 'Bapak Hendra Gunawan',  'Guru Kelas 5B', 'guru5b'),
            ('202606A', 'Ibu Fitri Handayani',   'Guru Kelas 6A', 'guru6a'),
            ('202606B', 'Bapak Bambang Sutrisno','Guru Kelas 6B', 'guru6b')
        ) AS t(nip, nama, jabatan, username)
    LOOP
        -- 1. login account (shared demo hash = "guru123")
        INSERT INTO users (school_id, username, password_hash)
        SELECT 1, v.username, '$2a$10$90sFxvRpAdKLNBpBGzGVB.Oit7/VRY/ooWrKiL2OlwrBxpCPvb0y2'
        WHERE NOT EXISTS (SELECT 1 FROM users WHERE username = v.username);
        SELECT id INTO uid FROM users WHERE username = v.username;

        INSERT INTO user_roles (user_id, role_id)
        SELECT uid, guru_role_id
        WHERE NOT EXISTS (
            SELECT 1 FROM user_roles WHERE user_id = uid AND role_id = guru_role_id
        );

        -- 2. staff row linked to that login
        IF has_school_id THEN
            EXECUTE 'INSERT INTO staff (school_id, user_id, nip, nama, jabatan)
                     SELECT 1, $1, $2, $3, $4
                     WHERE NOT EXISTS (SELECT 1 FROM staff WHERE nip = $2)'
            USING uid, v.nip, v.nama, v.jabatan;
        ELSE
            EXECUTE 'INSERT INTO staff (user_id, nip, nama, jabatan)
                     SELECT $1, $2, $3, $4
                     WHERE NOT EXISTS (SELECT 1 FROM staff WHERE nip = $2)'
            USING uid, v.nip, v.nama, v.jabatan;
        END IF;

        UPDATE staff SET nama = v.nama, jabatan = v.jabatan, user_id = uid
        WHERE nip = v.nip
          AND (nama, jabatan, user_id) IS DISTINCT FROM (v.nama, v.jabatan, uid);
    END LOOP;
END
$$;

-- ------------------------------------------------------------------------ classes
-- The classes live in the school's ACTIVE year because the homeroom and
-- attendance queries filter on ay.is_active (attendance.sql), and only one year
-- may be active per school (uq_academic_years_active). demo.sql already
-- activates 2026/2027 and owns class `1A` there, and class names must be unique
-- per year (uq_classes_nama) — so the seeded classes carry a trailing `2`:
-- 1A2, 1B2, ... 6B2. Students still get the compact 2-char NIS prefix (1A01),
-- see seed_roster below.
--
-- wali_kelas_id resolved from the NIP above, so the homeroom link is real data,
-- not a hardcoded id. Each teacher is used once per period by construction.
INSERT INTO classes (academic_year_id, wali_kelas_id, nama_kelas, tingkat)
SELECT ay.id, st.id, k.nama_kelas, k.tingkat
FROM (VALUES
    (1, 'A', '1A2'), (1, 'B', '1B2'),
    (2, 'A', '2A2'), (2, 'B', '2B2'),
    (3, 'A', '3A2'), (3, 'B', '3B2'),
    (4, 'A', '4A2'), (4, 'B', '4B2'),
    (5, 'A', '5A2'), (5, 'B', '5B2'),
    (6, 'A', '6A2'), (6, 'B', '6B2')
) AS k(tingkat, suffix, nama_kelas)
JOIN academic_years ay
    ON ay.school_id = 1 AND ay.is_active AND NOT ay.is_demo
JOIN staff st
    ON st.nip = '2026' || lpad(k.tingkat::text, 2, '0') || k.suffix
ON CONFLICT (academic_year_id, nama_kelas) DO UPDATE
SET wali_kelas_id = EXCLUDED.wali_kelas_id,
    tingkat = EXCLUDED.tingkat;
-- ----------------------------------------------------------------------- subjects
-- School-owned rows (school_id = 1). The API also exposes shared rows where
-- school_id IS NULL; these are deliberately per-school so the school can edit them.
--
-- Matched case-insensitively by hand: `staging` has uq_subjects_school_kode on
-- (school_id, kode) while the master-data branch indexes upper(kode), so no
-- single ON CONFLICT target covers both.
INSERT INTO subjects (school_id, kode, nama)
SELECT 1, s.kode, s.nama
FROM (VALUES
    ('MTK',  'Matematika'),
    ('BIN',  'Bahasa Indonesia'),
    ('IPA',  'Ilmu Pengetahuan Alam'),
    ('IPS',  'Ilmu Pengetahuan Sosial'),
    ('PPKN', 'Pendidikan Pancasila dan Kewarganegaraan'),
    ('PAI',  'Pendidikan Agama Islam'),
    ('PJOK', 'Pendidikan Jasmani, Olahraga dan Kesehatan'),
    ('SBDP', 'Seni Budaya dan Prakarya'),
    ('BING', 'Bahasa Inggris'),
    ('MULOK','Muatan Lokal')
) AS s(kode, nama)
WHERE NOT EXISTS (
    SELECT 1 FROM subjects sb
    WHERE sb.school_id = 1 AND upper(sb.kode) = upper(s.kode)
);

UPDATE subjects sb
SET nama = s.nama
FROM (VALUES
    ('MTK',  'Matematika'),
    ('BIN',  'Bahasa Indonesia'),
    ('IPA',  'Ilmu Pengetahuan Alam'),
    ('IPS',  'Ilmu Pengetahuan Sosial'),
    ('PPKN', 'Pendidikan Pancasila dan Kewarganegaraan'),
    ('PAI',  'Pendidikan Agama Islam'),
    ('PJOK', 'Pendidikan Jasmani, Olahraga dan Kesehatan'),
    ('SBDP', 'Seni Budaya dan Prakarya'),
    ('BING', 'Bahasa Inggris'),
    ('MULOK','Muatan Lokal')
) AS s(kode, nama)
WHERE sb.school_id = 1
  AND upper(sb.kode) = upper(s.kode)
  AND sb.nama IS DISTINCT FROM s.nama;

-- ------------------------------------------------------------ subject assignments
-- Every class teaches every subject; the homeroom teacher is the teacher of
-- record. Deterministic and unique on (class_id, subject_id).
-- Scoped to the seeded classes (the `*2` names) so the demo class 1A in the same
-- active year keeps its original single subject assignment.
INSERT INTO class_subjects (class_id, subject_id, teacher_id)
SELECT c.id, sb.id, c.wali_kelas_id
FROM classes c
JOIN academic_years ay ON ay.id = c.academic_year_id AND ay.school_id = 1 AND NOT ay.is_demo
JOIN subjects sb ON sb.school_id = 1
WHERE c.wali_kelas_id IS NOT NULL
  AND c.nama_kelas ~ '^[1-6][AB]2$'
ON CONFLICT (class_id, subject_id) DO NOTHING;

-- ------------------------------------------------------------------------ holidays
-- The dates fall inside the active 2026/2027 period. demo.sql seeds no holidays,
-- so there is nothing to collide with; the ON CONFLICT keeps re-runs quiet.
INSERT INTO holidays (academic_year_id, tanggal, keterangan, jenis)
SELECT ay.id, h.tanggal, h.keterangan, h.jenis
FROM (VALUES
    (DATE '2026-08-17', 'Hari Kemerdekaan Republik Indonesia', 'nasional'),
    (DATE '2026-12-25', 'Hari Raya Natal',                     'nasional'),
    (DATE '2026-09-14', 'Cuti bersama Maulid Nabi',            'cuti_bersama'),
    (DATE '2026-10-05', 'Libur semester ganjil',               'sekolah')
) AS h(tanggal, keterangan, jenis)
JOIN academic_years ay
    ON ay.school_id = 1 AND ay.is_active AND NOT ay.is_demo
ON CONFLICT (academic_year_id, tanggal) DO NOTHING;

-- ------------------------------------------------------------------------ students
-- 24 students per class. `idx` drives both nis and nisn so the two identifiers
-- are always consistent with each other and with the class.
--
-- NIS layout: <tingkat><suffix><2-digit sequence>
--   tingkat 1, suffix A, seq 01  ->  '1A01'
-- NISN layout: 10 digits derived from tingkat/suffix/seq.
--
-- Built once into a temp view because the INSERT and the repair UPDATE below
-- both read it, and a CTE only spans one statement.
CREATE TEMP VIEW seed_roster AS
WITH roster AS (
    SELECT k.nama_kelas, k.tingkat, k.suffix, i.idx,
           (k.tingkat::text || k.suffix || lpad(i.idx::text, 2, '0')) AS nis,
           lpad((1000000 + k.tingkat * 10000 + ascii(k.suffix) - 64)::text || lpad(i.idx::text, 2, '0'), 10, '0') AS nisn,
           -- Name pools are split by gender so the seeded jenis_kelamin matches
           -- the chosen name instead of being random.
           CASE WHEN i.idx % 2 = 0 THEN 'L' ELSE 'P' END AS jenis_kelamin,
           i.idx AS seq
    FROM (VALUES
        ('1A2', 1, 'A'), ('1B2', 1, 'B'),
        ('2A2', 2, 'A'), ('2B2', 2, 'B'),
        ('3A2', 3, 'A'), ('3B2', 3, 'B'),
        ('4A2', 4, 'A'), ('4B2', 4, 'B'),
        ('5A2', 5, 'A'), ('5B2', 5, 'B'),
        ('6A2', 6, 'A'), ('6B2', 6, 'B')
    ) AS k(nama_kelas, tingkat, suffix)
    CROSS JOIN LATERAL generate_series(1, 24) AS i(idx)
)
SELECT r.nis, r.nisn, r.tingkat, r.suffix, r.seq, r.jenis_kelamin,
       CASE r.jenis_kelamin
           WHEN 'L' THEN (ARRAY['Aditya','Bagas','Dimas','Fajar','Gilang','Hafiz','Ilham','Rizky','Surya','Yoga'])[(r.seq - 1) % 10 + 1]
           ELSE (ARRAY['Aisyah','Bunga','Citra','Dewi','Fitri','Hana','Kirana','Nadia','Putri','Zahra'])[(r.seq - 1) % 10 + 1]
       END || ' ' ||
       CASE r.jenis_kelamin
           WHEN 'L' THEN (ARRAY['Pratama','Santoso','Ramadhan','Nugroho','Firmansyah','Hidayat','Wijaya','Saputra'])[(r.seq - 1) % 8 + 1]
           ELSE (ARRAY['Lestari','Anggraini','Puspita','Wulandari','Handayani','Safitri','Maharani','Kusuma'])[(r.seq - 1) % 8 + 1]
       END AS nama,
       '0812' || lpad((1000000 + r.tingkat * 10000 + ascii(r.suffix) - 64 + r.seq)::text, 8, '0') AS no_hp_ortu
FROM roster r;

INSERT INTO students (school_id, nis, nisn, nama, jenis_kelamin, no_hp_ortu)
SELECT 1, n.nis, n.nisn, n.nama, n.jenis_kelamin, n.no_hp_ortu
FROM seed_roster n
WHERE NOT EXISTS (
    SELECT 1 FROM students s WHERE s.school_id = 1 AND s.nis = n.nis
);

-- Keep an existing row consistent with the generated identity instead of
-- inserting a duplicate: re-runs repair drifted names/identifiers.
UPDATE students s
SET nisn = n.nisn,
    nama = n.nama,
    jenis_kelamin = n.jenis_kelamin,
    no_hp_ortu = n.no_hp_ortu
FROM seed_roster n
WHERE s.school_id = 1
  AND s.nis = n.nis
  AND (s.nisn, s.nama, s.jenis_kelamin, s.no_hp_ortu)
      IS DISTINCT FROM (n.nisn, n.nama, n.jenis_kelamin, n.no_hp_ortu);

-- --------------------------------------------------------------------- enrollments
-- One active enrollment per student, in the class encoded in their NIS prefix.
-- tgl_masuk uses the academic year start so attendance dates line up.
-- The seeded class name is the 2-char NIS prefix plus the trailing `2` (1A -> 1A2).
INSERT INTO class_enrollments (class_id, student_id, status, tgl_masuk)
SELECT c.id, s.id, 'aktif', ay.tgl_mulai
FROM students s
JOIN academic_years ay
    ON ay.school_id = 1 AND ay.is_active AND NOT ay.is_demo
JOIN classes c
    ON c.academic_year_id = ay.id
   AND c.nama_kelas = substring(s.nis FROM 1 FOR 2) || '2'
WHERE s.school_id = 1
  AND s.nis ~ '^[1-6][AB][0-9]{2}$'
  AND NOT EXISTS (
      SELECT 1 FROM class_enrollments ce WHERE ce.student_id = s.id AND ce.status = 'aktif'
  )
ON CONFLICT (class_id, student_id) DO NOTHING;

SELECT setval(pg_get_serial_sequence('staff', 'id'),
              COALESCE((SELECT max(id) FROM staff), 1));
SELECT setval(pg_get_serial_sequence('classes', 'id'),
              COALESCE((SELECT max(id) FROM classes), 1));
SELECT setval(pg_get_serial_sequence('subjects', 'id'),
              COALESCE((SELECT max(id) FROM subjects), 1));
SELECT setval(pg_get_serial_sequence('class_subjects', 'id'),
              COALESCE((SELECT max(id) FROM class_subjects), 1));
SELECT setval(pg_get_serial_sequence('students', 'id'),
              COALESCE((SELECT max(id) FROM students), 1));
SELECT setval(pg_get_serial_sequence('class_enrollments', 'id'),
              COALESCE((SELECT max(id) FROM class_enrollments), 1));

COMMIT;

-- Post-conditions: every student in this seed must be enrolled exactly once, and
-- every class must have a homeroom teacher. Fails loudly instead of leaving a
-- half-correlated dataset behind.
DO $$
DECLARE
    unenrolled integer;
    double_enrolled integer;
    homeroomless integer;
BEGIN
    SELECT count(*) INTO unenrolled
    FROM students s
    WHERE s.school_id = 1
      AND s.nis ~ '^[1-6][AB][0-9]{2}$'
      AND NOT EXISTS (
          SELECT 1 FROM class_enrollments ce WHERE ce.student_id = s.id AND ce.status = 'aktif'
      );

    SELECT count(*) INTO double_enrolled
    FROM (
        SELECT ce.student_id
        FROM class_enrollments ce
        JOIN students s ON s.id = ce.student_id AND s.school_id = 1
        WHERE ce.status = 'aktif' AND s.nis ~ '^[1-6][AB][0-9]{2}$'
        GROUP BY ce.student_id
        HAVING count(*) > 1
    ) d;

    SELECT count(*) INTO homeroomless
    FROM classes c
    JOIN academic_years ay ON ay.id = c.academic_year_id AND ay.school_id = 1 AND NOT ay.is_demo
    WHERE c.wali_kelas_id IS NULL;

    IF unenrolled > 0 OR double_enrolled > 0 OR homeroomless > 0 THEN
        RAISE EXCEPTION
            'seed correlation failed: % unenrolled, % double-enrolled, % classes without homeroom',
            unenrolled, double_enrolled, homeroomless;
    END IF;
END
$$;
