-- name: StaffIDByUserID :one
SELECT id
FROM staff
WHERE user_id = sqlc.arg(user_id)::bigint AND is_active;

-- name: StaffIDForAttendanceActor :one
SELECT st.id
FROM staff st
JOIN users u ON u.id = st.user_id
WHERE u.id = sqlc.arg(user_id) AND u.school_id = sqlc.arg(school_id) AND st.is_active;

-- A guru may record for a class they teach (or are wali kelas of); a specific
-- subject session must belong to them.
-- name: CanRecordAttendance :one
SELECT EXISTS (
    SELECT 1
    FROM classes c
    JOIN academic_years ay ON ay.id = c.academic_year_id
    WHERE c.id = sqlc.arg(class_id)
      AND ay.school_id = sqlc.arg(school_id)
      AND (
          (sqlc.narg(class_subject_id)::bigint IS NOT NULL AND EXISTS (
              SELECT 1
              FROM class_subjects cs
              WHERE cs.id = sqlc.narg(class_subject_id)
                AND cs.class_id = c.id
                AND cs.teacher_id = sqlc.arg(staff_id)
          ))
          OR
          (sqlc.narg(class_subject_id)::bigint IS NULL AND (
              c.wali_kelas_id = sqlc.arg(staff_id)
              OR EXISTS (
                  SELECT 1
                  FROM class_subjects cs2
                  WHERE cs2.class_id = c.id AND cs2.teacher_id = sqlc.arg(staff_id)
              )
          ))
      )
);

-- name: CreateAttendanceSession :one
INSERT INTO attendance_sessions (class_id, class_subject_id, recorded_by, tanggal)
VALUES (sqlc.arg(class_id), sqlc.narg(class_subject_id), sqlc.arg(recorded_by), sqlc.arg(tanggal))
RETURNING *;

-- name: FindAttendanceSessionByDate :one
SELECT * FROM attendance_sessions
WHERE class_id = sqlc.arg(class_id)
  AND tanggal = sqlc.arg(tanggal)
  AND class_subject_id IS NOT DISTINCT FROM sqlc.narg(class_subject_id)::bigint;

-- name: LockAttendanceClass :one
-- Class is locked before any session or recap in the same transaction.
SELECT c.id FROM classes c
JOIN academic_years ay ON ay.id = c.academic_year_id
WHERE c.id = sqlc.arg(class_id) AND ay.school_id = sqlc.arg(school_id)
  AND c.is_active AND ay.is_active AND NOT ay.is_demo
FOR NO KEY UPDATE OF c FOR SHARE OF ay;

-- name: ClassAttendanceDateAllowed :one
SELECT EXISTS (
    SELECT 1 FROM classes c
    JOIN academic_years ay ON ay.id = c.academic_year_id
    WHERE c.id = sqlc.arg(class_id)
      AND ay.school_id = sqlc.arg(school_id)
      AND sqlc.arg(tanggal)::date BETWEEN ay.tgl_mulai AND ay.tgl_selesai
);

-- name: ClassHasAttendanceSubject :one
SELECT EXISTS (
    SELECT 1 FROM class_subjects cs
    JOIN classes c ON c.id = cs.class_id
    JOIN academic_years ay ON ay.id = c.academic_year_id
    WHERE cs.id = sqlc.arg(subject_id) AND c.id = sqlc.arg(class_id)
      AND ay.school_id = sqlc.arg(school_id)
);

-- name: ClassAttendanceMonthLocked :one
SELECT EXISTS (
    SELECT 1 FROM student_attendance_recaps r
    JOIN classes c ON c.id = r.class_id
    JOIN academic_years ay ON ay.id = c.academic_year_id
    WHERE r.class_id = sqlc.arg(class_id) AND r.status_kunci = 'dikunci'
      AND ay.school_id = sqlc.arg(school_id)
      AND r.tahun = EXTRACT(YEAR FROM sqlc.arg(tanggal)::date)::smallint
      AND r.bulan = EXTRACT(MONTH FROM sqlc.arg(tanggal)::date)::smallint
);

-- name: GetAttendanceSession :one
SELECT s.id, s.class_id, s.class_subject_id, s.recorded_by, s.tanggal, s.is_locked, s.created_at
FROM attendance_sessions s
JOIN classes c ON c.id = s.class_id
JOIN academic_years ay ON ay.id = c.academic_year_id
WHERE s.id = sqlc.arg(id) AND ay.school_id = sqlc.arg(school_id) AND NOT ay.is_demo;

-- name: ClassInSchool :one
SELECT EXISTS (
    SELECT 1
    FROM classes c
    JOIN academic_years ay ON ay.id = c.academic_year_id
    WHERE c.id = sqlc.arg(class_id) AND ay.school_id = sqlc.arg(school_id)
);

-- name: GetAttendanceSessionForMutation :one
SELECT s.* FROM attendance_sessions s
JOIN classes c ON c.id = s.class_id
JOIN academic_years ay ON ay.id = c.academic_year_id
WHERE s.id = sqlc.arg(id) AND s.class_id = sqlc.arg(class_id)
  AND ay.school_id = sqlc.arg(school_id)
