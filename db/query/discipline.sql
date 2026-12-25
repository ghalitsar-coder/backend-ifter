-- db/query/discipline.sql
-- Modul Kedisiplinan Siswa (Kelompok D-03)

-- name: ListViolationTypes :many
SELECT id, school_id, kode, nama, kategori, poin_default, is_active, created_at
FROM violation_types
WHERE school_id = sqlc.arg(school_id)
  AND (sqlc.arg(include_inactive)::boolean OR is_active)
ORDER BY kategori, kode;

-- name: GetViolationTypeByID :one
SELECT id, school_id, kode, nama, kategori, poin_default, is_active, created_at
FROM violation_types
WHERE id = sqlc.arg(id) AND school_id = sqlc.arg(school_id);

-- name: CreateViolationType :one
INSERT INTO violation_types (school_id, kode, nama, kategori, poin_default, is_active)
VALUES (sqlc.arg(school_id), sqlc.arg(kode), sqlc.arg(nama), sqlc.arg(kategori), sqlc.arg(poin_default), sqlc.arg(is_active))
RETURNING id, school_id, kode, nama, kategori, poin_default, is_active, created_at;

-- name: UpdateViolationType :one
UPDATE violation_types
SET kode = sqlc.arg(kode),
    nama = sqlc.arg(nama),
    kategori = sqlc.arg(kategori),
    poin_default = sqlc.arg(poin_default),
    is_active = sqlc.arg(is_active)
WHERE id = sqlc.arg(id) AND school_id = sqlc.arg(school_id)
RETURNING id, school_id, kode, nama, kategori, poin_default, is_active, created_at;

-- name: CountStudentViolationsByType :one
SELECT COUNT(*)::bigint
FROM student_violations
WHERE violation_type_id = sqlc.arg(violation_type_id) AND school_id = sqlc.arg(school_id);

-- name: DeleteViolationType :execrows
DELETE FROM violation_types
WHERE id = sqlc.arg(id) AND school_id = sqlc.arg(school_id);

-- name: CreateDisciplineInspection :one
INSERT INTO discipline_inspections (school_id, class_id, inspector_id, tanggal, jumlah_diperiksa, catatan)
VALUES (sqlc.arg(school_id), sqlc.arg(class_id), sqlc.arg(inspector_id), sqlc.arg(tanggal), sqlc.arg(jumlah_diperiksa), sqlc.narg(catatan))
ON CONFLICT (class_id, tanggal) DO NOTHING
RETURNING *;

-- name: FindDisciplineInspectionByClassDate :one
SELECT id FROM discipline_inspections
WHERE class_id = sqlc.arg(class_id) AND tanggal = sqlc.arg(tanggal) AND school_id = sqlc.arg(school_id)
FOR UPDATE;

-- name: LockDisciplineInspection :one
SELECT di.*
FROM discipline_inspections di
JOIN classes c ON c.id = di.class_id
JOIN academic_years ay ON ay.id = c.academic_year_id AND ay.school_id = di.school_id
JOIN staff st ON st.id = di.inspector_id
JOIN users u ON u.id = st.user_id AND u.school_id = di.school_id
WHERE di.id = sqlc.arg(id) AND di.school_id = sqlc.arg(school_id)
FOR UPDATE OF di FOR SHARE OF c, ay, st, u;

-- name: LockDisciplineClassInSchool :one
SELECT c.id FROM classes c
JOIN academic_years ay ON ay.id = c.academic_year_id
WHERE c.id = sqlc.arg(class_id) AND ay.school_id = sqlc.arg(school_id)
FOR SHARE OF c, ay;

-- name: GetDisciplineInspection :one
SELECT di.id, di.school_id, di.class_id, di.inspector_id, di.tanggal, di.jumlah_diperiksa, di.catatan, di.created_at,
       c.nama_kelas, st.nama AS inspector_name
FROM discipline_inspections di
JOIN classes c ON c.id = di.class_id
JOIN academic_years ay ON ay.id = c.academic_year_id AND ay.school_id = di.school_id
JOIN staff st ON st.id = di.inspector_id
JOIN users u ON u.id = st.user_id AND u.school_id = di.school_id
WHERE di.id = sqlc.arg(id) AND di.school_id = sqlc.arg(school_id);

