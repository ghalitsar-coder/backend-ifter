package masterdata

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func openAcademicTestDatabase(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func seedAcademicSchool(t *testing.T, pool *pgxpool.Pool) int64 {
	t.Helper()
	ctx := context.Background()
	npsn := fmt.Sprintf("%08d", 10000000+rand.IntN(90000000))
	var schoolID int64
	if err := pool.QueryRow(ctx, `INSERT INTO schools (npsn, nama, jenjang) VALUES ($1, 'Academic fixture', 'SMA') RETURNING id`, npsn).Scan(&schoolID); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		for _, query := range []string{
			`DELETE FROM class_enrollments WHERE student_id IN (SELECT id FROM students WHERE school_id = $1)`,
			`DELETE FROM class_enrollments WHERE class_id IN (SELECT c.id FROM classes c JOIN academic_years ay ON ay.id = c.academic_year_id WHERE ay.school_id = $1)`,
			`DELETE FROM students WHERE school_id = $1`,
			`DELETE FROM class_subjects WHERE class_id IN (SELECT c.id FROM classes c JOIN academic_years ay ON ay.id = c.academic_year_id WHERE ay.school_id = $1)`,
			`DELETE FROM classes WHERE academic_year_id IN (SELECT id FROM academic_years WHERE school_id = $1)`,
			`DELETE FROM academic_years WHERE school_id = $1`,
			`DELETE FROM staff_attendance_recaps WHERE staff_id IN (SELECT st.id FROM staff st JOIN users u ON u.id = st.user_id WHERE u.school_id = $1)`,
			`DELETE FROM staff WHERE user_id IN (SELECT id FROM users WHERE school_id = $1)`,
			`DELETE FROM users WHERE school_id = $1`,
			`DELETE FROM schools WHERE id = $1`,
		} {
			if _, err := pool.Exec(ctx, query, schoolID); err != nil {
				t.Error(err)
			}
		}
	})
	return schoolID
}

