package masterdata

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/ghalitsar-coder/backend-ifter/internal/platform/database"
)

const (
	DefaultStudentPageSize = 25
	MaxStudentPageSize     = 200
	MinPasswordLength      = 8
)

var (
	semesterSet     = map[string]bool{"ganjil": true, "genap": true}
	genderSet       = map[string]bool{"L": true, "P": true}
	holidayJenisSet = map[string]bool{"nasional": true, "cuti_bersama": true, "sekolah": true}
	enrollStatusSet = map[string]bool{"aktif": true, "naik_kelas": true, "pindah": true, "lulus": true, "keluar": true}
	mapelKodeRegex  = regexp.MustCompile(`^[A-Z0-9-]{2,20}$`)
)

type Service struct {
	repo Repository
	// hashPassword turns a plaintext password into a stored hash. Injected so the
	// service stays testable without bcrypt cost.
	hashPassword func(string) (string, error)
}

func NewService(repo Repository, hashPassword func(string) (string, error)) *Service {
	return &Service{repo: repo, hashPassword: hashPassword}
}

// ---------- validation helpers ----------

func requireSchool(schoolID int64) error {
	if schoolID <= 0 {
		return ErrForbidden
	}
	return nil
}

func requireID(id int64) error {
	if id <= 0 {
		return ErrInvalidID
	}
	return nil
}

func invalid(field, message string) error {
	return FieldError{Field: field, Message: message}
}

func parseDate(field, value string) (time.Time, error) {
	t, err := time.Parse("2006-01-02", strings.TrimSpace(value))
	if err != nil {
		return time.Time{}, invalid(field, "must be a date in YYYY-MM-DD format")
	}
	return t, nil
}

func normalizeUpper(s string) string { return strings.ToUpper(strings.TrimSpace(s)) }

// mapRepoError converts PostgreSQL constraint failures into domain errors the
// HTTP layer can translate into 409/422 with a useful field name.
func mapRepoError(err error, fields map[string]string) error {
	if err == nil {
		return nil
	}
	if database.IsNotFound(err) {
		return ErrNotFound
	}
	if database.IsUniqueViolation(err) {
		field := fields[database.ConstraintName(err)]
		return ConflictError{Field: field, Message: duplicateMessage(field)}
	}
	if database.IsForeignKeyViolation(err) {
		return ConflictError{Field: "", Message: "referenced record does not exist or is still in use"}
	}
	if database.IsCheckViolation(err) || database.IsNotNullViolation(err) {
		return invalid("", "value violates a database constraint")
	}
	return err
}

func duplicateMessage(field string) string {
	if field == "" {
		return "duplicate value"
	}
	return field + " already exists"
}

// ---------- tahun ajaran ----------

func (s *Service) ListAcademicYears(ctx context.Context, schoolID int64) ([]AcademicYear, error) {
	if err := requireSchool(schoolID); err != nil {
		return nil, err
	}
	items, err := s.repo.ListAcademicYears(ctx, schoolID)
	if err != nil {
		return nil, fmt.Errorf("list academic years: %w", err)
	}
	return items, nil
}

func (s *Service) GetAcademicYear(ctx context.Context, schoolID, id int64) (AcademicYear, error) {
	if err := requireSchool(schoolID); err != nil {
		return AcademicYear{}, err
	}
	if err := requireID(id); err != nil {
		return AcademicYear{}, err
	}
	item, err := s.repo.GetAcademicYear(ctx, schoolID, id)
	if err != nil {
		return AcademicYear{}, mapRepoError(fmt.Errorf("get academic year: %w", err), nil)
	}
	return item, nil
}

func validateAcademicYear(in *AcademicYearInput) (time.Time, time.Time, error) {
	in.Nama = strings.TrimSpace(in.Nama)
	in.Semester = strings.ToLower(strings.TrimSpace(in.Semester))
	if in.Nama == "" {
		return time.Time{}, time.Time{}, invalid("nama", "is required")
	}
	if len(in.Nama) > 20 {
		return time.Time{}, time.Time{}, invalid("nama", "must be at most 20 characters")
	}
	if !semesterSet[in.Semester] {
		return time.Time{}, time.Time{}, invalid("semester", "must be ganjil or genap")
	}
	start, err := parseDate("tgl_mulai", in.TglMulai)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	end, err := parseDate("tgl_selesai", in.TglSelesai)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	if !end.After(start) {
		return time.Time{}, time.Time{}, invalid("tgl_selesai", "must be after tgl_mulai")
	}
	in.TglMulai = start.Format("2006-01-02")
	in.TglSelesai = end.Format("2006-01-02")
	return start, end, nil
}

