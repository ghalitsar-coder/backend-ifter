-- name: ListSchoolMasterStudents :many
SELECT st.id, st.nis, st.nisn, st.nama, st.jenis_kelamin, st.no_hp_ortu,
       st.is_active, coalesce(enrollment.class_id, 0)::bigint AS class_id,
       coalesce(to_char(enrollment.tgl_masuk, 'YYYY-MM-DD'), '')::text AS tgl_masuk
FROM students st
LEFT JOIN LATERAL (
    SELECT e.class_id, e.tgl_masuk
    FROM class_enrollments e
    JOIN classes c ON c.id = e.class_id
    JOIN academic_years ay ON ay.id = c.academic_year_id
    WHERE e.student_id = st.id AND e.status = 'aktif' AND ay.school_id = st.school_id
) enrollment ON TRUE
WHERE st.school_id = sqlc.arg(school_id)
  AND (sqlc.narg(student_id)::bigint IS NULL OR st.id = sqlc.narg(student_id))
ORDER BY st.nama, st.id;

-- name: LockSchoolMasterStudent :one
SELECT st.id
FROM students st
WHERE st.id = sqlc.arg(student_id) AND st.school_id = sqlc.arg(school_id) AND st.is_active
FOR NO KEY UPDATE OF st;

-- name: LockMasterEnrollmentClass :one
SELECT c.id
FROM classes c
JOIN academic_years ay ON ay.id = c.academic_year_id
WHERE c.id = sqlc.arg(class_id)
  AND ay.school_id = sqlc.arg(school_id)
  AND NOT ay.is_demo AND ay.is_active AND c.is_active
  AND sqlc.arg(tgl_masuk)::date BETWEEN ay.tgl_mulai AND ay.tgl_selesai
FOR NO KEY UPDATE OF c FOR SHARE OF ay;

-- name: CreateSchoolMasterStudent :one
INSERT INTO students (school_id, nis, nisn, nama, jenis_kelamin, no_hp_ortu)
VALUES (sqlc.arg(school_id), sqlc.arg(nis), sqlc.narg(nisn), sqlc.arg(nama), sqlc.arg(jenis_kelamin), sqlc.narg(no_hp_ortu))
RETURNING id;

-- name: CloseSchoolMasterStudentActiveEnrollment :execrows
UPDATE class_enrollments e
SET status = 'keluar'
FROM students st
WHERE e.student_id = st.id AND e.status = 'aktif'
  AND st.id = sqlc.arg(student_id) AND st.school_id = sqlc.arg(school_id);

-- name: GetSchoolMasterStudentEnrollment :one
SELECT e.id, e.class_id, e.tgl_masuk
FROM class_enrollments e
JOIN students st ON st.id = e.student_id
JOIN classes c ON c.id = e.class_id
JOIN academic_years ay ON ay.id = c.academic_year_id
WHERE e.student_id = sqlc.arg(student_id) AND e.status = 'aktif'
  AND st.school_id = sqlc.arg(school_id) AND ay.school_id = st.school_id;

-- name: CloseSchoolMasterStudentEnrollment :execrows
UPDATE class_enrollments e
SET status = 'pindah'
FROM students st, classes c, academic_years ay
WHERE e.id = sqlc.arg(enrollment_id) AND e.status = 'aktif'
  AND st.id = e.student_id AND st.school_id = sqlc.arg(school_id)
  AND c.id = e.class_id AND ay.id = c.academic_year_id AND ay.school_id = st.school_id;

-- name: AddSchoolMasterStudentEnrollment :execrows
INSERT INTO class_enrollments (class_id, student_id, tgl_masuk)
SELECT c.id, st.id, sqlc.arg(tgl_masuk)::date
FROM students st
JOIN academic_years ay ON ay.school_id = st.school_id
JOIN classes c ON c.academic_year_id = ay.id
WHERE st.id = sqlc.arg(student_id) AND st.school_id = sqlc.arg(school_id)
  AND c.id = sqlc.arg(class_id);

-- name: ListSchoolMasterStaff :many
SELECT st.id, u.username, st.nama, st.nip, st.jabatan, st.no_hp,
       u.auth_version,
       (u.is_active AND st.is_active)::boolean AS is_active,
       coalesce(array_agg(r.kode ORDER BY r.kode) FILTER (WHERE r.kode IS NOT NULL),
                ARRAY[]::varchar[])::varchar[] AS roles
