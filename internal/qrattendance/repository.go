package qrattendance

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ghalitsar-coder/backend-ifter/internal/db"
	"github.com/ghalitsar-coder/backend-ifter/internal/platform/database"
)

type PostgresRepository struct {
	pool    *pgxpool.Pool
	queries *db.Queries
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool, queries: db.New(pool)}
}

func (r *PostgresRepository) SchoolTimeZone(ctx context.Context, schoolID int64) (string, error) {
	return r.queries.SchoolQRTimeZone(ctx, schoolID)
}

func (r *PostgresRepository) FindOpenSession(ctx context.Context, schoolID int64, date time.Time, clock string) (SessionRecord, error) {
	id, err := r.queries.FindOpenQRSession(ctx, db.FindOpenQRSessionParams{
		SchoolID: schoolID, Tanggal: date, Clock: clock,
	})
	if err != nil {
		return SessionRecord{}, err
	}
	return r.GetSession(ctx, id, schoolID)
}

func (r *PostgresRepository) CreateSession(ctx context.Context, schoolID, creatorID int64, secret string, input CreateSessionInput, date time.Time, openAt, closeAt string, lateAfter *string) (SessionRecord, error) {
	rotation := int32(30)
	if input.RotationSeconds != nil {
		rotation = int32(*input.RotationSeconds)
	}
	row, err := r.queries.CreateQRSession(ctx, db.CreateQRSessionParams{
		SchoolID: schoolID, CreatedBy: creatorID, TokenQr: secret,
		Tanggal: date, TipeSesi: input.Type, JamBuka: openAt,
		JamTutup: closeAt, BatasTerlambat: lateAfter, RotasiDetik: rotation,
	})
	if err != nil {
		return SessionRecord{}, err
	}
	return SessionRecord{
		Session: Session{
			ID: row.ID, Date: row.Tanggal.Format(dateLayout), Type: row.TipeSesi,
			OpenAt: row.JamBuka, CloseAt: row.JamTutup,
			LateAfter:       optionalString(row.BatasTerlambat),
			RotationSeconds: row.RotasiDetik, Status: row.Status, CreatedAt: row.CreatedAt,
		},
		SchoolID: row.SchoolID, CreatedBy: row.CreatedBy, TokenSecret: row.TokenQr,
	}, nil
}

func (r *PostgresRepository) GetSession(ctx context.Context, id, schoolID int64) (SessionRecord, error) {
	row, err := r.queries.GetQRSession(ctx, db.GetQRSessionParams{ID: id, SchoolID: schoolID})
	if err != nil {
		return SessionRecord{}, err
	}
	return SessionRecord{
		Session: Session{
			ID: row.ID, Date: row.Tanggal.Format(dateLayout), Type: row.TipeSesi,
			OpenAt: row.JamBuka, CloseAt: row.JamTutup,
			LateAfter:       optionalString(row.BatasTerlambat),
			RotationSeconds: row.RotasiDetik, Status: row.Status, CreatedAt: row.CreatedAt,
		},
		SchoolID: row.SchoolID, CreatedBy: row.CreatedBy, TokenSecret: row.TokenQr,
	}, nil
}

func (r *PostgresRepository) CloseSession(ctx context.Context, id, schoolID int64) error {
	_, err := r.queries.CloseQRSession(ctx, db.CloseQRSessionParams{ID: id, SchoolID: schoolID})
	return err
}

func (r *PostgresRepository) FindActiveStaff(ctx context.Context, userID, schoolID int64) (int64, error) {
	return r.queries.FindActiveStaffForSchool(ctx, db.FindActiveStaffForSchoolParams{
		UserID: userID, SchoolID: schoolID,
	})
}

func (r *PostgresRepository) CheckIn(ctx context.Context, schoolID, staffID, sessionID int64, date, scannedAt time.Time, status string) error {
	target := db.LockQRScanTargetParams{
		SchoolID: schoolID, StaffID: staffID, SessionID: sessionID, Tanggal: date, TipeSesi: "masuk",
	}
	return r.recordScan(ctx, target, func(q *db.Queries) error {
		_, err := q.RecordStaffCheckIn(ctx, db.RecordStaffCheckInParams{
			StaffID: staffID, SessionID: &sessionID, Tanggal: date,
			ScannedAt: pgtype.Timestamptz{Time: scannedAt, Valid: true}, Status: status,
		})
		return err
	})
}

func (r *PostgresRepository) CheckOut(ctx context.Context, schoolID, staffID, sessionID int64, date, scannedAt time.Time) error {
	target := db.LockQRScanTargetParams{
		SchoolID: schoolID, StaffID: staffID, SessionID: sessionID, Tanggal: date, TipeSesi: "pulang",
	}
	return r.recordScan(ctx, target, func(q *db.Queries) error {
		_, err := q.RecordStaffCheckOut(ctx, db.RecordStaffCheckOutParams{
			SessionID: &sessionID, ScannedAt: pgtype.Timestamptz{Time: scannedAt, Valid: true},
			StaffID: staffID, Tanggal: date,
		})
		return err
	})
}

func (r *PostgresRepository) recordScan(ctx context.Context, target db.LockQRScanTargetParams, write func(*db.Queries) error) error {
	return database.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		q := r.queries.WithTx(tx)
		// Recap verification takes the same lock before reading its source rows.
		if _, err := q.LockRecapSchool(ctx, target.SchoolID); err != nil {
			return err
		}
		status, err := q.LockQRScanTarget(ctx, target)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrForbidden
		}
		if err != nil {
			return err
		}
		if status != "aktif" {
			return ErrSessionClosed
		}
		locked, err := q.StaffQRPeriodLocked(ctx, db.StaffQRPeriodLockedParams{
			SchoolID: target.SchoolID, StaffID: target.StaffID, Tanggal: target.Tanggal,
		})
		if err != nil {
			return err
		}
		if locked {
			return ErrPeriodLocked
		}
		return write(q)
	})
}

func optionalString(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}