func TestPostgresAcademicMasterPersistsScopedSetup(t *testing.T) {
	pool := openAcademicTestDatabase(t)
	ctx := context.Background()
	var sharedSubjectID int64
	if err := pool.QueryRow(ctx, `INSERT INTO subjects (kode, nama) VALUES ($1, 'Shared fixture') RETURNING id`, fmt.Sprintf("SHARED-%d", rand.IntN(100000000))).Scan(&sharedSubjectID); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := pool.Exec(ctx, `DELETE FROM subjects WHERE id = $1`, sharedSubjectID); err != nil {
			t.Error(err)
		}
	})
	first := seedAcademicSchool(t, pool)
	second := seedAcademicSchool(t, pool)
	svc := NewAcademicService(NewAcademicRepository(pool))
	blank, err := svc.Overview(ctx, first)
	if err != nil || blank.School.ID != first || blank.School.Jenjang != "SMA" || blank.Classes == nil || blank.AcademicYears == nil || blank.Assignments == nil || blank.Holidays == nil {
		t.Fatalf("new school overview must return its own school and empty collections: %+v, %v", blank, err)
	}
	firstInput := AcademicYearInput{Nama: " 2030/2031 ", Semester: "ganjil", TglMulai: "2030-07-01", TglSelesai: "2030-12-31"}
	term, err := svc.CreateAcademicYear(ctx, first, firstInput)
	if err != nil || !term.IsActive || term.Nama != "2030/2031" {
		t.Fatalf("create first period: %+v, %v", term, err)
	}
	if _, err := svc.CreateAcademicYear(ctx, first, firstInput); !errors.Is(err, ErrConflict) {
		t.Fatalf("repeat period create: got %v, want conflict", err)
	}
	overlapping := AcademicYearInput{Nama: "Different term", Semester: "genap", TglMulai: "2030-12-31", TglSelesai: "2031-01-20"}
	if _, err := svc.CreateAcademicYear(ctx, first, overlapping); !errors.Is(err, ErrConflict) {
		t.Fatalf("overlapping period create: got %v, want conflict", err)
	}
	term2, err := svc.CreateAcademicYear(ctx, first, AcademicYearInput{Nama: "2030/2031", Semester: "genap", TglMulai: "2031-01-01", TglSelesai: "2031-06-30"})
	if err != nil || term2.IsActive {
		t.Fatalf("create second period: %+v, %v", term2, err)
	}
	otherTerm, err := svc.CreateAcademicYear(ctx, second, firstInput)
	if err != nil || !otherTerm.IsActive {
		t.Fatalf("same dates in another school: %+v, %v", otherTerm, err)
	}
	if _, err := svc.ActivateAcademicYear(ctx, first, otherTerm.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("activated other school period: %v", err)
	}
	for range 2 {
		if active, err := svc.ActivateAcademicYear(ctx, first, term2.ID); err != nil || active.ID != term2.ID || !active.IsActive {
			t.Fatalf("activate/replay: %+v, %v", active, err)
		}
	}
	if _, err := svc.CreateClass(ctx, first, ClassInput{AcademicYearID: otherTerm.ID, NamaKelas: "12A", Tingkat: 12}); !errors.Is(err, ErrInvalidRelation) {
		t.Fatalf("created class in foreign term: %v", err)
	}
	classInput := ClassInput{AcademicYearID: term2.ID, NamaKelas: "12A", Tingkat: 12}
	class, err := svc.CreateClass(ctx, first, classInput)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CreateClass(ctx, first, classInput); !errors.Is(err, ErrConflict) {
		t.Fatalf("repeat class create: %v", err)
	}
	teacher := seedAcademicTeacher(t, pool, first, "guru", true)
	inactiveTeacher := seedAcademicTeacher(t, pool, first, "guru", false)
	nonTeacher := seedAcademicTeacher(t, pool, first, "tu", true)
	foreignTeacher := seedAcademicTeacher(t, pool, second, "guru", true)
	assignedClass, err := svc.SetHomeroom(ctx, first, class.ID, &teacher, false)
	if err != nil || assignedClass.WaliKelasID == nil || *assignedClass.WaliKelasID != teacher {
		t.Fatalf("assign homeroom: %+v, %v", assignedClass, err)
	}
	for _, staffID := range []int64{inactiveTeacher, nonTeacher, foreignTeacher} {
		if _, err := svc.SetHomeroom(ctx, first, class.ID, &staffID, false); !errors.Is(err, ErrInvalidRelation) {
			t.Fatalf("accepted ineligible homeroom staff %d: %v", staffID, err)
		}
	}
	if _, err := svc.SetHomeroom(ctx, second, class.ID, nil, false); !errors.Is(err, ErrNotFound) {
		t.Fatalf("changed other school homeroom: %v", err)
	}
	subjectInput := SubjectInput{Kode: "BDX-1", Nama: "Coding"}
	subject, err := svc.CreateSubject(ctx, first, subjectInput)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CreateSubject(ctx, first, subjectInput); !errors.Is(err, ErrConflict) {
		t.Fatalf("repeat subject create: %v", err)
	}
	foreignSubject, err := svc.CreateSubject(ctx, second, subjectInput)
	if err != nil {
		t.Fatalf("same subject code in another school: %v", err)
	}
	if _, err := svc.AssignSubject(ctx, first, class.ID, foreignSubject.ID, teacher, false); !errors.Is(err, ErrInvalidRelation) {
		t.Fatalf("assigned foreign subject: %v", err)
	}
	if _, err := svc.AssignSubject(ctx, first, class.ID, subject.ID, foreignTeacher, false); !errors.Is(err, ErrInvalidRelation) {
		t.Fatalf("assigned foreign teacher: %v", err)
	}
	assignment, err := svc.AssignSubject(ctx, first, class.ID, subject.ID, teacher, false)
	if err != nil {
		t.Fatal(err)
	}
	if replay, err := svc.AssignSubject(ctx, first, class.ID, subject.ID, teacher, false); err != nil || replay != assignment {
		t.Fatalf("subject assignment replay changed row: %+v, %v", replay, err)
	}
	otherTeacher := seedAcademicTeacher(t, pool, first, "guru", true)
	if _, err := svc.SetHomeroom(ctx, first, class.ID, &otherTeacher, true); !errors.Is(err, ErrConflict) {
		t.Fatalf("stale homeroom import: %v", err)
	}
	if _, err := svc.AssignSubject(ctx, first, class.ID, subject.ID, otherTeacher, true); !errors.Is(err, ErrConflict) {
		t.Fatalf("stale assignment import: %v", err)
	}
	if replay, err := svc.AssignSubject(ctx, first, class.ID, subject.ID, teacher, true); err != nil || replay != assignment {
		t.Fatalf("repeat import: %v", err)
	}
	sharedAssignment, err := svc.AssignSubject(ctx, first, class.ID, sharedSubjectID, teacher, false)
	if err != nil || sharedAssignment.SubjectID != sharedSubjectID {
		t.Fatalf("shared subject unavailable: %+v, %v", sharedAssignment, err)
	}
	holidayInput := HolidayInput{AcademicYearID: term2.ID, Tanggal: "2031-01-01", Keterangan: "School closed", Jenis: "sekolah"}
	holiday, err := svc.CreateHoliday(ctx, first, holidayInput)
	if err != nil || holiday.Tanggal != "2031-01-01" {
		t.Fatalf("create holiday at start of term: %+v, %v", holiday, err)
	}
	if _, err := svc.CreateHoliday(ctx, first, holidayInput); !errors.Is(err, ErrConflict) {
		t.Fatalf("repeat holiday create: %v", err)
	}
	if _, err := svc.CreateHoliday(ctx, second, holidayInput); !errors.Is(err, ErrInvalidRelation) {
		t.Fatalf("added holiday to foreign term: %v", err)
	}
	holidayInput.Tanggal = "2030-12-31"
	if _, err := svc.CreateHoliday(ctx, first, holidayInput); !errors.Is(err, ErrInvalidRelation) {
		t.Fatalf("added holiday outside term: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO staff_attendance_recaps (staff_id, bulan, tahun, status_kunci) VALUES ($1, 2, 2031, 'dikunci')`, teacher); err != nil {
		t.Fatal(err)
	}
	holidayInput.Tanggal = "2031-02-09"
	if _, err := svc.CreateHoliday(ctx, first, holidayInput); !errors.Is(err, ErrPeriodLocked) {
		t.Fatalf("changed calendar of verified staff recap: %v", err)
	}
	reloaded, err := NewAcademicService(NewAcademicRepository(pool)).Overview(ctx, first)
	if err != nil || len(reloaded.AcademicYears) != 2 || !reloaded.AcademicYears[0].IsActive || reloaded.AcademicYears[1].IsActive || len(reloaded.Classes) != 1 || len(reloaded.Assignments) != 2 || len(reloaded.Holidays) != 1 {
		t.Fatalf("reload after create/replay/rejections: %+v, %v", reloaded, err)
	}
	if reloaded.Classes[0].WaliKelasID == nil || *reloaded.Classes[0].WaliKelasID != teacher {
		t.Fatalf("rejected mutation overwrote homeroom: %+v", reloaded.Classes[0])
	}
	for _, item := range reloaded.Subjects {
		if item.ID == foreignSubject.ID {
			t.Fatalf("overview exposed other school subject: %+v", item)
		}
	}
	for range 2 {
		if cleared, err := svc.SetHomeroom(ctx, first, class.ID, nil, false); err != nil || cleared.WaliKelasID != nil {
			t.Fatalf("clear homeroom/replay: %+v, %v", cleared, err)
		}
	}
	raceClass, err := svc.CreateClass(ctx, first, ClassInput{AcademicYearID: term2.ID, NamaKelas: "Race", Tingkat: 12})
	if err != nil {
		t.Fatal(err)
	}
	race := func(write func(int64) error) {
		t.Helper()
		start := make(chan struct{})
		results := make(chan error, 2)
		for _, id := range []int64{teacher, otherTeacher} {
			go func() { <-start; results <- write(id) }()
		}
		close(start)
		a, b := <-results, <-results
		if !(a == nil && errors.Is(b, ErrConflict) || b == nil && errors.Is(a, ErrConflict)) {
			t.Fatalf("concurrent import: %v, %v", a, b)
		}
	}
	race(func(id int64) error { _, err := svc.SetHomeroom(ctx, first, raceClass.ID, &id, true); return err })
	current, err := svc.Overview(ctx, first)
	if err != nil {
		t.Fatal(err)
	}
	var winner *int64
	for _, c := range current.Classes {
		if c.ID == raceClass.ID {
			winner = c.WaliKelasID
		}
	}
	if winner == nil {
		t.Fatal("missing homeroom after concurrent assignment")
	}
	for _, importMode := range []bool{false, true} {
		if _, err := svc.SetHomeroom(ctx, first, class.ID, winner, importMode); !errors.Is(err, ErrConflict) {
			t.Fatalf("same teacher in two classes, import=%v: %v", importMode, err)
		}
	}
	// Writing to a past period now requires it to be the active one; activate
	// the earlier term so the earlier-period homeroom path stays reachable.
	if _, err := svc.ActivateAcademicYear(ctx, first, term.ID); err != nil {
		t.Fatalf("activate earlier period: %v", err)
	}
	previous, err := svc.CreateClass(ctx, first, ClassInput{AcademicYearID: term.ID, NamaKelas: "12B", Tingkat: 12})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.SetHomeroom(ctx, first, previous.ID, winner, false); err != nil {
		t.Fatalf("same teacher in another period: %v", err)
	}
	if _, err := svc.ActivateAcademicYear(ctx, first, term2.ID); err != nil {
		t.Fatalf("restore active period: %v", err)
	}
	if _, err := svc.SetHomeroom(ctx, first, raceClass.ID, nil, false); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.SetHomeroom(ctx, first, class.ID, winner, false); err != nil {
		t.Fatalf("assign released teacher: %v", err)
	}
	race(func(id int64) error {
		_, err := svc.AssignSubject(ctx, first, raceClass.ID, subject.ID, id, true)
		return err
	})

}

