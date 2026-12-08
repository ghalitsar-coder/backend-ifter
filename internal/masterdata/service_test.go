package masterdata

import (
	"context"
	"errors"
	"testing"
	"time"
)

// fakeRepo is a narrow in-memory stand-in: only the methods a given test needs
// are wired, the rest return zero values.
type fakeRepo struct {
	years     map[int64]AcademicYear
	classes   map[int64]Class
	staff     map[int64]Staff
	students  map[int64]Student
	subjects  map[int64]Subject
	nextID    int64
	lastInput AcademicYearInput
	txUsed    bool
	username  bool
	assigned  int64
}

func newFakeRepo() *fakeRepo {
	return &fakeRepo{
		years:    map[int64]AcademicYear{},
		classes:  map[int64]Class{},
		staff:    map[int64]Staff{},
		students: map[int64]Student{},
		subjects: map[int64]Subject{},
	}
}

func (f *fakeRepo) id() int64 { f.nextID++; return f.nextID }

func (f *fakeRepo) WithTx(ctx context.Context, fn func(Repository) error) error {
	f.txUsed = true
	return fn(f)
}

func (f *fakeRepo) ListAcademicYears(context.Context, int64) ([]AcademicYear, error) {
	items := make([]AcademicYear, 0, len(f.years))
	for _, y := range f.years {
		items = append(items, y)
	}
	return items, nil
}

func (f *fakeRepo) GetAcademicYear(_ context.Context, schoolID, id int64) (AcademicYear, error) {
	y, ok := f.years[id]
	if !ok || schoolID <= 0 {
		return AcademicYear{}, ErrNotFound
	}
	return y, nil
}

func (f *fakeRepo) CreateAcademicYear(_ context.Context, schoolID int64, in AcademicYearInput, start, end time.Time) (AcademicYear, error) {
	f.lastInput = in
	id := f.id()
	y := AcademicYear{
		ID: id, Nama: in.Nama, Semester: in.Semester,
		TglMulai: start.Format("2006-01-02"), TglSelesai: end.Format("2006-01-02"),
		IsActive: in.IsActive,
	}
	f.years[id] = y
	return y, nil
}

func (f *fakeRepo) UpdateAcademicYear(_ context.Context, schoolID, id int64, in AcademicYearInput, start, end time.Time) (AcademicYear, error) {
	y, ok := f.years[id]
	if !ok {
		return AcademicYear{}, ErrNotFound
	}
	y.Nama, y.Semester, y.IsActive = in.Nama, in.Semester, in.IsActive
	y.TglMulai, y.TglSelesai = start.Format("2006-01-02"), end.Format("2006-01-02")
	f.years[id] = y
	return y, nil
}

func (f *fakeRepo) DeactivateAcademicYears(_ context.Context, schoolID, keepID int64) error {
	for id, y := range f.years {
		if id == keepID {
			continue
		}
		y.IsActive = false
		f.years[id] = y
	}
	return nil
}

func (f *fakeRepo) CountClassesByAcademicYear(context.Context, int64) (int64, error) { return 0, nil }
func (f *fakeRepo) DeleteAcademicYear(_ context.Context, schoolID, id int64) (int64, error) {
	delete(f.years, id)
	return 1, nil
}

func (f *fakeRepo) ListClasses(context.Context, int64, *int64, *int16, *bool) ([]Class, error) {
	items := make([]Class, 0, len(f.classes))
	for _, c := range f.classes {
		items = append(items, c)
	}
	return items, nil
}

func (f *fakeRepo) GetClass(_ context.Context, schoolID, id int64) (Class, error) {
	c, ok := f.classes[id]
	if !ok {
		return Class{}, ErrNotFound
	}
	return c, nil
}

func (f *fakeRepo) CreateClass(_ context.Context, in ClassInput) (Class, error) {
	id := f.id()
	c := Class{ID: id, AcademicYearID: in.AcademicYearID, NamaKelas: in.NamaKelas, Tingkat: in.Tingkat, IsActive: in.IsActive, WaliKelasID: in.WaliKelasID}
	f.classes[id] = c
	return c, nil
}

func (f *fakeRepo) UpdateClass(_ context.Context, id int64, in ClassInput) (Class, error) {
	c := Class{ID: id, AcademicYearID: in.AcademicYearID, NamaKelas: in.NamaKelas, Tingkat: in.Tingkat, IsActive: in.IsActive}
	f.classes[id] = c
	return c, nil
}