func (s *Service) CreateAcademicYear(ctx context.Context, schoolID int64, in AcademicYearInput) (AcademicYear, error) {
	if err := requireSchool(schoolID); err != nil {
		return AcademicYear{}, err
	}
	start, end, err := validateAcademicYear(&in)
	if err != nil {
		return AcademicYear{}, err
	}

	var created AcademicYear
	txErr := s.repo.WithTx(ctx, func(tx Repository) error {
		item, err := tx.CreateAcademicYear(ctx, schoolID, in, start, end)
		if err != nil {
			return mapRepoError(err, map[string]string{
				"uq_academic_years":        "nama",
				"uq_academic_years_active": "is_active",
			})
		}
		if in.IsActive {
			if err := tx.DeactivateAcademicYears(ctx, schoolID, item.ID); err != nil {
				return err
			}
			if item, err = tx.GetAcademicYear(ctx, schoolID, item.ID); err != nil {
				return err
			}
		}
		created = item
		return nil
	})
	if txErr != nil {
		return AcademicYear{}, mapRepoError(txErr, nil)
	}
	return created, nil
}

func (s *Service) UpdateAcademicYear(ctx context.Context, schoolID, id int64, in AcademicYearInput) (AcademicYear, error) {
	if err := requireSchool(schoolID); err != nil {
		return AcademicYear{}, err
	}
	if err := requireID(id); err != nil {
		return AcademicYear{}, err
	}
	start, end, err := validateAcademicYear(&in)
	if err != nil {
		return AcademicYear{}, err
	}

	var updated AcademicYear
	txErr := s.repo.WithTx(ctx, func(tx Repository) error {
		if _, err := tx.GetAcademicYear(ctx, schoolID, id); err != nil {
			return mapRepoError(err, nil)
		}
		if _, err := tx.UpdateAcademicYear(ctx, schoolID, id, in, start, end); err != nil {
			return mapRepoError(err, map[string]string{
				"uq_academic_years":        "nama",
				"uq_academic_years_active": "is_active",
			})
		}
		if in.IsActive {
			if err := tx.DeactivateAcademicYears(ctx, schoolID, id); err != nil {
				return err
			}
		}
		item, err := tx.GetAcademicYear(ctx, schoolID, id)
		if err != nil {
			return err
		}
		updated = item
		return nil
	})
	if txErr != nil {
		return AcademicYear{}, mapRepoError(txErr, nil)
	}
	return updated, nil
}

func (s *Service) ActivateAcademicYear(ctx context.Context, schoolID, id int64) (AcademicYear, error) {
	if err := requireSchool(schoolID); err != nil {
		return AcademicYear{}, err
	}
	if err := requireID(id); err != nil {
		return AcademicYear{}, err
	}

	var activated AcademicYear
	txErr := s.repo.WithTx(ctx, func(tx Repository) error {
		item, err := tx.GetAcademicYear(ctx, schoolID, id)
		if err != nil {
			return mapRepoError(err, nil)
		}
		in := AcademicYearInput{
			Nama: item.Nama, Semester: item.Semester, TglMulai: item.TglMulai,
			TglSelesai: item.TglSelesai, IsActive: true,
		}
		start, _ := time.Parse("2006-01-02", in.TglMulai)
		end, _ := time.Parse("2006-01-02", in.TglSelesai)
		if _, err := tx.UpdateAcademicYear(ctx, schoolID, id, in, start, end); err != nil {
			return err
		}
		if err := tx.DeactivateAcademicYears(ctx, schoolID, id); err != nil {
			return err
		}
		activated, err = tx.GetAcademicYear(ctx, schoolID, id)
		return err
	})
	if txErr != nil {
		return AcademicYear{}, mapRepoError(txErr, nil)
	}
	return activated, nil
}

func (s *Service) DeleteAcademicYear(ctx context.Context, schoolID, id int64) error {
	if err := requireSchool(schoolID); err != nil {
		return err
	}
	if err := requireID(id); err != nil {
		return err
	}
	if _, err := s.repo.GetAcademicYear(ctx, schoolID, id); err != nil {
		return mapRepoError(err, nil)
	}
	count, err := s.repo.CountClassesByAcademicYear(ctx, id)
	if err != nil {
		return fmt.Errorf("count classes: %w", err)
	}
	if count > 0 {
		return ConflictError{Field: "id", Message: "academic year still has classes; move or delete them first"}
	}
	deleted, err := s.repo.DeleteAcademicYear(ctx, schoolID, id)
	if err != nil {
		return mapRepoError(err, nil)
	}
	if deleted == 0 {
		return ErrNotFound
	}
	return nil
}

// ---------- kelas ----------

func (s *Service) ListClasses(ctx context.Context, schoolID int64, academicYearID *int64, tingkat *int16, isActive *bool) ([]Class, error) {
	if err := requireSchool(schoolID); err != nil {
		return nil, err
	}
	items, err := s.repo.ListClasses(ctx, schoolID, academicYearID, tingkat, isActive)
	if err != nil {
		return nil, fmt.Errorf("list classes: %w", err)
	}
	return items, nil
}

func (s *Service) GetClass(ctx context.Context, schoolID, id int64) (Class, error) {
	if err := requireSchool(schoolID); err != nil {
		return Class{}, err
	}
	if err := requireID(id); err != nil {
		return Class{}, err
	}
	item, err := s.repo.GetClass(ctx, schoolID, id)
	if err != nil {
		return Class{}, mapRepoError(fmt.Errorf("get class: %w", err), nil)
	}
	return item, nil
}

