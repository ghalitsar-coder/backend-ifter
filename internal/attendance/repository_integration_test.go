package attendance

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ghalitsar-coder/backend-ifter/internal/db"
	"github.com/ghalitsar-coder/backend-ifter/internal/platform/database"
)

// Runs only when TEST_DATABASE_URL points at a migrated database with the demo
// seed loaded (db/seed/demo.sql). Locally:
//
//	TEST_DATABASE_URL='postgres://app:app@localhost:5432/app?sslmode=disable' go test ./internal/attendance/
func TestPostgresRepositoryIntegration(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("connect database: %v", err)
	}
	t.Cleanup(pool.Close)

	var seeded bool
	if err := pool.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM classes WHERE id = 1)").Scan(&seeded); err != nil {
		t.Fatalf("check demo seed: %v", err)
	}
	if !seeded {
		t.Skip("demo seed is not loaded; run db/seed/demo.sql")
	}

	repo := NewPostgresRepository(pool)

	classes, err := repo.ListClasses(ctx, 1, nil)
	if err != nil || len(classes) == 0 || classes[0].NamaKelas != "1A" {
		t.Fatalf("ListClasses() = %+v, %v; want the seeded class 1A first", classes, err)
	}

	if outside, err := repo.ListClasses(ctx, 999, nil); err != nil || len(outside) != 0 {
		t.Fatalf("ListClasses(school 999) = %+v, %v; want empty, nil", outside, err)
	}
	if in, err := repo.ClassInSchool(ctx, 1, 999); err != nil || in {
		t.Fatalf("ClassInSchool(school 999) = %v, %v; want false, nil", in, err)
	}

	tanggal := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)
	_, _ = pool.Exec(ctx, "DELETE FROM attendance_sessions WHERE class_id = 1 AND tanggal = $1", tanggal)

	staffID, err := repo.StaffIDByUserID(ctx, 1, 1)
	if err != nil {
		t.Fatalf("StaffIDByUserID() error = %v", err)
	}
	if allowed, err := repo.CanRecord(ctx, staffID, 1, 1, nil); err != nil || !allowed {
		t.Fatalf("CanRecord() = %v, %v; want true, nil", allowed, err)
	}
	if allowed, err := repo.CanRecord(ctx, staffID, 1, 999, nil); err != nil || allowed {
		t.Fatalf("CanRecord(school 999) = %v, %v; want false, nil", allowed, err)
	}
	assigned, err := repo.ListClasses(ctx, 1, &staffID)
	if err != nil || len(assigned) != 1 || assigned[0].ID != 1 {
		t.Fatalf("ListClasses(teacher) = %+v, %v; want class 1 only", assigned, err)
	}
	if _, err := repo.CreateSession(ctx, 1, staffID, 1, nil, tanggal.AddDate(0, 0, 1)); !errors.Is(err, ErrDateOutsidePeriod) {
		t.Fatalf("CreateSession outside period = %v, want %v", err, ErrDateOutsidePeriod)
	}
	if _, err := repo.CreateSession(ctx, 1, staffID, 1, ptr(int64(999999)), tanggal); !errors.Is(err, ErrInvalidSubject) {
		t.Fatalf("CreateSession with missing subject = %v, want %v", err, ErrInvalidSubject)
	}

	session, err := repo.CreateSession(ctx, 1, staffID, 1, nil, tanggal)
	if err != nil {
		t.Fatalf("CreateSession() error = %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), "DELETE FROM attendance_sessions WHERE id = $1", session.ID)
	})

	type creation struct {
		session Session
		err     error
	}
	concurrent := make(chan creation, 4)
	for range cap(concurrent) {
		go func() {
			again, err := repo.CreateSession(ctx, 1, staffID, 1, nil, tanggal)
			concurrent <- creation{session: again, err: err}
		}()
	}
	for range cap(concurrent) {
		result := <-concurrent
		if result.err != nil || result.session.ID != session.ID {
			t.Fatalf("idempotent CreateSession() = %d, %v; want id %d", result.session.ID, result.err, session.ID)
		}
	}
	if _, err := repo.LockSession(ctx, 1, session); !errors.Is(err, ErrIncomplete) {
		t.Fatalf("LockSession(blank roster) = %v, want %v", err, ErrIncomplete)
	}

	entries := []AttendanceInput{
		{StudentID: 1, Status: "hadir", Revision: ptr(int64(0))},
		{StudentID: 2, Status: "sakit", Revision: ptr(int64(0))},
		{StudentID: 3, Status: "izin", Revision: ptr(int64(0))},
	}
	rows, err := repo.RecordAttendances(ctx, 1, session, entries)
	if err != nil || len(rows) != 3 || rows[0].Revision != 1 {
		t.Fatalf("RecordAttendances() = %+v, %v; want 3 rows with initial revisions", rows, err)
	}

	batch := []AttendanceInput{
		{StudentID: 1, Status: "sakit", Revision: ptr(int64(1))},
		{StudentID: 2, Status: "hadir", Revision: ptr(int64(0))},
	}
	if _, err := repo.RecordAttendances(ctx, 1, session, batch); !errors.Is(err, ErrConflict) {
		t.Fatalf("RecordAttendances(stale batch) = %v, want %v", err, ErrConflict)
	}
	rows, err = repo.ListAttendances(ctx, session.ID, 1)
	if err != nil {
		t.Fatalf("ListAttendances() error = %v", err)
	}
	if len(rows) != 3 || rows[0].Status == nil || *rows[0].Status != "hadir" || rows[0].Revision != 1 {
		t.Fatalf("ListAttendances() = %+v, want 3 rows starting with hadir", rows)
	}
	rows, err = repo.RecordAttendances(ctx, 1, session, batch[:1])
	if err != nil || rows[0].Revision != 2 || rows[0].Status == nil || *rows[0].Status != "sakit" || rows[1].Revision != 1 {
		t.Fatalf("RecordAttendances(current revision) = %+v, %v", rows, err)
	}

	locked, err := repo.LockSession(ctx, 1, session)
	if err != nil || !locked.IsLocked {
		t.Fatalf("LockSession() = %+v, %v; want locked", locked, err)
	}
	if _, err := repo.RecordAttendances(ctx, 1, session, entries); !errors.Is(err, ErrLocked) {
		t.Fatalf("RecordAttendances() after lock error = %v, want ErrLocked", err)
	}
}

