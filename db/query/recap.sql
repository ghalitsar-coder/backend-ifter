-- name: GenerateStudentAttendanceRecaps :one
WITH source AS (
    SELECT totals.* FROM student_recap_source_totals totals
    WHERE totals.school_id = sqlc.arg(school_id) AND totals.bulan = sqlc.arg(bulan) AND totals.tahun = sqlc.arg(tahun)
), ready AS (
    SELECT EXISTS (SELECT 1 FROM source WHERE total_dijadwalkan > total_belum_tercatat) AS available
), generated AS (
INSERT INTO student_attendance_recaps (
    student_id, class_id, bulan, tahun, total_hadir, total_sakit, total_izin, total_alpa,
    total_dijadwalkan, total_belum_tercatat, persentase_hadir, source_revision
)
SELECT l.student_id, l.class_id, l.bulan, l.tahun, l.total_hadir, l.total_sakit, l.total_izin, l.total_alpa,
       l.total_dijadwalkan, l.total_belum_tercatat, l.persentase_hadir, l.source_revision
FROM source l WHERE (SELECT available FROM ready)
ON CONFLICT (student_id, class_id, bulan, tahun)
DO UPDATE SET
    total_hadir = EXCLUDED.total_hadir,
    total_sakit = EXCLUDED.total_sakit,
    total_izin = EXCLUDED.total_izin,
    total_alpa = EXCLUDED.total_alpa,
    total_dijadwalkan = EXCLUDED.total_dijadwalkan,
    total_belum_tercatat = EXCLUDED.total_belum_tercatat,
    persentase_hadir = EXCLUDED.persentase_hadir,
    source_revision = EXCLUDED.source_revision
WHERE student_attendance_recaps.status_kunci = 'draft'
) SELECT available FROM ready;

-- name: ListStudentAttendanceRecapsLive :many
WITH live AS (
    SELECT * FROM student_recap_source_totals
    WHERE school_id = sqlc.arg(school_id) AND bulan = sqlc.arg(bulan) AND tahun = sqlc.arg(tahun)
), locked AS (
    SELECT r.student_id, r.class_id
    FROM student_attendance_recaps r
    JOIN classes c ON c.id = r.class_id
    JOIN academic_years ay ON ay.id = c.academic_year_id
    WHERE NOT ay.is_demo AND ay.school_id = sqlc.arg(school_id)
      AND r.bulan = sqlc.arg(bulan) AND r.tahun = sqlc.arg(tahun) AND r.status_kunci = 'dikunci'
), recap_keys AS (
    SELECT l.student_id, l.class_id FROM live l
    UNION
    SELECT f.student_id, f.class_id FROM locked f
)
SELECT COALESCE(r.id, 0)::bigint AS id,
       st.id AS student_id, st.nama AS student_name, c.id AS class_id, c.nama_kelas AS class_name,
       sqlc.arg(bulan)::smallint AS bulan, sqlc.arg(tahun)::smallint AS tahun,
       COALESCE(CASE WHEN r.status_kunci = 'dikunci' THEN r.total_hadir ELSE l.total_hadir END, 0)::integer AS total_hadir,
       COALESCE(CASE WHEN r.status_kunci = 'dikunci' THEN r.total_sakit ELSE l.total_sakit END, 0)::integer AS total_sakit,
       COALESCE(CASE WHEN r.status_kunci = 'dikunci' THEN r.total_izin ELSE l.total_izin END, 0)::integer AS total_izin,
       COALESCE(CASE WHEN r.status_kunci = 'dikunci' THEN r.total_alpa ELSE l.total_alpa END, 0)::integer AS total_alpa,
       COALESCE(CASE WHEN r.status_kunci = 'dikunci' THEN r.total_dijadwalkan ELSE l.total_dijadwalkan END, 0)::integer AS total_dijadwalkan,
       COALESCE(CASE WHEN r.status_kunci = 'dikunci' THEN r.total_belum_tercatat ELSE l.total_belum_tercatat END, 0)::integer AS total_belum_tercatat,
       COALESCE(CASE WHEN r.status_kunci = 'dikunci' THEN r.persentase_hadir ELSE l.persentase_hadir END, 0)::float8 AS persentase_hadir,
       COALESCE(CASE WHEN r.status_kunci = 'dikunci' THEN r.source_revision ELSE l.source_revision END, '')::text AS source_revision,
       COALESCE(r.status_kunci, 'draft')::text AS status_kunci, r.verified_by,
       COALESCE(r.created_at, now()) AS created_at
