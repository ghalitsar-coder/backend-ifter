package masterdata

import (
	"context"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ghalitsar-coder/backend-ifter/internal/db"
)

// Repository is the persistence port for master data. Everything is scoped by
// schoolID so one tenant can never read or write another tenant's rows.
type Repository interface {
	// Tahun ajaran
	ListAcademicYears(ctx context.Context, schoolID int64) ([]AcademicYear, error)
	GetAcademicYear(ctx context.Context, schoolID, id int64) (AcademicYear, error)
	CreateAcademicYear(ctx context.Context, schoolID int64, in AcademicYearInput, tglMulai, tglSelesai time.Time) (AcademicYear, error)
	UpdateAcademicYear(ctx context.Context, schoolID, id int64, in AcademicYearInput, tglMulai, tglSelesai time.Time) (AcademicYear, error)
	DeactivateAcademicYears(ctx context.Context, schoolID, keepID int64) error
	CountClassesByAcademicYear(ctx context.Context, academicYearID int64) (int64, error)
	DeleteAcademicYear(ctx context.Context, schoolID, id int64) (int64, error)

	// Kelas
	ListClasses(ctx context.Context, schoolID int64, academicYearID *int64, tingkat *int16, isActive *bool) ([]Class, error)
	GetClass(ctx context.Context, schoolID, id int64) (Class, error)
	CreateClass(ctx context.Context, in ClassInput) (Class, error)
	UpdateClass(ctx context.Context, id int64, in ClassInput) (Class, error)
	SetClassActive(ctx context.Context, id int64, isActive bool) error
	CountAttendanceSessionsByClass(ctx context.Context, classID int64) (int64, error)

	// Guru / pegawai
	ListStaff(ctx context.Context, schoolID int64, q, jabatan *string, isActive *bool) ([]Staff, error)
	GetStaff(ctx context.Context, schoolID, id int64) (Staff, error)
	CreateStaff(ctx context.Context, schoolID int64, in StaffInput) (Staff, error)
	UpdateStaff(ctx context.Context, schoolID, id int64, in StaffInput) (Staff, error)
	SetStaffActive(ctx context.Context, schoolID, id int64, isActive bool) error
	DeleteStaff(ctx context.Context, schoolID, id int64) (int64, error)
	StaffInSchool(ctx context.Context, schoolID, staffID int64) (bool, error)
	CountStaffAssignments(ctx context.Context, staffID int64) (int64, error)
	UsernameExists(ctx context.Context, username string) (bool, error)
	CreateStaffUser(ctx context.Context, schoolID, staffID int64, username, passwordHash, roleKode string) (StaffAccount, error)

	// Siswa
	ListStudents(ctx context.Context, schoolID int64, f StudentFilter) (StudentPage, error)
	GetStudent(ctx context.Context, schoolID, id int64) (Student, error)
	CreateStudent(ctx context.Context, schoolID int64, in StudentInput) (Student, error)
	UpdateStudent(ctx context.Context, schoolID, id int64, in StudentInput) (Student, error)
	SetStudentActive(ctx context.Context, schoolID, id int64, isActive bool) error
	DeleteStudent(ctx context.Context, schoolID, id int64) (int64, error)
	ClassInSchool(ctx context.Context, schoolID, classID int64) (bool, error)

	// Mapel
	ListSubjects(ctx context.Context, schoolID int64, q *string, isActive *bool) ([]Subject, error)
	GetSubject(ctx context.Context, schoolID, id int64) (Subject, error)
	CreateSubject(ctx context.Context, schoolID int64, in SubjectInput) (Subject, error)
	UpdateSubject(ctx context.Context, schoolID, id int64, in SubjectInput) (Subject, error)
	SetSubjectActive(ctx context.Context, schoolID, id int64, isActive bool) error
	CountClassSubjectsBySubject(ctx context.Context, subjectID int64) (int64, error)
	DeleteSubject(ctx context.Context, schoolID, id int64) (int64, error)

	// Penugasan guru
	ListClassSubjects(ctx context.Context, schoolID int64, classID, teacherID *int64) ([]ClassSubject, error)
	CreateClassSubject(ctx context.Context, in ClassSubjectInput) (ClassSubject, error)
	DeleteClassSubject(ctx context.Context, schoolID, id int64) (int64, error)

	// Hari libur
	ListHolidays(ctx context.Context, schoolID int64, academicYearID *int64, bulan, tahun *int32) ([]Holiday, error)
	GetHoliday(ctx context.Context, schoolID, id int64) (Holiday, error)
	CreateHoliday(ctx context.Context, in HolidayInput, tanggal time.Time) (Holiday, error)
	UpdateHoliday(ctx context.Context, id int64, in HolidayInput, tanggal time.Time) (Holiday, error)
	DeleteHoliday(ctx context.Context, schoolID, id int64) (int64, error)

	// Enrollment
	ListEnrollments(ctx context.Context, schoolID int64, classID, studentID *int64, status *string) ([]Enrollment, error)
	CreateEnrollment(ctx context.Context, in EnrollmentInput, tglMasuk time.Time) (Enrollment, error)
	UpdateEnrollmentStatus(ctx context.Context, schoolID, id int64, status string) (int64, error)
	CloseActiveEnrollments(ctx context.Context, studentID int64, status string) error

	// Transaksi lintas tabel
	WithTx(ctx context.Context, fn func(Repository) error) error
}

