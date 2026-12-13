-- name: MasterAcademicOverview :one
-- Read the catalog and its references from one database snapshot.
SELECT jsonb_build_object(
    'school', jsonb_build_object('id', sc.id, 'nama', sc.nama, 'jenjang', sc.jenjang),
    'academic_years', COALESCE((SELECT jsonb_agg(jsonb_build_object(
        'id', ay.id, 'nama', ay.nama, 'semester', ay.semester,
        'tgl_mulai', ay.tgl_mulai, 'tgl_selesai', ay.tgl_selesai, 'is_active', ay.is_active
    ) ORDER BY ay.tgl_mulai DESC, ay.id DESC) FROM academic_years ay WHERE ay.school_id = sc.id AND NOT ay.is_demo), '[]'::jsonb),
    'classes', COALESCE((SELECT jsonb_agg(jsonb_build_object(
        'id', c.id, 'academic_year_id', c.academic_year_id, 'nama_kelas', c.nama_kelas, 'tingkat', c.tingkat,
        'wali_kelas_id', CASE WHEN u.school_id = sc.id THEN c.wali_kelas_id END
    ) ORDER BY c.tingkat, c.nama_kelas, c.id)
        FROM classes c JOIN academic_years ay ON ay.id = c.academic_year_id
        LEFT JOIN staff st ON st.id = c.wali_kelas_id LEFT JOIN users u ON u.id = st.user_id
        WHERE ay.school_id = sc.id AND NOT ay.is_demo), '[]'::jsonb),
    'subjects', COALESCE((SELECT jsonb_agg(jsonb_build_object('id', sb.id, 'kode', sb.kode, 'nama', sb.nama)
        ORDER BY sb.kode, sb.id) FROM subjects sb WHERE sb.school_id = sc.id OR sb.school_id IS NULL), '[]'::jsonb),
    'assignments', COALESCE((SELECT jsonb_agg(jsonb_build_object(
        'id', cs.id, 'class_id', cs.class_id, 'subject_id', cs.subject_id, 'teacher_id', cs.teacher_id
    ) ORDER BY cs.class_id, cs.subject_id)
        FROM class_subjects cs JOIN classes c ON c.id = cs.class_id
        JOIN academic_years ay ON ay.id = c.academic_year_id
        JOIN subjects sb ON sb.id = cs.subject_id
        JOIN staff st ON st.id = cs.teacher_id JOIN users u ON u.id = st.user_id
        WHERE ay.school_id = sc.id AND NOT ay.is_demo AND u.school_id = sc.id AND (sb.school_id = sc.id OR sb.school_id IS NULL)), '[]'::jsonb),
    'holidays', COALESCE((SELECT jsonb_agg(jsonb_build_object(
        'id', h.id, 'academic_year_id', h.academic_year_id, 'tanggal', h.tanggal, 'keterangan', h.keterangan, 'jenis', h.jenis
    ) ORDER BY h.tanggal DESC, h.id)
        FROM holidays h JOIN academic_years ay ON ay.id = h.academic_year_id WHERE ay.school_id = sc.id AND NOT ay.is_demo), '[]'::jsonb)
)::text AS snapshot
FROM schools sc WHERE sc.id = sqlc.arg(school_id);

-- name: InsertMasterAcademicYear :one
-- The caller holds the school row lock while checking for overlaps and the first term.
INSERT INTO academic_years (school_id, nama, semester, tgl_mulai, tgl_selesai, is_active)
SELECT sqlc.arg(school_id)::bigint, sqlc.arg(nama)::varchar, sqlc.arg(semester)::varchar,
       sqlc.arg(tgl_mulai)::date, sqlc.arg(tgl_selesai)::date,
       NOT EXISTS (SELECT 1 FROM academic_years ay WHERE ay.school_id = sqlc.arg(school_id) AND NOT ay.is_demo)
WHERE NOT EXISTS (
    SELECT 1 FROM academic_years ay WHERE ay.school_id = sqlc.arg(school_id) AND NOT ay.is_demo
      AND ay.tgl_mulai <= sqlc.arg(tgl_selesai) AND ay.tgl_selesai >= sqlc.arg(tgl_mulai)
)
RETURNING *;

-- name: MasterAcademicYearByID :one
SELECT ay.* FROM academic_years ay
WHERE ay.id = sqlc.arg(id) AND ay.school_id = sqlc.arg(school_id) AND NOT ay.is_demo;