FROM recap_keys k
JOIN students st ON st.id = k.student_id
JOIN classes c ON c.id = k.class_id
JOIN academic_years ay ON ay.id = c.academic_year_id
LEFT JOIN live l ON l.student_id = k.student_id AND l.class_id = k.class_id
LEFT JOIN student_attendance_recaps r
    ON r.student_id = k.student_id AND r.class_id = k.class_id
   AND r.bulan = sqlc.arg(bulan) AND r.tahun = sqlc.arg(tahun)
WHERE NOT ay.is_demo AND ay.school_id = sqlc.arg(school_id)
  AND (sqlc.narg(teacher_user_id)::bigint IS NULL OR EXISTS (
      SELECT 1 FROM staff teacher
      JOIN users u ON u.id = teacher.user_id AND u.school_id = ay.school_id
      WHERE teacher.user_id = sqlc.narg(teacher_user_id) AND teacher.is_active
        AND (teacher.id = c.wali_kelas_id OR EXISTS (
            SELECT 1 FROM class_subjects cs WHERE cs.class_id = c.id AND cs.teacher_id = teacher.id
        ))
  ))
ORDER BY c.tingkat, c.nama_kelas, st.nama, st.id;

-- name: ListStudentDailyAttendances :many
SELECT s.tanggal, COALESCE(sa.status, 'belum_tercatat')::text AS status, sa.keterangan,
       s.id AS session_id, s.class_id, s.class_subject_id, s.is_locked,
       COALESCE(sa.revision, 0)::bigint AS revision,
       EXISTS (
           SELECT 1 FROM student_attendance_recaps r
           WHERE r.class_id = s.class_id AND r.bulan = sqlc.arg(bulan) AND r.tahun = sqlc.arg(tahun)
             AND r.status_kunci = 'dikunci'
       )::boolean AS period_locked
FROM attendance_session_roster roster
JOIN attendance_sessions s ON s.id = roster.session_id
JOIN classes c ON c.id = s.class_id
JOIN academic_years ay ON ay.id = c.academic_year_id
LEFT JOIN student_attendances sa ON sa.session_id = s.id AND sa.student_id = roster.student_id
WHERE roster.student_id = sqlc.arg(student_id)
  AND NOT ay.is_demo AND ay.school_id = sqlc.arg(school_id)
  AND s.tanggal >= make_date(sqlc.arg(tahun)::integer, sqlc.arg(bulan)::integer, 1)
  AND s.tanggal < (make_date(sqlc.arg(tahun)::integer, sqlc.arg(bulan)::integer, 1) + interval '1 month')::date
  AND (sqlc.narg(class_id)::bigint IS NULL OR s.class_id = sqlc.narg(class_id))
  AND s.class_subject_id IS NOT DISTINCT FROM sqlc.narg(class_subject_id)::bigint
  AND (sqlc.narg(teacher_user_id)::bigint IS NULL OR EXISTS (
      SELECT 1 FROM staff teacher
      JOIN users u ON u.id = teacher.user_id AND u.school_id = ay.school_id
      WHERE teacher.user_id = sqlc.narg(teacher_user_id) AND teacher.is_active
        AND (s.class_subject_id IS NULL AND c.wali_kelas_id = teacher.id OR EXISTS (
            SELECT 1 FROM class_subjects cs
            WHERE cs.id = s.class_subject_id AND cs.class_id = c.id AND cs.teacher_id = teacher.id
        ))
  ))
