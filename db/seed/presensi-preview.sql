-- Local preview seed: a full class roster with attendance across the whole academic year.
-- Not a migration: production databases should not get fake pupils.
-- Apply with: docker compose exec -T postgres psql -U app -d app < db/seed/presensi-preview.sql
-- Safe to re-run.
--
-- Why this exists: the base demo seed only ships three pupils in November, so every recap
-- filter other than that single month rendered an empty table. This file fills July-December
-- 2026 (semester ganjil) and January-June 2027 (semester genap) with 40 pupils each, weekday
-- sessions, and correlated attendance so no month/semester choice is ever blank.

-- ---------------------------------------------------------------- classes for both years

INSERT INTO academic_years (id, school_id, nama, semester, tgl_mulai, tgl_selesai, is_active)
OVERRIDING SYSTEM VALUE VALUES
    (2, 1, '2027/2028', 'genap', DATE '2027-01-01', DATE '2027-06-30', FALSE)
ON CONFLICT (id) DO NOTHING;

INSERT INTO classes (id, academic_year_id, wali_kelas_id, nama_kelas, tingkat)
OVERRIDING SYSTEM VALUE VALUES
    (2, 2, 1, '1A', 1)
ON CONFLICT (id) DO NOTHING;

-- ---------------------------------------------------------------- 40 pupils in the demo class

INSERT INTO students (school_id, nis, nisn, nama, jenis_kelamin, no_hp_ortu)
SELECT
    1,
    lpad((1000 + i)::text, 4, '0'),
    (7700000 + i)::text,
    (ARRAY[
        'Aditya', 'Aisyah', 'Budi', 'Cahaya', 'Dimas', 'Eka', 'Fajar', 'Gita',
        'Hadi', 'Indah', 'Joko', 'Kartika', 'Lukman', 'Maya', 'Naufal', 'Olivia',
        'Putra', 'Qory', 'Rian', 'Siti', 'Taufik', 'Umi', 'Vanesha', 'Wahyu',
        'Xaverius', 'Yuni', 'Zainal', 'Annisa', 'Bambang', 'Citra', 'Doni', 'Eri',
        'Farel', 'Giring', 'Hanum', 'Irfan', 'Jihan', 'Kirana', 'Rahmat', 'Salma'
    ])[i]
        || ' '
        || (ARRAY[
            'Pratama', 'Putri', 'Santoso', 'Lestari', 'Anggara', 'Nuraini', 'Maulana', 'Gutawa',
            'Purnomo', 'Permata', 'Anwar', 'Sari', 'Hakim', 'Estianty', 'Hakim', 'Zalianty',
            'Siregar', 'Sandioriva', 'Masiv', 'Aminah', 'Hidayat', 'Kalsum', 'Prescilla', 'Hidayat',
            'Tan', 'Shara', 'Arifin', 'Pohan', 'Trihatmodjo', 'Scholastika', 'Salmanan', 'Cahyadi',
            'Prayoga', 'Ganesha', 'Salsabila', 'Hakim', 'Fahira', 'Larasati', 'Wijaya', 'Ramadhani'
        ])[i],
    CASE WHEN i % 2 = 0 THEN 'L' ELSE 'P' END,
    '0812000' || lpad(i::text, 4, '0')
FROM generate_series(1, 40) AS i
ON CONFLICT (school_id, nis) DO NOTHING;

-- Enroll the 40 seeded pupils into both demo classes.
INSERT INTO class_enrollments (class_id, student_id, tgl_masuk)
SELECT c.id, s.id, DATE '2026-07-01'
FROM classes c
CROSS JOIN students s
WHERE c.id IN (1, 2)
  AND s.school_id = 1
  AND s.nis BETWEEN '1001' AND '1040'
ON CONFLICT DO NOTHING;

-- ---------------------------------------------------------------- weekday attendance sessions

-- One daily session per weekday for the whole school year, so every month has data.
INSERT INTO attendance_sessions (class_id, class_subject_id, recorded_by, tanggal, is_locked)
SELECT c.id, NULL, 1, d::date, TRUE
FROM classes c
CROSS JOIN generate_series(DATE '2026-07-01', DATE '2027-06-30', INTERVAL '1 day') AS d
WHERE c.id IN (1, 2)
  AND extract(isodow FROM d) < 6
ON CONFLICT DO NOTHING;

-- ---------------------------------------------------------------- correlated per-pupil attendance

