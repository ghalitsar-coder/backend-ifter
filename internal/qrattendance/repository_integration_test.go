package qrattendance

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestPostgresQRAttendanceIntegration(t *testing.T) {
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

	const schoolID, creatorID, staffID = 1, 2, 2
	date := time.Date(2097, 11, 16, 0, 0, 0, 0, time.UTC)
	_, _ = pool.Exec(ctx, `DELETE FROM qr_sessions WHERE school_id = $1 AND tanggal = $2`, schoolID, date)
	_, _ = pool.Exec(ctx, `DELETE FROM staff_attendances WHERE staff_id = $1 AND tanggal = $2`, staffID, date)
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM staff_attendances WHERE staff_id = $1 AND tanggal = $2`, staffID, date)
		_, _ = pool.Exec(context.Background(), `DELETE FROM qr_sessions WHERE school_id = $1 AND tanggal = $2`, schoolID, date)
	})

	repo := NewPostgresRepository(pool)
	lateAfter := "07:30:00"
	input := CreateSessionInput{Date: date.Format(dateLayout), Type: "masuk", OpenAt: "07:00", CloseAt: "09:00", LateAfter: &lateAfter}
	session, err := repo.CreateSession(ctx, schoolID, creatorID, "integration-test-secret", input, date, "07:00:00", "09:00:00", &lateAfter)
	if err != nil {
		t.Fatalf("CreateSession() error = %v", err)
	}
	if session.ID <= 0 || session.TokenSecret != "integration-test-secret" || session.Status != "aktif" || session.Date != date.Format(dateLayout) {
		t.Fatalf("CreateSession() = %+v", session)
	}

	if _, err := repo.GetSession(ctx, session.ID, 999); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("GetSession(other school) error = %v, want ErrNoRows", err)
	}
	loaded, err := repo.GetSession(ctx, session.ID, schoolID)
	if err != nil || loaded.ID != session.ID || loaded.LateAfter == nil || *loaded.LateAfter != lateAfter {
		t.Fatalf("GetSession() = %+v, %v", loaded, err)
	}
	for _, clock := range []string{"06:00:00", "08:00:00"} {
		open, err := repo.FindOpenSession(ctx, schoolID, date, clock)
		if err != nil || open.ID != session.ID {
			t.Fatalf("FindOpenSession(%s) = %+v, %v", clock, open, err)
		}
	}
	if _, err := repo.FindOpenSession(ctx, 999, date, "08:00:00"); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("FindOpenSession(other school) error = %v, want ErrNoRows", err)
	}
	if _, err := repo.FindOpenSession(ctx, schoolID, date, "09:01:00"); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("FindOpenSession(expired) error = %v, want ErrNoRows", err)
	}
	checkoutInput := CreateSessionInput{Date: date.Format(dateLayout), Type: "pulang"}
	checkout, err := repo.CreateSession(ctx, schoolID, creatorID, "checkout-test-secret", checkoutInput, date, "10:00:00", "11:00:00", nil)
	if err != nil {
		t.Fatalf("CreateSession(checkout) error = %v", err)
	}
	open, err := repo.FindOpenSession(ctx, schoolID, date, "08:00:00")
	if err != nil || open.ID != session.ID {
		t.Fatalf("FindOpenSession() = %+v, %v; want running check-in", open, err)
	}
	open, err = repo.FindOpenSession(ctx, schoolID, date, "09:30:00")
	if err != nil || open.ID != checkout.ID {
		t.Fatalf("FindOpenSession() = %+v, %v; want next checkout", open, err)
	}
	if staff, err := repo.FindActiveStaff(ctx, 2, schoolID); err != nil || staff != staffID {
		t.Fatalf("FindActiveStaff() = %d, %v; want %d", staff, err, staffID)
	}
	if _, err := repo.FindActiveStaff(ctx, 2, 999); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("FindActiveStaff(other school) error = %v, want ErrNoRows", err)
	}

	scannedAt := time.Date(2097, 11, 16, 7, 45, 0, 0, time.UTC)
	var recapID int64
	if err := pool.QueryRow(ctx, `INSERT INTO staff_attendance_recaps (staff_id, bulan, tahun, status_kunci)
		VALUES ($1, 11, 2097, 'dikunci') RETURNING id`, staffID).Scan(&recapID); err != nil {
		t.Fatal(err)
	}
	removeRecap := func() {
		if _, err := pool.Exec(ctx, `DELETE FROM staff_attendance_recaps WHERE id = $1`, recapID); err != nil {
			t.Error(err)
		}
	}
	t.Cleanup(removeRecap)
	if err := repo.CheckIn(ctx, schoolID, staffID, session.ID, date, scannedAt, "terlambat"); !errors.Is(err, ErrPeriodLocked) {
		t.Fatalf("CheckIn with locked recap = %v, want locked period", err)
	}
	removeRecap()
	if err := repo.CheckIn(ctx, schoolID, staffID, session.ID, date, scannedAt, "terlambat"); err != nil {
		t.Fatalf("CheckIn() error = %v", err)
	}
	if err := repo.CheckIn(ctx, schoolID, staffID, session.ID, date, scannedAt, "hadir"); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("duplicate CheckIn() error = %v, want ErrNoRows", err)
	}
	checkOutAt := scannedAt.Add(8 * time.Hour)
	if err := repo.CheckOut(ctx, schoolID, staffID, checkout.ID, date, checkOutAt); err != nil {
		t.Fatalf("CheckOut() error = %v", err)
	}
	if err := repo.CheckOut(ctx, schoolID, staffID, checkout.ID, date, checkOutAt); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("duplicate CheckOut() error = %v, want ErrNoRows", err)
	}
	if err := repo.CloseSession(ctx, checkout.ID, schoolID); err != nil {
		t.Fatalf("CloseSession(checkout) error = %v", err)
	}
	if err := repo.CheckOut(ctx, schoolID, staffID, checkout.ID, date, checkOutAt); !errors.Is(err, ErrSessionClosed) {
		t.Fatalf("CheckOut after close = %v, want closed session", err)
	}
	if err := repo.CloseSession(ctx, session.ID, schoolID); err != nil {
		t.Fatalf("CloseSession() error = %v", err)
	}
	loaded, err = repo.GetSession(ctx, session.ID, schoolID)
	if err != nil || loaded.Status != "selesai" {
		t.Fatalf("closed session = %+v, %v; want selesai", loaded, err)
	}
	if _, err := repo.FindOpenSession(ctx, schoolID, date, "08:00:00"); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("FindOpenSession(closed) error = %v, want ErrNoRows", err)
	}
}