ORDER BY s.tanggal, s.id;

-- name: ListStudentAttendanceRecaps :many
SELECT r.id, r.student_id, st.nama AS student_name, r.class_id, c.nama_kelas AS class_name,
       r.bulan, r.tahun, r.total_hadir, r.total_sakit, r.total_izin, r.total_alpa,
       r.total_dijadwalkan, r.total_belum_tercatat, r.persentase_hadir::float8 AS persentase_hadir,
       COALESCE(r.source_revision, '')::text AS source_revision, r.status_kunci, r.verified_by, r.created_at
FROM student_attendance_recaps r
JOIN students st ON st.id = r.student_id
JOIN classes c ON c.id = r.class_id
JOIN academic_years ay ON ay.id = c.academic_year_id
WHERE NOT ay.is_demo AND ay.school_id = sqlc.arg(school_id) AND r.bulan = sqlc.arg(bulan) AND r.tahun = sqlc.arg(tahun)
ORDER BY c.tingkat, c.nama_kelas, st.nama, st.id;

-- name: StudentAttendanceRecapStatus :one
SELECT r.status_kunci
FROM student_attendance_recaps r
JOIN classes c ON c.id = r.class_id
JOIN academic_years ay ON ay.id = c.academic_year_id
WHERE r.id = sqlc.arg(id) AND NOT ay.is_demo AND ay.school_id = sqlc.arg(school_id);

-- name: LockStudentRecapClass :one
SELECT c.id
FROM student_attendance_recaps r
JOIN classes c ON c.id = r.class_id
JOIN academic_years ay ON ay.id = c.academic_year_id
WHERE r.id = sqlc.arg(id) AND NOT ay.is_demo AND ay.school_id = sqlc.arg(school_id)
FOR NO KEY UPDATE OF c;

-- name: VerifyStudentAttendanceRecap :one
UPDATE student_attendance_recaps r
SET status_kunci = 'dikunci', verified_by = sqlc.arg(user_id),
    total_hadir = l.total_hadir, total_sakit = l.total_sakit, total_izin = l.total_izin,
    total_alpa = l.total_alpa, total_dijadwalkan = l.total_dijadwalkan,
    total_belum_tercatat = l.total_belum_tercatat, persentase_hadir = l.persentase_hadir,
    source_revision = l.source_revision
FROM student_recap_source_totals l JOIN schools sc ON sc.id = l.school_id
WHERE r.id = sqlc.arg(id) AND l.school_id = sqlc.arg(school_id)
  AND r.student_id = l.student_id AND r.class_id = l.class_id AND r.bulan = l.bulan AND r.tahun = l.tahun
  AND r.status_kunci = 'draft' AND l.source_revision = sqlc.arg(source_revision)::text
  AND make_date(r.tahun, r.bulan, 1) < date_trunc('month', now() AT TIME ZONE sc.time_zone)::date
  AND NOT EXISTS (
      SELECT 1 FROM attendance_sessions pending
      WHERE pending.class_id = r.class_id AND pending.class_subject_id IS NULL AND NOT pending.is_locked
        AND pending.tanggal >= make_date(r.tahun, r.bulan, 1)
        AND pending.tanggal < (make_date(r.tahun, r.bulan, 1) + interval '1 month')::date
  )
RETURNING r.id, r.status_kunci, r.verified_by;