type PostgresRepository struct {
	pool    *pgxpool.Pool
	queries *db.Queries
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool, queries: db.New(pool)}
}

// WithTx runs fn against a transaction-scoped repository. A nil result commits.
func (r *PostgresRepository) WithTx(ctx context.Context, fn func(Repository) error) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := fn(&PostgresRepository{pool: r.pool, queries: r.queries.WithTx(tx)}); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// ---------- helpers ----------

func dateString(t time.Time) string { return t.Format("2006-01-02") }

func strPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func trimPtr(s *string) *string {
	if s == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*s)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

// ---------- tahun ajaran ----------

func (r *PostgresRepository) ListAcademicYears(ctx context.Context, schoolID int64) ([]AcademicYear, error) {
	rows, err := r.queries.ListAcademicYears(ctx, schoolID)
	if err != nil {
		return nil, err
	}
	items := make([]AcademicYear, 0, len(rows))
	for _, row := range rows {
		items = append(items, AcademicYear{
			ID: row.ID, Nama: row.Nama, Semester: row.Semester,
			TglMulai: dateString(row.TglMulai), TglSelesai: dateString(row.TglSelesai),
			IsActive: row.IsActive, JumlahKelas: row.JumlahKelas,
			CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
		})
	}
	return items, nil
}

func (r *PostgresRepository) GetAcademicYear(ctx context.Context, schoolID, id int64) (AcademicYear, error) {
	row, err := r.queries.GetAcademicYear(ctx, db.GetAcademicYearParams{ID: id, SchoolID: schoolID})
	if err != nil {
		return AcademicYear{}, err
	}
	return AcademicYear{
		ID: row.ID, Nama: row.Nama, Semester: row.Semester,
		TglMulai: dateString(row.TglMulai), TglSelesai: dateString(row.TglSelesai),
		IsActive: row.IsActive, JumlahKelas: row.JumlahKelas,
		CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
	}, nil
}

func (r *PostgresRepository) CreateAcademicYear(ctx context.Context, schoolID int64, in AcademicYearInput, tglMulai, tglSelesai time.Time) (AcademicYear, error) {
	id, err := r.queries.CreateAcademicYear(ctx, db.CreateAcademicYearParams{
		SchoolID: schoolID, Nama: in.Nama, Semester: in.Semester,
		TglMulai: tglMulai, TglSelesai: tglSelesai, IsActive: in.IsActive,
	})
	if err != nil {
		return AcademicYear{}, err
	}
	return r.GetAcademicYear(ctx, schoolID, id)
}