-- name: ListDisciplineInspections :many
SELECT di.id, di.school_id, di.class_id, di.inspector_id, di.tanggal, di.jumlah_diperiksa, di.catatan, di.created_at,
       c.nama_kelas, st.nama AS inspector_name
FROM discipline_inspections di
JOIN classes c ON c.id = di.class_id
JOIN academic_years ay ON ay.id = c.academic_year_id AND ay.school_id = di.school_id
JOIN staff st ON st.id = di.inspector_id
JOIN users u ON u.id = st.user_id AND u.school_id = di.school_id
WHERE di.school_id = sqlc.arg(school_id)
  AND (sqlc.narg(class_id)::bigint IS NULL OR di.class_id = sqlc.narg(class_id))
  AND (sqlc.narg(tanggal)::date IS NULL OR di.tanggal = sqlc.narg(tanggal))
ORDER BY di.tanggal DESC, di.created_at DESC;

-- name: UpdateDisciplineInspection :one
UPDATE discipline_inspections
SET tanggal = sqlc.arg(tanggal),
    jumlah_diperiksa = sqlc.arg(jumlah_diperiksa),
    catatan = sqlc.narg(catatan)
WHERE id = sqlc.arg(id) AND school_id = sqlc.arg(school_id)
RETURNING id, school_id, class_id, inspector_id, tanggal, jumlah_diperiksa, catatan, created_at;

-- name: DeleteDisciplineInspection :execrows
DELETE FROM discipline_inspections
WHERE id = sqlc.arg(id) AND school_id = sqlc.arg(school_id);

-- name: MoveInspectionViolationDates :exec
UPDATE student_violations
SET tanggal = sqlc.arg(tanggal)
WHERE school_id = sqlc.arg(school_id) AND id = ANY(sqlc.arg(ids)::bigint[]);

-- name: LockDisciplineStudentInSchool :one
SELECT c.id
FROM class_enrollments ce
JOIN students s ON s.id = ce.student_id
JOIN classes c ON c.id = ce.class_id
JOIN academic_years ay ON ay.id = c.academic_year_id
WHERE s.id = sqlc.arg(student_id) AND ay.school_id = sqlc.arg(school_id)
  AND ce.status = 'aktif' AND s.is_active
  AND ce.tgl_masuk <= sqlc.arg(tanggal)::date
  AND (sqlc.narg(class_id)::bigint IS NULL OR c.id = sqlc.narg(class_id))
FOR SHARE OF ce, s, c, ay;

-- name: DisciplineInspectorInSchool :one
SELECT EXISTS (
    SELECT 1 FROM staff st JOIN users u ON u.id = st.user_id
    WHERE st.id = sqlc.arg(staff_id) AND u.school_id = sqlc.arg(school_id) AND st.is_active
)::boolean;

-- name: ListViolationsByInspectionIDs :many
SELECT sv.id, sv.school_id, sv.inspection_id, sv.student_id, sv.violation_type_id, sv.poin, sv.keterangan, sv.tindak_lanjut, sv.tanggal, sv.created_at,
       s.nis, s.nama AS student_name, c.id AS incident_class_id, c.tingkat AS incident_grade, c.nama_kelas,
       vt.kode AS violation_code, vt.nama AS violation_name, vt.kategori AS violation_category
FROM discipline_scoped_violations sv
JOIN students s ON s.id = sv.student_id
JOIN discipline_inspections di ON di.id = sv.inspection_id AND di.school_id = sv.school_id
JOIN classes c ON c.id = di.class_id
JOIN violation_types vt ON vt.id = sv.violation_type_id
WHERE sv.school_id = sqlc.arg(school_id)
  AND sv.inspection_id = ANY(sqlc.arg(inspection_ids)::bigint[])
ORDER BY s.nama, vt.kode, sv.id;

