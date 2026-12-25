package masterdata

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

type AcademicOverview struct {
	School        AcademicSchool      `json:"school"`
	AcademicYears []AcademicYear      `json:"academic_years"`
	Classes       []Class             `json:"classes"`
	Subjects      []Subject           `json:"subjects"`
	Assignments   []SubjectAssignment `json:"assignments"`
	Holidays      []Holiday           `json:"holidays"`
}

type AcademicSchool struct {
	ID       int64  `json:"id"`
	Nama     string `json:"nama"`
	Jenjang  string `json:"jenjang"`
	TimeZone string `json:"time_zone"`
}

type AcademicYear struct {
	ID         int64  `json:"id"`
	Nama       string `json:"nama"`
	Semester   string `json:"semester"`
	TglMulai   string `json:"tgl_mulai"`
	TglSelesai string `json:"tgl_selesai"`
	IsActive   bool   `json:"is_active"`
}

type Class struct {
	ID             int64  `json:"id"`
	AcademicYearID int64  `json:"academic_year_id"`
	NamaKelas      string `json:"nama_kelas"`
	Tingkat        int16  `json:"tingkat"`
	WaliKelasID    *int64 `json:"wali_kelas_id"`
}

type Subject struct {
	ID       int64  `json:"id"`
	Kode     string `json:"kode"`
	Nama     string `json:"nama"`
	IsActive bool   `json:"is_active"`
	IsShared bool   `json:"is_shared"`
}

type SubjectAssignment struct {
	ID        int64 `json:"id"`
	ClassID   int64 `json:"class_id"`
	SubjectID int64 `json:"subject_id"`
	TeacherID int64 `json:"teacher_id"`
}

type Holiday struct {
	ID             int64  `json:"id"`
	AcademicYearID int64  `json:"academic_year_id"`
	Tanggal        string `json:"tanggal"`
	Keterangan     string `json:"keterangan"`
	Jenis          string `json:"jenis"`
}

type AcademicYearInput struct {
	Nama       string `json:"nama"`
	Semester   string `json:"semester"`
	TglMulai   string `json:"tgl_mulai"`
	TglSelesai string `json:"tgl_selesai"`
}

type ClassInput struct {
	AcademicYearID int64  `json:"academic_year_id"`
	NamaKelas      string `json:"nama_kelas"`
	Tingkat        int16  `json:"tingkat"`
}

type ClassUpdateInput struct {
	NamaKelas string `json:"nama_kelas"`
	Tingkat   int16  `json:"tingkat"`
}

type SubjectInput struct {
	Kode string `json:"kode"`
	Nama string `json:"nama"`
}

type SubjectUpdateInput struct {
	Kode     string `json:"kode"`
	Nama     string `json:"nama"`
	IsActive bool   `json:"is_active"`
}

type SchoolUpdateInput struct {
	Nama     string `json:"nama"`
	Jenjang  string `json:"jenjang"`
	TimeZone string `json:"time_zone"`
}

type HolidayInput struct {
	AcademicYearID int64  `json:"academic_year_id"`
	Tanggal        string `json:"tanggal"`
	Keterangan     string `json:"keterangan"`
	Jenis          string `json:"jenis"`
}

type AcademicService struct {
	repo *AcademicRepository
}

func NewAcademicService(repo *AcademicRepository) *AcademicService {
	return &AcademicService{repo: repo}
}

func (s *AcademicService) Overview(ctx context.Context, schoolID int64) (AcademicOverview, error) {
	if schoolID <= 0 {
		return AcademicOverview{}, ErrInvalidInput
	}
	return s.repo.Overview(ctx, schoolID)
}

func (s *AcademicService) CreateAcademicYear(ctx context.Context, schoolID int64, in AcademicYearInput) (AcademicYear, error) {
	in.Nama = strings.TrimSpace(in.Nama)
	if schoolID <= 0 || !validAcademicText(in.Nama, 20) || (in.Semester != "ganjil" && in.Semester != "genap") {
		return AcademicYear{}, ErrInvalidInput
	}
	starts, err := parseAcademicDate(in.TglMulai)
	if err != nil {
		return AcademicYear{}, err
	}
	ends, err := parseAcademicDate(in.TglSelesai)
	if err != nil {
		return AcademicYear{}, err
	}
	if !ends.After(starts) {
		return AcademicYear{}, fmt.Errorf("%w: tgl_selesai must follow tgl_mulai", ErrInvalidInput)
	}
	return s.repo.CreateAcademicYear(ctx, schoolID, in, starts, ends)
}