func (r *PostgresRepository) UpdateAcademicYear(ctx context.Context, schoolID, id int64, in AcademicYearInput, tglMulai, tglSelesai time.Time) (AcademicYear, error) {
	updated, err := r.queries.UpdateAcademicYear(ctx, db.UpdateAcademicYearParams{
		Nama: in.Nama, Semester: in.Semester, TglMulai: tglMulai, TglSelesai: tglSelesai,
		IsActive: in.IsActive, ID: id, SchoolID: schoolID,
	})
	if err != nil {
		return AcademicYear{}, err
	}
	return r.GetAcademicYear(ctx, schoolID, updated)
}

func (r *PostgresRepository) DeactivateAcademicYears(ctx context.Context, schoolID, keepID int64) error {
	return r.queries.DeactivateAcademicYears(ctx, db.DeactivateAcademicYearsParams{
		SchoolID: schoolID, KeepID: keepID,
	})
}

func (r *PostgresRepository) CountClassesByAcademicYear(ctx context.Context, academicYearID int64) (int64, error) {
	return r.queries.CountClassesByAcademicYear(ctx, academicYearID)
}

func (r *PostgresRepository) DeleteAcademicYear(ctx context.Context, schoolID, id int64) (int64, error) {
	return r.queries.DeleteAcademicYear(ctx, db.DeleteAcademicYearParams{ID: id, SchoolID: schoolID})
}

// ---------- kelas ----------

func classFromRow(row db.ListClassesRow) Class {
	return Class{
		ID: row.ID, AcademicYearID: row.AcademicYearID, AcademicYear: row.AcademicYear,
		WaliKelasID: row.WaliKelasID, WaliKelas: row.WaliKelas,
		NamaKelas: row.NamaKelas, Tingkat: row.Tingkat, IsActive: row.IsActive,
		JumlahSiswa: row.JumlahSiswa, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
	}
}

func classFromGetRow(row db.GetClassRow) Class {
	return Class{
		ID: row.ID, AcademicYearID: row.AcademicYearID, AcademicYear: row.AcademicYear,
		WaliKelasID: row.WaliKelasID, WaliKelas: row.WaliKelas,
		NamaKelas: row.NamaKelas, Tingkat: row.Tingkat, IsActive: row.IsActive,
		JumlahSiswa: row.JumlahSiswa, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
	}
}

func (r *PostgresRepository) ListClasses(ctx context.Context, schoolID int64, academicYearID *int64, tingkat *int16, isActive *bool) ([]Class, error) {
	rows, err := r.queries.ListClasses(ctx, db.ListClassesParams{
		SchoolID: schoolID, AcademicYearID: academicYearID, Tingkat: tingkat, IsActive: isActive,
	})
	if err != nil {
		return nil, err
	}
	items := make([]Class, 0, len(rows))
	for _, row := range rows {
		items = append(items, classFromRow(row))
	}
	return items, nil
}

func (r *PostgresRepository) GetClass(ctx context.Context, schoolID, id int64) (Class, error) {
	row, err := r.queries.GetClass(ctx, db.GetClassParams{ID: id, SchoolID: schoolID})
	if err != nil {
		return Class{}, err
	}
	return classFromGetRow(row), nil
}

func (r *PostgresRepository) CreateClass(ctx context.Context, in ClassInput) (Class, error) {
	id, err := r.queries.CreateClass(ctx, db.CreateClassParams{
		AcademicYearID: in.AcademicYearID, WaliKelasID: in.WaliKelasID,
		NamaKelas: in.NamaKelas, Tingkat: in.Tingkat, IsActive: in.IsActive,
	})
	if err != nil {
		return Class{}, err
	}
	return r.getClassUnscoped(ctx, id)
}

func (r *PostgresRepository) UpdateClass(ctx context.Context, id int64, in ClassInput) (Class, error) {
	if _, err := r.queries.UpdateClass(ctx, db.UpdateClassParams{
		AcademicYearID: in.AcademicYearID, WaliKelasID: in.WaliKelasID,
		NamaKelas: in.NamaKelas, Tingkat: in.Tingkat, IsActive: in.IsActive, ID: id,
	}); err != nil {
		return Class{}, err
	}
	return r.getClassUnscoped(ctx, id)
}