func (s *Service) validateClass(ctx context.Context, schoolID int64, in *ClassInput) error {
	in.NamaKelas = strings.TrimSpace(in.NamaKelas)
	if in.AcademicYearID <= 0 {
		return invalid("academic_year_id", "is required")
	}
	if in.NamaKelas == "" {
		return invalid("nama_kelas", "is required")
	}
	if len(in.NamaKelas) > 20 {
		return invalid("nama_kelas", "must be at most 20 characters")
	}
	if in.Tingkat < 1 || in.Tingkat > 6 {
		return invalid("tingkat", "must be between 1 and 6")
	}
	if _, err := s.repo.GetAcademicYear(ctx, schoolID, in.AcademicYearID); err != nil {
		if database.IsNotFound(err) {
			return invalid("academic_year_id", "does not exist in this school")
		}
		return err
	}
	if in.WaliKelasID != nil {
		ok, err := s.repo.StaffInSchool(ctx, schoolID, *in.WaliKelasID)
		if err != nil {
			return err
		}
		if !ok {
			return invalid("wali_kelas_id", "must be an active staff member of this school")
		}
	}
	return nil
}

func (s *Service) CreateClass(ctx context.Context, schoolID int64, in ClassInput) (Class, error) {
	if err := requireSchool(schoolID); err != nil {
		return Class{}, err
	}
	if err := s.validateClass(ctx, schoolID, &in); err != nil {
		return Class{}, err
	}
	item, err := s.repo.CreateClass(ctx, in)
	if err != nil {
		return Class{}, mapRepoError(err, map[string]string{"uq_classes_nama": "nama_kelas"})
	}
	return item, nil
}

func (s *Service) UpdateClass(ctx context.Context, schoolID, id int64, in ClassInput) (Class, error) {
	if err := requireSchool(schoolID); err != nil {
		return Class{}, err
	}
	if err := requireID(id); err != nil {
		return Class{}, err
	}
	if _, err := s.repo.GetClass(ctx, schoolID, id); err != nil {
		return Class{}, mapRepoError(err, nil)
	}
	if err := s.validateClass(ctx, schoolID, &in); err != nil {
		return Class{}, err
	}
	item, err := s.repo.UpdateClass(ctx, id, in)
	if err != nil {
		return Class{}, mapRepoError(err, map[string]string{"uq_classes_nama": "nama_kelas"})
	}
	return item, nil
}

func (s *Service) DeleteClass(ctx context.Context, schoolID, id int64) error {
	if err := requireSchool(schoolID); err != nil {
		return err
	}
	if err := requireID(id); err != nil {
		return err
	}
	if _, err := s.repo.GetClass(ctx, schoolID, id); err != nil {
		return mapRepoError(err, nil)
	}
	sessions, err := s.repo.CountAttendanceSessionsByClass(ctx, id)
	if err != nil {
		return fmt.Errorf("count sessions: %w", err)
	}
	if sessions > 0 {
		return ConflictError{Field: "id", Message: "class already has attendance sessions; archive it instead (is_active=false)"}
	}
	if err := s.repo.SetClassActive(ctx, id, false); err != nil {
		return mapRepoError(err, nil)
	}
	return nil
}

// ---------- guru ----------

func (s *Service) ListStaff(ctx context.Context, schoolID int64, q, jabatan *string, isActive *bool) ([]Staff, error) {
	if err := requireSchool(schoolID); err != nil {
		return nil, err
	}
	items, err := s.repo.ListStaff(ctx, schoolID, trimPtr(q), trimPtr(jabatan), isActive)
	if err != nil {
		return nil, fmt.Errorf("list staff: %w", err)
	}
	return items, nil
}

func (s *Service) GetStaff(ctx context.Context, schoolID, id int64) (Staff, error) {
	if err := requireSchool(schoolID); err != nil {
		return Staff{}, err
	}
	if err := requireID(id); err != nil {
		return Staff{}, err
	}
	item, err := s.repo.GetStaff(ctx, schoolID, id)
	if err != nil {
		return Staff{}, mapRepoError(fmt.Errorf("get staff: %w", err), nil)
	}
	return item, nil
}

func validateStaff(in *StaffInput) error {
	in.Nama = strings.TrimSpace(in.Nama)
	in.NIP = trimPtr(in.NIP)
	in.Jabatan = trimPtr(in.Jabatan)
	in.NoHP = trimPtr(in.NoHP)
	if in.Nama == "" {
		return invalid("nama", "is required")
	}
	if len(in.Nama) > 100 {
		return invalid("nama", "must be at most 100 characters")
	}
	if in.NIP != nil && len(*in.NIP) > 30 {
		return invalid("nip", "must be at most 30 characters")
	}
	if in.NoHP != nil && len(*in.NoHP) > 20 {
		return invalid("no_hp", "must be at most 20 characters")
	}
	return nil
}