func TestPostgresHistoricalRosterAndVerifiedMonth(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	repo := NewPostgresRepository(pool)
	const schoolID = 1
	suffix := fmt.Sprint(time.Now().UnixNano() % 10000000)
	var classID int64
	if err := pool.QueryRow(ctx, `
		INSERT INTO classes (academic_year_id, nama_kelas, tingkat)
		VALUES (1, $1, 1) RETURNING id`, "Uji "+suffix).Scan(&classID); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cleanup := context.Background()
		_, _ = pool.Exec(cleanup, "DELETE FROM student_attendance_recaps WHERE class_id = $1", classID)
		_, _ = pool.Exec(cleanup, "DELETE FROM attendance_sessions WHERE class_id = $1", classID)
		_, _ = pool.Exec(cleanup, "DELETE FROM class_enrollments WHERE class_id = $1", classID)
		_, _ = pool.Exec(cleanup, "DELETE FROM classes WHERE id = $1", classID)
		_, _ = pool.Exec(cleanup, "DELETE FROM students WHERE nis IN ($1, $2)", "T"+suffix, "N"+suffix)
	})
	firstDay := time.Date(2026, 11, 17, 0, 0, 0, 0, time.UTC)
	newStudent := func(nis, name string, startsAt time.Time) int64 {
		t.Helper()
		var id int64
		if err := pool.QueryRow(ctx, `
			INSERT INTO students (school_id, nis, nama, jenis_kelamin) VALUES ($1, $2, $3, 'L') RETURNING id`,
			schoolID, nis, name).Scan(&id); err != nil {
			t.Fatal(err)
		}
		if _, err := pool.Exec(ctx, `
			INSERT INTO class_enrollments(class_id, student_id, tgl_masuk) VALUES ($1, $2, $3)`,
			classID, id, startsAt); err != nil {
			t.Fatal(err)
		}
		return id
	}
	oldID := newStudent("T"+suffix, "Siswa awal", firstDay)
	newID := newStudent("N"+suffix, "Siswa baru", firstDay.AddDate(0, 0, 1))
	session, err := repo.CreateSession(ctx, classID, 1, schoolID, nil, firstDay)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := pool.Exec(ctx, `
		UPDATE class_enrollments SET status='pindah' WHERE class_id=$1 AND student_id=$2`,
		classID, oldID); err != nil {
		t.Fatal(err)
	}
	rows, err := repo.ListAttendances(ctx, session.ID, schoolID)
	if err != nil || len(rows) != 1 || rows[0].StudentID != oldID || rows[0].Revision != 0 {
		t.Fatalf("old roster = %+v (%v), want original student only", rows, err)
	}
	if outside, err := repo.ListAttendances(ctx, session.ID, 999); err != nil || len(outside) != 0 {
		t.Fatalf("outside school roster = %+v (%v), want empty", outside, err)
	}
	oldInput := []AttendanceInput{{StudentID: oldID, Status: "hadir", Revision: ptr(int64(0))}}
	if _, err := repo.RecordAttendances(ctx, 999, session, oldInput); !database.IsNotFound(err) {
		t.Fatalf("outside school write error = %v, want not found", err)
	}
	if _, err := repo.RecordAttendances(ctx, schoolID, session, []AttendanceInput{
		{StudentID: newID, Status: "hadir", Revision: ptr(int64(0))},
	}); !errors.Is(err, ErrStudentNotEnrolled) {
		t.Fatalf("future enrollee write error = %v, want %v", err, ErrStudentNotEnrolled)
	}
	if _, err := repo.RecordAttendances(ctx, schoolID, session, oldInput); err != nil {
		t.Fatalf("write moved student's historical record: %v", err)
	}
	next, err := repo.CreateSession(ctx, classID, 1, schoolID, nil, firstDay.AddDate(0, 0, 1))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `
		INSERT INTO student_attendance_recaps (student_id, class_id, bulan, tahun, status_kunci)
		VALUES ($1, $2, 11, 2026, 'dikunci')`, oldID, classID); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.RecordAttendances(ctx, schoolID, next, []AttendanceInput{
		{StudentID: newID, Status: "hadir", Revision: ptr(int64(0))},
	}); !errors.Is(err, ErrRecapLocked) {
		t.Fatalf("verified month write error = %v, want %v", err, ErrRecapLocked)
	}
	if _, err := repo.CreateSession(ctx, classID, 1, schoolID, nil, firstDay.AddDate(0, 0, 2)); !errors.Is(err, ErrRecapLocked) {
		t.Fatalf("verified month new session error = %v, want %v", err, ErrRecapLocked)
	}
	if existing, err := repo.CreateSession(ctx, classID, 1, schoolID, nil, firstDay); err != nil || existing.ID != session.ID {
		t.Fatalf("open existing verified session = %v (%v)", existing, err)
	}
}

