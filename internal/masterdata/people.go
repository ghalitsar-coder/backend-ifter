package masterdata

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"

	"github.com/ghalitsar-coder/backend-ifter/internal/auth"
)

const peopleDateLayout = "2006-01-02"

type Student struct {
	ID           int64   `json:"id"`
	NIS          *string `json:"nis"`
	NISN         *string `json:"nisn"`
	Nama         string  `json:"nama"`
	JenisKelamin string  `json:"jenis_kelamin"`
	NoHPOrtu     *string `json:"no_hp_ortu"`
	ClassID      *int64  `json:"class_id"`
	TglMasuk     *string `json:"tgl_masuk"`
	IsActive     bool    `json:"is_active"`
}

type Staff struct {
	ID          int64    `json:"id"`
	Username    string   `json:"username"`
	Nama        string   `json:"nama"`
	NIP         *string  `json:"nip"`
	Jabatan     *string  `json:"jabatan"`
	NoHP        *string  `json:"no_hp"`
	Roles       []string `json:"roles"`
	IsActive    bool     `json:"is_active"`
	AuthVersion int64    `json:"auth_version"`
}

type StudentInput struct {
	NIS          string  `json:"nis"`
	NISN         *string `json:"nisn"`
	Nama         string  `json:"nama"`
	JenisKelamin string  `json:"jenis_kelamin"`
	NoHPOrtu     *string `json:"no_hp_ortu"`
	ClassID      int64   `json:"class_id"`
	TglMasuk     string  `json:"tgl_masuk"`
}

type EnrollmentInput struct {
	ClassID         int64  `json:"class_id"`
	TglMasuk        string `json:"tgl_masuk"`
	ExpectedClassID *int64 `json:"expected_class_id"`
}

type StudentUpdateInput struct {
	NIS          string  `json:"nis"`
	NISN         *string `json:"nisn"`
	Nama         string  `json:"nama"`
	JenisKelamin string  `json:"jenis_kelamin"`
	NoHPOrtu     *string `json:"no_hp_ortu"`
}

type StaffProfileInput struct {
	Nama    string  `json:"nama"`
	NIP     *string `json:"nip"`
	Jabatan *string `json:"jabatan"`
	NoHP    *string `json:"no_hp"`
}

type StaffInput struct {
	Username string   `json:"username"`
	Password string   `json:"password"`
	Nama     string   `json:"nama"`
	NIP      *string  `json:"nip"`
	Jabatan  *string  `json:"jabatan"`
	NoHP     *string  `json:"no_hp"`
	Roles    []string `json:"roles"`
}

type StaffPasswordResetInput struct {
	Password            string `json:"password"`
	ExpectedAuthVersion int64  `json:"expected_auth_version"`
}

type StaffAccessInput struct {
	ExpectedAuthVersion int64    `json:"expected_auth_version"`
	Deactivate          bool     `json:"deactivate"`
	Roles               []string `json:"roles"`
}

type PeopleRepository interface {
	UpdateStaffAccess(ctx context.Context, schoolID, staffID int64, in StaffAccessInput) (Staff, error)
	ListStudents(ctx context.Context, schoolID int64) ([]Student, error)
	ListStaff(ctx context.Context, schoolID int64) ([]Staff, error)
	CreateStudent(ctx context.Context, schoolID int64, in StudentInput, date time.Time) (Student, error)
	UpdateStudent(ctx context.Context, schoolID, studentID int64, in StudentUpdateInput) (Student, error)
	DeactivateStudent(ctx context.Context, schoolID, studentID int64) (Student, error)
	ChangeEnrollment(ctx context.Context, schoolID, studentID int64, in EnrollmentInput, date time.Time) (Student, error)
	CreateStaff(ctx context.Context, schoolID int64, in StaffInput, passwordHash string) (Staff, error)
	UpdateStaffProfile(ctx context.Context, schoolID, staffID int64, in StaffProfileInput) (Staff, error)
	ResetStaffPassword(ctx context.Context, schoolID, staffID, expectedAuthVersion int64, passwordHash string) (Staff, error)
}

type PeopleService struct {
	repo PeopleRepository
}

