package recap

import (
	"errors"
	"time"
)

var (
	ErrForbidden     = errors.New("school scope is required")
	ErrInvalidPeriod = errors.New("invalid recap period")
	ErrInvalidID     = errors.New("invalid recap id")
	ErrNotFound      = errors.New("student attendance recap not found")
	ErrLocked        = errors.New("student attendance recap is already locked")
)

// StudentDailyAttendance is one recorded day of a student inside a period.
type StudentDailyAttendance struct {
	Tanggal    string  `json:"tanggal"`
	Status     string  `json:"status"`
	Keterangan *string `json:"keterangan"`
}

type StudentRecap struct {
	ID             int64     `json:"id"`
	StudentID      int64     `json:"student_id"`
	StudentName    string    `json:"student_name"`
	ClassID        int64     `json:"class_id"`
	ClassName      string    `json:"class_name"`
	Month          int16     `json:"bulan"`
	Year           int16     `json:"tahun"`
	TotalHadir     int32     `json:"total_hadir"`
	TotalSakit     int32     `json:"total_sakit"`
	TotalIzin      int32     `json:"total_izin"`
	TotalAlpa      int32     `json:"total_alpa"`
	AttendanceRate float64   `json:"persentase_hadir"`
	Status         string    `json:"status_kunci"`
	VerifiedBy     *int64    `json:"verified_by"`
	CreatedAt      time.Time `json:"created_at"`
}

type StaffRecap struct {
	ID             int64     `json:"id"`
	StaffID        int64     `json:"staff_id"`
	StaffName      string    `json:"nama_pegawai"`
	NIP            *string   `json:"nip"`
	Month          int16     `json:"bulan"`
	Year           int16     `json:"tahun"`
	TotalWorkdays  int32     `json:"total_hari_kerja"`
	TotalHadir     int32     `json:"total_hadir"`
	TotalTerlambat int32     `json:"total_terlambat"`
	TotalIzin      int32     `json:"total_izin"`
	TotalSakit     int32     `json:"total_sakit"`
	TotalAlpa      int32     `json:"total_alpa"`
	AttendanceRate float64   `json:"persentase_hadir"`
	Status         string    `json:"status_kunci"`
	VerifiedBy     *int64    `json:"verified_by"`
	CreatedAt      time.Time `json:"created_at"`
}

type Verification struct {
	ID         int64  `json:"id"`
	Status     string `json:"status_kunci"`
	VerifiedBy *int64 `json:"verified_by"`
}

// SyncedPeriod summarizes one monthly student recap period synced from teacher attendance logs.
type SyncedPeriod struct {
	Month        int16 `json:"bulan"`
	Year         int16 `json:"tahun"`
	StudentCount int64 `json:"student_count"`
}

// SyncStudentsResult reports how many student recap rows and periods were synced from teacher attendance.
type SyncStudentsResult struct {
	TotalSynced   int64          `json:"total_synced"`
	SyncedPeriods []SyncedPeriod `json:"synced_periods"`
}

// TeacherAttendanceSession summarizes one attendance session recorded by a teacher for TU visibility.
type TeacherAttendanceSession struct {
	SessionID     int64  `json:"session_id"`
	Tanggal       string `json:"tanggal"`
	Month         int16  `json:"bulan"`
	Year          int16  `json:"tahun"`
	ClassID       int64  `json:"class_id"`
	ClassName     string `json:"class_name"`
	TeacherID     int64  `json:"teacher_id"`
	TeacherName   string `json:"teacher_name"`
	SubjectName   string `json:"subject_name"`
	TotalRecorded int32  `json:"total_recorded"`
	TotalHadir    int32  `json:"total_hadir"`
	TotalSakit    int32  `json:"total_sakit"`
	TotalIzin     int32  `json:"total_izin"`
	TotalAlpa     int32  `json:"total_alpa"`
	IsLocked      bool   `json:"is_locked"`
}