-- name: RecordStudentViolation :one
INSERT INTO student_violations (school_id, inspection_id, student_id, violation_type_id, poin, keterangan, tindak_lanjut, tanggal, incident_class_id)
VALUES (sqlc.arg(school_id), sqlc.narg(inspection_id), sqlc.arg(student_id), sqlc.arg(violation_type_id), sqlc.arg(poin), sqlc.narg(keterangan), sqlc.narg(tindak_lanjut), sqlc.arg(tanggal), sqlc.narg(incident_class_id))
RETURNING id, school_id, inspection_id, student_id, violation_type_id, poin, keterangan, tindak_lanjut, tanggal, created_at;

-- name: GetStudentViolationByID :one
SELECT sv.id, sv.school_id, sv.inspection_id, sv.student_id, sv.violation_type_id, sv.poin, sv.keterangan, sv.tindak_lanjut, sv.tanggal, sv.created_at,
       s.nis, s.nama AS student_name, c.id AS incident_class_id, c.tingkat AS incident_grade, c.nama_kelas,
       vt.kode AS violation_code, vt.nama AS violation_name, vt.kategori AS violation_category
FROM discipline_scoped_violations sv
JOIN students s ON s.id = sv.student_id
JOIN student_violations source ON source.id = sv.id AND source.school_id = sv.school_id
LEFT JOIN discipline_inspections di ON di.id = sv.inspection_id AND di.school_id = sv.school_id
LEFT JOIN classes c ON c.id = COALESCE(di.class_id, source.incident_class_id)
    AND EXISTS (SELECT 1 FROM academic_years ay WHERE ay.id = c.academic_year_id AND ay.school_id = sv.school_id)
JOIN violation_types vt ON vt.id = sv.violation_type_id
WHERE sv.id = sqlc.arg(id) AND sv.school_id = sqlc.arg(school_id);

-- name: ListStudentViolations :many
SELECT sv.id, sv.school_id, sv.inspection_id, sv.student_id, sv.violation_type_id, sv.poin, sv.keterangan, sv.tindak_lanjut, sv.tanggal, sv.created_at,
       s.nis, s.nama AS student_name, c.id AS incident_class_id, c.tingkat AS incident_grade, c.nama_kelas,
       vt.kode AS violation_code, vt.nama AS violation_name, vt.kategori AS violation_category
FROM discipline_scoped_violations sv
JOIN students s ON s.id = sv.student_id
JOIN student_violations source ON source.id = sv.id AND source.school_id = sv.school_id
LEFT JOIN discipline_inspections di ON di.id = sv.inspection_id AND di.school_id = sv.school_id
LEFT JOIN classes c ON c.id = COALESCE(di.class_id, source.incident_class_id)
    AND EXISTS (SELECT 1 FROM academic_years ay WHERE ay.id = c.academic_year_id AND ay.school_id = sv.school_id)
JOIN violation_types vt ON vt.id = sv.violation_type_id
WHERE sv.school_id = sqlc.arg(school_id)
  AND (sqlc.narg(student_id)::bigint IS NULL OR sv.student_id = sqlc.narg(student_id))
  AND (sqlc.narg(class_id)::bigint IS NULL OR c.id = sqlc.narg(class_id))
  AND (sqlc.narg(kategori)::varchar IS NULL OR vt.kategori = sqlc.narg(kategori))
ORDER BY sv.tanggal DESC, sv.created_at DESC;

-- name: UpdateStudentViolation :one
UPDATE student_violations
SET violation_type_id = sqlc.arg(violation_type_id),
    poin = sqlc.arg(poin),
    keterangan = sqlc.narg(keterangan),
    tindak_lanjut = sqlc.narg(tindak_lanjut),
    tanggal = sqlc.arg(tanggal)
WHERE student_violations.id = sqlc.arg(id) AND student_violations.school_id = sqlc.arg(school_id)
  AND student_violations.id IN (SELECT sv.id FROM discipline_scoped_violations sv)
RETURNING id, school_id, inspection_id, student_id, violation_type_id, poin, keterangan, tindak_lanjut, tanggal, created_at;

