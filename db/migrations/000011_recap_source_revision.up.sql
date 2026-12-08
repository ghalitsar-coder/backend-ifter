ALTER TABLE student_attendance_recaps
    ADD COLUMN total_dijadwalkan INTEGER NOT NULL DEFAULT 0,
    ADD COLUMN total_belum_tercatat INTEGER NOT NULL DEFAULT 0,
    ADD COLUMN source_revision TEXT;

UPDATE student_attendance_recaps
SET total_dijadwalkan = total_hadir + total_sakit + total_izin + total_alpa;

ALTER TABLE staff_attendance_recaps
    ADD COLUMN total_belum_tercatat INTEGER NOT NULL DEFAULT 0,
    ADD COLUMN source_revision TEXT;

UPDATE staff_attendance_recaps
SET total_belum_tercatat = GREATEST(0, total_hari_kerja - total_hadir - total_terlambat - total_sakit - total_izin - total_alpa);

-- One scheduled day per student on each daily class roster. Open sessions
-- count toward the expected days while their marks remain unconfirmed.
CREATE VIEW student_recap_daily_source AS
SELECT ay.school_id, s.class_id, r.student_id, s.id AS session_id, s.tanggal,
       CASE WHEN s.is_locked THEN a.status END AS status,
       CASE WHEN s.is_locked THEN a.keterangan END AS keterangan,
       s.is_locked, COALESCE(a.revision, 0)::bigint AS attendance_revision
FROM attendance_sessions s
JOIN classes c ON c.id = s.class_id
JOIN academic_years ay ON ay.id = c.academic_year_id
JOIN attendance_session_roster r ON r.session_id = s.id
LEFT JOIN student_attendances a ON a.session_id = r.session_id AND a.student_id = r.student_id
WHERE s.class_subject_id IS NULL;

CREATE VIEW student_recap_source_totals AS
SELECT school_id, class_id, student_id,
       EXTRACT(MONTH FROM tanggal)::smallint AS bulan,
       EXTRACT(YEAR FROM tanggal)::smallint AS tahun,
       count(*)::integer AS total_dijadwalkan,
       count(*) FILTER (WHERE status IS NULL)::integer AS total_belum_tercatat,
       count(*) FILTER (WHERE status = 'hadir')::integer AS total_hadir,
       count(*) FILTER (WHERE status = 'sakit')::integer AS total_sakit,
       count(*) FILTER (WHERE status = 'izin')::integer AS total_izin,
       count(*) FILTER (WHERE status = 'alpa')::integer AS total_alpa,
       round(100.0 * count(*) FILTER (WHERE status = 'hadir') / count(*), 2) AS persentase_hadir,
       encode(sha256(convert_to(jsonb_agg(
           jsonb_build_array(tanggal, session_id, is_locked, status, keterangan, attendance_revision)
           ORDER BY tanggal, session_id
       )::text, 'UTF8')), 'hex')::text AS source_revision
FROM student_recap_daily_source
GROUP BY school_id, class_id, student_id, EXTRACT(MONTH FROM tanggal), EXTRACT(YEAR FROM tanggal);