func seedAcademicTeacher(t *testing.T, pool *pgxpool.Pool, schoolID int64, role string, active bool) int64 {
	t.Helper()
	username := fmt.Sprintf("academic-%d-%d", schoolID, rand.IntN(100000000))
	var staffID int64
	err := pool.QueryRow(context.Background(), `WITH account AS (
		INSERT INTO users (school_id, username, password_hash) VALUES ($1, $2, 'fixture') RETURNING id
	), roles_added AS (
		INSERT INTO user_roles (user_id, role_id) SELECT account.id, roles.id FROM account, roles WHERE roles.kode = $3
	) INSERT INTO staff (user_id, nama, is_active) SELECT account.id, 'Fixture teacher', $4 FROM account RETURNING id`, schoolID, username, role, active).Scan(&staffID)
	if err != nil {
		t.Fatal(err)
	}
	return staffID
}

func TestPostgresAcademicSchemaSupportsUpperGradesAndScopedSubjects(t *testing.T) {
	pool := openAcademicTestDatabase(t)
	ctx := context.Background()
	first := seedAcademicSchool(t, pool)
	second := seedAcademicSchool(t, pool)
	var yearID int64
	if err := pool.QueryRow(ctx, `INSERT INTO academic_years (school_id, nama, semester, tgl_mulai, tgl_selesai) VALUES ($1, '2030/2031', 'ganjil', '2030-07-01', '2030-12-31') RETURNING id`, first).Scan(&yearID); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO classes (academic_year_id, nama_kelas, tingkat) VALUES ($1, '12A', 12)`, yearID); err != nil {
		t.Errorf("cannot store an SMA class: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO subjects (school_id, kode, nama) VALUES ($1, 'ONBOARD-01', 'Subject A'), ($2, 'ONBOARD-01', 'Subject B')`, first, second); err != nil {
		t.Errorf("two schools cannot reuse a subject code: %v", err)
	}
}