var staffConstraints = map[string]string{"uq_staff_school_nip": "nip"}

func (s *Service) CreateStaff(ctx context.Context, schoolID int64, in StaffInput) (Staff, error) {
	if err := requireSchool(schoolID); err != nil {
		return Staff{}, err
	}
	if err := validateStaff(&in); err != nil {
		return Staff{}, err
	}
	item, err := s.repo.CreateStaff(ctx, schoolID, in)
	if err != nil {
		return Staff{}, mapRepoError(err, staffConstraints)
	}
	return item, nil
}

func (s *Service) UpdateStaff(ctx context.Context, schoolID, id int64, in StaffInput) (Staff, error) {
	if err := requireSchool(schoolID); err != nil {
		return Staff{}, err
	}
	if err := requireID(id); err != nil {
		return Staff{}, err
	}
	if err := validateStaff(&in); err != nil {
		return Staff{}, err
	}
	item, err := s.repo.UpdateStaff(ctx, schoolID, id, in)
	if err != nil {
		return Staff{}, mapRepoError(err, staffConstraints)
	}
	return item, nil
}

func (s *Service) DeleteStaff(ctx context.Context, schoolID, id int64) error {
	if err := requireSchool(schoolID); err != nil {
		return err
	}
	if err := requireID(id); err != nil {
		return err
	}
	if _, err := s.repo.GetStaff(ctx, schoolID, id); err != nil {
		return mapRepoError(err, nil)
	}
	assignments, err := s.repo.CountStaffAssignments(ctx, id)
	if err != nil {
		return fmt.Errorf("count staff assignments: %w", err)
	}
	if assignments > 0 {
		return ConflictError{Field: "id", Message: "staff still has classes or subjects assigned; archive instead (is_active=false)"}
	}
	if err := s.repo.SetStaffActive(ctx, schoolID, id, false); err != nil {
		return mapRepoError(err, nil)
	}
	return nil
}

func (s *Service) CreateStaffAccount(ctx context.Context, schoolID, id int64, in StaffAccountInput) (StaffAccount, error) {
	if err := requireSchool(schoolID); err != nil {
		return StaffAccount{}, err
	}
	if err := requireID(id); err != nil {
		return StaffAccount{}, err
	}
	username := strings.TrimSpace(in.Username)
	if username == "" {
		return StaffAccount{}, invalid("username", "is required")
	}
	if len(in.Password) < MinPasswordLength {
		return StaffAccount{}, invalid("password", fmt.Sprintf("must be at least %d characters", MinPasswordLength))
	}

	staff, err := s.repo.GetStaff(ctx, schoolID, id)
	if err != nil {
		return StaffAccount{}, mapRepoError(err, nil)
	}
	if staff.UserID != nil {
		return StaffAccount{}, ConflictError{Field: "user_id", Message: "staff already has a login account"}
	}

	exists, err := s.repo.UsernameExists(ctx, username)
	if err != nil {
		return StaffAccount{}, fmt.Errorf("check username: %w", err)
	}
	if exists {
		return StaffAccount{}, ConflictError{Field: "username", Message: "username already exists"}
	}

	hash, err := s.hashPassword(in.Password)
	if err != nil {
		return StaffAccount{}, fmt.Errorf("hash password: %w", err)
	}

	var account StaffAccount
	txErr := s.repo.WithTx(ctx, func(tx Repository) error {
		created, err := tx.CreateStaffUser(ctx, schoolID, id, username, hash, "guru")
		if err != nil {
			return mapRepoError(err, map[string]string{"uq_users_username": "username"})
		}
		account = created
		return nil
	})
	if txErr != nil {
		return StaffAccount{}, mapRepoError(txErr, nil)
	}
	return account, nil
}

// ---------- siswa ----------

func (s *Service) ListStudents(ctx context.Context, schoolID int64, f StudentFilter) (StudentPage, error) {
	if err := requireSchool(schoolID); err != nil {
		return StudentPage{}, err
	}
	if f.Page <= 0 {
		f.Page = 1
	}
	if f.Limit <= 0 {
		f.Limit = DefaultStudentPageSize
	}
	if f.Limit > MaxStudentPageSize {
		f.Limit = MaxStudentPageSize
	}
	page, err := s.repo.ListStudents(ctx, schoolID, f)
	if err != nil {
		return StudentPage{}, fmt.Errorf("list students: %w", err)
	}
	return page, nil
}

func (s *Service) GetStudent(ctx context.Context, schoolID, id int64) (Student, error) {
	if err := requireSchool(schoolID); err != nil {
		return Student{}, err
	}
	if err := requireID(id); err != nil {
		return Student{}, err
	}
	item, err := s.repo.GetStudent(ctx, schoolID, id)
	if err != nil {
		return Student{}, mapRepoError(fmt.Errorf("get student: %w", err), nil)
	}
	return item, nil
}