func (f *fakeRepo) SetClassActive(context.Context, int64, bool) error { return nil }
func (f *fakeRepo) CountAttendanceSessionsByClass(context.Context, int64) (int64, error) {
	return 0, nil
}

func (f *fakeRepo) ListStaff(context.Context, int64, *string, *string, *bool) ([]Staff, error) {
	items := make([]Staff, 0, len(f.staff))
	for _, s := range f.staff {
		items = append(items, s)
	}
	return items, nil
}

func (f *fakeRepo) GetStaff(_ context.Context, schoolID, id int64) (Staff, error) {
	s, ok := f.staff[id]
	if !ok {
		return Staff{}, ErrNotFound
	}
	return s, nil
}

func (f *fakeRepo) CreateStaff(_ context.Context, schoolID int64, in StaffInput) (Staff, error) {
	id := f.id()
	s := Staff{ID: id, NIP: in.NIP, Nama: in.Nama, Jabatan: in.Jabatan, NoHP: in.NoHP, IsActive: in.IsActive}
	f.staff[id] = s
	return s, nil
}

func (f *fakeRepo) UpdateStaff(_ context.Context, schoolID, id int64, in StaffInput) (Staff, error) {
	if _, ok := f.staff[id]; !ok {
		return Staff{}, ErrNotFound
	}
	s := Staff{ID: id, NIP: in.NIP, Nama: in.Nama, Jabatan: in.Jabatan, NoHP: in.NoHP, IsActive: in.IsActive}
	f.staff[id] = s
	return s, nil
}

func (f *fakeRepo) SetStaffActive(context.Context, int64, int64, bool) error { return nil }
func (f *fakeRepo) DeleteStaff(context.Context, int64, int64) (int64, error) { return 1, nil }
func (f *fakeRepo) StaffInSchool(_ context.Context, schoolID, staffID int64) (bool, error) {
	_, ok := f.staff[staffID]
	return ok, nil
}

func (f *fakeRepo) CountStaffAssignments(context.Context, int64) (int64, error) {
	return f.assigned, nil
}
func (f *fakeRepo) UsernameExists(context.Context, string) (bool, error) { return f.username, nil }

func (f *fakeRepo) CreateStaffUser(_ context.Context, schoolID, staffID int64, username, passwordHash, roleKode string) (StaffAccount, error) {
	return StaffAccount{ID: staffID, UserID: f.id(), Username: username}, nil
}

func (f *fakeRepo) ListStudents(_ context.Context, schoolID int64, filter StudentFilter) (StudentPage, error) {
	items := make([]Student, 0, len(f.students))
	for _, s := range f.students {
		items = append(items, s)
	}
	return StudentPage{Items: items, Page: filter.Page, Limit: filter.Limit, Total: int64(len(items))}, nil
}

func (f *fakeRepo) GetStudent(_ context.Context, schoolID, id int64) (Student, error) {
	s, ok := f.students[id]
	if !ok {
		return Student{}, ErrNotFound
	}
	return s, nil
}

func (f *fakeRepo) CreateStudent(_ context.Context, schoolID int64, in StudentInput) (Student, error) {
	id := f.id()
	s := Student{ID: id, NIS: in.NIS, NISN: in.NISN, Nama: in.Nama, JenisKelamin: in.JenisKelamin, NoHPOrtu: in.NoHPOrtu, IsActive: in.IsActive}
	f.students[id] = s
	return s, nil
}

func (f *fakeRepo) UpdateStudent(_ context.Context, schoolID, id int64, in StudentInput) (Student, error) {
	s, ok := f.students[id]
	if !ok {
		return Student{}, ErrNotFound
	}
	s.Nama, s.JenisKelamin, s.IsActive = in.Nama, in.JenisKelamin, in.IsActive
	f.students[id] = s
	return s, nil
}

func (f *fakeRepo) SetStudentActive(context.Context, int64, int64, bool) error { return nil }
func (f *fakeRepo) DeleteStudent(context.Context, int64, int64) (int64, error) { return 1, nil }
func (f *fakeRepo) ClassInSchool(_ context.Context, schoolID, classID int64) (bool, error) {
	_, ok := f.classes[classID]
	return ok, nil
}