FOR UPDATE OF s;

-- name: AttendanceSessionReadyToLock :one
SELECT EXISTS (
    SELECT 1 FROM attendance_session_roster r WHERE r.session_id = sqlc.arg(session_id)
) AND NOT EXISTS (
    SELECT 1 FROM attendance_session_roster sr
    LEFT JOIN student_attendances sa ON sa.session_id = sr.session_id AND sa.student_id = sr.student_id
    WHERE sr.session_id = sqlc.arg(session_id) AND sa.id IS NULL
);

-- name: LockAttendanceSession :one
UPDATE attendance_sessions
SET is_locked = TRUE
WHERE id = sqlc.arg(id)
RETURNING id, class_id, class_subject_id, recorded_by, tanggal, is_locked, created_at;

-- The captured roster keeps students even after they transfer or leave.
-- name: ListSessionAttendances :many
SELECT st.id AS student_id, st.nis, st.nama, sa.status, sa.keterangan,
       COALESCE((SELECT d.category FROM dispensation_requests d
          WHERE d.school_id = ay.school_id AND d.class_id = s.class_id AND d.student_id = sr.student_id
            AND d.status = 'approved' AND s.tanggal BETWEEN d.starts_on AND d.ends_on
          ORDER BY d.id DESC LIMIT 1), '')::text AS approved_letter,
       COALESCE(sa.revision, 0)::bigint AS revision
FROM attendance_session_roster sr
JOIN students st ON st.id = sr.student_id
JOIN attendance_sessions s ON s.id = sr.session_id
JOIN classes c ON c.id = s.class_id
JOIN academic_years ay ON ay.id = c.academic_year_id
LEFT JOIN student_attendances sa ON sa.session_id = sr.session_id AND sa.student_id = sr.student_id
WHERE sr.session_id = sqlc.arg(session_id) AND ay.school_id = sqlc.arg(school_id)
ORDER BY st.nama, st.id;

-- name: CountAttendanceRosterStudents :one
SELECT count(*)
FROM attendance_session_roster
WHERE session_id = sqlc.arg(session_id)
  AND student_id = ANY(sqlc.arg(student_ids)::bigint[]);

-- name: InsertStudentAttendance :execrows
INSERT INTO student_attendances (session_id, student_id, status, keterangan)
VALUES (sqlc.arg(session_id), sqlc.arg(student_id), sqlc.arg(status), sqlc.narg(keterangan))
ON CONFLICT (session_id, student_id) DO NOTHING;

-- name: UpdateStudentAttendanceAtRevision :execrows
UPDATE student_attendances
SET status = sqlc.arg(status), keterangan = sqlc.narg(keterangan), revision = revision + 1
WHERE session_id = sqlc.arg(session_id)
  AND student_id = sqlc.arg(student_id)
  AND revision = sqlc.arg(expected_revision);

-- Class picker data for the attendance form: only classes of the active
-- academic period.
-- name: ListActiveClasses :many
SELECT c.id, c.nama_kelas, c.tingkat, s.nama AS wali_kelas
FROM classes c
JOIN academic_years ay ON ay.id = c.academic_year_id
LEFT JOIN staff s ON s.id = c.wali_kelas_id
WHERE ay.is_active AND NOT ay.is_demo AND c.is_active AND ay.school_id = sqlc.arg(school_id)
  AND (
      sqlc.narg(staff_id)::bigint IS NULL OR c.wali_kelas_id = sqlc.narg(staff_id)
      OR EXISTS (
          SELECT 1 FROM class_subjects cs
          WHERE cs.class_id = c.id AND cs.teacher_id = sqlc.narg(staff_id)
      )
  )
ORDER BY c.tingkat, c.nama_kelas;

-- name: AttendanceRosterPopulated :one
SELECT EXISTS (SELECT 1 FROM attendance_session_roster WHERE session_id = sqlc.arg(session_id));
-- name: ListHomeroomStudents :many
SELECT st.id, st.nama, st.nis, st.nisn, c.id AS class_id, c.nama_kelas
FROM classes c
JOIN academic_years ay ON ay.id = c.academic_year_id
JOIN schools sc ON sc.id = ay.school_id
JOIN class_enrollments e ON e.class_id = c.id
JOIN students st ON st.id = e.student_id AND st.school_id = sc.id
JOIN staff w ON w.id = c.wali_kelas_id
JOIN users u ON u.id = w.user_id AND u.school_id = sc.id
WHERE sc.id = sqlc.arg(school_id) AND u.id = sqlc.arg(user_id)
  AND u.is_active AND w.is_active AND ay.is_active AND NOT ay.is_demo
  AND c.is_active AND st.is_active AND e.status = 'aktif'
  AND e.tgl_masuk <= (now() AT TIME ZONE sc.time_zone)::date
ORDER BY c.tingkat, c.nama_kelas, st.nama, st.id;
