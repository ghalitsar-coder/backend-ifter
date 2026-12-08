-- db/query/master.sql
-- Master data: tahun ajaran, kelas, guru/pegawai, siswa, mapel, penugasan guru,
-- hari libur, dan enrollment. Semua query di-scope per school_id.

-- =========================================================
-- TAHUN AJARAN
-- =========================================================

-- name: ListAcademicYears :many
SELECT
    ay.id,
    ay.nama,
    ay.semester,
    ay.tgl_mulai::date AS tgl_mulai,
    ay.tgl_selesai::date AS tgl_selesai,
    ay.is_active,
    (SELECT count(*)::bigint FROM classes c WHERE c.academic_year_id = ay.id) AS jumlah_kelas,
    ay.created_at,
    ay.updated_at
FROM academic_years ay
WHERE ay.school_id = sqlc.arg(school_id)
ORDER BY ay.is_active DESC, ay.tgl_mulai DESC, ay.id DESC;

-- name: GetAcademicYear :one
SELECT
    ay.id,
    ay.nama,
    ay.semester,
    ay.tgl_mulai::date AS tgl_mulai,
    ay.tgl_selesai::date AS tgl_selesai,
    ay.is_active,
    (SELECT count(*)::bigint FROM classes c WHERE c.academic_year_id = ay.id) AS jumlah_kelas,
    ay.created_at,
    ay.updated_at
FROM academic_years ay
WHERE ay.id = sqlc.arg(id) AND ay.school_id = sqlc.arg(school_id);

-- name: CreateAcademicYear :one
INSERT INTO academic_years (school_id, nama, semester, tgl_mulai, tgl_selesai, is_active)
VALUES (sqlc.arg(school_id), sqlc.arg(nama), sqlc.arg(semester), sqlc.arg(tgl_mulai), sqlc.arg(tgl_selesai), sqlc.arg(is_active))
RETURNING id;

-- name: UpdateAcademicYear :one
UPDATE academic_years
SET nama = sqlc.arg(nama),
    semester = sqlc.arg(semester),
    tgl_mulai = sqlc.arg(tgl_mulai),
    tgl_selesai = sqlc.arg(tgl_selesai),
    is_active = sqlc.arg(is_active),
    updated_at = now()
WHERE id = sqlc.arg(id) AND school_id = sqlc.arg(school_id)
RETURNING id;

-- name: DeactivateAcademicYears :exec
UPDATE academic_years
SET is_active = FALSE, updated_at = now()
WHERE school_id = sqlc.arg(school_id) AND is_active AND id <> sqlc.arg(keep_id);

-- name: CountClassesByAcademicYear :one
SELECT count(*)::bigint FROM classes WHERE academic_year_id = sqlc.arg(academic_year_id);

-- name: DeleteAcademicYear :execrows
DELETE FROM academic_years WHERE id = sqlc.arg(id) AND school_id = sqlc.arg(school_id);

-- =========================================================
-- KELAS
-- =========================================================

-- name: ListClasses :many
SELECT
    c.id,
    c.academic_year_id,
    ay.nama AS academic_year,
    c.wali_kelas_id,
    st.nama AS wali_kelas,
    c.nama_kelas,
    c.tingkat,
    c.is_active,
    (SELECT count(*)::bigint FROM class_enrollments ce WHERE ce.class_id = c.id AND ce.status = 'aktif') AS jumlah_siswa,
    c.created_at,
    c.updated_at
FROM classes c
JOIN academic_years ay ON ay.id = c.academic_year_id
LEFT JOIN staff st ON st.id = c.wali_kelas_id
WHERE ay.school_id = sqlc.arg(school_id)
  AND (sqlc.narg(academic_year_id)::bigint IS NULL OR c.academic_year_id = sqlc.narg(academic_year_id))
  AND (sqlc.narg(tingkat)::smallint IS NULL OR c.tingkat = sqlc.narg(tingkat))
  AND (sqlc.narg(is_active)::boolean IS NULL OR c.is_active = sqlc.narg(is_active))
ORDER BY ay.is_active DESC, c.tingkat, c.nama_kelas;