func (r *PostgresRepository) getClassUnscoped(ctx context.Context, id int64) (Class, error) {
	row, err := r.queries.GetClassByIDOnly(ctx, id)
	if err != nil {
		return Class{}, err
	}
	return Class{
		ID: row.ID, AcademicYearID: row.AcademicYearID, AcademicYear: row.AcademicYear,
		WaliKelasID: row.WaliKelasID, WaliKelas: row.WaliKelas,
		NamaKelas: row.NamaKelas, Tingkat: row.Tingkat, IsActive: row.IsActive,
		JumlahSiswa: row.JumlahSiswa, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
	}, nil
}

func (r *PostgresRepository) SetClassActive(ctx context.Context, id int64, isActive bool) error {
	return r.queries.SetClassActive(ctx, db.SetClassActiveParams{ID: id, IsActive: isActive})
}

func (r *PostgresRepository) CountAttendanceSessionsByClass(ctx context.Context, classID int64) (int64, error) {
	return r.queries.CountAttendanceSessionsByClass(ctx, classID)
}

// ---------- guru ----------

func staffFromRow(row db.ListStaffRow) Staff {
	return Staff{
		ID: row.ID, UserID: row.UserID, Username: row.Username, NIP: row.Nip,
		Nama: row.Nama, Jabatan: row.Jabatan, NoHP: row.NoHp, IsActive: row.IsActive,
		CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
	}
}

func staffFromGetRow(row db.GetStaffRow) Staff {
	return Staff{
		ID: row.ID, UserID: row.UserID, Username: row.Username, NIP: row.Nip,
		Nama: row.Nama, Jabatan: row.Jabatan, NoHP: row.NoHp, IsActive: row.IsActive,
		CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
	}
}

func (r *PostgresRepository) ListStaff(ctx context.Context, schoolID int64, q, jabatan *string, isActive *bool) ([]Staff, error) {
	rows, err := r.queries.ListStaff(ctx, db.ListStaffParams{
		SchoolID: schoolID, Q: q, Jabatan: jabatan, IsActive: isActive,
	})
	if err != nil {
		return nil, err
	}
	items := make([]Staff, 0, len(rows))
	for _, row := range rows {
		items = append(items, staffFromRow(row))
	}
	return items, nil
}

func (r *PostgresRepository) GetStaff(ctx context.Context, schoolID, id int64) (Staff, error) {
	row, err := r.queries.GetStaff(ctx, db.GetStaffParams{ID: id, SchoolID: schoolID})
	if err != nil {
		return Staff{}, err
	}
	return staffFromGetRow(row), nil
}

func (r *PostgresRepository) CreateStaff(ctx context.Context, schoolID int64, in StaffInput) (Staff, error) {
	id, err := r.queries.CreateStaff(ctx, db.CreateStaffParams{
		SchoolID: schoolID, Nip: in.NIP, Nama: in.Nama, Jabatan: in.Jabatan,
		NoHp: in.NoHP, IsActive: in.IsActive,
	})
	if err != nil {
		return Staff{}, err
	}
	return r.GetStaff(ctx, schoolID, id)
}

func (r *PostgresRepository) UpdateStaff(ctx context.Context, schoolID, id int64, in StaffInput) (Staff, error) {
	if _, err := r.queries.UpdateStaff(ctx, db.UpdateStaffParams{
		Nip: in.NIP, Nama: in.Nama, Jabatan: in.Jabatan, NoHp: in.NoHP,
		IsActive: in.IsActive, ID: id, SchoolID: schoolID,
	}); err != nil {
		return Staff{}, err
	}
	return r.GetStaff(ctx, schoolID, id)
}

func (r *PostgresRepository) SetStaffActive(ctx context.Context, schoolID, id int64, isActive bool) error {
	return r.queries.SetStaffActive(ctx, db.SetStaffActiveParams{ID: id, SchoolID: schoolID, IsActive: isActive})
}

