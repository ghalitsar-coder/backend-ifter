package recap

import (
	"context"
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ghalitsar-coder/backend-ifter/internal/attendance"
)

func TestPostgresStudentRecapIntegration(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)

	insert := func(query string, args ...any) int64 {
		t.Helper()
		var id int64
		if err := pool.QueryRow(ctx, query, args...).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	npsn := fmt.Sprintf("%08d", 10000000+rand.IntN(90000000))
	schoolID := insert("INSERT INTO schools (npsn, nama, jenjang) VALUES ($1, 'Recap fixture', 'SD') RETURNING id", npsn)
	yearID := insert("INSERT INTO academic_years (school_id, nama, semester, tgl_mulai, tgl_selesai, is_active) VALUES ($1, '1997/1998', 'ganjil', '1997-07-01', '1997-12-31', true) RETURNING id", schoolID)
	teacherUser := insert("INSERT INTO users (school_id, username, password_hash) VALUES ($1, $2, 'test') RETURNING id", schoolID, "recap-class-"+npsn)
	subjectUser := insert("INSERT INTO users (school_id, username, password_hash) VALUES ($1, $2, 'test') RETURNING id", schoolID, "recap-subject-"+npsn)
	otherUser := insert("INSERT INTO users (school_id, username, password_hash) VALUES ($1, $2, 'test') RETURNING id", schoolID, "recap-other-"+npsn)
	teacher := insert("INSERT INTO staff (user_id, nama) VALUES ($1, 'Teacher') RETURNING id", teacherUser)
	subjectTeacher := insert("INSERT INTO staff (user_id, nama) VALUES ($1, 'Subject teacher') RETURNING id", subjectUser)
	insert("INSERT INTO staff (user_id, nama) VALUES ($1, 'Unassigned teacher') RETURNING id", otherUser)
	classID := insert("INSERT INTO classes (academic_year_id, nama_kelas, tingkat, wali_kelas_id) VALUES ($1, '1A', 1, $2) RETURNING id", yearID, teacher)
	studentID := insert("INSERT INTO students (school_id, nama, jenis_kelamin) VALUES ($1, 'Recap fixture student', 'P') RETURNING id", schoolID)
	insert("INSERT INTO class_enrollments (class_id, student_id, tgl_masuk) VALUES ($1, $2, '1997-07-01') RETURNING id", classID, studentID)
	subjectID := insert("INSERT INTO subjects (kode, nama) VALUES ($1, 'Recap subject') RETURNING id", "R"+npsn)
	assignmentID := insert("INSERT INTO class_subjects (class_id, subject_id, teacher_id) VALUES ($1, $2, $3) RETURNING id", classID, subjectID, subjectTeacher)
	t.Cleanup(func() {
		for _, statement := range []struct {
			sql string
			id  int64
		}{
			{"DELETE FROM student_attendance_recaps WHERE class_id = $1", classID},
			{"DELETE FROM attendance_sessions WHERE class_id = $1", classID},
			{"DELETE FROM class_enrollments WHERE class_id = $1", classID},
			{"DELETE FROM class_subjects WHERE class_id = $1", classID},
			{"DELETE FROM subjects WHERE id = $1", subjectID},
			{"DELETE FROM students WHERE id = $1", studentID},
			{"DELETE FROM classes WHERE id = $1", classID},
			{"DELETE FROM academic_years WHERE id = $1", yearID},
			{"DELETE FROM staff WHERE user_id = $1", teacherUser},
			{"DELETE FROM staff WHERE user_id = $1", subjectUser},
			{"DELETE FROM staff WHERE user_id = $1", otherUser},
			{"DELETE FROM users WHERE school_id = $1", schoolID},
			{"DELETE FROM schools WHERE id = $1", schoolID},
		} {
			if _, err := pool.Exec(ctx, statement.sql, statement.id); err != nil {
				t.Error(err)
			}
		}
	})

	const month, year = 11, 1997
	repo := NewPostgresRepository(pool)
	svc := NewService(repo)
	if items, err := svc.GenerateStudentRecaps(ctx, schoolID, month, year); err == nil {
		t.Fatalf("generated a student recap before any attendance: %+v", items)
	}

	dailyID := insert("INSERT INTO attendance_sessions (class_id, recorded_by, tanggal, is_locked) VALUES ($1, $2, '1997-11-10', true) RETURNING id", classID, teacher)
	pendingDailyID := insert("INSERT INTO attendance_sessions (class_id, recorded_by, tanggal) VALUES ($1, $2, '1997-11-11') RETURNING id", classID, teacher)
	subjectSessionID := insert("INSERT INTO attendance_sessions (class_id, class_subject_id, recorded_by, tanggal, is_locked) VALUES ($1, $2, $3, '1997-11-10', true) RETURNING id", classID, assignmentID, subjectTeacher)
	dailyAttendanceID := insert("INSERT INTO student_attendances (session_id, student_id, status) VALUES ($1, $2, 'hadir') RETURNING id", dailyID, studentID)
	insert("INSERT INTO student_attendances (session_id, student_id, status) VALUES ($1, $2, 'hadir') RETURNING id", subjectSessionID, studentID)

	// Even recorded open and subject sessions do not supply finalized daily marks.
	insert("INSERT INTO student_attendances (session_id, student_id, status) VALUES ($1, $2, 'sakit') RETURNING id", pendingDailyID, studentID)
	m, y, offMonth := month, year, 10
	for _, tc := range []struct {
		name        string
		school      int64
		month, year *int
		want        int
	}{
		{"all", schoolID, nil, nil, 1},
		{"matching period", schoolID, &m, &y, 1},
		{"other period", schoolID, &offMonth, &y, 0},
		{"other school", schoolID + 999999, nil, nil, 0},
	} {
		sources, err := svc.ListTeacherAttendanceSessions(ctx, tc.school, tc.month, tc.year)
		if err != nil || len(sources) != tc.want {
			t.Fatalf("%s sources = %+v, %v", tc.name, sources, err)
		}
		if tc.want > 0 {
			got := sources[0]
			if got.SessionID != dailyID || got.TeacherID != teacher || got.TotalRecorded != 1 || got.TotalHadir != 1 || !got.IsLocked || got.Tanggal != "1997-11-10" {
				t.Fatalf("%s source = %+v", tc.name, got)
			}
		}
	}
	if _, err := pool.Exec(ctx, "DELETE FROM student_attendances WHERE session_id = $1", pendingDailyID); err != nil {
		t.Fatal(err)
	}
	items, err := svc.GenerateStudentRecaps(ctx, schoolID, month, year)
	if err != nil || len(items) != 1 || items[0].TotalHadir != 1 || items[0].TotalScheduled != 2 || items[0].TotalMissing != 1 || items[0].AttendanceRate != 50 {
		t.Fatalf("daily roster and subject totals = %+v, %v; want 1 present, 1 missing and 50%%", items, err)
	}
	row := items[0]
	daily, err := svc.ListStudentDailyAttendances(ctx, studentID, schoolID, month, year, StudentReadScope{TeacherUserID: &teacherUser})
	if err != nil || len(daily) != 2 || daily[1].Status != "belum_tercatat" {
		t.Fatalf("homeroom sees daily roster with missing day: %+v, %v", daily, err)
	}
	daily, err = svc.ListStudentDailyAttendances(ctx, studentID, schoolID, month, year, StudentReadScope{TeacherUserID: &subjectUser, ClassSubjectID: &assignmentID})
	if err != nil || len(daily) != 1 || daily[0].SessionID != subjectSessionID {
		t.Fatalf("subject teacher sees assigned subject: %+v, %v", daily, err)
	}
	daily, err = svc.ListStudentDailyAttendances(ctx, studentID, schoolID, month, year, StudentReadScope{TeacherUserID: &subjectUser})
	if err != nil || len(daily) != 0 {
		t.Fatalf("subject teacher must not see homeroom detail: %+v, %v", daily, err)
	}
	for _, scope := range []struct {
		schoolID int64
		teacher  *int64
	}{{schoolID, &otherUser}, {1, nil}} {
		items, err := svc.ListStudentRecaps(ctx, scope.schoolID, month, year, StudentReadScope{TeacherUserID: scope.teacher})
		if err != nil || len(items) != 0 {
			t.Fatalf("another school or unassigned teacher received recap: %+v, %v", items, err)
		}
	}
	if _, err := svc.VerifyStudentRecap(ctx, row.ID, schoolID, teacherUser, row.SourceRevision); !errors.Is(err, ErrStale) {
		t.Fatalf("must not verify while a daily roster remains open, got %v", err)
	}
	if _, err := pool.Exec(ctx, "UPDATE attendance_sessions SET is_locked = true WHERE id = $1", pendingDailyID); err != nil {
		t.Fatal(err)
	}

	if _, err := pool.Exec(ctx, "UPDATE student_attendances SET status = 'izin', revision = revision + 1 WHERE id = $1", dailyAttendanceID); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.VerifyStudentRecap(ctx, row.ID, schoolID, teacherUser, row.SourceRevision); !errors.Is(err, ErrStale) {
		t.Fatalf("old student review should be stale, got %v", err)
	}
	fresh, err := svc.ListStudentRecaps(ctx, schoolID, month, year, StudentReadScope{})
	if err != nil || len(fresh) != 1 || fresh[0].SourceRevision == row.SourceRevision {
		t.Fatalf("expected fresh live revision: %+v, %v", fresh, err)
	}
	verified, err := svc.VerifyStudentRecap(ctx, row.ID, schoolID, teacherUser, fresh[0].SourceRevision)
	if err != nil || verified.Status != "dikunci" {
		t.Fatalf("verify fresh student recap: %+v, %v", verified, err)
	}
	locked, err := repo.ListStudentRecaps(ctx, schoolID, month, year)
	if err != nil || len(locked) != 1 || locked[0].TotalIzin != 1 || locked[0].TotalMissing != 1 {
		t.Fatalf("verified recap did not retain reviewed totals: %+v, %v", locked, err)
	}
	attendanceService := attendance.NewService(attendance.NewPostgresRepository(pool))
	if _, err := attendanceService.CreateSession(ctx,
		attendance.Actor{UserID: teacherUser, SchoolID: schoolID, Teacher: true},
		attendance.CreateSessionInput{ClassID: classID, Tanggal: "1997-11-12"},
	); !errors.Is(err, attendance.ErrRecapLocked) {
		t.Fatalf("verified class-month allowed a new attendance source: %v", err)
	}
}