-- name: GetClass :one
SELECT
    c.id,
    c.academic_year_id,
    ay.nama AS academic_year,
    c.wali_kelas_id,
    st.nama AS wali_kelas,
    c.nama_kelas,
    c.tingkat,
    c.is_active,
    (SELECT count(*)::bigint FROM class_enrollments ce WHERE ce.class_id = c.id AND ce.status = 'aktif') AS jumlah_siswa,
    c.created_at,
    c.updated_at
FROM classes c
JOIN academic_years ay ON ay.id = c.academic_year_id
LEFT JOIN staff st ON st.id = c.wali_kelas_id
WHERE c.id = sqlc.arg(id) AND ay.school_id = sqlc.arg(school_id);

-- name: CreateClass :one
INSERT INTO classes (academic_year_id, wali_kelas_id, nama_kelas, tingkat, is_active)
VALUES (sqlc.arg(academic_year_id), sqlc.narg(wali_kelas_id), sqlc.arg(nama_kelas), sqlc.arg(tingkat), sqlc.arg(is_active))
RETURNING id;

-- name: UpdateClass :one
UPDATE classes
SET academic_year_id = sqlc.arg(academic_year_id),
    wali_kelas_id = sqlc.narg(wali_kelas_id),
    nama_kelas = sqlc.arg(nama_kelas),
    tingkat = sqlc.arg(tingkat),
    is_active = sqlc.arg(is_active),
    updated_at = now()
WHERE id = sqlc.arg(id)
RETURNING id;

-- name: SetClassActive :exec
UPDATE classes SET is_active = sqlc.arg(is_active), updated_at = now() WHERE id = sqlc.arg(id);

-- name: CountAttendanceSessionsByClass :one
SELECT count(*)::bigint FROM attendance_sessions WHERE class_id = sqlc.arg(class_id);

-- =========================================================
-- GURU / PEGAWAI
-- =========================================================

-- name: ListStaff :many
SELECT
    s.id,
    s.user_id,
    u.username,
    s.nip,
    s.nama,
    s.jabatan,
    s.no_hp,
    s.is_active,
    s.created_at,
    s.updated_at
FROM staff s
LEFT JOIN users u ON u.id = s.user_id
WHERE s.school_id = sqlc.arg(school_id)
  AND (sqlc.narg(q)::text IS NULL OR s.nama ILIKE '%' || sqlc.narg(q)::text || '%' OR s.nip ILIKE '%' || sqlc.narg(q)::text || '%')
  AND (sqlc.narg(jabatan)::text IS NULL OR s.jabatan ILIKE '%' || sqlc.narg(jabatan)::text || '%')
  AND (sqlc.narg(is_active)::boolean IS NULL OR s.is_active = sqlc.narg(is_active))
ORDER BY s.is_active DESC, s.nama, s.id;

-- name: GetStaff :one
SELECT
    s.id,
    s.user_id,
    u.username,
    s.nip,
    s.nama,
    s.jabatan,
    s.no_hp,
    s.is_active,
    s.created_at,
    s.updated_at
FROM staff s
LEFT JOIN users u ON u.id = s.user_id
WHERE s.id = sqlc.arg(id) AND s.school_id = sqlc.arg(school_id);

-- name: CreateStaff :one
INSERT INTO staff (school_id, user_id, nip, nama, jabatan, no_hp, is_active)
VALUES (sqlc.arg(school_id), sqlc.narg(user_id), sqlc.narg(nip), sqlc.arg(nama), sqlc.narg(jabatan), sqlc.narg(no_hp), sqlc.arg(is_active))
RETURNING id;

-- name: UpdateStaff :one
UPDATE staff
SET nip = sqlc.narg(nip),
    nama = sqlc.arg(nama),
    jabatan = sqlc.narg(jabatan),
    no_hp = sqlc.narg(no_hp),
    is_active = sqlc.arg(is_active),
    updated_at = now()
WHERE id = sqlc.arg(id) AND school_id = sqlc.arg(school_id)
RETURNING id;

-- name: SetStaffActive :exec
UPDATE staff SET is_active = sqlc.arg(is_active), updated_at = now()
WHERE id = sqlc.arg(id) AND school_id = sqlc.arg(school_id);

-- name: LinkStaffAccount :exec
UPDATE staff SET user_id = sqlc.arg(user_id), updated_at = now()
WHERE id = sqlc.arg(id) AND school_id = sqlc.arg(school_id);