func (r *PostgresRepository) DeleteStaff(ctx context.Context, schoolID, id int64) (int64, error) {
	return r.queries.DeleteStaff(ctx, db.DeleteStaffParams{ID: id, SchoolID: schoolID})
}

func (r *PostgresRepository) StaffInSchool(ctx context.Context, schoolID, staffID int64) (bool, error) {
	return r.queries.StaffInSchool(ctx, db.StaffInSchoolParams{StaffID: staffID, SchoolID: schoolID})
}

func (r *PostgresRepository) CountStaffAssignments(ctx context.Context, staffID int64) (int64, error) {
	return r.queries.CountStaffAssignments(ctx, &staffID)
}

func (r *PostgresRepository) UsernameExists(ctx context.Context, username string) (bool, error) {
	return r.queries.UsernameExists(ctx, username)
}

func (r *PostgresRepository) CreateStaffUser(ctx context.Context, schoolID, staffID int64, username, passwordHash, roleKode string) (StaffAccount, error) {
	userID, err := r.queries.CreateStaffUser(ctx, db.CreateStaffUserParams{
		SchoolID: schoolID, StaffID: staffID, Username: username,
		PasswordHash: passwordHash, RoleKode: roleKode,
	})
	if err != nil {
		return StaffAccount{}, err
	}
	return StaffAccount{ID: staffID, UserID: userID, Username: username}, nil
}

// ---------- siswa ----------

func studentFromListRow(row db.ListStudentsRow) Student {
	return Student{
		ID: row.ID, NIS: row.Nis, NISN: row.Nisn, Nama: row.Nama,
		JenisKelamin: row.JenisKelamin, NoHPOrtu: row.NoHpOrtu, IsActive: row.IsActive,
		ClassID: row.ClassID, NamaKelas: row.NamaKelas,
		CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
	}
}

func studentFromGetRow(row db.GetStudentRow) Student {
	return Student{
		ID: row.ID, NIS: row.Nis, NISN: row.Nisn, Nama: row.Nama,
		JenisKelamin: row.JenisKelamin, NoHPOrtu: row.NoHpOrtu, IsActive: row.IsActive,
		ClassID: row.ClassID, NamaKelas: row.NamaKelas,
		CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
	}
}

func (r *PostgresRepository) ListStudents(ctx context.Context, schoolID int64, f StudentFilter) (StudentPage, error) {
	q := trimPtr(strPtr(f.Q))
	rows, err := r.queries.ListStudents(ctx, db.ListStudentsParams{
		SchoolID: schoolID, Q: q, ClassID: f.ClassID, IsActive: f.IsActive,
		OffsetCount: int32((f.Page - 1) * f.Limit), LimitCount: int32(f.Limit),
	})
	if err != nil {
		return StudentPage{}, err
	}
	total, err := r.queries.CountStudents(ctx, db.CountStudentsParams{
		SchoolID: schoolID, Q: q, ClassID: f.ClassID, IsActive: f.IsActive,
	})
	if err != nil {
		return StudentPage{}, err
	}
	items := make([]Student, 0, len(rows))
	for _, row := range rows {
		items = append(items, studentFromListRow(row))
	}
	return StudentPage{Items: items, Page: f.Page, Limit: f.Limit, Total: total}, nil
}

func (r *PostgresRepository) GetStudent(ctx context.Context, schoolID, id int64) (Student, error) {
	row, err := r.queries.GetStudent(ctx, db.GetStudentParams{ID: id, SchoolID: schoolID})
	if err != nil {
		return Student{}, err
	}
	return studentFromGetRow(row), nil
}

func (r *PostgresRepository) CreateStudent(ctx context.Context, schoolID int64, in StudentInput) (Student, error) {
	id, err := r.queries.CreateStudent(ctx, db.CreateStudentParams{
		SchoolID: schoolID, Nis: in.NIS, Nisn: in.NISN, Nama: in.Nama,
		JenisKelamin: in.JenisKelamin, NoHpOrtu: in.NoHPOrtu, IsActive: in.IsActive,
	})
	if err != nil {
		return Student{}, err
	}
	return r.GetStudent(ctx, schoolID, id)
}

