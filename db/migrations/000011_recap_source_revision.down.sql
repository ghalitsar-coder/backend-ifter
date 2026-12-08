DROP VIEW student_recap_source_totals;
DROP VIEW student_recap_daily_source;

ALTER TABLE staff_attendance_recaps DROP COLUMN source_revision, DROP COLUMN total_belum_tercatat;
ALTER TABLE student_attendance_recaps DROP COLUMN source_revision, DROP COLUMN total_belum_tercatat, DROP COLUMN total_dijadwalkan;