-- name: UpdateStudentViolationFollowup :one
UPDATE student_violations
SET tindak_lanjut = sqlc.arg(tindak_lanjut)
WHERE student_violations.id = sqlc.arg(id) AND student_violations.school_id = sqlc.arg(school_id)
  AND student_violations.id IN (SELECT sv.id FROM discipline_scoped_violations sv)
RETURNING id, school_id, inspection_id, student_id, violation_type_id, poin, keterangan, tindak_lanjut, tanggal, created_at;

-- name: DeleteStudentViolation :execrows
DELETE FROM student_violations
WHERE id = sqlc.arg(id) AND school_id = sqlc.arg(school_id);

-- name: RemoveUnfollowedInspectionViolation :execrows
DELETE FROM student_violations
WHERE id = sqlc.arg(id) AND school_id = sqlc.arg(school_id)
  AND inspection_id = sqlc.arg(inspection_id)
  AND NULLIF(btrim(tindak_lanjut), '') IS NULL;

-- name: GetStudentPointsSummary :one
SELECT COALESCE(SUM(sv.poin), 0)::bigint AS total_points,
       COUNT(sv.id)::bigint AS total_incidents
FROM discipline_scoped_violations sv
WHERE sv.student_id = sqlc.arg(student_id)
  AND sv.school_id = sqlc.arg(school_id);

-- name: ListClassStudentsForInspection :many
SELECT s.id, s.nis, s.nama, s.jenis_kelamin, c.nama_kelas
FROM class_enrollments ce
JOIN students s ON s.id = ce.student_id
JOIN classes c ON c.id = ce.class_id
JOIN academic_years ay ON ay.id = c.academic_year_id
WHERE ce.class_id = sqlc.arg(class_id)
  AND ay.school_id = sqlc.arg(school_id)
  AND ce.status = 'aktif'
  AND s.is_active
ORDER BY s.nama;

-- name: ListSchoolStudents :many
SELECT s.id, s.nis, s.nama, s.jenis_kelamin, s.no_hp_ortu, c.id AS class_id, c.nama_kelas, c.tingkat
FROM class_enrollments ce
JOIN students s ON s.id = ce.student_id
JOIN classes c ON c.id = ce.class_id
JOIN academic_years ay ON ay.id = c.academic_year_id
WHERE ay.school_id = sqlc.arg(school_id)
  AND ay.is_active
  AND ce.status = 'aktif'
  AND s.is_active
  AND (sqlc.narg(class_id)::bigint IS NULL OR c.id = sqlc.narg(class_id))
ORDER BY c.tingkat, c.nama_kelas, s.nama;

-- name: StudentInSchool :one
SELECT EXISTS (
    SELECT 1
    FROM class_enrollments ce
    JOIN classes c ON c.id = ce.class_id
    JOIN academic_years ay ON ay.id = c.academic_year_id
    WHERE ce.student_id = sqlc.arg(student_id)
      AND ay.school_id = sqlc.arg(school_id)
)::boolean;

-- name: ListStudentsWatchlist :many
SELECT s.id AS student_id, s.nis, s.nama AS student_name, s.no_hp_ortu,
       c.id AS class_id, c.nama_kelas,
       COALESCE(SUM(sv.poin), 0)::bigint AS total_points,
       COUNT(sv.id)::bigint AS total_incidents,
       MAX(sv.tanggal)::date AS last_violation_date
FROM discipline_scoped_violations sv
JOIN students s ON s.id = sv.student_id
LEFT JOIN class_enrollments ce ON ce.student_id = s.id AND ce.status = 'aktif'
    AND EXISTS (SELECT 1 FROM classes ec JOIN academic_years ay ON ay.id = ec.academic_year_id
                WHERE ec.id = ce.class_id AND ay.school_id = sv.school_id)
LEFT JOIN classes c ON c.id = ce.class_id
WHERE sv.school_id = sqlc.arg(school_id)
  AND (sqlc.narg(teacher_user_id)::bigint IS NULL OR EXISTS (
      SELECT 1
      FROM class_enrollments tce
      JOIN classes tc ON tc.id = tce.class_id
      JOIN academic_years tay ON tay.id = tc.academic_year_id
      JOIN staff tw ON tw.id = tc.wali_kelas_id
      JOIN users tu ON tu.id = tw.user_id AND tu.school_id = sv.school_id
      WHERE tce.student_id = s.id AND tce.status = 'aktif'
        AND tay.school_id = sv.school_id AND tay.is_active AND NOT tay.is_demo
        AND tc.is_active AND tw.is_active AND tu.is_active
        AND tu.id = sqlc.narg(teacher_user_id)
  ))