func (s *AcademicService) ActivateAcademicYear(ctx context.Context, schoolID, id int64) (AcademicYear, error) {
	if schoolID <= 0 || id <= 0 {
		return AcademicYear{}, ErrInvalidInput
	}
	return s.repo.ActivateAcademicYear(ctx, schoolID, id)
}

func (s *AcademicService) UpdateAcademicYear(ctx context.Context, schoolID, id int64, in AcademicYearInput) (AcademicYear, error) {
	in.Nama = strings.TrimSpace(in.Nama)
	if schoolID <= 0 || id <= 0 || !validAcademicText(in.Nama, 20) || (in.Semester != "ganjil" && in.Semester != "genap") {
		return AcademicYear{}, ErrInvalidInput
	}
	starts, err := parseAcademicDate(in.TglMulai)
	if err != nil {
		return AcademicYear{}, err
	}
	ends, err := parseAcademicDate(in.TglSelesai)
	if err != nil {
		return AcademicYear{}, err
	}
	if !ends.After(starts) {
		return AcademicYear{}, fmt.Errorf("%w: tgl_selesai must follow tgl_mulai", ErrInvalidInput)
	}
	return s.repo.UpdateAcademicYear(ctx, schoolID, id, in, starts, ends)
}

func (s *AcademicService) DeleteAcademicYear(ctx context.Context, schoolID, id int64) (AcademicYear, error) {
	if schoolID <= 0 || id <= 0 {
		return AcademicYear{}, ErrInvalidInput
	}
	return s.repo.DeleteAcademicYear(ctx, schoolID, id)
}

func (s *AcademicService) CreateClass(ctx context.Context, schoolID int64, in ClassInput) (Class, error) {
	in.NamaKelas = strings.TrimSpace(in.NamaKelas)
	if schoolID <= 0 || in.AcademicYearID <= 0 || !validAcademicText(in.NamaKelas, 20) || in.Tingkat < 1 || in.Tingkat > 12 {
		return Class{}, ErrInvalidInput
	}
	return s.repo.CreateClass(ctx, schoolID, in)
}

func (s *AcademicService) UpdateClass(ctx context.Context, schoolID, classID int64, in ClassUpdateInput) (Class, error) {
	in.NamaKelas = strings.TrimSpace(in.NamaKelas)
	if schoolID <= 0 || classID <= 0 || !validAcademicText(in.NamaKelas, 20) || in.Tingkat < 1 || in.Tingkat > 12 {
		return Class{}, ErrInvalidInput
	}
	return s.repo.UpdateClass(ctx, schoolID, classID, in)
}

func (s *AcademicService) DeleteClass(ctx context.Context, schoolID, classID int64) (Class, error) {
	if schoolID <= 0 || classID <= 0 {
		return Class{}, ErrInvalidInput
	}
	return s.repo.DeleteClass(ctx, schoolID, classID)
}

func (s *AcademicService) SetHomeroom(ctx context.Context, schoolID, classID int64, staffID *int64, onlyIfEmpty bool) (Class, error) {
	if schoolID <= 0 || classID <= 0 || (staffID != nil && *staffID <= 0) {
		return Class{}, ErrInvalidInput
	}
	return s.repo.SetHomeroom(ctx, schoolID, classID, staffID, onlyIfEmpty)
}

func (s *AcademicService) CreateSubject(ctx context.Context, schoolID int64, in SubjectInput) (Subject, error) {
	in.Kode = strings.TrimSpace(in.Kode)
	in.Nama = strings.TrimSpace(in.Nama)
	if schoolID <= 0 || !validAcademicText(in.Kode, 20) || !validAcademicText(in.Nama, 100) {
		return Subject{}, ErrInvalidInput
	}
	return s.repo.CreateSubject(ctx, schoolID, in)
}

func (s *AcademicService) UpdateSubject(ctx context.Context, schoolID, id int64, in SubjectUpdateInput) (Subject, error) {
	in.Kode = strings.TrimSpace(in.Kode)
	in.Nama = strings.TrimSpace(in.Nama)
	if schoolID <= 0 || id <= 0 || !validAcademicText(in.Kode, 20) || !validAcademicText(in.Nama, 100) {
		return Subject{}, ErrInvalidInput
	}
	return s.repo.UpdateSubject(ctx, schoolID, id, in)
}

