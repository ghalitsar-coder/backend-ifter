package recap

import (
	"errors"
	"time"
)

var (
	ErrForbidden       = errors.New("school scope is required")
	ErrInvalidPeriod   = errors.New("invalid recap period")
	ErrInvalidID       = errors.New("invalid recap id")
	ErrInvalidRevision = errors.New("a reviewed recap revision is required")
	ErrNotFound        = errors.New("student attendance recap not found")
	ErrLocked          = errors.New("student attendance recap is already locked")
	ErrNoAttendance    = errors.New("no finalized student attendance in this period")
	ErrStale           = errors.New("attendance changed since review or no eligible days remain")
)

// StudentReadScope limits teachers to assigned classes and applicable daily sessions.
type StudentReadScope struct {
	TeacherUserID  *int64
	ClassID        *int64
	ClassSubjectID *int64
}

// StudentDailyAttendance is one roster entry for a day inside a period.
type StudentDailyAttendance struct {
	Tanggal        string  `json:"tanggal"`
	Status         string  `json:"status"`
	Keterangan     *string `json:"keterangan"`
	SessionID      int64   `json:"session_id"`
	ClassID        int64   `json:"class_id"`
	ClassSubjectID *int64  `json:"class_subject_id"`
	IsLocked       bool    `json:"is_locked"`
	PeriodLocked   bool    `json:"period_locked"`
	Revision       int64   `json:"revision"`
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
	TotalScheduled int32     `json:"total_dijadwalkan"`
	TotalMissing   int32     `json:"total_belum_tercatat"`
	SourceRevision string    `json:"source_revision"`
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
	TotalMissing   int32     `json:"total_belum_tercatat"`
	SourceRevision string    `json:"source_revision"`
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
