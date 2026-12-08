DROP INDEX idx_student_recaps_locked_class_period;
DROP TRIGGER snapshot_attendance_session_roster ON attendance_sessions;
DROP FUNCTION snapshot_attendance_session_roster();
ALTER TABLE student_attendances
    DROP CONSTRAINT fk_student_attendances_roster,
    DROP COLUMN revision;
DROP TABLE attendance_session_roster;