func (s *AcademicService) DeleteAssignment(ctx context.Context, schoolID, classID, subjectID int64) (SubjectAssignment, error) {
	if schoolID <= 0 || classID <= 0 || subjectID <= 0 {
		return SubjectAssignment{}, ErrInvalidInput
	}
	return s.repo.DeleteAssignment(ctx, schoolID, classID, subjectID)
}

func (s *AcademicService) UpdateHoliday(ctx context.Context, schoolID, id int64, in HolidayInput) (Holiday, error) {
	in.Keterangan = strings.TrimSpace(in.Keterangan)
	if schoolID <= 0 || id <= 0 || !validAcademicText(in.Keterangan, 150) {
		return Holiday{}, ErrInvalidInput
	}
	switch in.Jenis {
	case "nasional", "cuti_bersama", "sekolah":
	default:
		return Holiday{}, ErrInvalidInput
	}
	date, err := parseAcademicDate(in.Tanggal)
	if err != nil {
		return Holiday{}, err
	}
	return s.repo.UpdateHoliday(ctx, schoolID, id, in, date)
}

func (s *AcademicService) DeleteHoliday(ctx context.Context, schoolID, id int64) (Holiday, error) {
	if schoolID <= 0 || id <= 0 {
		return Holiday{}, ErrInvalidInput
	}
	return s.repo.DeleteHoliday(ctx, schoolID, id)
}

func (s *AcademicService) UpdateSchool(ctx context.Context, schoolID int64, in SchoolUpdateInput) (AcademicSchool, error) {
	in.Nama = strings.TrimSpace(in.Nama)
	in.Jenjang = strings.TrimSpace(in.Jenjang)
	in.TimeZone = strings.TrimSpace(in.TimeZone)
	if schoolID <= 0 || !validAcademicText(in.Nama, 120) || !validAcademicText(in.Jenjang, 20) ||
		!validAcademicText(in.TimeZone, 64) {
		return AcademicSchool{}, ErrInvalidInput
	}
	if in.TimeZone == "Local" {
		return AcademicSchool{}, ErrInvalidInput
	}
	if _, err := time.LoadLocation(in.TimeZone); err != nil {
		return AcademicSchool{}, fmt.Errorf("%w: time_zone must be an IANA zone", ErrInvalidInput)
	}
	return s.repo.UpdateSchool(ctx, schoolID, in)
}

func (s *AcademicService) AssignSubject(ctx context.Context, schoolID, classID, subjectID, teacherID int64, onlyIfEmpty bool) (SubjectAssignment, error) {
	if schoolID <= 0 || classID <= 0 || subjectID <= 0 || teacherID <= 0 {
		return SubjectAssignment{}, ErrInvalidInput
	}
	return s.repo.AssignSubject(ctx, schoolID, classID, subjectID, teacherID, onlyIfEmpty)
}

func (s *AcademicService) CreateHoliday(ctx context.Context, schoolID int64, in HolidayInput) (Holiday, error) {
	in.Keterangan = strings.TrimSpace(in.Keterangan)
	if schoolID <= 0 || in.AcademicYearID <= 0 || !validAcademicText(in.Keterangan, 150) {
		return Holiday{}, ErrInvalidInput
	}
	switch in.Jenis {
	case "nasional", "cuti_bersama", "sekolah":
	default:
		return Holiday{}, ErrInvalidInput
	}
	date, err := parseAcademicDate(in.Tanggal)
	if err != nil {
		return Holiday{}, err
	}
	return s.repo.CreateHoliday(ctx, schoolID, in, date)
}

func validAcademicText(value string, limit int) bool {
	return value != "" && !strings.ContainsRune(value, 0) && utf8.RuneCountInString(value) <= limit
}

func parseAcademicDate(raw string) (time.Time, error) {
	date, err := time.Parse(time.DateOnly, raw)
	if err != nil || date.Year() < 1 {
		return time.Time{}, fmt.Errorf("%w: dates must use YYYY-MM-DD", ErrInvalidInput)
	}
	return date, nil
}