func (s *Service) validateStudent(ctx context.Context, schoolID int64, in *StudentInput) error {
	in.Nama = strings.TrimSpace(in.Nama)
	in.NIS = trimPtr(in.NIS)
	in.NISN = trimPtr(in.NISN)
	in.NoHPOrtu = trimPtr(in.NoHPOrtu)
	in.JenisKelamin = strings.ToUpper(strings.TrimSpace(in.JenisKelamin))

	if in.Nama == "" {
		return invalid("nama", "is required")
	}
	if len(in.Nama) > 100 {
		return invalid("nama", "must be at most 100 characters")
	}
	if !genderSet[in.JenisKelamin] {
		return invalid("jenis_kelamin", "must be L or P")
	}
	if in.NIS != nil && len(*in.NIS) > 20 {
		return invalid("nis", "must be at most 20 characters")
	}
	if in.NISN != nil && len(*in.NISN) > 20 {
		return invalid("nisn", "must be at most 20 characters")
	}
	if in.NoHPOrtu != nil && len(*in.NoHPOrtu) > 20 {
		return invalid("no_hp_ortu", "must be at most 20 characters")
	}
	if in.ClassID != nil {
		ok, err := s.repo.ClassInSchool(ctx, schoolID, *in.ClassID)
		if err != nil {
			return err
		}
		if !ok {
			return invalid("class_id", "does not exist in this school")
		}
	}
	return nil
}

var studentConstraints = map[string]string{
	"uq_students_school_nis":  "nis",
	"uq_students_school_nisn": "nisn",
}

func (s *Service) CreateStudent(ctx context.Context, schoolID int64, in StudentInput) (Student, error) {
	if err := requireSchool(schoolID); err != nil {
		return Student{}, err
	}
	if err := s.validateStudent(ctx, schoolID, &in); err != nil {
		return Student{}, err
	}

	var created Student
	txErr := s.repo.WithTx(ctx, func(tx Repository) error {
		item, err := tx.CreateStudent(ctx, schoolID, in)
		if err != nil {
			return mapRepoError(err, studentConstraints)
		}
		if in.ClassID != nil {
			today := time.Now()
			if _, err := tx.CreateEnrollment(ctx, EnrollmentInput{
				ClassID: *in.ClassID, StudentID: item.ID,
			}, today); err != nil {
				return mapRepoError(err, nil)
			}
			if item, err = tx.GetStudent(ctx, schoolID, item.ID); err != nil {
				return err
			}
		}
		created = item
		return nil
	})
	if txErr != nil {
		return Student{}, mapRepoError(txErr, nil)
	}
	return created, nil
}

func (s *Service) UpdateStudent(ctx context.Context, schoolID, id int64, in StudentInput) (Student, error) {
	if err := requireSchool(schoolID); err != nil {
		return Student{}, err
	}
	if err := requireID(id); err != nil {
		return Student{}, err
	}
	if _, err := s.repo.GetStudent(ctx, schoolID, id); err != nil {
		return Student{}, mapRepoError(err, nil)
	}
	if err := s.validateStudent(ctx, schoolID, &in); err != nil {
		return Student{}, err
	}

	var updated Student
	txErr := s.repo.WithTx(ctx, func(tx Repository) error {
		item, err := tx.UpdateStudent(ctx, schoolID, id, in)
		if err != nil {
			return mapRepoError(err, studentConstraints)
		}
		if in.ClassID != nil && (item.ClassID == nil || *item.ClassID != *in.ClassID) {
			if err := tx.CloseActiveEnrollments(ctx, id, "pindah"); err != nil {
				return err
			}
			if _, err := tx.CreateEnrollment(ctx, EnrollmentInput{
				ClassID: *in.ClassID, StudentID: id,
			}, time.Now()); err != nil {
				return mapRepoError(err, nil)
			}
			if item, err = tx.GetStudent(ctx, schoolID, id); err != nil {
				return err
			}
		}
		updated = item
		return nil
	})
	if txErr != nil {
		return Student{}, mapRepoError(txErr, nil)
	}
	return updated, nil
}

func (s *Service) DeleteStudent(ctx context.Context, schoolID, id int64) error {
	if err := requireSchool(schoolID); err != nil {
		return err
	}
	if err := requireID(id); err != nil {
		return err
	}
	if _, err := s.repo.GetStudent(ctx, schoolID, id); err != nil {
		return mapRepoError(err, nil)
	}
	if err := s.repo.SetStudentActive(ctx, schoolID, id, false); err != nil {
		return mapRepoError(err, nil)
	}
	return nil
}