-- Each pupil gets a different absence pattern, so hadir/sakit/izin/alpa and the percentages all
-- vary instead of every row reading 100%. Weekdays are numbered per month so the pattern repeats
-- inside a month but still yields a realistic distribution.
INSERT INTO student_attendances (session_id, student_id, status, keterangan)
SELECT
    ses.id,
    st.id,
    CASE
        WHEN (st.id + extract(day FROM ses.tanggal)::int) % 17 = 0 THEN 'alpa'
        WHEN (st.id + extract(day FROM ses.tanggal)::int) % 11 = 0 THEN 'sakit'
        WHEN (st.id + extract(day FROM ses.tanggal)::int) % 7 = 0 THEN 'izin'
        ELSE 'hadir'
    END,
    CASE
        WHEN (st.id + extract(day FROM ses.tanggal)::int) % 17 = 0 THEN 'Tanpa keterangan'
        WHEN (st.id + extract(day FROM ses.tanggal)::int) % 11 = 0 THEN 'Sakit demam'
        WHEN (st.id + extract(day FROM ses.tanggal)::int) % 7 = 0 THEN 'Keperluan keluarga'
        ELSE NULL
    END
FROM attendance_sessions ses
JOIN attendance_session_roster sr ON sr.session_id = ses.id
JOIN students st ON st.id = sr.student_id
WHERE ses.class_id IN (1, 2) AND ses.class_subject_id IS NULL
ON CONFLICT (session_id, student_id) DO NOTHING;

-- ---------------------------------------------------------------- recap rows for every month

-- Rebuild the monthly recap for every month that now has attendance, so the recap page has rows
-- for each filter choice without waiting for a manual generate sweep.
INSERT INTO student_attendance_recaps (
    student_id, class_id, bulan, tahun,
    total_hadir, total_sakit, total_izin, total_alpa, persentase_hadir, status_kunci
)
SELECT
    sa.student_id,
    ses.class_id,
    extract(month FROM ses.tanggal)::smallint,
    extract(year FROM ses.tanggal)::smallint,
    count(*) FILTER (WHERE sa.status = 'hadir')::integer,
    count(*) FILTER (WHERE sa.status = 'sakit')::integer,
    count(*) FILTER (WHERE sa.status = 'izin')::integer,
    count(*) FILTER (WHERE sa.status = 'alpa')::integer,
    round(100.0 * count(*) FILTER (WHERE sa.status = 'hadir') / count(*), 2),
    'draft'
FROM student_attendances sa
JOIN attendance_sessions ses ON ses.id = sa.session_id
WHERE ses.class_id IN (1, 2) AND ses.class_subject_id IS NULL
GROUP BY sa.student_id, ses.class_id, extract(month FROM ses.tanggal), extract(year FROM ses.tanggal)
ON CONFLICT (student_id, class_id, bulan, tahun) DO UPDATE SET
    total_hadir = EXCLUDED.total_hadir,
    total_sakit = EXCLUDED.total_sakit,
    total_izin = EXCLUDED.total_izin,
    total_alpa = EXCLUDED.total_alpa,
    persentase_hadir = EXCLUDED.persentase_hadir
WHERE student_attendance_recaps.status_kunci = 'draft';

-- ---------------------------------------------------------------- previous academic year

-- One pupil may be active in a single class only (uq_class_enrollments_active), so the earlier
-- year uses its own alumni roster instead of reusing the current pupils.
INSERT INTO academic_years (id, school_id, nama, semester, tgl_mulai, tgl_selesai, is_active)
OVERRIDING SYSTEM VALUE VALUES
    (3, 1, '2025/2026', 'ganjil', DATE '2025-07-01', DATE '2026-06-30', FALSE)
ON CONFLICT (id) DO NOTHING;

INSERT INTO classes (id, academic_year_id, wali_kelas_id, nama_kelas, tingkat)
OVERRIDING SYSTEM VALUE VALUES
    (3, 3, 1, '1A', 1)
ON CONFLICT (id) DO NOTHING;

INSERT INTO students (school_id, nis, nisn, nama, jenis_kelamin, no_hp_ortu, is_active)
SELECT
    1,
    lpad((2000 + i)::text, 4, '0'),
    (8800000 + i)::text,
    'Alumni ' || i || ' Kelas 1A',
    CASE WHEN i % 2 = 0 THEN 'L' ELSE 'P' END,
    '0813000' || lpad(i::text, 4, '0'),
    FALSE
FROM generate_series(1, 40) AS i
ON CONFLICT (school_id, nis) DO NOTHING;

