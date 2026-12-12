-- name: ListDailyStaffAttendance :many
SELECT st.id AS staff_id, st.nama, (NOT (st.is_active AND u.is_active))::boolean AS inactive, a.status, a.metode, a.keterangan, a.jam_masuk, a.jam_pulang,
       COALESCE(a.revision, 0)::bigint AS revision,
       COALESCE(r.status_kunci = 'dikunci', FALSE)::boolean AS period_locked
FROM staff st
JOIN users u ON u.id = st.user_id AND u.school_id = sqlc.arg(school_id)
LEFT JOIN staff_attendances a ON a.staff_id = st.id AND a.tanggal = sqlc.arg(tanggal)::date
LEFT JOIN staff_attendance_recaps r ON r.staff_id = st.id
    AND r.bulan = EXTRACT(MONTH FROM sqlc.arg(tanggal)::date)
    AND r.tahun = EXTRACT(YEAR FROM sqlc.arg(tanggal)::date)
WHERE ((st.is_active AND u.is_active) OR a.staff_id IS NOT NULL) AND (sqlc.narg(staff_id)::bigint IS NULL OR st.id = sqlc.narg(staff_id))
ORDER BY st.nama, st.id;

-- name: LockManualStaffAttendanceTarget :one
SELECT st.id FROM staff st
JOIN users u ON u.id = st.user_id
JOIN users recorder ON recorder.id = sqlc.arg(user_id) AND recorder.school_id = u.school_id AND recorder.is_active
WHERE st.id = sqlc.arg(staff_id) AND u.school_id = sqlc.arg(school_id) AND st.is_active AND u.is_active
FOR SHARE OF st, u, recorder;

-- name: PutManualStaffAttendance :execrows
INSERT INTO staff_attendances AS a (staff_id, tanggal, status, metode, keterangan, corrected_by)
SELECT st.id, sqlc.arg(tanggal)::date, sqlc.arg(status)::varchar, 'manual', sqlc.narg(keterangan)::text,
       sqlc.arg(corrected_by)::bigint
FROM staff st JOIN users u ON u.id = st.user_id
WHERE st.id = sqlc.arg(staff_id) AND u.school_id = sqlc.arg(school_id) AND st.is_active AND u.is_active
ON CONFLICT (staff_id, tanggal) DO UPDATE
SET status = EXCLUDED.status, metode = EXCLUDED.metode, keterangan = EXCLUDED.keterangan,
    corrected_by = EXCLUDED.corrected_by, revision = a.revision + 1
WHERE a.revision = sqlc.arg(expected_revision);

-- name: ListPersonalStaffAttendance :many
SELECT a.tanggal, a.status, a.metode, a.keterangan, a.jam_masuk, a.jam_pulang
FROM staff_attendances a
JOIN staff st ON st.id = a.staff_id AND st.is_active
JOIN users u ON u.id = st.user_id AND u.is_active
WHERE u.id = sqlc.arg(user_id) AND u.school_id = sqlc.arg(school_id)
  AND a.tanggal >= sqlc.arg(starts_on)::date AND a.tanggal < sqlc.arg(ends_before)::date
ORDER BY a.tanggal DESC;