func TestHomeroomDirectoryScope(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	id := func(sql string, args ...any) int64 {
		t.Helper()
		var result int64
		if err := tx.QueryRow(ctx, sql, args...).Scan(&result); err != nil {
			t.Fatal(err)
		}
		return result
	}
	school := id(`insert into schools(npsn,nama,jenjang) values ('97082041','Directory fixture','SD') returning id`)
	user := id(`insert into users(school_id,username,password_hash) values ($1,'roster-teacher-fixture','test') returning id`, school)
	staff := id(`insert into staff(user_id,nama) values ($1,'Teacher') returning id`, user)
	year := id(`insert into academic_years(school_id,nama,semester,tgl_mulai,tgl_selesai,is_active) values ($1,'Fixture','ganjil',current_date-30,current_date+30,true) returning id`, school)
	for i := 0; i < 2; i++ {
		var wali *int64
		if i == 0 {
			wali = &staff
		}
		class := id(`insert into classes(academic_year_id,wali_kelas_id,nama_kelas,tingkat) values($1,$2,$3,1) returning id`, year, wali, fmt.Sprintf("Class %d", i))
		student := id(`insert into students(school_id,nama,jenis_kelamin) values($1,$2,'P') returning id`, school, fmt.Sprintf("Student %d", i))
		id(`insert into class_enrollments(student_id,class_id,tgl_masuk) values($1,$2,current_date-1) returning id`, student, class)
	}
	q := db.New(tx)
	for _, test := range []struct {
		school, user int64
		count        int
	}{{school, user, 1}, {school, -1, 0}, {-1, user, 0}} {
		rows, err := q.ListHomeroomStudents(ctx, db.ListHomeroomStudentsParams{SchoolID: test.school, UserID: test.user})
		if err != nil || len(rows) != test.count || len(rows) > 0 && rows[0].Nama != "Student 0" {
			t.Fatalf("directory: %+v %v", rows, err)
		}
	}
}