-- name: DeactivateOtherMasterAcademicYears :exec
UPDATE academic_years SET is_active = FALSE
WHERE school_id = sqlc.arg(school_id) AND id <> sqlc.arg(id) AND is_active;

-- name: ActivateMasterAcademicYear :one
UPDATE academic_years SET is_active = TRUE
WHERE school_id = sqlc.arg(school_id) AND id = sqlc.arg(id)
RETURNING *;

-- name: InsertMasterClass :one
INSERT INTO classes (academic_year_id, nama_kelas, tingkat)
SELECT ay.id, sqlc.arg(nama_kelas)::varchar, sqlc.arg(tingkat)::smallint
FROM academic_years ay WHERE ay.id = sqlc.arg(academic_year_id) AND ay.school_id = sqlc.arg(school_id) AND NOT ay.is_demo
RETURNING *;

-- name: MasterClassByID :one
SELECT c.* FROM classes c JOIN academic_years ay ON ay.id = c.academic_year_id
WHERE c.id = sqlc.arg(id) AND ay.school_id = sqlc.arg(school_id) AND NOT ay.is_demo;

-- name: MasterEligibleTeacher :one
SELECT EXISTS (
    SELECT 1 FROM staff st JOIN users u ON u.id = st.user_id
    JOIN user_roles ur ON ur.user_id = u.id JOIN roles r ON r.id = ur.role_id
    WHERE st.id = sqlc.arg(staff_id) AND u.school_id = sqlc.arg(school_id) AND st.is_active AND u.is_active AND r.kode = 'guru'
)::boolean;

-- name: SetMasterClassHomeroom :one
UPDATE classes c SET wali_kelas_id = sqlc.narg(staff_id)
FROM academic_years ay
WHERE c.id = sqlc.arg(id) AND ay.id = c.academic_year_id AND ay.school_id = sqlc.arg(school_id) AND NOT ay.is_demo
RETURNING c.*;

-- name: InsertMasterSubject :one
INSERT INTO subjects (school_id, kode, nama)
VALUES (sqlc.arg(school_id)::bigint, sqlc.arg(kode), sqlc.arg(nama))
RETURNING *;

-- name: UpsertMasterSubjectAssignment :one
INSERT INTO class_subjects (class_id, subject_id, teacher_id)
SELECT c.id, sb.id, sqlc.arg(teacher_id)::bigint
FROM classes c JOIN academic_years ay ON ay.id = c.academic_year_id
CROSS JOIN subjects sb
WHERE c.id = sqlc.arg(class_id) AND ay.school_id = sqlc.arg(school_id) AND NOT ay.is_demo
  AND sb.id = sqlc.arg(subject_id) AND (sb.school_id = ay.school_id OR sb.school_id IS NULL)
ON CONFLICT (class_id, subject_id) DO UPDATE SET teacher_id = EXCLUDED.teacher_id
RETURNING *;

-- name: MasterStaffRecapMonthLocked :one
SELECT EXISTS (
    SELECT 1 FROM staff_attendance_recaps r
    JOIN staff st ON st.id = r.staff_id JOIN users u ON u.id = st.user_id
    WHERE u.school_id = sqlc.arg(school_id) AND r.status_kunci = 'dikunci'
      AND r.bulan = EXTRACT(MONTH FROM sqlc.arg(tanggal)::date)::smallint
      AND r.tahun = EXTRACT(YEAR FROM sqlc.arg(tanggal)::date)::smallint
)::boolean;

-- name: InsertMasterHoliday :one
INSERT INTO holidays (academic_year_id, tanggal, keterangan, jenis)
SELECT ay.id, sqlc.arg(tanggal)::date, sqlc.arg(keterangan)::varchar, sqlc.arg(jenis)::varchar
FROM academic_years ay WHERE ay.id = sqlc.arg(academic_year_id) AND ay.school_id = sqlc.arg(school_id) AND NOT ay.is_demo
  AND sqlc.arg(tanggal) BETWEEN ay.tgl_mulai AND ay.tgl_selesai
RETURNING *;

-- name: MasterAssignmentTeacher :one
SELECT cs.teacher_id FROM class_subjects cs
JOIN classes c ON c.id = cs.class_id
JOIN academic_years ay ON ay.id = c.academic_year_id
WHERE cs.class_id = sqlc.arg(class_id) AND cs.subject_id = sqlc.arg(subject_id)
  AND ay.school_id = sqlc.arg(school_id);