func (s *Service) ImportStudents(ctx context.Context, schoolID int64, in ImportInput) (ImportResult, error) {
	if err := requireSchool(schoolID); err != nil {
		return ImportResult{}, err
	}
	if len(in.Students) == 0 {
		return ImportResult{}, invalid("students", "must contain at least one row")
	}

	result := ImportResult{Total: len(in.Students), Errors: []ImportError{}}
	classes, err := s.repo.ListClasses(ctx, schoolID, nil, nil, nil)
	if err != nil {
		return ImportResult{}, fmt.Errorf("list classes for import: %w", err)
	}
	classByName := make(map[string]int64, len(classes))
	for i := len(classes) - 1; i >= 0; i-- {
		// Later rows win so the most recent academic year overrides older ones.
		classByName[strings.ToLower(classes[i].NamaKelas)] = classes[i].ID
	}

	for i, row := range in.Students {
		rowNo := i + 1
		student := StudentInput{
			NIS: row.NIS, NISN: row.NISN, Nama: row.Nama,
			JenisKelamin: row.JenisKelamin, NoHPOrtu: row.NoHPOrtu, IsActive: true,
		}
		rowErr := s.validateStudent(ctx, schoolID, &student)
		if rowErr == nil && strings.TrimSpace(row.NamaKelas) != "" {
			classID, ok := classByName[strings.ToLower(strings.TrimSpace(row.NamaKelas))]
			if !ok {
				rowErr = invalid("nama_kelas", "class not found in this school")
			} else {
				student.ClassID = &classID
			}
		}
		if rowErr != nil {
			result.Skipped++
			result.Errors = append(result.Errors, importError(rowNo, row.NIS, rowErr))
			continue
		}

		if in.DryRun {
			result.Valid++
			continue
		}
		if _, err := s.CreateStudent(ctx, schoolID, student); err != nil {
			result.Skipped++
			result.Errors = append(result.Errors, importError(rowNo, row.NIS, err))
			continue
		}
		result.Inserted++
		result.Valid++
	}
	return result, nil
}

func importError(row int, nis *string, err error) ImportError {
	message := err.Error()
	var field FieldError
	if errors.As(err, &field) {
		message = field.Message
		if field.Field != "" {
			message = field.Field + ": " + field.Message
		}
	}
	value := ""
	if nis != nil {
		value = *nis
	}
	return ImportError{Row: row, NIS: value, Message: message}
}

// ---------- mapel ----------

func (s *Service) ListSubjects(ctx context.Context, schoolID int64, q *string, isActive *bool) ([]Subject, error) {
	if err := requireSchool(schoolID); err != nil {
		return nil, err
	}
	items, err := s.repo.ListSubjects(ctx, schoolID, q, isActive)
	if err != nil {
		return nil, fmt.Errorf("list subjects: %w", err)
	}
	return items, nil
}

func (s *Service) GetSubject(ctx context.Context, schoolID, id int64) (Subject, error) {
	if err := requireSchool(schoolID); err != nil {
		return Subject{}, err
	}
	if err := requireID(id); err != nil {
		return Subject{}, err
	}
	item, err := s.repo.GetSubject(ctx, schoolID, id)
	if err != nil {
		return Subject{}, mapRepoError(fmt.Errorf("get subject: %w", err), nil)
	}
	return item, nil
}

func validateSubject(in *SubjectInput) error {
	in.Kode = normalizeUpper(in.Kode)
	in.Nama = strings.TrimSpace(in.Nama)
	if !mapelKodeRegex.MatchString(in.Kode) {
		return invalid("kode", "must be 2-20 characters of A-Z, 0-9 or dash")
	}
	if in.Nama == "" {
		return invalid("nama", "is required")
	}
	if len(in.Nama) > 100 {
		return invalid("nama", "must be at most 100 characters")
	}
	return nil
}

var subjectConstraints = map[string]string{"uq_subjects_school_kode": "kode"}

func (s *Service) CreateSubject(ctx context.Context, schoolID int64, in SubjectInput) (Subject, error) {
	if err := requireSchool(schoolID); err != nil {
		return Subject{}, err
	}
	if err := validateSubject(&in); err != nil {
		return Subject{}, err
	}
	item, err := s.repo.CreateSubject(ctx, schoolID, in)
	if err != nil {
		return Subject{}, mapRepoError(err, subjectConstraints)
	}
	return item, nil
}

func (s *Service) UpdateSubject(ctx context.Context, schoolID, id int64, in SubjectInput) (Subject, error) {
	if err := requireSchool(schoolID); err != nil {
		return Subject{}, err
	}
	if err := requireID(id); err != nil {
		return Subject{}, err
	}
	if err := validateSubject(&in); err != nil {
		return Subject{}, err
	}
	item, err := s.repo.UpdateSubject(ctx, schoolID, id, in)
	if err != nil {
		return Subject{}, mapRepoError(err, subjectConstraints)
	}
	return item, nil
}

func (s *Service) DeleteSubject(ctx context.Context, schoolID, id int64) error {
	if err := requireSchool(schoolID); err != nil {
		return err
	}
	if err := requireID(id); err != nil {
		return err
	}
	if _, err := s.repo.GetSubject(ctx, schoolID, id); err != nil {
		return mapRepoError(err, nil)
	}
	count, err := s.repo.CountClassSubjectsBySubject(ctx, id)
	if err != nil {
		return fmt.Errorf("count class subjects: %w", err)
	}
	if count > 0 {
		return ConflictError{Field: "id", Message: "subject is still assigned to a class; unassign it first"}
	}
	if err := s.repo.SetSubjectActive(ctx, schoolID, id, false); err != nil {
		return mapRepoError(err, nil)
	}
	return nil
}