GROUP BY s.id, s.nis, s.nama, s.no_hp_ortu, c.id, c.nama_kelas
HAVING COALESCE(SUM(sv.poin), 0) >= sqlc.arg(min_points)::bigint
ORDER BY total_points DESC, total_incidents DESC, s.nama;

-- name: ListCounselingRecords :many
SELECT cr.id, cr.revision, cr.school_id, cr.student_id, cr.counselor_id, cr.tanggal, cr.topik, cr.catatan, cr.tindak_lanjut, cr.status, cr.created_at,
       s.nis, s.nama AS student_name, c.nama_kelas, st.nama AS counselor_name
FROM counseling_records cr
JOIN students s ON s.id = cr.student_id
JOIN discipline_school_students ds ON ds.student_id = s.id AND ds.school_id = cr.school_id
LEFT JOIN class_enrollments ce ON ce.student_id = s.id AND ce.status = 'aktif'
    AND EXISTS (SELECT 1 FROM classes ec JOIN academic_years ay ON ay.id = ec.academic_year_id
                WHERE ec.id = ce.class_id AND ay.school_id = cr.school_id)
LEFT JOIN classes c ON c.id = ce.class_id
LEFT JOIN staff st ON st.id = cr.counselor_id
    AND EXISTS (SELECT 1 FROM users u WHERE u.id = st.user_id AND u.school_id = cr.school_id)
WHERE cr.school_id = sqlc.arg(school_id)
  AND (sqlc.narg(student_id)::bigint IS NULL OR cr.student_id = sqlc.narg(student_id))
  AND (sqlc.narg(status)::varchar IS NULL OR cr.status = sqlc.narg(status))
ORDER BY cr.tanggal DESC, cr.created_at DESC;

-- name: GetCounselingRecord :one
SELECT cr.id, cr.revision, cr.school_id, cr.student_id, cr.counselor_id, cr.tanggal, cr.topik, cr.catatan, cr.tindak_lanjut, cr.status, cr.created_at,
       s.nis, s.nama AS student_name, c.nama_kelas, st.nama AS counselor_name
FROM counseling_records cr
JOIN students s ON s.id = cr.student_id
JOIN discipline_school_students ds ON ds.student_id = s.id AND ds.school_id = cr.school_id
LEFT JOIN class_enrollments ce ON ce.student_id = s.id AND ce.status = 'aktif'
    AND EXISTS (SELECT 1 FROM classes ec JOIN academic_years ay ON ay.id = ec.academic_year_id
                WHERE ec.id = ce.class_id AND ay.school_id = cr.school_id)
LEFT JOIN classes c ON c.id = ce.class_id
LEFT JOIN staff st ON st.id = cr.counselor_id
    AND EXISTS (SELECT 1 FROM users u WHERE u.id = st.user_id AND u.school_id = cr.school_id)
WHERE cr.id = sqlc.arg(id) AND cr.school_id = sqlc.arg(school_id);

-- name: CreateCounselingRecord :one
INSERT INTO counseling_records (school_id, student_id, counselor_id, tanggal, topik, catatan, tindak_lanjut, status)
VALUES (sqlc.arg(school_id), sqlc.arg(student_id), sqlc.narg(counselor_id), sqlc.arg(tanggal), sqlc.arg(topik), sqlc.narg(catatan), sqlc.narg(tindak_lanjut), sqlc.arg(status))
RETURNING id;

-- name: UpdateCounselingRecord :one
UPDATE counseling_records
SET revision = revision + 1, tanggal = sqlc.arg(tanggal),
    topik = sqlc.arg(topik),
    catatan = sqlc.narg(catatan),
    tindak_lanjut = sqlc.narg(tindak_lanjut),
    status = sqlc.arg(status)