func (f *fakeRepo) ListSubjects(context.Context, int64, *string, *bool) ([]Subject, error) {
	return []Subject{}, nil
}

func (f *fakeRepo) GetSubject(_ context.Context, schoolID, id int64) (Subject, error) {
	s, ok := f.subjects[id]
	if !ok {
		return Subject{}, ErrNotFound
	}
	return s, nil
}

func (f *fakeRepo) CreateSubject(_ context.Context, schoolID int64, in SubjectInput) (Subject, error) {
	id := f.id()
	s := Subject{ID: id, Kode: in.Kode, Nama: in.Nama, IsActive: in.IsActive}
	f.subjects[id] = s
	return s, nil
}

func (f *fakeRepo) UpdateSubject(_ context.Context, schoolID, id int64, in SubjectInput) (Subject, error) {
	s := Subject{ID: id, Kode: in.Kode, Nama: in.Nama, IsActive: in.IsActive}
	f.subjects[id] = s
	return s, nil
}

func (f *fakeRepo) SetSubjectActive(context.Context, int64, int64, bool) error { return nil }
func (f *fakeRepo) CountClassSubjectsBySubject(context.Context, int64) (int64, error) {
	return 0, nil
}
func (f *fakeRepo) DeleteSubject(context.Context, int64, int64) (int64, error) { return 1, nil }

func (f *fakeRepo) ListClassSubjects(context.Context, int64, *int64, *int64) ([]ClassSubject, error) {
	return []ClassSubject{}, nil
}

func (f *fakeRepo) CreateClassSubject(_ context.Context, in ClassSubjectInput) (ClassSubject, error) {
	return ClassSubject{ID: f.id(), ClassID: in.ClassID, SubjectID: in.SubjectID, TeacherID: in.TeacherID}, nil
}

func (f *fakeRepo) DeleteClassSubject(context.Context, int64, int64) (int64, error) { return 1, nil }

func (f *fakeRepo) ListHolidays(context.Context, int64, *int64, *int32, *int32) ([]Holiday, error) {
	return []Holiday{}, nil
}

func (f *fakeRepo) GetHoliday(context.Context, int64, int64) (Holiday, error) { return Holiday{}, nil }

func (f *fakeRepo) CreateHoliday(_ context.Context, in HolidayInput, tanggal time.Time) (Holiday, error) {
	return Holiday{ID: f.id(), AcademicYearID: in.AcademicYearID, Tanggal: tanggal.Format("2006-01-02"), Keterangan: in.Keterangan, Jenis: in.Jenis}, nil
}

func (f *fakeRepo) UpdateHoliday(_ context.Context, id int64, in HolidayInput, tanggal time.Time) (Holiday, error) {
	return Holiday{ID: id, AcademicYearID: in.AcademicYearID, Tanggal: tanggal.Format("2006-01-02")}, nil
}

func (f *fakeRepo) DeleteHoliday(context.Context, int64, int64) (int64, error) { return 1, nil }

func (f *fakeRepo) ListEnrollments(context.Context, int64, *int64, *int64, *string) ([]Enrollment, error) {
	return []Enrollment{}, nil
}

func (f *fakeRepo) CreateEnrollment(_ context.Context, in EnrollmentInput, tglMasuk time.Time) (Enrollment, error) {
	return Enrollment{ID: f.id(), ClassID: in.ClassID, StudentID: in.StudentID, Status: "aktif", TglMasuk: tglMasuk.Format("2006-01-02")}, nil
}

func (f *fakeRepo) UpdateEnrollmentStatus(context.Context, int64, int64, string) (int64, error) {
	return 1, nil
}

func (f *fakeRepo) CloseActiveEnrollments(context.Context, int64, string) error { return nil }

func testService(repo Repository) *Service {
	return NewService(repo, func(string) (string, error) { return "hashed", nil })
}

// ---------- tests ----------