INSERT INTO class_enrollments (class_id, student_id, status, tgl_masuk)
SELECT 3, s.id, 'naik_kelas', DATE '2025-07-01'
FROM students s
WHERE s.school_id = 1 AND s.nis BETWEEN '2001' AND '2040'
ON CONFLICT DO NOTHING;

INSERT INTO attendance_sessions (class_id, class_subject_id, recorded_by, tanggal, is_locked)
SELECT 3, NULL, 1, d::date, TRUE
FROM generate_series(DATE '2025-07-01', DATE '2026-06-30', INTERVAL '1 day') AS d
WHERE extract(isodow FROM d) < 6
ON CONFLICT DO NOTHING;

-- The fixture has the historical membership that is unavailable to the
-- active-enrollment snapshot for departed pupils.
INSERT INTO attendance_session_roster (session_id, student_id)
SELECT ses.id, ce.student_id
FROM attendance_sessions ses
JOIN class_enrollments ce ON ce.class_id = ses.class_id
JOIN students st ON st.id = ce.student_id
WHERE ses.class_id = 3 AND ses.class_subject_id IS NULL
  AND st.school_id = 1 AND st.nis BETWEEN '2001' AND '2040' AND ce.tgl_masuk <= ses.tanggal
ON CONFLICT DO NOTHING;

INSERT INTO student_attendances (session_id, student_id, status, keterangan)
SELECT ses.id, st.id,
  CASE
    WHEN (st.id + extract(day FROM ses.tanggal)::int) % 19 = 0 THEN 'alpa'
    WHEN (st.id + extract(day FROM ses.tanggal)::int) % 13 = 0 THEN 'sakit'
    WHEN (st.id + extract(day FROM ses.tanggal)::int) % 8 = 0 THEN 'izin'
    ELSE 'hadir'
  END, NULL
FROM attendance_sessions ses
JOIN attendance_session_roster sr ON sr.session_id = ses.id
JOIN students st ON st.id = sr.student_id
WHERE ses.class_id = 3 AND ses.class_subject_id IS NULL
ON CONFLICT (session_id, student_id) DO NOTHING;

INSERT INTO student_attendance_recaps (student_id, class_id, bulan, tahun,
  total_hadir, total_sakit, total_izin, total_alpa, persentase_hadir, status_kunci)
SELECT sa.student_id, ses.class_id,
  extract(month FROM ses.tanggal)::smallint, extract(year FROM ses.tanggal)::smallint,
  count(*) FILTER (WHERE sa.status='hadir')::integer,
  count(*) FILTER (WHERE sa.status='sakit')::integer,
  count(*) FILTER (WHERE sa.status='izin')::integer,
  count(*) FILTER (WHERE sa.status='alpa')::integer,
  round(100.0 * count(*) FILTER (WHERE sa.status='hadir') / count(*), 2), 'draft'
FROM student_attendances sa
JOIN attendance_sessions ses ON ses.id = sa.session_id
WHERE ses.class_id = 3 AND ses.class_subject_id IS NULL
GROUP BY sa.student_id, ses.class_id, extract(month FROM ses.tanggal), extract(year FROM ses.tanggal)
ON CONFLICT (student_id, class_id, bulan, tahun) DO UPDATE SET
  total_hadir=EXCLUDED.total_hadir, total_sakit=EXCLUDED.total_sakit,
  total_izin=EXCLUDED.total_izin, total_alpa=EXCLUDED.total_alpa,
  persentase_hadir=EXCLUDED.persentase_hadir
WHERE student_attendance_recaps.status_kunci='draft';

SELECT setval(pg_get_serial_sequence('academic_years', 'id'), (SELECT max(id) FROM academic_years));
SELECT setval(pg_get_serial_sequence('classes', 'id'), (SELECT max(id) FROM classes));
SELECT setval(pg_get_serial_sequence('students', 'id'), (SELECT max(id) FROM students));
SELECT setval(pg_get_serial_sequence('class_enrollments', 'id'), (SELECT max(id) FROM class_enrollments));
SELECT setval(pg_get_serial_sequence('attendance_sessions', 'id'), (SELECT max(id) FROM attendance_sessions));
SELECT setval(pg_get_serial_sequence('student_attendances', 'id'), (SELECT max(id) FROM student_attendances));
SELECT setval(pg_get_serial_sequence('student_attendance_recaps', 'id'), (SELECT max(id) FROM student_attendance_recaps));