WHERE id = sqlc.arg(id) AND school_id = sqlc.arg(school_id) AND revision = sqlc.arg(expected_revision)
RETURNING id;

-- name: DeleteCounselingRecord :execrows
DELETE FROM counseling_records
WHERE id = sqlc.arg(id) AND school_id = sqlc.arg(school_id) AND revision = sqlc.arg(expected_revision);

-- name: ListParentSummons :many
SELECT ps.id, ps.school_id, ps.student_id, ps.created_by, ps.nomor_surat, ps.tanggal_surat, ps.jadwal_pertemuan,
       ps.ruangan, ps.alasan, ps.nama_ortu, ps.no_hp_ortu, ps.status, ps.sent_at, ps.completed_at, ps.catatan_hasil, ps.created_at,
       s.nis, s.nama AS student_name, c.nama_kelas, st.nama AS created_by_name, st.nip AS creator_nip,
       sch.nama AS school_name, sch.npsn AS school_npsn, sch.time_zone AS school_timezone,
       COALESCE(head.principal_name, '')::varchar AS principal_name, COALESCE(head.principal_nip, '')::varchar AS principal_nip,
       COALESCE((SELECT SUM(sv.poin) FROM discipline_scoped_violations sv WHERE sv.student_id = ps.student_id AND sv.school_id = ps.school_id), 0)::bigint AS total_points
FROM parent_summons ps
JOIN schools sch ON sch.id = ps.school_id
LEFT JOIN LATERAL (
    SELECT MIN(pr.nama)::varchar AS principal_name, MIN(pr.nip)::varchar AS principal_nip
    FROM staff pr
    JOIN users u ON u.id = pr.user_id
    JOIN user_roles ur ON ur.user_id = u.id
    JOIN roles role ON role.id = ur.role_id AND role.kode = 'kepala_sekolah'
    WHERE u.school_id = ps.school_id AND u.is_active AND pr.is_active
    HAVING COUNT(*) = 1
) head ON true
JOIN students s ON s.id = ps.student_id
JOIN discipline_school_students ds ON ds.student_id = s.id AND ds.school_id = ps.school_id
LEFT JOIN class_enrollments ce ON ce.student_id = s.id AND ce.status = 'aktif'
    AND EXISTS (SELECT 1 FROM classes ec JOIN academic_years ay ON ay.id = ec.academic_year_id
                WHERE ec.id = ce.class_id AND ay.school_id = ps.school_id)
LEFT JOIN classes c ON c.id = ce.class_id
LEFT JOIN staff st ON st.id = ps.created_by
    AND EXISTS (SELECT 1 FROM users u WHERE u.id = st.user_id AND u.school_id = ps.school_id)
WHERE ps.school_id = sqlc.arg(school_id)
  AND (sqlc.narg(student_id)::bigint IS NULL OR ps.student_id = sqlc.narg(student_id))
  AND (sqlc.narg(status)::varchar IS NULL OR ps.status = sqlc.narg(status))
ORDER BY ps.tanggal_surat DESC, ps.created_at DESC;

-- name: GetParentSummons :one
SELECT ps.id, ps.school_id, ps.student_id, ps.created_by, ps.nomor_surat, ps.tanggal_surat, ps.jadwal_pertemuan,
       ps.ruangan, ps.alasan, ps.nama_ortu, ps.no_hp_ortu, ps.status, ps.sent_at, ps.completed_at, ps.catatan_hasil, ps.created_at,
       s.nis, s.nama AS student_name, c.nama_kelas, st.nama AS created_by_name, st.nip AS creator_nip,
       sch.nama AS school_name, sch.npsn AS school_npsn, sch.time_zone AS school_timezone,
       COALESCE(head.principal_name, '')::varchar AS principal_name, COALESCE(head.principal_nip, '')::varchar AS principal_nip,
       COALESCE((SELECT SUM(sv.poin) FROM discipline_scoped_violations sv WHERE sv.student_id = ps.student_id AND sv.school_id = ps.school_id), 0)::bigint AS total_points