func TestAcademicYearRejectsInvalidPeriod(t *testing.T) {
	svc := testService(newFakeRepo())
	base := AcademicYearInput{Nama: "2026/2027", Semester: "ganjil", TglMulai: "2026-07-01", TglSelesai: "2026-12-31"}

	cases := []struct {
		name   string
		mutate func(*AcademicYearInput)
		field  string
	}{
		{"empty name", func(in *AcademicYearInput) { in.Nama = "  " }, "nama"},
		{"bad semester", func(in *AcademicYearInput) { in.Semester = "triwulan" }, "semester"},
		{"bad date", func(in *AcademicYearInput) { in.TglMulai = "01-07-2026" }, "tgl_mulai"},
		{"end before start", func(in *AcademicYearInput) { in.TglSelesai = "2026-06-01" }, "tgl_selesai"},
		{"end equals start", func(in *AcademicYearInput) { in.TglSelesai = in.TglMulai }, "tgl_selesai"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			in := base
			tc.mutate(&in)
			_, err := svc.CreateAcademicYear(context.Background(), 1, in)
			var fieldErr FieldError
			if !errors.As(err, &fieldErr) || fieldErr.Field != tc.field {
				t.Fatalf("error = %v, want FieldError on %q", err, tc.field)
			}
		})
	}
}

func TestActivatingAcademicYearDeactivatesPrevious(t *testing.T) {
	repo := newFakeRepo()
	svc := testService(repo)
	first, err := svc.CreateAcademicYear(context.Background(), 1, AcademicYearInput{
		Nama: "2025/2026", Semester: "genap", TglMulai: "2026-01-01", TglSelesai: "2026-06-30", IsActive: true,
	})
	if err != nil {
		t.Fatalf("create first: %v", err)
	}
	second, err := svc.CreateAcademicYear(context.Background(), 1, AcademicYearInput{
		Nama: "2026/2027", Semester: "ganjil", TglMulai: "2026-07-01", TglSelesai: "2026-12-31", IsActive: true,
	})
	if err != nil {
		t.Fatalf("create second: %v", err)
	}
	if !repo.txUsed {
		t.Error("create with is_active=true must run inside a transaction")
	}
	if repo.years[first.ID].IsActive {
		t.Error("previous academic year still active after activating a new one")
	}
	if !repo.years[second.ID].IsActive {
		t.Error("new academic year not active")
	}
}

func TestCreateClassValidatesWaliKelas(t *testing.T) {
	repo := newFakeRepo()
	svc := testService(repo)
	repo.years[1] = AcademicYear{ID: 1, Nama: "2026/2027"}

	missing := int64(99)
	_, err := svc.CreateClass(context.Background(), 1, ClassInput{
		AcademicYearID: 1, NamaKelas: "1A", Tingkat: 1, IsActive: true, WaliKelasID: &missing,
	})
	var fieldErr FieldError
	if !errors.As(err, &fieldErr) || fieldErr.Field != "wali_kelas_id" {
		t.Fatalf("error = %v, want FieldError on wali_kelas_id", err)
	}

	repo.staff[5] = Staff{ID: 5, Nama: "Ibu Sari", IsActive: true}
	valid := int64(5)
	class, err := svc.CreateClass(context.Background(), 1, ClassInput{
		AcademicYearID: 1, NamaKelas: "1A", Tingkat: 1, IsActive: true, WaliKelasID: &valid,
	})
	if err != nil {
		t.Fatalf("create class: %v", err)
	}
	if class.WaliKelasID == nil || *class.WaliKelasID != 5 {
		t.Fatalf("wali kelas = %v, want 5", class.WaliKelasID)
	}
}

func TestCreateClassRejectsTingkatOutsidePrimarySchool(t *testing.T) {
	repo := newFakeRepo()
	svc := testService(repo)
	repo.years[1] = AcademicYear{ID: 1}
	for _, tingkat := range []int16{0, 7} {
		_, err := svc.CreateClass(context.Background(), 1, ClassInput{
			AcademicYearID: 1, NamaKelas: "X", Tingkat: tingkat, IsActive: true,
		})
		var fieldErr FieldError
		if !errors.As(err, &fieldErr) || fieldErr.Field != "tingkat" {
			t.Fatalf("tingkat %d: error = %v, want FieldError on tingkat", tingkat, err)
		}
	}
}

func TestDeleteStaffBlockedWhileAssigned(t *testing.T) {
	repo := newFakeRepo()
	svc := testService(repo)
	repo.staff[3] = Staff{ID: 3, Nama: "Bapak Andi", IsActive: true}
	repo.assigned = 2

	err := svc.DeleteStaff(context.Background(), 1, 3)
	var conflict ConflictError
	if !errors.As(err, &conflict) {
		t.Fatalf("error = %v, want ConflictError", err)
	}
	if !errors.Is(err, ErrConflict) {
		t.Error("ConflictError should match ErrConflict for the HTTP layer")
	}
}