func TestPostgresStaffRecapIntegration(t *testing.T) {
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

	const month, year = 11, 1998
	startsOn := time.Date(year, month, 1, 0, 0, 0, 0, time.UTC)
	endsOn := startsOn.AddDate(0, 1, 0)
	var holidays []time.Time
	for day := startsOn; day.Before(endsOn); day = day.AddDate(0, 0, 1) {
		if day.Weekday() == time.Tuesday {
			holidays = append(holidays, day)
			break
		}
	}
	if len(holidays) == 0 {
		t.Fatal("test month has no Tuesday to use as a school holiday")
	}

	_, err = pool.Exec(ctx, `DELETE FROM staff_attendance_recaps WHERE bulan = $1 AND tahun = $2`, month, year)
	if err != nil {
		t.Fatalf("clean old recaps: %v", err)
	}
	_, err = pool.Exec(ctx, `DELETE FROM staff_attendances WHERE tanggal >= $1 AND tanggal < $2`, startsOn, endsOn)
	if err != nil {
		t.Fatalf("clean old staff attendance: %v", err)
	}
	_, err = pool.Exec(ctx, `DELETE FROM holidays WHERE academic_year_id = 1 AND tanggal >= $1 AND tanggal < $2`, startsOn, endsOn)
	if err != nil {
		t.Fatalf("clean old test holidays: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM staff_attendance_recaps WHERE bulan = $1 AND tahun = $2`, month, year)
		_, _ = pool.Exec(context.Background(), `DELETE FROM staff_attendances WHERE tanggal >= $1 AND tanggal < $2`, startsOn, endsOn)
		_, _ = pool.Exec(context.Background(), `DELETE FROM holidays WHERE academic_year_id = 1 AND tanggal >= $1 AND tanggal < $2`, startsOn, endsOn)
	})

	_, err = pool.Exec(ctx, `
		INSERT INTO holidays (academic_year_id, tanggal, keterangan)
		VALUES (1, $1, 'Integration test holiday')`, holidays[0])
	if err != nil {
		t.Fatalf("create test holiday: %v", err)
	}

	statuses := []string{"hadir", "terlambat", "izin", "sakit", "alpa"}
	date := startsOn
	for _, status := range statuses {
		for date.Weekday() == time.Saturday || date.Weekday() == time.Sunday || date.Equal(holidays[0]) {
			date = date.AddDate(0, 0, 1)
		}
		_, err := pool.Exec(ctx, `
			INSERT INTO staff_attendances (staff_id, tanggal, status)
			VALUES (1, $1, $2)`, date, status)
		if err != nil {
			t.Fatalf("create %s attendance: %v", status, err)
		}
		date = date.AddDate(0, 0, 1)
	}
	weekend := startsOn
	for weekend.Weekday() != time.Sunday {
		weekend = weekend.AddDate(0, 0, 1)
	}
	if _, err := pool.Exec(ctx, `
		INSERT INTO staff_attendances (staff_id, tanggal, status)
		VALUES (1, $1, 'hadir'), (1, $2, 'hadir')`, weekend, holidays[0]); err != nil {
		t.Fatalf("add off-calendar attendance: %v", err)
	}

	expectedWorkdays := 0
	for day := startsOn; day.Before(endsOn); day = day.AddDate(0, 0, 1) {
		if day.Weekday() != time.Saturday && day.Weekday() != time.Sunday && !day.Equal(holidays[0]) {
			expectedWorkdays++
		}
	}

	repo := NewPostgresRepository(pool)
	if err := repo.GenerateStaffRecaps(ctx, 1, month, year); err != nil {
		t.Fatalf("GenerateStaffRecaps() error = %v", err)
	}
	items, err := repo.ListStaffRecaps(ctx, 1, month, year)
	if err != nil {
		t.Fatalf("ListStaffRecaps() error = %v", err)
	}
	// Other seeds (db/seed/master-students.sql) add more active staff to the
	// school, so assert the demo staff are present rather than an exact total.
	seen := map[int64]bool{}
	for _, item := range items {
		seen[item.StaffID] = true
	}
	for _, want := range []int64{1, 2} {
		if !seen[want] {
			t.Fatalf("got %d staff recaps, missing demo staff %d: %+v", len(items), want, items)
		}
	}
	var recapID int64
	var reviewedRevision string
	for _, item := range items {
		switch item.StaffID {
		case 1:
			recapID = item.ID
			reviewedRevision = item.SourceRevision
			if item.TotalWorkdays != int32(expectedWorkdays) || item.TotalHadir != 1 || item.TotalTerlambat != 1 ||
				item.TotalIzin != 1 || item.TotalSakit != 1 || item.TotalAlpa != 1 || item.TotalMissing != int32(expectedWorkdays-5) || item.AttendanceRate != math.Round(20000.0/float64(expectedWorkdays))/100 {
				t.Errorf("staff 1 recap = %+v, expected workdays %d and all five statuses", item, expectedWorkdays)
			}
		case 2:
			if item.TotalHadir != 0 || item.TotalWorkdays != int32(expectedWorkdays) {
				t.Errorf("staff 2 recap = %+v, want zero attendance and expected workdays", item)
			}
		}
	}
	if recapID == 0 {
		t.Fatal("staff 1 recap not found")
	}
	if otherSchool, err := repo.ListStaffRecaps(ctx, 999, month, year); err != nil || len(otherSchool) != 0 {
		t.Fatalf("ListStaffRecaps(other school) = %+v, %v; want empty, nil", otherSchool, err)
	}

	if _, err := NewService(repo).VerifyStaffRecap(ctx, recapID, 1, 2, reviewedRevision); !errors.Is(err, ErrStale) {
		t.Fatalf("incomplete staff recap should stay draft, got %v", err)
	}
	_, err = pool.Exec(ctx, `
		UPDATE staff_attendances SET keterangan = 'Reviewed note changed'
		WHERE staff_id = 1 AND tanggal = (
			SELECT min(tanggal) FROM staff_attendances WHERE staff_id = 1 AND tanggal >= $1 AND tanggal < $2 AND status = 'izin'
		)`, startsOn, endsOn)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := NewService(repo).VerifyStaffRecap(ctx, recapID, 1, 2, reviewedRevision); !errors.Is(err, ErrStale) {
		t.Fatalf("staff note changed without changing totals: got %v, want stale review", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO staff_attendances(staff_id, tanggal, status, metode)
		SELECT 1, day::date, 'izin', 'manual'
		FROM generate_series($1::date, $2::date - 1, interval '1 day') day
		WHERE extract(isodow FROM day) <= 5
		  AND NOT EXISTS (SELECT 1 FROM holidays WHERE academic_year_id = 1 AND tanggal = day::date)
		ON CONFLICT (staff_id,tanggal) DO NOTHING`, startsOn, endsOn); err != nil {
		t.Fatal(err)
	}
	if err := repo.GenerateStaffRecaps(ctx, 1, month, year); err != nil {
		t.Fatal(err)
	}
	items, err = repo.ListStaffRecaps(ctx, 1, month, year)
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range items {
		if item.ID == recapID {
			reviewedRevision = item.SourceRevision
		}
	}
	verified, err := repo.VerifyStaffRecap(ctx, recapID, 1, 2, reviewedRevision)
	if err != nil {
		t.Fatalf("VerifyStaffRecap() error = %v", err)
	}
	if verified.Status != "dikunci" || verified.VerifiedBy == nil || *verified.VerifiedBy != 2 {
		t.Fatalf("verification = %+v, want locked by TU user 2", verified)
	}
	_, err = pool.Exec(ctx, `UPDATE staff_attendances SET status = 'alpa' WHERE staff_id = 1 AND tanggal = $1`, startsOn)
	if err != nil {
		t.Fatalf("change source attendance: %v", err)
	}
	if err := repo.GenerateStaffRecaps(ctx, 1, month, year); err != nil {
		t.Fatalf("regenerate recaps: %v", err)
	}
	items, err = repo.ListStaffRecaps(ctx, 1, month, year)
	if err != nil {
		t.Fatalf("list recaps after regeneration: %v", err)
	}
	for _, item := range items {
		if item.ID == recapID && (item.TotalHadir != 1 || item.Status != "dikunci") {
			t.Errorf("locked staff recap changed after generation: %+v", item)
		}
	}
}