-- Guru aktif di sekolah ini (validasi wali kelas / teacher_id).
-- name: StaffInSchool :one
SELECT EXISTS (
    SELECT 1 FROM staff s
    WHERE s.id = sqlc.arg(staff_id) AND s.school_id = sqlc.arg(school_id) AND s.is_active
)::boolean;

-- Dipakai sebelum hard delete: guru yang sudah mengajar tidak boleh dihapus.
-- name: CountStaffAssignments :one
SELECT (
    (SELECT count(*) FROM classes c WHERE c.wali_kelas_id = sqlc.arg(staff_id))
  + (SELECT count(*) FROM class_subjects cs WHERE cs.teacher_id = sqlc.arg(staff_id))
)::bigint;

-- name: DeleteStaff :execrows
DELETE FROM staff WHERE id = sqlc.arg(id) AND school_id = sqlc.arg(school_id);

-- =========================================================
-- SISWA
-- =========================================================

-- name: ListStudents :many
SELECT
    st.id,
    st.nis,
    st.nisn,
    st.nama,
    st.jenis_kelamin,
    st.no_hp_ortu,
    st.is_active,
    c.id AS class_id,
    c.nama_kelas,
    st.created_at,
    st.updated_at
FROM students st
LEFT JOIN class_enrollments ce ON ce.student_id = st.id AND ce.status = 'aktif'
LEFT JOIN classes c ON c.id = ce.class_id
WHERE st.school_id = sqlc.arg(school_id)
  AND (sqlc.narg(q)::text IS NULL OR st.nama ILIKE '%' || sqlc.narg(q)::text || '%' OR st.nis ILIKE '%' || sqlc.narg(q)::text || '%' OR st.nisn ILIKE '%' || sqlc.narg(q)::text || '%')
  AND (sqlc.narg(class_id)::bigint IS NULL OR c.id = sqlc.narg(class_id))
  AND (sqlc.narg(is_active)::boolean IS NULL OR st.is_active = sqlc.narg(is_active))
ORDER BY c.tingkat NULLS LAST, c.nama_kelas NULLS LAST, st.nama, st.id
LIMIT sqlc.arg(limit_count) OFFSET sqlc.arg(offset_count);

-- name: CountStudents :one
SELECT count(*)::bigint
FROM students st
LEFT JOIN class_enrollments ce ON ce.student_id = st.id AND ce.status = 'aktif'
LEFT JOIN classes c ON c.id = ce.class_id
WHERE st.school_id = sqlc.arg(school_id)
  AND (sqlc.narg(q)::text IS NULL OR st.nama ILIKE '%' || sqlc.narg(q)::text || '%' OR st.nis ILIKE '%' || sqlc.narg(q)::text || '%' OR st.nisn ILIKE '%' || sqlc.narg(q)::text || '%')
  AND (sqlc.narg(class_id)::bigint IS NULL OR c.id = sqlc.narg(class_id))
  AND (sqlc.narg(is_active)::boolean IS NULL OR st.is_active = sqlc.narg(is_active));

-- name: GetStudent :one
SELECT
    st.id,
    st.nis,
    st.nisn,
    st.nama,
    st.jenis_kelamin,
    st.no_hp_ortu,
    st.is_active,
    c.id AS class_id,
    c.nama_kelas,
    st.created_at,
    st.updated_at
FROM students st
LEFT JOIN class_enrollments ce ON ce.student_id = st.id AND ce.status = 'aktif'
LEFT JOIN classes c ON c.id = ce.class_id
WHERE st.id = sqlc.arg(id) AND st.school_id = sqlc.arg(school_id);

-- name: CreateStudent :one
INSERT INTO students (school_id, nis, nisn, nama, jenis_kelamin, no_hp_ortu, is_active)
VALUES (sqlc.arg(school_id), sqlc.narg(nis), sqlc.narg(nisn), sqlc.arg(nama), sqlc.arg(jenis_kelamin), sqlc.narg(no_hp_ortu), sqlc.arg(is_active))
RETURNING id;

-- name: UpdateStudent :one
UPDATE students
SET nis = sqlc.narg(nis),
    nisn = sqlc.narg(nisn),
    nama = sqlc.arg(nama),
    jenis_kelamin = sqlc.arg(jenis_kelamin),
    no_hp_ortu = sqlc.narg(no_hp_ortu),
    is_active = sqlc.arg(is_active),
    updated_at = now()