func NewPeopleService(repo PeopleRepository) *PeopleService {
	return &PeopleService{repo: repo}
}

func (s *PeopleService) ListStudents(ctx context.Context, schoolID int64) ([]Student, error) {
	if schoolID <= 0 {
		return nil, ErrInvalidInput
	}
	return s.repo.ListStudents(ctx, schoolID)
}

func (s *PeopleService) ListStaff(ctx context.Context, schoolID int64) ([]Staff, error) {
	if schoolID <= 0 {
		return nil, ErrInvalidInput
	}
	return s.repo.ListStaff(ctx, schoolID)
}

func (s *PeopleService) CreateStudent(ctx context.Context, schoolID int64, in StudentInput) (Student, error) {
	in.NIS = strings.TrimSpace(in.NIS)
	in.Nama = strings.TrimSpace(in.Nama)
	in.JenisKelamin = strings.ToUpper(strings.TrimSpace(in.JenisKelamin))
	in.NISN = normalizePeopleField(in.NISN)
	in.NoHPOrtu = normalizePeopleField(in.NoHPOrtu)
	date, err := parsePeopleDate(in.TglMasuk)
	if err != nil || schoolID <= 0 || in.ClassID <= 0 ||
		!validPeopleField(in.NIS, 20) || !validPeopleField(in.Nama, 100) ||
		!validOptionalPeopleField(in.NISN, 20) || !validOptionalPeopleField(in.NoHPOrtu, 20) ||
		(in.JenisKelamin != "L" && in.JenisKelamin != "P") {
		return Student{}, ErrInvalidInput
	}
	return s.repo.CreateStudent(ctx, schoolID, in, date)
}

func (s *PeopleService) UpdateStudent(ctx context.Context, schoolID, studentID int64, in StudentUpdateInput) (Student, error) {
	in.NIS = strings.TrimSpace(in.NIS)
	in.Nama = strings.TrimSpace(in.Nama)
	in.JenisKelamin = strings.ToUpper(strings.TrimSpace(in.JenisKelamin))
	in.NISN = normalizePeopleField(in.NISN)
	in.NoHPOrtu = normalizePeopleField(in.NoHPOrtu)
	if schoolID <= 0 || studentID <= 0 ||
		!validPeopleField(in.NIS, 20) || !validPeopleField(in.Nama, 100) ||
		!validOptionalPeopleField(in.NISN, 20) || !validOptionalPeopleField(in.NoHPOrtu, 20) ||
		(in.JenisKelamin != "L" && in.JenisKelamin != "P") {
		return Student{}, ErrInvalidInput
	}
	return s.repo.UpdateStudent(ctx, schoolID, studentID, in)
}

func (s *PeopleService) DeactivateStudent(ctx context.Context, schoolID, studentID int64) (Student, error) {
	if schoolID <= 0 || studentID <= 0 {
		return Student{}, ErrInvalidInput
	}
	return s.repo.DeactivateStudent(ctx, schoolID, studentID)
}

func (s *PeopleService) ChangeEnrollment(ctx context.Context, schoolID, studentID int64, in EnrollmentInput) (Student, error) {
	date, err := parsePeopleDate(in.TglMasuk)
	if err != nil || schoolID <= 0 || studentID <= 0 || in.ClassID <= 0 ||
		(in.ExpectedClassID != nil && *in.ExpectedClassID <= 0) {
		return Student{}, ErrInvalidInput
	}
	return s.repo.ChangeEnrollment(ctx, schoolID, studentID, in, date)
}

func (s *PeopleService) CreateStaff(ctx context.Context, schoolID int64, in StaffInput) (Staff, error) {
	in.Username = strings.ToLower(strings.TrimSpace(in.Username))
	in.Nama = strings.TrimSpace(in.Nama)
	in.NIP = normalizePeopleField(in.NIP)
	in.Jabatan = normalizePeopleField(in.Jabatan)
	in.NoHP = normalizePeopleField(in.NoHP)
	if schoolID <= 0 || !validPeopleField(in.Username, 254) || strings.IndexFunc(in.Username, unicode.IsSpace) >= 0 ||
		!validPeopleField(in.Nama, 100) || !validOptionalPeopleField(in.NIP, 30) ||
		!validOptionalPeopleField(in.Jabatan, 50) || !validOptionalPeopleField(in.NoHP, 20) ||
		len(in.Password) < 12 || len(in.Password) > 72 || strings.TrimSpace(in.Password) == "" {
		return Staff{}, ErrInvalidInput
	}
	roles, err := normalizeStaffRoles(in.Roles)
	if err != nil {
		return Staff{}, err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		return Staff{}, fmt.Errorf("hash new staff password: %w", err)
	}
	in.Password = ""
	in.Roles = roles
	return s.repo.CreateStaff(ctx, schoolID, in, string(hash))
}