func (r *PostgresRepository) UpdateStudent(ctx context.Context, schoolID, id int64, in StudentInput) (Student, error) {
	if _, err := r.queries.UpdateStudent(ctx, db.UpdateStudentParams{
		Nis: in.NIS, Nisn: in.NISN, Nama: in.Nama, JenisKelamin: in.JenisKelamin,
		NoHpOrtu: in.NoHPOrtu, IsActive: in.IsActive, ID: id, SchoolID: schoolID,
	}); err != nil {
		return Student{}, err
	}
	return r.GetStudent(ctx, schoolID, id)
}

func (r *PostgresRepository) SetStudentActive(ctx context.Context, schoolID, id int64, isActive bool) error {
	return r.queries.SetStudentActive(ctx, db.SetStudentActiveParams{ID: id, SchoolID: schoolID, IsActive: isActive})
}

func (r *PostgresRepository) DeleteStudent(ctx context.Context, schoolID, id int64) (int64, error) {
	return r.queries.DeleteStudent(ctx, db.DeleteStudentParams{ID: id, SchoolID: schoolID})
}

func (r *PostgresRepository) ClassInSchool(ctx context.Context, schoolID, classID int64) (bool, error) {
	return r.queries.ClassInSchoolByID(ctx, db.ClassInSchoolByIDParams{ClassID: classID, SchoolID: schoolID})
}

// ---------- mapel ----------

func (r *PostgresRepository) ListSubjects(ctx context.Context, schoolID int64, q *string, isActive *bool) ([]Subject, error) {
	rows, err := r.queries.ListSubjects(ctx, db.ListSubjectsParams{
		SchoolID: schoolID, Q: trimPtr(q), IsActive: isActive,
	})
	if err != nil {
		return nil, err
	}
	items := make([]Subject, 0, len(rows))
	for _, row := range rows {
		items = append(items, Subject{
			ID: row.ID, Kode: row.Kode, Nama: row.Nama, IsActive: row.IsActive,
			CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
		})
	}
	return items, nil
}

func (r *PostgresRepository) GetSubject(ctx context.Context, schoolID, id int64) (Subject, error) {
	row, err := r.queries.GetSubject(ctx, db.GetSubjectParams{ID: id, SchoolID: schoolID})
	if err != nil {
		return Subject{}, err
	}
	return Subject{
		ID: row.ID, Kode: row.Kode, Nama: row.Nama, IsActive: row.IsActive,
		CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
	}, nil
}

func (r *PostgresRepository) CreateSubject(ctx context.Context, schoolID int64, in SubjectInput) (Subject, error) {
	id, err := r.queries.CreateSubject(ctx, db.CreateSubjectParams{
		SchoolID: schoolID, Kode: in.Kode, Nama: in.Nama, IsActive: in.IsActive,
	})
	if err != nil {
		return Subject{}, err
	}
	return r.GetSubject(ctx, schoolID, id)
}

func (r *PostgresRepository) UpdateSubject(ctx context.Context, schoolID, id int64, in SubjectInput) (Subject, error) {
	if _, err := r.queries.UpdateSubject(ctx, db.UpdateSubjectParams{
		Kode: in.Kode, Nama: in.Nama, IsActive: in.IsActive, ID: id, SchoolID: schoolID,
	}); err != nil {
		return Subject{}, err
	}
	return r.GetSubject(ctx, schoolID, id)
}

func (r *PostgresRepository) SetSubjectActive(ctx context.Context, schoolID, id int64, isActive bool) error {
	return r.queries.SetSubjectActive(ctx, db.SetSubjectActiveParams{ID: id, SchoolID: schoolID, IsActive: isActive})
}

func (r *PostgresRepository) CountClassSubjectsBySubject(ctx context.Context, subjectID int64) (int64, error) {
	return r.queries.CountClassSubjectsBySubject(ctx, subjectID)
}