WHERE id = sqlc.arg(id) AND school_id = sqlc.arg(school_id)
RETURNING id;

-- name: SetStudentActive :exec
UPDATE students SET is_active = sqlc.arg(is_active), updated_at = now()
WHERE id = sqlc.arg(id) AND school_id = sqlc.arg(school_id);

-- name: DeleteStudent :execrows
DELETE FROM students WHERE id = sqlc.arg(id) AND school_id = sqlc.arg(school_id);

-- name: ClassInSchoolByID :one
SELECT EXISTS (
    SELECT 1 FROM classes c
    JOIN academic_years ay ON ay.id = c.academic_year_id
    WHERE c.id = sqlc.arg(class_id) AND ay.school_id = sqlc.arg(school_id)
)::boolean;

-- =========================================================
-- MAPEL
-- =========================================================

-- name: ListSubjects :many
SELECT id, kode, nama, is_active, created_at, updated_at
FROM subjects
WHERE school_id = sqlc.arg(school_id)
  AND (sqlc.narg(q)::text IS NULL OR nama ILIKE '%' || sqlc.narg(q)::text || '%' OR kode ILIKE '%' || sqlc.narg(q)::text || '%')
  AND (sqlc.narg(is_active)::boolean IS NULL OR is_active = sqlc.narg(is_active))
ORDER BY is_active DESC, kode;

-- name: GetSubject :one
SELECT id, kode, nama, is_active, created_at, updated_at
FROM subjects
WHERE id = sqlc.arg(id) AND school_id = sqlc.arg(school_id);

-- name: CreateSubject :one
INSERT INTO subjects (school_id, kode, nama, is_active)
VALUES (sqlc.arg(school_id), sqlc.arg(kode), sqlc.arg(nama), sqlc.arg(is_active))
RETURNING id;

-- name: UpdateSubject :one
UPDATE subjects
SET kode = sqlc.arg(kode), nama = sqlc.arg(nama), is_active = sqlc.arg(is_active), updated_at = now()
WHERE id = sqlc.arg(id) AND school_id = sqlc.arg(school_id)
RETURNING id;

-- name: SetSubjectActive :exec
UPDATE subjects SET is_active = sqlc.arg(is_active), updated_at = now()
WHERE id = sqlc.arg(id) AND school_id = sqlc.arg(school_id);

-- name: CountClassSubjectsBySubject :one
SELECT count(*)::bigint FROM class_subjects WHERE subject_id = sqlc.arg(subject_id);

-- name: DeleteSubject :execrows
DELETE FROM subjects WHERE id = sqlc.arg(id) AND school_id = sqlc.arg(school_id);

-- =========================================================
-- PENUGASAN GURU (class_subjects)
-- =========================================================

-- name: ListClassSubjects :many
SELECT
    cs.id,
    cs.class_id,
    c.nama_kelas,
    cs.subject_id,
    sub.kode AS kode_mapel,
    sub.nama AS nama_mapel,
    cs.teacher_id,
    st.nama AS nama_guru,
    cs.created_at
FROM class_subjects cs
JOIN classes c ON c.id = cs.class_id
JOIN academic_years ay ON ay.id = c.academic_year_id
JOIN subjects sub ON sub.id = cs.subject_id
JOIN staff st ON st.id = cs.teacher_id
WHERE ay.school_id = sqlc.arg(school_id)
  AND (sqlc.narg(class_id)::bigint IS NULL OR cs.class_id = sqlc.narg(class_id))
  AND (sqlc.narg(teacher_id)::bigint IS NULL OR cs.teacher_id = sqlc.narg(teacher_id))
ORDER BY c.tingkat, c.nama_kelas, sub.kode;

-- name: GetClassSubject :one
SELECT
    cs.id,
    cs.class_id,
    c.nama_kelas,
    cs.subject_id,
    sub.kode AS kode_mapel,
    sub.nama AS nama_mapel,
    cs.teacher_id,
    st.nama AS nama_guru,
    cs.created_at
