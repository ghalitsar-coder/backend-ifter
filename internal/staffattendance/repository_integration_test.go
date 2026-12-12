package staffattendance

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ghalitsar-coder/backend-ifter/internal/recap"
)

func TestPostgresManualStaffAttendanceAndPersonalHistory(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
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
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, query, args...); err != nil {
			t.Fatal(err)
		}
	}
	cleanup := func(query string, args ...any) {
		t.Cleanup(func() {
			if _, err := pool.Exec(context.Background(), query, args...); err != nil {
				t.Error(err)
			}
		})
	}
	suffix := time.Now().UnixNano() % 10000000
	newSchool := func(prefix int64) int64 {
		t.Helper()
		id := insert(`INSERT INTO schools (npsn, nama, jenjang, time_zone)
			VALUES ($1, 'Staff attendance fixture', 'SD', 'Asia/Jakarta') RETURNING id`, fmt.Sprintf("%d%07d", prefix, suffix))
		cleanup(`DELETE FROM schools WHERE id = $1`, id)
		return id
	}
	newUser := func(schoolID int64, label, role string) int64 {
		t.Helper()
		id := insert(`INSERT INTO users (school_id, username, password_hash) VALUES ($1, $2, 'test') RETURNING id`, schoolID, fmt.Sprintf("staff-history-%d-%s", suffix, label))
		cleanup(`DELETE FROM users WHERE id = $1`, id)
		exec(`INSERT INTO user_roles (user_id, role_id) SELECT $1, id FROM roles WHERE kode = $2`, id, role)
		return id
	}
	newStaff := func(userID int64, label string) int64 {
		t.Helper()
		id := insert(`INSERT INTO staff (user_id, nama) VALUES ($1, $2) RETURNING id`, userID, label)
		cleanup(`DELETE FROM staff WHERE id = $1`, id)
		return id
	}
	school := newSchool(7)
	otherSchool := newSchool(8)
	tu := newUser(school, "tu", "tu")
	secondTU := newUser(school, "tu2", "tu")
	teacher := newUser(school, "guru1", "guru")
	colleague := newUser(school, "guru2", "guru")
	outside := newUser(otherSchool, "guru3", "guru")
	staffID := newStaff(teacher, "Guru 1")
	colleagueID := newStaff(colleague, "Guru 2")
	outsideID := newStaff(outside, "Guru 3")
	cleanup(`DELETE FROM staff_attendance_recaps WHERE staff_id IN ($1, $2, $3)`, staffID, colleagueID, outsideID)
	cleanup(`DELETE FROM staff_attendances WHERE staff_id IN ($1, $2, $3)`, staffID, colleagueID, outsideID)

	now := time.Now().In(time.FixedZone("WIB", 7*60*60))
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC).AddDate(0, -1, 0)
	date := monthStart
	for date.Weekday() == time.Saturday || date.Weekday() == time.Sunday {
		date = date.AddDate(0, 0, 1)
	}
	value := date.Format(time.DateOnly)
	service := NewService(NewPostgresRepository(pool))
	note := "  Surat dokter  "
	emptyRevision, qrRevision := int64(0), int64(1)
	input := ManualInput{Date: value, Status: "sakit", Note: &note, Revision: &qrRevision}
	if _, err := service.PutManual(ctx, school, tu, outsideID, input); !errors.Is(err, ErrNotFound) {
		t.Fatalf("outside school write = %v, want not found", err)
	}
	if _, err := service.PutManual(ctx, school, outside, staffID, input); !errors.Is(err, ErrNotFound) {
		t.Fatalf("outside recorder write = %v, want not found", err)
	}
	checkIn := date.Add(7 * time.Hour)
	exec(`INSERT INTO staff_attendances (staff_id, tanggal, status, metode, jam_masuk)
		VALUES ($1, $3, 'hadir', 'qr', $4), ($2, $3, 'hadir', 'qr', $4)`, staffID, colleagueID, date, checkIn)
	exec(`INSERT INTO staff_attendances (staff_id, tanggal, status, metode)
		VALUES ($1, $2, 'terlambat', 'manual'), ($1, $3, 'alpa', 'manual')`, staffID, monthStart.AddDate(0, 0, 9), monthStart.AddDate(0, 1, 0))

	row, err := service.PutManual(ctx, school, tu, staffID, input)
	if err != nil || row.Revision != 2 || row.Attendance == nil || row.Attendance.Method != "manual" || row.Attendance.Status != "sakit" ||
		row.Attendance.Note == nil || *row.Attendance.Note != "Surat dokter" || row.Attendance.CheckIn == nil || !row.Attendance.CheckIn.Equal(checkIn) {
		t.Fatalf("manual saved row (%+v, %v) has incorrect status, note, or original QR timestamp", row.Attendance, err)
	}
	if _, err := service.PutManual(ctx, school, secondTU, staffID, input); err != nil {
		t.Fatalf("repeat manual save: %v", err)
	}
	if _, err := service.PutManual(ctx, school, secondTU, staffID, ManualInput{Date: value, Status: "hadir", Revision: &qrRevision}); !errors.Is(err, ErrConflict) {
		t.Fatalf("stale change = %v, want revision conflict", err)
	}
	var correctedBy int64
	if err := pool.QueryRow(ctx, `SELECT corrected_by FROM staff_attendances WHERE staff_id = $1 AND tanggal = $2`, staffID, date).Scan(&correctedBy); err != nil || correctedBy != tu {
		t.Fatalf("repeated save changed attribution to %d: %v", correctedBy, err)
	}
	newDate := date.AddDate(0, 0, 1)
	if _, err := service.PutManual(ctx, school, tu, staffID, ManualInput{Date: newDate.Format(time.DateOnly), Status: "izin", Revision: &emptyRevision}); err != nil {
		t.Fatalf("create manual attendance without scans: %v", err)
	}
	freshService := NewService(NewPostgresRepository(pool))
	daily, err := freshService.Daily(ctx, school, value)
	if err != nil || len(daily.Staff) != 2 || daily.Staff[0].Attendance == nil || daily.Staff[0].Attendance.Status != "sakit" {
		t.Fatalf("daily reload = %+v, %v", daily, err)
	}
	history, err := freshService.Personal(ctx, school, teacher, int(date.Month()), date.Year())
	if err != nil || len(history.Records) != 3 || history.Records[0].Status != "terlambat" ||
		history.Records[1].Status != "izin" || history.Records[2].Status != "sakit" || history.TimeZone != "Asia/Jakarta" {
		t.Fatalf("personal month reload = %+v, %v", history, err)
	}
	if _, err := freshService.Personal(ctx, otherSchool, teacher, int(date.Month()), date.Year()); !errors.Is(err, ErrNotFound) {
		t.Fatalf("outside-school personal read = %v, want not found", err)
	}

	exec(`INSERT INTO staff_attendances (staff_id, tanggal, status, metode)
		SELECT $1, d::date, 'hadir', 'manual'
		FROM generate_series($2::date, $3::date - 1, interval '1 day') d
		WHERE extract(isodow FROM d) <= 5 ON CONFLICT (staff_id, tanggal) DO NOTHING`,
		staffID, monthStart, monthStart.AddDate(0, 1, 0))
	reports := recap.NewPostgresRepository(pool)
	if err := reports.GenerateStaffRecaps(ctx, school, int16(date.Month()), int16(date.Year())); err != nil {
		t.Fatal(err)
	}
	recaps, err := reports.ListStaffRecaps(ctx, school, int16(date.Month()), int16(date.Year()))
	if err != nil || len(recaps) != 2 || recaps[0].StaffID != staffID || recaps[0].TotalSakit != 1 {
		t.Fatalf("generated report omitted manual sick status: %+v (%v)", recaps, err)
	}
	if _, err := reports.VerifyStaffRecap(ctx, recaps[0].ID, school, tu, recaps[0].SourceRevision); err != nil {
		t.Fatalf("verify staff recap: %v", err)
	}
	if _, err := service.PutManual(ctx, school, tu, staffID, input); !errors.Is(err, ErrPeriodLocked) {
		t.Fatalf("manual replay after verification = %v, want recap locked", err)
	}
	if _, err := service.PutManual(ctx, school, tu, staffID, ManualInput{Date: value, Status: "alpa", Revision: &row.Revision}); !errors.Is(err, ErrPeriodLocked) {
		t.Fatalf("manual change after verification = %v, want recap locked", err)
	}
	daily, err = freshService.Daily(ctx, school, value)
	if err != nil || !daily.Staff[0].PeriodLocked || daily.Staff[0].Attendance.Status != "sakit" || daily.Staff[1].PeriodLocked {
		t.Fatalf("verified daily state = %+v, %v", daily, err)
	}
}