FROM parent_summons ps
JOIN schools sch ON sch.id = ps.school_id
LEFT JOIN LATERAL (
    SELECT MIN(pr.nama)::varchar AS principal_name, MIN(pr.nip)::varchar AS principal_nip
    FROM staff pr
    JOIN users u ON u.id = pr.user_id
    JOIN user_roles ur ON ur.user_id = u.id
    JOIN roles role ON role.id = ur.role_id AND role.kode = 'kepala_sekolah'
    WHERE u.school_id = ps.school_id AND u.is_active AND pr.is_active
    HAVING COUNT(*) = 1
) head ON true
JOIN students s ON s.id = ps.student_id
JOIN discipline_school_students ds ON ds.student_id = s.id AND ds.school_id = ps.school_id
LEFT JOIN class_enrollments ce ON ce.student_id = s.id AND ce.status = 'aktif'
    AND EXISTS (SELECT 1 FROM classes ec JOIN academic_years ay ON ay.id = ec.academic_year_id
                WHERE ec.id = ce.class_id AND ay.school_id = ps.school_id)
LEFT JOIN classes c ON c.id = ce.class_id
LEFT JOIN staff st ON st.id = ps.created_by
    AND EXISTS (SELECT 1 FROM users u WHERE u.id = st.user_id AND u.school_id = ps.school_id)
WHERE ps.id = sqlc.arg(id) AND ps.school_id = sqlc.arg(school_id);

-- name: AllocateSummonsSequence :one
INSERT INTO summons_counters (school_id, period, last_number)
VALUES (sqlc.arg(school_id), sqlc.arg(period), 1)
ON CONFLICT (school_id, period) DO UPDATE SET last_number = summons_counters.last_number + 1
RETURNING last_number;

-- name: GetSummonsByRequest :one
SELECT id, request_hash FROM parent_summons
WHERE school_id = sqlc.arg(school_id) AND request_key = sqlc.arg(request_key);

-- name: CreateParentSummons :one
INSERT INTO parent_summons (school_id, student_id, created_by, nomor_surat, tanggal_surat, jadwal_pertemuan, ruangan, alasan, nama_ortu, no_hp_ortu, status, request_key, request_hash)
VALUES (sqlc.arg(school_id), sqlc.arg(student_id), sqlc.narg(created_by), sqlc.arg(nomor_surat), sqlc.arg(tanggal_surat), sqlc.arg(jadwal_pertemuan), sqlc.arg(ruangan), sqlc.arg(alasan), sqlc.narg(nama_ortu), sqlc.narg(no_hp_ortu), sqlc.arg(status), sqlc.narg(request_key), sqlc.narg(request_hash))
ON CONFLICT DO NOTHING
RETURNING id;

-- name: UpdateParentSummons :one
UPDATE parent_summons
SET tanggal_surat = sqlc.arg(tanggal_surat),
    jadwal_pertemuan = sqlc.arg(jadwal_pertemuan),
    ruangan = sqlc.arg(ruangan),
    alasan = sqlc.arg(alasan),
    nama_ortu = sqlc.narg(nama_ortu),
    no_hp_ortu = sqlc.narg(no_hp_ortu),
    catatan_hasil = sqlc.narg(catatan_hasil)
WHERE id = sqlc.arg(id) AND school_id = sqlc.arg(school_id)
RETURNING id;

-- name: UpdateParentSummonsStatus :one
UPDATE parent_summons
SET status = sqlc.arg(status),
    sent_at = CASE WHEN sqlc.arg(status)::varchar = 'sent' AND sent_at IS NULL THEN now() ELSE sent_at END,
    completed_at = CASE WHEN sqlc.arg(status)::varchar = 'completed' THEN COALESCE(completed_at, now()) ELSE completed_at END,
    catatan_hasil = COALESCE(sqlc.narg(catatan_hasil), catatan_hasil)
WHERE id = sqlc.arg(id) AND school_id = sqlc.arg(school_id)
RETURNING id;

-- name: DeleteParentSummons :execrows
DELETE FROM parent_summons
WHERE id = sqlc.arg(id) AND school_id = sqlc.arg(school_id);
