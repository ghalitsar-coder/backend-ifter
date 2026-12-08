package masterdata

import (
	"errors"
	"time"
)

var (
	ErrForbidden      = errors.New("school scope is required")
	ErrInvalidID      = errors.New("invalid id")
	ErrInvalidInput   = errors.New("invalid input")
	ErrNotFound       = errors.New("resource not found")
	ErrConflict       = errors.New("resource conflicts with existing data")
	ErrDuplicateField = errors.New("duplicate value")
)

// FieldError is a validation failure the frontend can map onto a form field.
type FieldError struct {
	Field   string
	Message string
}

func (e FieldError) Error() string { return e.Field + ": " + e.Message }

// ConflictError reports a unique-constraint hit so the handler can return 409
// with a message that names the offending field.
type ConflictError struct {
	Field   string
	Message string
}

func (e ConflictError) Error() string { return e.Message }

func (e ConflictError) Is(target error) bool { return target == ErrConflict }

// AcademicYear is one period (semester) of a school year.
type AcademicYear struct {
	ID          int64     `json:"id"`
	Nama        string    `json:"nama"`
	Semester    string    `json:"semester"`
	TglMulai    string    `json:"tgl_mulai"`
	TglSelesai  string    `json:"tgl_selesai"`
	IsActive    bool      `json:"is_active"`
	JumlahKelas int64     `json:"jumlah_kelas"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type AcademicYearInput struct {
	Nama       string `json:"nama"`
	Semester   string `json:"semester"`
	TglMulai   string `json:"tgl_mulai"`
	TglSelesai string `json:"tgl_selesai"`
	IsActive   bool   `json:"is_active"`
}

type Class struct {
	ID             int64     `json:"id"`
	AcademicYearID int64     `json:"academic_year_id"`
	AcademicYear   string    `json:"academic_year"`
	WaliKelasID    *int64    `json:"wali_kelas_id"`
	WaliKelas      *string   `json:"wali_kelas"`
	NamaKelas      string    `json:"nama_kelas"`
	Tingkat        int16     `json:"tingkat"`
	IsActive       bool      `json:"is_active"`
	JumlahSiswa    int64     `json:"jumlah_siswa"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type ClassInput struct {
	AcademicYearID int64  `json:"academic_year_id"`
	WaliKelasID    *int64 `json:"wali_kelas_id"`
	NamaKelas      string `json:"nama_kelas"`
	Tingkat        int16  `json:"tingkat"`
	IsActive       bool   `json:"is_active"`
}

type Staff struct {
	ID        int64     `json:"id"`
	UserID    *int64    `json:"user_id"`
	Username  *string   `json:"username"`
	NIP       *string   `json:"nip"`
	Nama      string    `json:"nama"`
	Jabatan   *string   `json:"jabatan"`
	NoHP      *string   `json:"no_hp"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type StaffInput struct {
	NIP      *string `json:"nip"`
	Nama     string  `json:"nama"`
	Jabatan  *string `json:"jabatan"`
	NoHP     *string `json:"no_hp"`
	IsActive bool    `json:"is_active"`
}

type StaffAccountInput struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type StaffAccount struct {
	ID       int64  `json:"id"`
	UserID   int64  `json:"user_id"`
	Username string `json:"username"`
}

type Student struct {
	ID           int64     `json:"id"`
	NIS          *string   `json:"nis"`
	NISN         *string   `json:"nisn"`
	Nama         string    `json:"nama"`
	JenisKelamin string    `json:"jenis_kelamin"`
	NoHPOrtu     *string   `json:"no_hp_ortu"`
	IsActive     bool      `json:"is_active"`
	ClassID      *int64    `json:"class_id"`
	NamaKelas    *string   `json:"nama_kelas"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type StudentInput struct {
	NIS          *string `json:"nis"`
	NISN         *string `json:"nisn"`
	Nama         string  `json:"nama"`
	JenisKelamin string  `json:"jenis_kelamin"`
	NoHPOrtu     *string `json:"no_hp_ortu"`
	IsActive     bool    `json:"is_active"`
	// ClassID optionally enrolls the student in the same transaction.
	ClassID *int64 `json:"class_id"`
}

// StudentPage is the paginated student list.
type StudentPage struct {
	Items []Student
	Page  int
	Limit int
	Total int64
}

type StudentFilter struct {
	Q        string
	ClassID  *int64
	IsActive *bool
	Page     int
	Limit    int
}

type Subject struct {
	ID        int64     `json:"id"`
	Kode      string    `json:"kode"`
	Nama      string    `json:"nama"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type SubjectInput struct {
	Kode     string `json:"kode"`
	Nama     string `json:"nama"`
	IsActive bool   `json:"is_active"`
}

type ClassSubject struct {
	ID        int64     `json:"id"`
	ClassID   int64     `json:"class_id"`
	NamaKelas string    `json:"nama_kelas"`
	SubjectID int64     `json:"subject_id"`
	KodeMapel string    `json:"kode_mapel"`
	NamaMapel string    `json:"nama_mapel"`
	TeacherID int64     `json:"teacher_id"`
	NamaGuru  string    `json:"nama_guru"`
	CreatedAt time.Time `json:"created_at"`
}

type ClassSubjectInput struct {
	ClassID   int64 `json:"class_id"`
	SubjectID int64 `json:"subject_id"`
	TeacherID int64 `json:"teacher_id"`
}

type Holiday struct {
	ID             int64     `json:"id"`
	AcademicYearID int64     `json:"academic_year_id"`
	Tanggal        string    `json:"tanggal"`
	Keterangan     string    `json:"keterangan"`
	Jenis          string    `json:"jenis"`
	CreatedAt      time.Time `json:"created_at"`
}

type HolidayInput struct {
	AcademicYearID int64  `json:"academic_year_id"`
	Tanggal        string `json:"tanggal"`
	Keterangan     string `json:"keterangan"`
	Jenis          string `json:"jenis"`
}

type Enrollment struct {
	ID        int64     `json:"id"`
	ClassID   int64     `json:"class_id"`
	StudentID int64     `json:"student_id"`
	NamaSiswa string    `json:"nama_siswa"`
	NamaKelas string    `json:"nama_kelas"`
	Status    string    `json:"status"`
	TglMasuk  string    `json:"tgl_masuk"`
	CreatedAt time.Time `json:"created_at"`
}

type EnrollmentInput struct {
	ClassID   int64  `json:"class_id"`
	StudentID int64  `json:"student_id"`
	TglMasuk  string `json:"tgl_masuk"`
}

type ImportRow struct {
	NIS          *string `json:"nis"`
	NISN         *string `json:"nisn"`
	Nama         string  `json:"nama"`
	JenisKelamin string  `json:"jenis_kelamin"`
	NoHPOrtu     *string `json:"no_hp_ortu"`
	NamaKelas    string  `json:"nama_kelas"`
}

type ImportInput struct {
	DryRun   bool        `json:"dry_run"`
	Students []ImportRow `json:"students"`
}

type ImportError struct {
	Row     int    `json:"row"`
	NIS     string `json:"nis"`
	Message string `json:"message"`
}

type ImportResult struct {
	Total    int           `json:"total"`
	Valid    int           `json:"valid"`
	Inserted int           `json:"inserted"`
	Skipped  int           `json:"skipped"`
	Errors   []ImportError `json:"errors"`
}