-- name: GenerateStaffAttendanceRecaps :execrows
WITH period AS (
    SELECT make_date(sqlc.arg(tahun)::integer, sqlc.arg(bulan)::integer, 1) AS starts_on,
           (now() AT TIME ZONE sc.time_zone)::date AS today
    FROM schools sc WHERE sc.id = sqlc.arg(school_id)
), workdays AS (
    SELECT calendar.day::date AS workday
    FROM period p
    CROSS JOIN LATERAL generate_series(p.starts_on::timestamp,
        LEAST((p.starts_on + interval '1 month' - interval '1 day')::date, p.today)::timestamp,
        interval '1 day') AS calendar(day)
    WHERE extract(isodow FROM calendar.day) < 6
      AND NOT EXISTS (
          SELECT 1 FROM holidays h JOIN academic_years holiday_year ON holiday_year.id = h.academic_year_id
          WHERE h.tanggal = calendar.day::date AND holiday_year.school_id = sqlc.arg(school_id)
      )
), scoped_staff AS (
    SELECT st.id FROM staff st JOIN users u ON u.id = st.user_id
    WHERE u.school_id = sqlc.arg(school_id)
      AND (st.is_active OR EXISTS (
          SELECT 1 FROM staff_attendances a JOIN workdays w ON w.workday = a.tanggal WHERE a.staff_id = st.id
      ) OR EXISTS (
          SELECT 1 FROM staff_attendance_recaps r
          WHERE r.staff_id = st.id AND r.bulan = sqlc.arg(bulan) AND r.tahun = sqlc.arg(tahun)
      ))
), attendance_totals AS (
    SELECT st.id AS staff_id, count(w.workday)::integer AS total_hari_kerja,
           count(*) FILTER (WHERE a.status = 'hadir')::integer AS total_hadir,
           count(*) FILTER (WHERE a.status = 'terlambat')::integer AS total_terlambat,
           count(*) FILTER (WHERE a.status = 'izin')::integer AS total_izin,
           count(*) FILTER (WHERE a.status = 'sakit')::integer AS total_sakit,
           count(*) FILTER (WHERE a.status = 'alpa')::integer AS total_alpa,
           count(*) FILTER (WHERE w.workday IS NOT NULL AND a.id IS NULL)::integer AS total_belum_tercatat,
           encode(sha256(convert_to(COALESCE(jsonb_agg(
               jsonb_build_array(w.workday, a.id, a.status, a.jam_masuk, a.jam_pulang, a.keterangan)
               ORDER BY w.workday
           ) FILTER (WHERE w.workday IS NOT NULL), '[]'::jsonb)::text, 'UTF8')), 'hex')::text AS source_revision
    FROM scoped_staff st
    LEFT JOIN workdays w ON true
    LEFT JOIN staff_attendances a ON a.staff_id = st.id AND a.tanggal = w.workday
    GROUP BY st.id
)
INSERT INTO staff_attendance_recaps (
    staff_id, bulan, tahun, total_hari_kerja, total_hadir, total_terlambat,
    total_izin, total_sakit, total_alpa, total_belum_tercatat, persentase_hadir, source_revision
)
SELECT a.staff_id, sqlc.arg(bulan)::smallint, sqlc.arg(tahun)::smallint, a.total_hari_kerja,
       a.total_hadir, a.total_terlambat, a.total_izin, a.total_sakit, a.total_alpa, a.total_belum_tercatat,
       COALESCE(round(100.0 * (a.total_hadir + a.total_terlambat) / NULLIF(a.total_hari_kerja, 0), 2), 0),
       a.source_revision
FROM attendance_totals a
ON CONFLICT (staff_id, bulan, tahun)
DO UPDATE SET
    total_hari_kerja = EXCLUDED.total_hari_kerja,
    total_hadir = EXCLUDED.total_hadir,
    total_terlambat = EXCLUDED.total_terlambat,
    total_izin = EXCLUDED.total_izin,
    total_sakit = EXCLUDED.total_sakit,
    total_alpa = EXCLUDED.total_alpa,
    total_belum_tercatat = EXCLUDED.total_belum_tercatat,
    persentase_hadir = EXCLUDED.persentase_hadir,
    source_revision = EXCLUDED.source_revision
WHERE staff_attendance_recaps.status_kunci = 'draft';