func TestCreateStudentNormalizesAndRequiresGender(t *testing.T) {
	repo := newFakeRepo()
	svc := testService(repo)

	_, err := svc.CreateStudent(context.Background(), 1, StudentInput{Nama: "Budi", JenisKelamin: "X", IsActive: true})
	var fieldErr FieldError
	if !errors.As(err, &fieldErr) || fieldErr.Field != "jenis_kelamin" {
		t.Fatalf("error = %v, want FieldError on jenis_kelamin", err)
	}

	created, err := svc.CreateStudent(context.Background(), 1, StudentInput{Nama: "Budi", JenisKelamin: "l", IsActive: true})
	if err != nil {
		t.Fatalf("create student: %v", err)
	}
	if created.JenisKelamin != "L" {
		t.Fatalf("jenis_kelamin = %q, want L", created.JenisKelamin)
	}
}

func TestCreateStudentWithClassEnrollsInTransaction(t *testing.T) {
	repo := newFakeRepo()
	svc := testService(repo)
	repo.classes[7] = Class{ID: 7, NamaKelas: "1A"}
	classID := int64(7)

	if _, err := svc.CreateStudent(context.Background(), 1, StudentInput{
		Nama: "Aisyah", JenisKelamin: "P", IsActive: true, ClassID: &classID,
	}); err != nil {
		t.Fatalf("create student: %v", err)
	}
	if !repo.txUsed {
		t.Error("creating a student with class_id must enroll inside a transaction")
	}
}

func TestCreateStudentRejectsUnknownClass(t *testing.T) {
	repo := newFakeRepo()
	svc := testService(repo)
	classID := int64(404)
	_, err := svc.CreateStudent(context.Background(), 1, StudentInput{
		Nama: "Aisyah", JenisKelamin: "P", IsActive: true, ClassID: &classID,
	})
	var fieldErr FieldError
	if !errors.As(err, &fieldErr) || fieldErr.Field != "class_id" {
		t.Fatalf("error = %v, want FieldError on class_id", err)
	}
}

func TestListStudentsClampsPagination(t *testing.T) {
	repo := newFakeRepo()
	svc := testService(repo)

	page, err := svc.ListStudents(context.Background(), 1, StudentFilter{Page: 0, Limit: 0})
	if err != nil {
		t.Fatalf("list students: %v", err)
	}
	if page.Page != 1 || page.Limit != DefaultStudentPageSize {
		t.Fatalf("page/limit = %d/%d, want 1/%d", page.Page, page.Limit, DefaultStudentPageSize)
	}

	page, err = svc.ListStudents(context.Background(), 1, StudentFilter{Page: 1, Limit: 10_000})
	if err != nil {
		t.Fatalf("list students: %v", err)
	}
	if page.Limit != MaxStudentPageSize {
		t.Fatalf("limit = %d, want %d", page.Limit, MaxStudentPageSize)
	}
}

func TestCreateStaffAccountValidatesPasswordAndUniqueness(t *testing.T) {
	repo := newFakeRepo()
	svc := testService(repo)
	repo.staff[2] = Staff{ID: 2, Nama: "Bapak Andi", IsActive: true}

	_, err := svc.CreateStaffAccount(context.Background(), 1, 2, StaffAccountInput{Username: "andi", Password: "pendek"})
	var fieldErr FieldError
	if !errors.As(err, &fieldErr) || fieldErr.Field != "password" {
		t.Fatalf("error = %v, want FieldError on password", err)
	}

	repo.username = true
	_, err = svc.CreateStaffAccount(context.Background(), 1, 2, StaffAccountInput{Username: "andi", Password: "rahasia123"})
	var conflict ConflictError
	if !errors.As(err, &conflict) || conflict.Field != "username" {
		t.Fatalf("error = %v, want ConflictError on username", err)
	}

	repo.username = false
	account, err := svc.CreateStaffAccount(context.Background(), 1, 2, StaffAccountInput{Username: "andi", Password: "rahasia123"})
	if err != nil {
		t.Fatalf("create account: %v", err)
	}
	if account.Username != "andi" || account.UserID <= 0 {
		t.Fatalf("account = %+v, want username and user id", account)
	}
}