func (r *PostgresRepository) DeleteSubject(ctx context.Context, schoolID, id int64) (int64, error) {
	return r.queries.DeleteSubject(ctx, db.DeleteSubjectParams{ID: id, SchoolID: schoolID})
}

// ---------- penugasan guru ----------

func classSubjectFromRow(row db.ListClassSubjectsRow) ClassSubject {
	return ClassSubject{
		ID: row.ID, ClassID: row.ClassID, NamaKelas: row.NamaKelas,
		SubjectID: row.SubjectID, KodeMapel: row.KodeMapel, NamaMapel: row.NamaMapel,
		TeacherID: row.TeacherID, NamaGuru: row.NamaGuru, CreatedAt: row.CreatedAt,
	}
}

func (r *PostgresRepository) ListClassSubjects(ctx context.Context, schoolID int64, classID, teacherID *int64) ([]ClassSubject, error) {
	rows, err := r.queries.ListClassSubjects(ctx, db.ListClassSubjectsParams{
		SchoolID: schoolID, ClassID: classID, TeacherID: teacherID,
	})
	if err != nil {
		return nil, err
	}
	items := make([]ClassSubject, 0, len(rows))
	for _, row := range rows {
		items = append(items, classSubjectFromRow(row))
	}
	return items, nil
}

func (r *PostgresRepository) CreateClassSubject(ctx context.Context, in ClassSubjectInput) (ClassSubject, error) {
	id, err := r.queries.CreateClassSubject(ctx, db.CreateClassSubjectParams{
		ClassID: in.ClassID, SubjectID: in.SubjectID, TeacherID: in.TeacherID,
	})
	if err != nil {
		return ClassSubject{}, err
	}
	row, err := r.queries.GetClassSubjectByID(ctx, id)
	if err != nil {
		return ClassSubject{}, err
	}
	return ClassSubject{
		ID: row.ID, ClassID: row.ClassID, NamaKelas: row.NamaKelas,
		SubjectID: row.SubjectID, KodeMapel: row.KodeMapel, NamaMapel: row.NamaMapel,
		TeacherID: row.TeacherID, NamaGuru: row.NamaGuru, CreatedAt: row.CreatedAt,
	}, nil
}

func (r *PostgresRepository) DeleteClassSubject(ctx context.Context, schoolID, id int64) (int64, error) {
	return r.queries.DeleteClassSubject(ctx, db.DeleteClassSubjectParams{ID: id, SchoolID: schoolID})
}

// ---------- hari libur ----------

func holidayFromRow(row db.ListHolidaysRow) Holiday {
	return Holiday{
		ID: row.ID, AcademicYearID: row.AcademicYearID, Tanggal: dateString(row.Tanggal),
		Keterangan: row.Keterangan, Jenis: row.Jenis, CreatedAt: row.CreatedAt,
	}
}

func (r *PostgresRepository) ListHolidays(ctx context.Context, schoolID int64, academicYearID *int64, bulan, tahun *int32) ([]Holiday, error) {
	rows, err := r.queries.ListHolidays(ctx, db.ListHolidaysParams{
		SchoolID: schoolID, AcademicYearID: academicYearID, Bulan: bulan, Tahun: tahun,
	})
	if err != nil {
		return nil, err
	}
	items := make([]Holiday, 0, len(rows))
	for _, row := range rows {
		items = append(items, holidayFromRow(row))
	}
	return items, nil
}

func (r *PostgresRepository) GetHoliday(ctx context.Context, schoolID, id int64) (Holiday, error) {
	row, err := r.queries.GetHoliday(ctx, db.GetHolidayParams{ID: id, SchoolID: schoolID})
	if err != nil {
		return Holiday{}, err
	}
	return Holiday{
		ID: row.ID, AcademicYearID: row.AcademicYearID, Tanggal: dateString(row.Tanggal),
		Keterangan: row.Keterangan, Jenis: row.Jenis, CreatedAt: row.CreatedAt,
	}, nil
}

