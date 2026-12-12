package staffattendance

import (
	"context"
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

func (r *PostgresRepository) ListDaily(ctx context.Context, schoolID int64, date time.Time) ([]DailyRow, error) {
	return listDaily(ctx, r.queries, schoolID, date, nil)
}

func listDaily(ctx context.Context, q *db.Queries, schoolID int64, date time.Time, staffID *int64) ([]DailyRow, error) {
	rows, err := q.ListDailyStaffAttendance(ctx, db.ListDailyStaffAttendanceParams{SchoolID: schoolID, Tanggal: date, StaffID: staffID})
	if err != nil {
		return nil, err
	}
	result := make([]DailyRow, 0, len(rows))
	for _, row := range rows {
		item := DailyRow{Inactive: row.Inactive, StaffID: row.StaffID, Name: row.Nama, PeriodLocked: row.PeriodLocked, Revision: row.Revision}
		if row.Status != nil && row.Metode != nil {
			item.Attendance = &Record{
				Date: date.Format(time.DateOnly), Status: *row.Status, Method: *row.Metode, Note: row.Keterangan,
				CheckIn: nullableTime(row.JamMasuk), CheckOut: nullableTime(row.JamPulang),
			}
		}
		result = append(result, item)
	}
	return result, nil
}

func (r *PostgresRepository) PutManual(ctx context.Context, schoolID, userID, staffID int64, date time.Time, input ManualInput) (DailyRow, error) {
	var result DailyRow
	err := database.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		q := r.queries.WithTx(tx)
		// Recap verification and QR scans acquire the school lock in the same order.
		if _, err := q.LockRecapSchool(ctx, schoolID); err != nil {
			return err
		}
		if _, err := q.LockManualStaffAttendanceTarget(ctx, db.LockManualStaffAttendanceTargetParams{
			SchoolID: schoolID, UserID: userID, StaffID: staffID,
		}); err != nil {
			return err
		}
		locked, err := q.StaffQRPeriodLocked(ctx, db.StaffQRPeriodLockedParams{SchoolID: schoolID, StaffID: staffID, Tanggal: date})
		if err != nil {
			return err
		}
		if locked {
			return ErrPeriodLocked
		}
		rows, err := listDaily(ctx, q, schoolID, date, &staffID)
		if err != nil {
			return err
		}
		if len(rows) == 0 {
			return ErrNotFound
		}
		current := rows[0]
		if a := current.Attendance; a != nil && a.Method == "manual" && a.Status == input.Status && sameNote(a.Note, input.Note) {
			result = current
			return nil
		}
		if input.Revision == nil || current.Revision != *input.Revision {
			return ErrConflict
		}
		updated, err := q.PutManualStaffAttendance(ctx, db.PutManualStaffAttendanceParams{
			SchoolID: schoolID, StaffID: staffID, Tanggal: date,
			Status: input.Status, Keterangan: input.Note, CorrectedBy: userID, ExpectedRevision: current.Revision,
		})
		if err != nil {
			return err
		}
		if updated != 1 {
			return ErrConflict
		}
		rows, err = listDaily(ctx, q, schoolID, date, &staffID)
		if err != nil {
			return err
		}
		if len(rows) == 0 {
			return ErrNotFound
		}
		result = rows[0]
		return nil
	})
	if database.IsNotFound(err) {
		return DailyRow{}, ErrNotFound
	}
	return result, err
}

func (r *PostgresRepository) ListPersonal(ctx context.Context, schoolID, userID int64, start, end time.Time) ([]Record, error) {
	if _, err := r.queries.FindActiveStaffForSchool(ctx, db.FindActiveStaffForSchoolParams{SchoolID: schoolID, UserID: userID}); err != nil {
		if database.IsNotFound(err) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	rows, err := r.queries.ListPersonalStaffAttendance(ctx, db.ListPersonalStaffAttendanceParams{
		SchoolID: schoolID, UserID: userID, StartsOn: start, EndsBefore: end,
	})
	if err != nil {
		return nil, err
	}
	result := make([]Record, 0, len(rows))
	for _, row := range rows {
		result = append(result, Record{
			Date: row.Tanggal.Format(time.DateOnly), Status: row.Status, Method: row.Metode,
			Note: row.Keterangan, CheckIn: nullableTime(row.JamMasuk), CheckOut: nullableTime(row.JamPulang),
		})
	}
	return result, nil
}

func nullableTime(value pgtype.Timestamptz) *time.Time {
	if !value.Valid {
		return nil
	}
	return &value.Time
}

func sameNote(a, b *string) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}