func TestPostgresMasterClassUpdateAndDelete(t *testing.T) {
	pool := openAcademicTestDatabase(t)
	ctx := context.Background()
	first := seedAcademicSchool(t, pool)
	second := seedAcademicSchool(t, pool)
	var yearID int64
	if err := pool.QueryRow(ctx, `INSERT INTO academic_years (school_id, nama, semester, tgl_mulai, tgl_selesai, is_active)
		VALUES ($1, '2030/2031', 'ganjil', '2030-07-01', '2030-12-31', true) RETURNING id`, first).Scan(&yearID); err != nil {
		t.Fatal(err)
	}
	svc := NewAcademicService(NewAcademicRepository(pool))
	class, err := svc.CreateClass(ctx, first, ClassInput{AcademicYearID: yearID, NamaKelas: "9A", Tingkat: 9})
	if err != nil {
		t.Fatal(err)
	}
	updated, err := svc.UpdateClass(ctx, first, class.ID, ClassUpdateInput{NamaKelas: "9Z", Tingkat: 8})
	if err != nil || updated.NamaKelas != "9Z" || updated.Tingkat != 8 {
		t.Fatalf("update class = %+v, %v", updated, err)
	}
	if _, err := svc.UpdateClass(ctx, second, class.ID, ClassUpdateInput{NamaKelas: "9Z", Tingkat: 8}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("cross-school class update error = %v, want not found", err)
	}
	if _, err := svc.CreateClass(ctx, first, ClassInput{AcademicYearID: yearID, NamaKelas: "9Z", Tingkat: 9}); !errors.Is(err, ErrConflict) {
		t.Fatalf("duplicate class name error = %v, want conflict", err)
	}

	// A class with an active enrollment must not be deleted.
	var studentID int64
	if err := pool.QueryRow(ctx, `INSERT INTO students (school_id, nama, jenis_kelamin) VALUES ($1, 'Kelas Terisi', 'L') RETURNING id`, first).Scan(&studentID); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO class_enrollments (class_id, student_id) VALUES ($1, $2)`, class.ID, studentID); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.DeleteClass(ctx, first, class.ID); !errors.Is(err, ErrConflict) {
		t.Fatalf("delete occupied class error = %v, want conflict", err)
	}
	if _, err := pool.Exec(ctx, `UPDATE class_enrollments SET status = 'pindah' WHERE class_id = $1`, class.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.DeleteClass(ctx, second, class.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("cross-school delete error = %v, want not found", err)
	}
	removed, err := svc.DeleteClass(ctx, first, class.ID)
	if err != nil || removed.ID != class.ID {
		t.Fatalf("delete class = %+v, %v", removed, err)
	}
	if _, err := svc.DeleteClass(ctx, first, class.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("repeat class delete error = %v, want not found", err)
	}
	var active bool
	if err := pool.QueryRow(ctx, `SELECT is_active FROM classes WHERE id = $1`, class.ID).Scan(&active); err != nil || active {
		t.Fatalf("class is_active after delete = %t, %v", active, err)
	}
}

// Writes into a period that is not the active one must be rejected so past
// terms stay an archive. Reads still return their rows.
func TestPostgresInactiveAcademicYearIsReadOnly(t *testing.T) {
	pool := openAcademicTestDatabase(t)
	ctx := context.Background()
	first := seedAcademicSchool(t, pool)
	svc := NewAcademicService(NewAcademicRepository(pool))
	active, err := svc.CreateAcademicYear(ctx, first, AcademicYearInput{
		Nama: "2030/2031", Semester: "ganjil", TglMulai: "2030-07-01", TglSelesai: "2030-12-31",
	})
	if err != nil || !active.IsActive {
		t.Fatalf("create active period: %+v, %v", active, err)
	}
	archived, err := svc.CreateAcademicYear(ctx, first, AcademicYearInput{
		Nama: "2031/2032", Semester: "ganjil", TglMulai: "2031-07-01", TglSelesai: "2031-12-31",
	})
	if err != nil || archived.IsActive {
		t.Fatalf("create archived period: %+v, %v", archived, err)
	}
	// A class row may exist in the archived period (e.g. created while it was
	// active); insert it directly to model that legacy state.
	var archivedClass int64
	if err := pool.QueryRow(ctx,
		`INSERT INTO classes (academic_year_id, nama_kelas, tingkat) VALUES ($1, 'Lama', 12) RETURNING id`,
		archived.ID).Scan(&archivedClass); err != nil {
		t.Fatal(err)
	}
	subject, err := svc.CreateSubject(ctx, first, SubjectInput{Kode: "ARC-01", Nama: "Archived subject"})
	if err != nil {
		t.Fatal(err)
	}
	teacher := seedAcademicTeacher(t, pool, first, "guru", true)
	if _, err := svc.CreateClass(ctx, first, ClassInput{AcademicYearID: active.ID, NamaKelas: "12A", Tingkat: 12}); err != nil {
		t.Fatal(err)
	}

	if _, err := svc.CreateClass(ctx, first, ClassInput{AcademicYearID: archived.ID, NamaKelas: "Baru", Tingkat: 12}); !errors.Is(err, ErrInvalidRelation) {
		t.Fatalf("create class in archived period error = %v, want invalid relation", err)
	}
	if _, err := svc.UpdateClass(ctx, first, archivedClass, ClassUpdateInput{NamaKelas: "Ubah", Tingkat: 11}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("update class in archived period error = %v, want not found", err)
	}
	if _, err := svc.SetHomeroom(ctx, first, archivedClass, &teacher, false); !errors.Is(err, ErrNotFound) {
		t.Fatalf("set homeroom in archived period error = %v, want not found", err)
	}
	if _, err := svc.AssignSubject(ctx, first, archivedClass, subject.ID, teacher, false); !errors.Is(err, ErrNotFound) {
		t.Fatalf("assign subject in archived period error = %v, want not found", err)
	}
	if _, err := svc.CreateHoliday(ctx, first, HolidayInput{
		AcademicYearID: archived.ID, Tanggal: "2031-08-01", Keterangan: "Libur", Jenis: "sekolah",
	}); !errors.Is(err, ErrInvalidRelation) {
		t.Fatalf("create holiday in archived period error = %v, want invalid relation", err)
	}
	if _, err := NewPeopleService(NewPeoplePostgresRepository(pool)).CreateStudent(ctx, first, StudentInput{
		NIS: "ARC1", Nama: "Siswa Arsip", JenisKelamin: "L", ClassID: archivedClass, TglMasuk: "2031-08-01",
	}); !errors.Is(err, ErrInvalidRelation) {
		t.Fatalf("enroll student in archived period error = %v, want invalid relation", err)
	}
	// The archived class remains visible to reads.
	overview, err := svc.Overview(ctx, first)
	if err != nil {
		t.Fatal(err)
	}
	seen := false
	for _, item := range overview.Classes {
		if item.ID == archivedClass {
			seen = true
		}
	}
	if !seen {
		t.Fatalf("archived class %d missing from overview", archivedClass)
	}
	// Activating the period makes the same writes succeed again.
	if _, err := svc.ActivateAcademicYear(ctx, first, archived.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CreateClass(ctx, first, ClassInput{AcademicYearID: archived.ID, NamaKelas: "Baru", Tingkat: 12}); err != nil {
		t.Fatalf("create class after activating period: %v", err)
	}
}

// The academic-year, subject, holiday and school edit paths complete the CRUD
// cycle for the master-data catalog. Each write is guarded so the catalog
// keeps its invariants (unique terms, active period, locked recap months).
func TestPostgresMasterCatalogCrud(t *testing.T) {
	pool := openAcademicTestDatabase(t)
	ctx := context.Background()
	first := seedAcademicSchool(t, pool)
	second := seedAcademicSchool(t, pool)
	svc := NewAcademicService(NewAcademicRepository(pool))

	active, err := svc.CreateAcademicYear(ctx, first, AcademicYearInput{
		Nama: "2030/2031", Semester: "ganjil", TglMulai: "2030-07-01", TglSelesai: "2030-12-31",
	})
	if err != nil || !active.IsActive {
		t.Fatalf("create active period: %+v, %v", active, err)
	}
	archived, err := svc.CreateAcademicYear(ctx, first, AcademicYearInput{
		Nama: "2031/2032", Semester: "ganjil", TglMulai: "2031-07-01", TglSelesai: "2031-12-31",
	})
	if err != nil || archived.IsActive {
		t.Fatalf("create archived period: %+v, %v", archived, err)
	}
	if _, err := svc.UpdateAcademicYear(ctx, first, archived.ID, AcademicYearInput{
		Nama: "2030/2031", Semester: "ganjil", TglMulai: "2030-07-01", TglSelesai: "2030-12-31",
	}); !errors.Is(err, ErrConflict) {
		t.Fatalf("overlapping period update error = %v, want conflict", err)
	}
	updated, err := svc.UpdateAcademicYear(ctx, first, archived.ID, AcademicYearInput{
		Nama: "2031/2032", Semester: "genap", TglMulai: "2031-07-01", TglSelesai: "2031-12-31",
	})
	if err != nil || updated.Semester != "genap" {
		t.Fatalf("update archived period = %+v, %v", updated, err)
	}
	if _, err := svc.DeleteAcademicYear(ctx, first, active.ID); !errors.Is(err, ErrConflict) {
		t.Fatalf("delete active period error = %v, want conflict", err)
	}
	if _, err := svc.UpdateAcademicYear(ctx, second, archived.ID, AcademicYearInput{
		Nama: "2031/2032", Semester: "ganjil", TglMulai: "2031-07-01", TglSelesai: "2031-12-31",
	}); !errors.Is(err, ErrConflict) {
		t.Fatalf("cross-school period update error = %v, want conflict", err)
	}
	if _, err := svc.DeleteAcademicYear(ctx, second, archived.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("cross-school period delete error = %v, want not found", err)
	}
	class, err := svc.CreateClass(ctx, first, ClassInput{AcademicYearID: active.ID, NamaKelas: "12A", Tingkat: 12})
	if err != nil {
		t.Fatal(err)
	}
	// A period that still owns classes cannot be removed.
	if _, err := svc.UpdateAcademicYear(ctx, first, archived.ID, AcademicYearInput{
		Nama: "2031/2032", Semester: "ganjil", TglMulai: "2031-07-01", TglSelesai: "2031-12-31",
	}); err != nil {
		t.Fatal(err)
	}
	var archivedClass int64
	if err := pool.QueryRow(ctx,
		`INSERT INTO classes (academic_year_id, nama_kelas, tingkat) VALUES ($1, 'Lama', 12) RETURNING id`,
		archived.ID).Scan(&archivedClass); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.DeleteAcademicYear(ctx, first, archived.ID); !errors.Is(err, ErrConflict) {
		t.Fatalf("delete period with classes error = %v, want conflict", err)
	}

	subject, err := svc.CreateSubject(ctx, first, SubjectInput{Kode: "MTK", Nama: "Matematika"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.UpdateSubject(ctx, second, subject.ID, SubjectUpdateInput{
		Kode: "MTK", Nama: "Matematika", IsActive: false,
	}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("cross-school subject update error = %v, want not found", err)
	}
	toggled, err := svc.UpdateSubject(ctx, first, subject.ID, SubjectUpdateInput{
		Kode: "MTK", Nama: "Matematika Lanjut", IsActive: false,
	})
	if err != nil || toggled.Nama != "Matematika Lanjut" {
		t.Fatalf("update subject = %+v, %v", toggled, err)
	}
	var stored bool
	if err := pool.QueryRow(ctx, `SELECT is_active FROM subjects WHERE id = $1`, subject.ID).Scan(&stored); err != nil || stored {
		t.Fatalf("subject is_active after update = %t, %v", stored, err)
	}

	teacher := seedAcademicTeacher(t, pool, first, "guru", true)
	assignment, err := svc.AssignSubject(ctx, first, class.ID, subject.ID, teacher, false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.DeleteAssignment(ctx, second, class.ID, subject.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("cross-school unassign error = %v, want not found", err)
	}
	removed, err := svc.DeleteAssignment(ctx, first, class.ID, subject.ID)
	if err != nil || removed.ID != assignment.ID {
		t.Fatalf("unassign = %+v, %v", removed, err)
	}
	if _, err := svc.DeleteAssignment(ctx, first, class.ID, subject.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("repeat unassign error = %v, want not found", err)
	}
	// Attendance sessions that reference the assignment block its removal.
	if _, err := svc.AssignSubject(ctx, first, class.ID, subject.ID, teacher, false); err != nil {
		t.Fatal(err)
	}
	again, err := svc.AssignSubject(ctx, first, class.ID, subject.ID, teacher, false)
	if err != nil {
		t.Fatal(err)
	}
	var sessionID int64
	if err := pool.QueryRow(ctx, `INSERT INTO attendance_sessions (class_id, class_subject_id, recorded_by, tanggal) VALUES ($1, $2, $3, '2030-08-01') RETURNING id`,
		class.ID, again.ID, teacher).Scan(&sessionID); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := pool.Exec(ctx, `DELETE FROM attendance_sessions WHERE id = $1`, sessionID); err != nil {
			t.Error(err)
		}
	})
	if _, err := svc.DeleteAssignment(ctx, first, class.ID, subject.ID); !errors.Is(err, ErrConflict) {
		t.Fatalf("unassign with attendance error = %v, want conflict", err)
	}

	holiday, err := svc.CreateHoliday(ctx, first, HolidayInput{
		AcademicYearID: active.ID, Tanggal: "2030-08-17", Keterangan: "Kemerdekaan", Jenis: "nasional",
	})
	if err != nil {
		t.Fatal(err)
	}
	changed, err := svc.UpdateHoliday(ctx, first, holiday.ID, HolidayInput{
		AcademicYearID: active.ID, Tanggal: "2030-08-18", Keterangan: "Kemerdekaan H+1", Jenis: "sekolah",
	})
	if err != nil || changed.Tanggal != "2030-08-18" {
		t.Fatalf("update holiday = %+v, %v", changed, err)
	}
	if _, err := svc.UpdateHoliday(ctx, second, holiday.ID, HolidayInput{
		AcademicYearID: active.ID, Tanggal: "2030-08-18", Keterangan: "Kemerdekaan", Jenis: "nasional",
	}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("cross-school holiday update error = %v, want not found", err)
	}

	school, err := svc.UpdateSchool(ctx, first, SchoolUpdateInput{
		Nama: "Sekolah Fixture Baru", Jenjang: "SMA", TimeZone: "Asia/Makassar",
	})
	if err != nil || school.Nama != "Sekolah Fixture Baru" || school.TimeZone != "Asia/Makassar" {
		t.Fatalf("update school = %+v, %v", school, err)
	}
	if _, err := svc.UpdateSchool(ctx, first, SchoolUpdateInput{
		Nama: "Sekolah Fixture Baru", Jenjang: "SMA", TimeZone: "Local",
	}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("invalid time zone error = %v, want invalid input", err)
	}
	deleted, err := svc.DeleteHoliday(ctx, first, holiday.ID)
	if err != nil || deleted.ID != holiday.ID {
		t.Fatalf("delete holiday = %+v, %v", deleted, err)
	}
	if _, err := svc.DeleteHoliday(ctx, first, holiday.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("repeat holiday delete error = %v, want not found", err)
	}
}