// ---------- penugasan guru ----------

func (s *Service) ListClassSubjects(ctx context.Context, schoolID int64, classID, teacherID *int64) ([]ClassSubject, error) {
	if err := requireSchool(schoolID); err != nil {
		return nil, err
	}
	items, err := s.repo.ListClassSubjects(ctx, schoolID, classID, teacherID)
	if err != nil {
		return nil, fmt.Errorf("list class subjects: %w", err)
	}
	return items, nil
}

func (s *Service) CreateClassSubject(ctx context.Context, schoolID int64, in ClassSubjectInput) (ClassSubject, error) {
	if err := requireSchool(schoolID); err != nil {
		return ClassSubject{}, err
	}
	if in.ClassID <= 0 {
		return ClassSubject{}, invalid("class_id", "is required")
	}
	if in.SubjectID <= 0 {
		return ClassSubject{}, invalid("subject_id", "is required")
	}
	if in.TeacherID <= 0 {
		return ClassSubject{}, invalid("teacher_id", "is required")
	}

	ok, err := s.repo.ClassInSchool(ctx, schoolID, in.ClassID)
	if err != nil {
		return ClassSubject{}, err
	}
	if !ok {
		return ClassSubject{}, invalid("class_id", "does not exist in this school")
	}
	if _, err := s.repo.GetSubject(ctx, schoolID, in.SubjectID); err != nil {
		if database.IsNotFound(err) {
			return ClassSubject{}, invalid("subject_id", "does not exist in this school")
		}
		return ClassSubject{}, err
	}
	active, err := s.repo.StaffInSchool(ctx, schoolID, in.TeacherID)
	if err != nil {
		return ClassSubject{}, err
	}
	if !active {
		return ClassSubject{}, invalid("teacher_id", "must be an active staff member of this school")
	}

	item, err := s.repo.CreateClassSubject(ctx, in)
	if err != nil {
		return ClassSubject{}, mapRepoError(err, map[string]string{"uq_class_subjects": "subject_id"})
	}
	return item, nil
}

func (s *Service) DeleteClassSubject(ctx context.Context, schoolID, id int64) error {
	if err := requireSchool(schoolID); err != nil {
		return err
	}
	if err := requireID(id); err != nil {
		return err
	}
	deleted, err := s.repo.DeleteClassSubject(ctx, schoolID, id)
	if err != nil {
		return mapRepoError(err, nil)
	}
	if deleted == 0 {
		return ErrNotFound
	}
	return nil
}

// ---------- hari libur ----------

func (s *Service) ListHolidays(ctx context.Context, schoolID int64, academicYearID *int64, bulan, tahun *int32) ([]Holiday, error) {
	if err := requireSchool(schoolID); err != nil {
		return nil, err
	}
	if bulan != nil && (*bulan < 1 || *bulan > 12) {
		return nil, invalid("bulan", "must be between 1 and 12")
	}
	items, err := s.repo.ListHolidays(ctx, schoolID, academicYearID, bulan, tahun)
	if err != nil {
		return nil, fmt.Errorf("list holidays: %w", err)
	}
	return items, nil
}

func validateHoliday(ctx context.Context, schoolID int64, s *Service, in *HolidayInput) (time.Time, error) {
	in.Keterangan = strings.TrimSpace(in.Keterangan)
	in.Jenis = strings.ToLower(strings.TrimSpace(in.Jenis))
	if in.AcademicYearID <= 0 {
		return time.Time{}, invalid("academic_year_id", "is required")
	}
	if in.Keterangan == "" {
		return time.Time{}, invalid("keterangan", "is required")
	}
	if len(in.Keterangan) > 150 {
		return time.Time{}, invalid("keterangan", "must be at most 150 characters")
	}
	if !holidayJenisSet[in.Jenis] {
		return time.Time{}, invalid("jenis", "must be nasional, cuti_bersama or sekolah")
	}
	tanggal, err := parseDate("tanggal", in.Tanggal)
	if err != nil {
		return time.Time{}, err
	}
	in.Tanggal = tanggal.Format("2006-01-02")
	if _, err := s.repo.GetAcademicYear(ctx, schoolID, in.AcademicYearID); err != nil {
		if database.IsNotFound(err) {
			return time.Time{}, invalid("academic_year_id", "does not exist in this school")
		}
		return time.Time{}, err
	}
	return tanggal, nil
}

func (s *Service) CreateHoliday(ctx context.Context, schoolID int64, in HolidayInput) (Holiday, error) {
	if err := requireSchool(schoolID); err != nil {
		return Holiday{}, err
	}
	tanggal, err := validateHoliday(ctx, schoolID, s, &in)
	if err != nil {
		return Holiday{}, err
	}
	item, err := s.repo.CreateHoliday(ctx, in, tanggal)
	if err != nil {
		return Holiday{}, mapRepoError(err, map[string]string{"uq_holidays_academic_year_tanggal": "tanggal"})
	}
	return item, nil
}