-- name: ListStaffAttendanceRecaps :many
SELECT r.id, r.staff_id, st.nama AS staff_name, st.nip, r.bulan, r.tahun, r.total_hari_kerja,
       r.total_hadir, r.total_terlambat, r.total_izin, r.total_sakit, r.total_alpa,
       r.total_belum_tercatat, r.persentase_hadir::float8 AS persentase_hadir, COALESCE(r.source_revision, '')::text AS source_revision,
       r.status_kunci, r.verified_by, r.created_at
FROM staff_attendance_recaps r
JOIN staff st ON st.id = r.staff_id
JOIN users u ON u.id = st.user_id
WHERE u.school_id = sqlc.arg(school_id) AND r.bulan = sqlc.arg(bulan) AND r.tahun = sqlc.arg(tahun)
ORDER BY st.nama, st.id;

-- name: StaffAttendanceRecapStatus :one
SELECT r.status_kunci
FROM staff_attendance_recaps r
JOIN staff st ON st.id = r.staff_id
JOIN users u ON u.id = st.user_id
WHERE r.id = sqlc.arg(id) AND u.school_id = sqlc.arg(school_id);

-- name: StaffAttendanceRecapPeriod :one
SELECT r.bulan, r.tahun
FROM staff_attendance_recaps r
JOIN staff st ON st.id = r.staff_id
JOIN users u ON u.id = st.user_id
WHERE r.id = sqlc.arg(id) AND u.school_id = sqlc.arg(school_id);

-- name: VerifyStaffAttendanceRecap :one
UPDATE staff_attendance_recaps r
SET status_kunci = 'dikunci', verified_by = sqlc.arg(user_id)
FROM staff st JOIN users u ON u.id = st.user_id JOIN schools sc ON sc.id = u.school_id
WHERE r.id = sqlc.arg(id) AND r.staff_id = st.id AND u.school_id = sqlc.arg(school_id)
  AND r.status_kunci = 'draft' AND r.total_hari_kerja > 0 AND r.total_belum_tercatat = 0
  AND r.source_revision = sqlc.arg(source_revision)::text
  AND make_date(r.tahun, r.bulan, 1) < date_trunc('month', now() AT TIME ZONE sc.time_zone)::date
RETURNING r.id, r.status_kunci, r.verified_by;

-- name: ListTeacherAttendanceSessions :many
SELECT s.id AS session_id, d.tanggal, EXTRACT(MONTH FROM d.tanggal)::smallint AS bulan,
       EXTRACT(YEAR FROM d.tanggal)::smallint AS tahun, c.id AS class_id, c.nama_kelas AS class_name,
       st.id AS teacher_id, st.nama AS teacher_name,
       count(*)::integer AS total_recorded,
       count(*) FILTER (WHERE d.status = 'hadir')::integer AS total_hadir,
       count(*) FILTER (WHERE d.status = 'sakit')::integer AS total_sakit,
       count(*) FILTER (WHERE d.status = 'izin')::integer AS total_izin,
       count(*) FILTER (WHERE d.status = 'alpa')::integer AS total_alpa
FROM student_recap_daily_source d
JOIN attendance_sessions s ON s.id = d.session_id
JOIN classes c ON c.id = d.class_id
JOIN staff st ON st.id = s.recorded_by
JOIN users u ON u.id = st.user_id AND u.school_id = d.school_id
WHERE d.school_id = sqlc.arg(school_id) AND d.is_locked AND d.status IS NOT NULL
  AND (sqlc.narg(bulan)::smallint IS NULL OR EXTRACT(MONTH FROM d.tanggal) = sqlc.narg(bulan))
  AND (sqlc.narg(tahun)::smallint IS NULL OR EXTRACT(YEAR FROM d.tanggal) = sqlc.narg(tahun))
GROUP BY s.id, d.tanggal, c.id, c.nama_kelas, c.tingkat, st.id, st.nama
ORDER BY d.tanggal DESC, c.tingkat, c.nama_kelas, s.id DESC;