func (s *PeopleService) UpdateStaffProfile(ctx context.Context, schoolID, staffID int64, in StaffProfileInput) (Staff, error) {
	in.Nama = strings.TrimSpace(in.Nama)
	in.NIP = normalizePeopleField(in.NIP)
	in.Jabatan = normalizePeopleField(in.Jabatan)
	in.NoHP = normalizePeopleField(in.NoHP)
	if schoolID <= 0 || staffID <= 0 ||
		!validPeopleField(in.Nama, 100) || !validOptionalPeopleField(in.NIP, 30) ||
		!validOptionalPeopleField(in.Jabatan, 50) || !validOptionalPeopleField(in.NoHP, 20) {
		return Staff{}, ErrInvalidInput
	}
	return s.repo.UpdateStaffProfile(ctx, schoolID, staffID, in)
}

func (s *PeopleService) ResetStaffPassword(ctx context.Context, schoolID, staffID int64, in StaffPasswordResetInput) (Staff, error) {
	if schoolID <= 0 || staffID <= 0 || in.ExpectedAuthVersion <= 0 {
		return Staff{}, ErrInvalidInput
	}
	hash, err := auth.HashReplacementPassword(in.Password)
	if errors.Is(err, auth.ErrInvalidPasswordReset) {
		return Staff{}, ErrInvalidInput
	}
	if err != nil {
		return Staff{}, err
	}
	return s.repo.ResetStaffPassword(ctx, schoolID, staffID, in.ExpectedAuthVersion, hash)
}

func (s *PeopleService) UpdateStaffAccess(ctx context.Context, schoolID, staffID int64, in StaffAccessInput) (Staff, error) {
	if schoolID <= 0 || staffID <= 0 || in.ExpectedAuthVersion <= 0 || (in.Deactivate && in.Roles != nil) {
		return Staff{}, ErrInvalidInput
	}
	if !in.Deactivate {
		roles, err := normalizeStaffRoles(in.Roles)
		if err != nil {
			return Staff{}, err
		}
		in.Roles = roles
	}
	return s.repo.UpdateStaffAccess(ctx, schoolID, staffID, in)
}

func parsePeopleDate(value string) (time.Time, error) {
	date, err := time.Parse(peopleDateLayout, value)
	if err != nil || date.Year() < 1 {
		return time.Time{}, ErrInvalidInput
	}
	return date, nil
}

func normalizePeopleField(value *string) *string {
	if value == nil {
		return nil
	}
	clean := strings.TrimSpace(*value)
	if clean == "" {
		return nil
	}
	return &clean
}

func validPeopleField(value string, maxRunes int) bool {
	return value != "" && !strings.ContainsRune(value, 0) && utf8.RuneCountInString(value) <= maxRunes
}

func validOptionalPeopleField(value *string, maxRunes int) bool {
	return value == nil || validPeopleField(*value, maxRunes)
}

func normalizeStaffRoles(roles []string) ([]string, error) {
	if len(roles) < 1 || len(roles) > 4 {
		return nil, ErrInvalidInput
	}
	normalized := make([]string, 0, len(roles))
	for _, role := range roles {
		role = strings.ToLower(strings.TrimSpace(role))
		switch role {
		case "guru", "tu", "kepala_sekolah", "kesiswaan":
		default:
			return nil, ErrInvalidInput
		}
		if slices.Contains(normalized, role) {
			return nil, ErrInvalidInput
		}
		normalized = append(normalized, role)
	}
	slices.Sort(normalized)
	return normalized, nil
}