func (s *Service) UpdateHoliday(ctx context.Context, schoolID, id int64, in HolidayInput) (Holiday, error) {
	if err := requireSchool(schoolID); err != nil {
		return Holiday{}, err
	}
	if err := requireID(id); err != nil {
		return Holiday{}, err
	}
	if _, err := s.repo.GetHoliday(ctx, schoolID, id); err != nil {
		return Holiday{}, mapRepoError(err, nil)
	}
	tanggal, err := validateHoliday(ctx, schoolID, s, &in)
	if err != nil {
		return Holiday{}, err
	}
	item, err := s.repo.UpdateHoliday(ctx, id, in, tanggal)
	if err != nil {
		return Holiday{}, mapRepoError(err, map[string]string{"uq_holidays_academic_year_tanggal": "tanggal"})
	}
	return item, nil
}

func (s *Service) DeleteHoliday(ctx context.Context, schoolID, id int64) error {
	if err := requireSchool(schoolID); err != nil {
		return err
	}
	if err := requireID(id); err != nil {
		return err
	}
	deleted, err := s.repo.DeleteHoliday(ctx, schoolID, id)
	if err != nil {
		return mapRepoError(err, nil)
	}
	if deleted == 0 {
		return ErrNotFound
	}
	return nil
}

// ---------- enrollment ----------

func (s *Service) ListEnrollments(ctx context.Context, schoolID int64, classID, studentID *int64, status *string) ([]Enrollment, error) {
	if err := requireSchool(schoolID); err != nil {
		return nil, err
	}
	if status != nil {
		normalized := strings.ToLower(strings.TrimSpace(*status))
		if !enrollStatusSet[normalized] {
			return nil, invalid("status", "must be aktif, naik_kelas, pindah, lulus or keluar")
		}
		status = &normalized
	}
	items, err := s.repo.ListEnrollments(ctx, schoolID, classID, studentID, status)
	if err != nil {
		return nil, fmt.Errorf("list enrollments: %w", err)
	}
	return items, nil
}

func (s *Service) EnrollStudent(ctx context.Context, schoolID, studentID int64, in EnrollmentInput) (Enrollment, error) {
	if err := requireSchool(schoolID); err != nil {
		return Enrollment{}, err
	}
	if err := requireID(studentID); err != nil {
		return Enrollment{}, err
	}
	if in.ClassID <= 0 {
		return Enrollment{}, invalid("class_id", "is required")
	}
	if _, err := s.repo.GetStudent(ctx, schoolID, studentID); err != nil {
		return Enrollment{}, mapRepoError(err, nil)
	}
	ok, err := s.repo.ClassInSchool(ctx, schoolID, in.ClassID)
	if err != nil {
		return Enrollment{}, err
	}
	if !ok {
		return Enrollment{}, invalid("class_id", "does not exist in this school")
	}
	tglMasuk := time.Now()
	if strings.TrimSpace(in.TglMasuk) != "" {
		if tglMasuk, err = parseDate("tgl_masuk", in.TglMasuk); err != nil {
			return Enrollment{}, err
		}
	}
	in.StudentID = studentID

	var enrollment Enrollment
	txErr := s.repo.WithTx(ctx, func(tx Repository) error {
		if err := tx.CloseActiveEnrollments(ctx, studentID, "pindah"); err != nil {
			return err
		}
		created, err := tx.CreateEnrollment(ctx, in, tglMasuk)
		if err != nil {
			return mapRepoError(err, nil)
		}
		enrollment = created
		return nil
	})
	if txErr != nil {
		return Enrollment{}, mapRepoError(txErr, nil)
	}
	return enrollment, nil
}

func (s *Service) UpdateEnrollmentStatus(ctx context.Context, schoolID, id int64, status string) (Enrollment, error) {
	if err := requireSchool(schoolID); err != nil {
		return Enrollment{}, err
	}
	if err := requireID(id); err != nil {
		return Enrollment{}, err
	}
	normalized := strings.ToLower(strings.TrimSpace(status))
	if !enrollStatusSet[normalized] {
		return Enrollment{}, invalid("status", "must be aktif, naik_kelas, pindah, lulus or keluar")
	}
	updated, err := s.repo.UpdateEnrollmentStatus(ctx, schoolID, id, normalized)
	if err != nil {
		return Enrollment{}, mapRepoError(err, nil)
	}
	if updated == 0 {
		return Enrollment{}, ErrNotFound
	}
	items, err := s.repo.ListEnrollments(ctx, schoolID, nil, nil, nil)
	if err != nil {
		return Enrollment{}, fmt.Errorf("reload enrollments: %w", err)
	}
	for _, item := range items {
		if item.ID == id {
			return item, nil
		}
	}
	return Enrollment{}, ErrNotFound
}