func TestCreateStaffAccountRejectsExistingAccount(t *testing.T) {
	repo := newFakeRepo()
	svc := testService(repo)
	userID := int64(9)
	repo.staff[2] = Staff{ID: 2, Nama: "Bapak Andi", UserID: &userID, IsActive: true}

	_, err := svc.CreateStaffAccount(context.Background(), 1, 2, StaffAccountInput{Username: "andi", Password: "rahasia123"})
	var conflict ConflictError
	if !errors.As(err, &conflict) || conflict.Field != "user_id" {
		t.Fatalf("error = %v, want ConflictError on user_id", err)
	}
}

func TestSubjectKodeIsUpperCasedAndValidated(t *testing.T) {
	repo := newFakeRepo()
	svc := testService(repo)

	if _, err := svc.CreateSubject(context.Background(), 1, SubjectInput{Kode: "m", Nama: "Matematika", IsActive: true}); err == nil {
		t.Fatal("expected validation error for a one-character kode")
	}
	created, err := svc.CreateSubject(context.Background(), 1, SubjectInput{Kode: " mtk ", Nama: "Matematika", IsActive: true})
	if err != nil {
		t.Fatalf("create subject: %v", err)
	}
	if created.Kode != "MTK" {
		t.Fatalf("kode = %q, want MTK", created.Kode)
	}
}

func TestHolidayRejectsInvalidJenis(t *testing.T) {
	repo := newFakeRepo()
	svc := testService(repo)
	repo.years[1] = AcademicYear{ID: 1}

	_, err := svc.CreateHoliday(context.Background(), 1, HolidayInput{
		AcademicYearID: 1, Tanggal: "2026-08-17", Keterangan: "HUT RI", Jenis: "libur",
	})
	var fieldErr FieldError
	if !errors.As(err, &fieldErr) || fieldErr.Field != "jenis" {
		t.Fatalf("error = %v, want FieldError on jenis", err)
	}
}

func TestImportStudentsDryRunWritesNothing(t *testing.T) {
	repo := newFakeRepo()
	svc := testService(repo)
	repo.classes[1] = Class{ID: 1, NamaKelas: "1A"}

	nis := "0001"
	result, err := svc.ImportStudents(context.Background(), 1, ImportInput{
		DryRun: true,
		Students: []ImportRow{
			{NIS: &nis, Nama: "Aisyah", JenisKelamin: "P", NamaKelas: "1a"},
			{Nama: "Budi", JenisKelamin: "X"},
			{Nama: "Citra", JenisKelamin: "P", NamaKelas: "9Z"},
		},
	})
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	if result.Total != 3 || result.Valid != 1 || result.Inserted != 0 || result.Skipped != 2 {
		t.Fatalf("result = %+v, want total=3 valid=1 inserted=0 skipped=2", result)
	}
	if len(result.Errors) != 2 {
		t.Fatalf("errors = %d, want 2", len(result.Errors))
	}
	if len(repo.students) != 0 {
		t.Fatalf("dry run wrote %d students", len(repo.students))
	}
}

func TestImportStudentsWritesWhenNotDryRun(t *testing.T) {
	repo := newFakeRepo()
	svc := testService(repo)
	repo.classes[1] = Class{ID: 1, NamaKelas: "1A"}

	result, err := svc.ImportStudents(context.Background(), 1, ImportInput{
		Students: []ImportRow{{Nama: "Aisyah", JenisKelamin: "P", NamaKelas: "1A"}},
	})
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	if result.Inserted != 1 || len(repo.students) != 1 {
		t.Fatalf("result = %+v, stored = %d, want 1 inserted", result, len(repo.students))
	}
}

func TestServiceRequiresSchoolScope(t *testing.T) {
	svc := testService(newFakeRepo())
	if _, err := svc.ListAcademicYears(context.Background(), 0); !errors.Is(err, ErrForbidden) {
		t.Fatalf("error = %v, want ErrForbidden", err)
	}
	if _, err := svc.ListStudents(context.Background(), -1, StudentFilter{}); !errors.Is(err, ErrForbidden) {
		t.Fatalf("error = %v, want ErrForbidden", err)
	}
}