FROM staff st
JOIN users u ON u.id = st.user_id
LEFT JOIN user_roles ur ON ur.user_id = u.id
LEFT JOIN roles r ON r.id = ur.role_id
WHERE u.school_id = sqlc.arg(school_id)
  AND (sqlc.narg(staff_id)::bigint IS NULL OR st.id = sqlc.narg(staff_id))
GROUP BY st.id, u.id
ORDER BY st.nama, st.id;

-- name: CreateSchoolMasterStaffUser :one
INSERT INTO users (school_id, username, password_hash)
VALUES (sqlc.arg(school_id), sqlc.arg(username), sqlc.arg(password_hash))
RETURNING id;

-- name: CreateSchoolMasterStaffProfile :one
INSERT INTO staff (user_id, nama, nip, jabatan, no_hp)
SELECT u.id, sqlc.arg(nama)::varchar, sqlc.narg(nip)::varchar, sqlc.narg(jabatan)::varchar, sqlc.narg(no_hp)::varchar
FROM users u
WHERE u.id = sqlc.arg(user_id) AND u.school_id = sqlc.arg(school_id)
RETURNING id;

-- name: GrantSchoolMasterStaffRoles :execrows
INSERT INTO user_roles (user_id, role_id)
SELECT u.id, r.id
FROM users u
CROSS JOIN roles r
WHERE u.id = sqlc.arg(user_id) AND u.school_id = sqlc.arg(school_id)
  AND r.kode = ANY(sqlc.arg(role_codes)::varchar[]);

-- name: ResetSchoolMasterStaffPassword :execrows
UPDATE users u
SET password_hash = sqlc.arg(password_hash)
FROM staff st
WHERE st.user_id = u.id AND st.id = sqlc.arg(staff_id)
  AND u.school_id = sqlc.arg(school_id) AND u.is_active AND st.is_active
  AND u.auth_version = sqlc.arg(expected_auth_version)
  AND EXISTS (SELECT 1 FROM user_roles ur WHERE ur.user_id = u.id)
  AND NOT EXISTS (
    SELECT 1 FROM user_roles ur JOIN roles r ON r.id = ur.role_id
    WHERE ur.user_id = u.id AND r.kode NOT IN ('guru', 'tu', 'kepala_sekolah', 'kesiswaan')
  );

-- name: LockSchoolStaffAccess :one
SELECT u.id
FROM users u JOIN staff st ON st.user_id = u.id
WHERE u.school_id = sqlc.arg(school_id) AND st.id = sqlc.arg(staff_id)
FOR UPDATE OF u, st;

-- name: ClearStaffAccessRoles :exec
DELETE FROM user_roles WHERE user_id = sqlc.arg(user_id);

-- name: DeactivateStaffUser :exec
UPDATE users SET is_active = false WHERE id = sqlc.arg(user_id);

-- name: DeactivateStaffProfile :exec
UPDATE staff SET is_active = false WHERE id = sqlc.arg(staff_id);

-- name: UpdateSchoolMasterStudent :execrows
UPDATE students st
SET nis = sqlc.narg(nis)::varchar,
    nisn = sqlc.narg(nisn)::varchar,
    nama = sqlc.arg(nama)::varchar,
    jenis_kelamin = sqlc.arg(jenis_kelamin),
    no_hp_ortu = sqlc.narg(no_hp_ortu)::varchar
WHERE st.id = sqlc.arg(student_id) AND st.school_id = sqlc.arg(school_id) AND st.is_active;

-- name: CloseSchoolMasterStudentEnrollments :execrows
UPDATE class_enrollments e
SET status = sqlc.arg(status)::varchar
FROM students st, classes c, academic_years ay
WHERE e.student_id = st.id AND e.status = 'aktif'
  AND st.id = sqlc.arg(student_id) AND st.school_id = sqlc.arg(school_id)
  AND c.id = e.class_id AND ay.id = c.academic_year_id AND ay.school_id = st.school_id;

-- name: DeactivateSchoolMasterStudent :execrows
UPDATE students st
SET is_active = FALSE
WHERE st.id = sqlc.arg(student_id) AND st.school_id = sqlc.arg(school_id) AND st.is_active;

-- name: UpdateSchoolMasterStaffProfile :execrows
UPDATE staff st
SET nama = sqlc.arg(nama)::varchar,
    nip = sqlc.narg(nip)::varchar,
    jabatan = sqlc.narg(jabatan)::varchar,
    no_hp = sqlc.narg(no_hp)::varchar
FROM users u
WHERE st.user_id = u.id AND st.id = sqlc.arg(staff_id) AND u.school_id = sqlc.arg(school_id);