FROM class_subjects cs
JOIN classes c ON c.id = cs.class_id
JOIN academic_years ay ON ay.id = c.academic_year_id
JOIN subjects sub ON sub.id = cs.subject_id
JOIN staff st ON st.id = cs.teacher_id
WHERE cs.id = sqlc.arg(id) AND ay.school_id = sqlc.arg(school_id);

-- name: CreateClassSubject :one
INSERT INTO class_subjects (class_id, subject_id, teacher_id)
VALUES (sqlc.arg(class_id), sqlc.arg(subject_id), sqlc.arg(teacher_id))
RETURNING id;

-- name: DeleteClassSubject :execrows
DELETE FROM class_subjects cs
USING classes c, academic_years ay
WHERE cs.id = sqlc.arg(id)
  AND cs.class_id = c.id
  AND ay.id = c.academic_year_id
  AND ay.school_id = sqlc.arg(school_id);

-- =========================================================
-- HARI LIBUR
-- =========================================================

-- name: ListHolidays :many
SELECT h.id, h.academic_year_id, h.tanggal::date AS tanggal, h.keterangan, h.jenis, h.created_at
FROM holidays h
JOIN academic_years ay ON ay.id = h.academic_year_id
WHERE ay.school_id = sqlc.arg(school_id)
  AND (sqlc.narg(academic_year_id)::bigint IS NULL OR h.academic_year_id = sqlc.narg(academic_year_id))
  AND (sqlc.narg(bulan)::integer IS NULL OR EXTRACT(MONTH FROM h.tanggal) = sqlc.narg(bulan))
  AND (sqlc.narg(tahun)::integer IS NULL OR EXTRACT(YEAR FROM h.tanggal) = sqlc.narg(tahun))
ORDER BY h.tanggal;

-- name: GetHoliday :one
SELECT h.id, h.academic_year_id, h.tanggal::date AS tanggal, h.keterangan, h.jenis, h.created_at
FROM holidays h
JOIN academic_years ay ON ay.id = h.academic_year_id
WHERE h.id = sqlc.arg(id) AND ay.school_id = sqlc.arg(school_id);

-- name: CreateHoliday :one
INSERT INTO holidays (academic_year_id, tanggal, keterangan, jenis)
VALUES (sqlc.arg(academic_year_id), sqlc.arg(tanggal), sqlc.arg(keterangan), sqlc.arg(jenis))
RETURNING id;

-- name: UpdateHoliday :one
UPDATE holidays
SET academic_year_id = sqlc.arg(academic_year_id),
    tanggal = sqlc.arg(tanggal),
    keterangan = sqlc.arg(keterangan),
    jenis = sqlc.arg(jenis)
WHERE id = sqlc.arg(id)
RETURNING id;

-- name: DeleteHoliday :execrows
DELETE FROM holidays h
USING academic_years ay
WHERE h.id = sqlc.arg(id)
  AND ay.id = h.academic_year_id
  AND ay.school_id = sqlc.arg(school_id);

-- =========================================================
-- ENROLLMENT
-- =========================================================

-- name: ListEnrollments :many
SELECT
    ce.id,
    ce.class_id,
    ce.student_id,
    st.nama AS nama_siswa,
    c.nama_kelas,
    ce.status,
    ce.tgl_masuk::date AS tgl_masuk,
    ce.created_at
FROM class_enrollments ce
JOIN classes c ON c.id = ce.class_id
JOIN academic_years ay ON ay.id = c.academic_year_id
JOIN students st ON st.id = ce.student_id
WHERE ay.school_id = sqlc.arg(school_id)
  AND (sqlc.narg(class_id)::bigint IS NULL OR ce.class_id = sqlc.narg(class_id))
  AND (sqlc.narg(student_id)::bigint IS NULL OR ce.student_id = sqlc.narg(student_id))
  AND (sqlc.narg(status)::text IS NULL OR ce.status = sqlc.narg(status))
ORDER BY st.nama, ce.created_at DESC;

-- name: GetEnrollment :one
SELECT
    ce.id,
    ce.class_id,
    ce.student_id,
    st.nama AS nama_siswa,
    c.nama_kelas,
    ce.status,
    ce.tgl_masuk::date AS tgl_masuk,
    ce.created_at
FROM class_enrollments ce
JOIN classes c ON c.id = ce.class_id
JOIN academic_years ay ON ay.id = c.academic_year_id
JOIN students st ON st.id = ce.student_id
WHERE ce.id = sqlc.arg(id) AND ay.school_id = sqlc.arg(school_id);