func (r *PostgresRepository) CreateHoliday(ctx context.Context, in HolidayInput, tanggal time.Time) (Holiday, error) {
	id, err := r.queries.CreateHoliday(ctx, db.CreateHolidayParams{
		AcademicYearID: in.AcademicYearID, Tanggal: tanggal,
		Keterangan: in.Keterangan, Jenis: in.Jenis,
	})
	if err != nil {
		return Holiday{}, err
	}
	return r.getHolidayByID(ctx, id)
}

func (r *PostgresRepository) UpdateHoliday(ctx context.Context, id int64, in HolidayInput, tanggal time.Time) (Holiday, error) {
	if _, err := r.queries.UpdateHoliday(ctx, db.UpdateHolidayParams{
		AcademicYearID: in.AcademicYearID, Tanggal: tanggal,
		Keterangan: in.Keterangan, Jenis: in.Jenis, ID: id,
	}); err != nil {
		return Holiday{}, err
	}
	return r.getHolidayByID(ctx, id)
}

func (r *PostgresRepository) getHolidayByID(ctx context.Context, id int64) (Holiday, error) {
	row, err := r.queries.GetHolidayByIDOnly(ctx, id)
	if err != nil {
		return Holiday{}, err
	}
	return Holiday{
		ID: row.ID, AcademicYearID: row.AcademicYearID, Tanggal: dateString(row.Tanggal),
		Keterangan: row.Keterangan, Jenis: row.Jenis, CreatedAt: row.CreatedAt,
	}, nil
}

func (r *PostgresRepository) DeleteHoliday(ctx context.Context, schoolID, id int64) (int64, error) {
	return r.queries.DeleteHoliday(ctx, db.DeleteHolidayParams{ID: id, SchoolID: schoolID})
}

// ---------- enrollment ----------

func enrollmentFromRow(row db.ListEnrollmentsRow) Enrollment {
	return Enrollment{
		ID: row.ID, ClassID: row.ClassID, StudentID: row.StudentID,
		NamaSiswa: row.NamaSiswa, NamaKelas: row.NamaKelas, Status: row.Status,
		TglMasuk: dateString(row.TglMasuk), CreatedAt: row.CreatedAt,
	}
}

func (r *PostgresRepository) ListEnrollments(ctx context.Context, schoolID int64, classID, studentID *int64, status *string) ([]Enrollment, error) {
	rows, err := r.queries.ListEnrollments(ctx, db.ListEnrollmentsParams{
		SchoolID: schoolID, ClassID: classID, StudentID: studentID, Status: status,
	})
	if err != nil {
		return nil, err
	}
	items := make([]Enrollment, 0, len(rows))
	for _, row := range rows {
		items = append(items, enrollmentFromRow(row))
	}
	return items, nil
}

func (r *PostgresRepository) CreateEnrollment(ctx context.Context, in EnrollmentInput, tglMasuk time.Time) (Enrollment, error) {
	id, err := r.queries.CreateEnrollment(ctx, db.CreateEnrollmentParams{
		ClassID: in.ClassID, StudentID: in.StudentID, TglMasuk: tglMasuk,
	})
	if err != nil {
		return Enrollment{}, err
	}
	row, err := r.queries.GetEnrollmentByID(ctx, id)
	if err != nil {
		return Enrollment{}, err
	}
	return Enrollment{
		ID: row.ID, ClassID: row.ClassID, StudentID: row.StudentID,
		NamaSiswa: row.NamaSiswa, NamaKelas: row.NamaKelas, Status: row.Status,
		TglMasuk: dateString(row.TglMasuk), CreatedAt: row.CreatedAt,
	}, nil
}

func (r *PostgresRepository) UpdateEnrollmentStatus(ctx context.Context, schoolID, id int64, status string) (int64, error) {
	return r.queries.UpdateEnrollmentStatus(ctx, db.UpdateEnrollmentStatusParams{
		Status: status, ID: id, SchoolID: schoolID,
	})
}

func (r *PostgresRepository) CloseActiveEnrollments(ctx context.Context, studentID int64, status string) error {
	return r.queries.CloseActiveEnrollments(ctx, db.CloseActiveEnrollmentsParams{
		StudentID: studentID, Status: status,
	})
}
