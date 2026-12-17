-- name: DispensationByRequestID :one
SELECT d.* FROM dispensation_metadata d
WHERE d.school_id = sqlc.arg(school_id) AND d.submitted_by = sqlc.arg(submitted_by) AND d.request_id = sqlc.arg(request_id);

-- name: DispensationByID :one
SELECT d.* FROM dispensation_metadata d
WHERE d.school_id = sqlc.arg(school_id) AND d.id = sqlc.arg(id);

-- name: ListReviewDispensations :many
SELECT d.* FROM dispensation_metadata d
WHERE d.school_id = sqlc.arg(school_id) AND d.status = sqlc.arg(status)
  AND EXISTS (SELECT 1 FROM classes c JOIN staff w ON w.id=c.wali_kelas_id JOIN users u ON u.id=w.user_id WHERE c.id=d.class_id AND w.is_active AND u.school_id=d.school_id AND u.id=sqlc.arg(user_id))
  AND (sqlc.narg(before_id)::bigint IS NULL OR d.id < sqlc.narg(before_id))
ORDER BY d.id DESC LIMIT 51;

-- name: DispensationOverlaps :one
SELECT EXISTS (
    SELECT 1 FROM dispensation_requests d
    WHERE d.school_id = sqlc.arg(school_id) AND d.student_id = sqlc.arg(student_id)
      AND d.status IN ('pending', 'approved')
      AND d.starts_on <= sqlc.arg(ends_on) AND d.ends_on >= sqlc.arg(starts_on)
)::boolean;

-- name: InsertDispensation :one
INSERT INTO dispensation_requests (school_id, class_id, student_id, submitted_by, request_id,
    category, starts_on, ends_on, note, filename, mime_type, document_hash, document, status, decided_by, decided_at)
VALUES (sqlc.arg(school_id), sqlc.arg(class_id), sqlc.arg(student_id), sqlc.arg(submitted_by), sqlc.arg(request_id),
    sqlc.arg(category), sqlc.arg(starts_on), sqlc.arg(ends_on), sqlc.arg(note), sqlc.arg(filename), sqlc.arg(mime_type), sqlc.arg(document_hash), sqlc.arg(document), 'approved', sqlc.arg(submitted_by), now())
RETURNING id;

-- name: DecideDispensation :execrows
UPDATE dispensation_requests
SET status = sqlc.arg(status), decided_by = sqlc.arg(decided_by), decided_at = now(), decision_reason = sqlc.narg(reason)
WHERE id = sqlc.arg(id) AND school_id = sqlc.arg(school_id) AND status = 'pending';

-- name: DispensationDocument :one
SELECT d.filename, d.mime_type, d.document
FROM dispensation_requests d JOIN dispensation_metadata m ON m.id = d.id
WHERE m.school_id = sqlc.arg(school_id) AND m.id = sqlc.arg(id)
  AND EXISTS (SELECT 1 FROM classes c JOIN staff w ON w.id=c.wali_kelas_id JOIN users u ON u.id=w.user_id WHERE c.id=d.class_id AND w.is_active AND u.school_id=d.school_id AND u.id=sqlc.arg(user_id));

-- name: LetterEnrollment :one
SELECT e.tgl_masuk, ay.tgl_mulai, ay.tgl_selesai
FROM class_enrollments e JOIN classes c ON c.id=e.class_id
JOIN academic_years ay ON ay.id=c.academic_year_id JOIN students st ON st.id=e.student_id AND st.school_id=ay.school_id
WHERE ay.school_id=$1 AND e.class_id=$2 AND e.student_id=$3 AND ay.is_active AND NOT ay.is_demo
AND c.is_active AND st.is_active AND e.status='aktif' AND EXISTS (
    SELECT 1 FROM staff w JOIN users u ON u.id=w.user_id
    JOIN user_roles ur ON ur.user_id=u.id JOIN roles r ON r.id=ur.role_id
    WHERE w.id=c.wali_kelas_id AND w.is_active AND u.is_active AND u.school_id=ay.school_id AND r.kode='guru'
)
FOR SHARE OF e,c,ay,st;

-- name: LetterHomeroom :one
SELECT c.id FROM classes c JOIN academic_years ay ON ay.id=c.academic_year_id
JOIN staff w ON w.id=c.wali_kelas_id JOIN users u ON u.id=w.user_id AND u.school_id=ay.school_id
WHERE c.id=$1 AND ay.school_id=$2 AND u.id=$3 AND w.is_active AND u.is_active FOR SHARE OF c,w,u;

-- name: LetterStudents :many
SELECT st.id AS student_id,st.nama,c.id AS class_id,c.nama_kelas
FROM students st JOIN class_enrollments e ON e.student_id=st.id AND e.status='aktif'
JOIN classes c ON c.id=e.class_id JOIN academic_years ay ON ay.id=c.academic_year_id AND ay.school_id=st.school_id
WHERE st.school_id=sqlc.arg(school_id) AND ay.is_active AND NOT ay.is_demo AND c.is_active AND st.is_active AND EXISTS (
    SELECT 1 FROM staff w JOIN users u ON u.id=w.user_id
    JOIN user_roles ur ON ur.user_id=u.id JOIN roles r ON r.id=ur.role_id
    WHERE u.id=sqlc.arg(user_id) AND w.id=c.wali_kelas_id AND w.is_active AND u.is_active AND u.school_id=ay.school_id AND r.kode='guru'
)
ORDER BY c.nama_kelas,st.nama,st.id;