-- name: CloseActiveEnrollments :exec
UPDATE class_enrollments
SET status = sqlc.arg(status)
WHERE student_id = sqlc.arg(student_id) AND status = 'aktif';

-- name: CreateEnrollment :one
INSERT INTO class_enrollments (class_id, student_id, status, tgl_masuk)
VALUES (sqlc.arg(class_id), sqlc.arg(student_id), 'aktif', sqlc.arg(tgl_masuk))
ON CONFLICT (class_id, student_id) DO UPDATE
SET status = 'aktif', tgl_masuk = EXCLUDED.tgl_masuk
RETURNING id;

-- name: UpdateEnrollmentStatus :execrows
UPDATE class_enrollments ce
SET status = sqlc.arg(status)
FROM classes c
JOIN academic_years ay ON ay.id = c.academic_year_id
WHERE ce.id = sqlc.arg(id)
  AND ce.class_id = c.id
  AND ay.school_id = sqlc.arg(school_id);

-- =========================================================
-- AKUN LOGIN GURU
-- =========================================================

-- Satu statement: user + role guru + link ke staff, supaya gagal di tengah tidak
-- meninggalkan akun tanpa role atau staff tanpa akun.
-- name: CreateStaffUser :one
WITH new_user AS (
    INSERT INTO users (school_id, username, password_hash)
    VALUES (sqlc.arg(school_id), sqlc.arg(username), sqlc.arg(password_hash))
    RETURNING id
), new_role AS (
    INSERT INTO user_roles (user_id, role_id)
    SELECT new_user.id, r.id
    FROM new_user
    JOIN roles r ON r.kode = sqlc.arg(role_kode)
    RETURNING user_id
), linked AS (
    UPDATE staff s
    SET user_id = new_role.user_id, updated_at = now()
    FROM new_role
    WHERE s.id = sqlc.arg(staff_id) AND s.school_id = sqlc.arg(school_id)
    RETURNING s.id
)
SELECT new_user.id AS user_id FROM new_user;

-- name: UsernameExists :one
SELECT EXISTS (SELECT 1 FROM users WHERE username = sqlc.arg(username))::boolean;

-- =========================================================
-- READ-BACK setelah INSERT/UPDATE di dalam transaksi
-- =========================================================

-- name: GetClassByIDOnly :one
SELECT
    c.id,
    c.academic_year_id,
    ay.nama AS academic_year,
    c.wali_kelas_id,
    st.nama AS wali_kelas,
    c.nama_kelas,
    c.tingkat,
    c.is_active,
    (SELECT count(*)::bigint FROM class_enrollments ce WHERE ce.class_id = c.id AND ce.status = 'aktif') AS jumlah_siswa,
    c.created_at,
    c.updated_at
FROM classes c
JOIN academic_years ay ON ay.id = c.academic_year_id
LEFT JOIN staff st ON st.id = c.wali_kelas_id
WHERE c.id = sqlc.arg(id);

-- name: GetHolidayByIDOnly :one
SELECT id, academic_year_id, tanggal::date AS tanggal, keterangan, jenis, created_at
FROM holidays
WHERE id = sqlc.arg(id);

-- name: GetClassSubjectByID :one
SELECT
    cs.id,
    cs.class_id,
    c.nama_kelas,
    cs.subject_id,
    sub.kode AS kode_mapel,
    sub.nama AS nama_mapel,
    cs.teacher_id,
    st.nama AS nama_guru,
    cs.created_at
FROM class_subjects cs
JOIN classes c ON c.id = cs.class_id
JOIN subjects sub ON sub.id = cs.subject_id
JOIN staff st ON st.id = cs.teacher_id
WHERE cs.id = sqlc.arg(id);

-- name: GetEnrollmentByID :one
SELECT
    ce.id,
    ce.class_id,
    ce.student_id,
    st.nama AS nama_siswa,
    c.nama_kelas,
    ce.status,
    ce.tgl_masuk::date AS tgl_masuk,
    ce.created_at
FROM class_enrollments ce
JOIN classes c ON c.id = ce.class_id
JOIN students st ON st.id = ce.student_id
WHERE ce.id = sqlc.arg(id);
