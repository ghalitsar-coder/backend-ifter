package recap

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ghalitsar-coder/backend-ifter/internal/db"
	"github.com/ghalitsar-coder/backend-ifter/internal/platform/database"
)

type Repository interface {
	ListTeacherAttendanceSessions(ctx context.Context, schoolID int64, month, year *int16) ([]TeacherAttendanceSession, error)
	GenerateStudentRecaps(ctx context.Context, schoolID int64, month, year int16) error
	ListStudentRecaps(ctx context.Context, schoolID int64, month, year int16) ([]StudentRecap, error)
	ListStudentRecapsLive(ctx context.Context, schoolID int64, month, year int16, scope StudentReadScope) ([]StudentRecap, error)
	ListStudentDailyAttendances(ctx context.Context, studentID, schoolID int64, month, year int16, scope StudentReadScope) ([]StudentDailyAttendance, error)
	StudentRecapStatus(ctx context.Context, id, schoolID int64) (string, error)
	VerifyStudentRecap(ctx context.Context, id, schoolID, userID int64, revision string) (Verification, error)
	GenerateStaffRecaps(ctx context.Context, schoolID int64, month, year int16) error
	ListStaffRecaps(ctx context.Context, schoolID int64, month, year int16) ([]StaffRecap, error)
	StaffRecapStatus(ctx context.Context, id, schoolID int64) (string, error)
	VerifyStaffRecap(ctx context.Context, id, schoolID, userID int64, revision string) (Verification, error)
}

type PostgresRepository struct {
	queries *db.Queries
	pool    *pgxpool.Pool
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{queries: db.New(pool), pool: pool}
}

func (r *PostgresRepository) GenerateStudentRecaps(ctx context.Context, schoolID int64, month, year int16) error {
	ready, err := r.queries.GenerateStudentAttendanceRecaps(ctx, db.GenerateStudentAttendanceRecapsParams{
		Bulan: month, Tahun: year, SchoolID: schoolID,
	})
	if err == nil && !ready {
		return ErrNoAttendance
	}
	return err
}

func (r *PostgresRepository) ListStudentRecaps(ctx context.Context, schoolID int64, month, year int16) ([]StudentRecap, error) {
	rows, err := r.queries.ListStudentAttendanceRecaps(ctx, db.ListStudentAttendanceRecapsParams{
		SchoolID: schoolID, Bulan: month, Tahun: year,
	})
	if err != nil {
		return nil, err
	}

	items := make([]StudentRecap, 0, len(rows))
	for _, row := range rows {
		items = append(items, StudentRecap{
			ID: row.ID, StudentID: row.StudentID, StudentName: row.StudentName,
			ClassID: row.ClassID, ClassName: row.ClassName, Month: row.Bulan,
			Year: row.Tahun, TotalHadir: row.TotalHadir, TotalSakit: row.TotalSakit,
			TotalIzin: row.TotalIzin, TotalAlpa: row.TotalAlpa,
			TotalScheduled: row.TotalDijadwalkan, TotalMissing: row.TotalBelumTercatat, SourceRevision: row.SourceRevision,
			AttendanceRate: row.PersentaseHadir, Status: row.StatusKunci,
			VerifiedBy: row.VerifiedBy, CreatedAt: row.CreatedAt,
		})
	}
	return items, nil
}

// ListStudentRecapsLive reads daily rosters and finalized marks; verified recaps keep their snapshot.
func (r *PostgresRepository) ListStudentRecapsLive(ctx context.Context, schoolID int64, month, year int16, scope StudentReadScope) ([]StudentRecap, error) {
	rows, err := r.queries.ListStudentAttendanceRecapsLive(ctx, db.ListStudentAttendanceRecapsLiveParams{
		SchoolID: schoolID, Bulan: month, Tahun: year, TeacherUserID: scope.TeacherUserID,
	})
	if err != nil {
		return nil, err
	}

	items := make([]StudentRecap, 0, len(rows))
	for _, row := range rows {
		items = append(items, StudentRecap{
			ID: row.ID, StudentID: row.StudentID, StudentName: row.StudentName,
			ClassID: row.ClassID, ClassName: row.ClassName, Month: row.Bulan,
			Year: row.Tahun, TotalHadir: row.TotalHadir, TotalSakit: row.TotalSakit,
			TotalIzin: row.TotalIzin, TotalAlpa: row.TotalAlpa,
			TotalScheduled: row.TotalDijadwalkan, TotalMissing: row.TotalBelumTercatat, SourceRevision: row.SourceRevision,
			AttendanceRate: row.PersentaseHadir, Status: row.StatusKunci,
			VerifiedBy: row.VerifiedBy, CreatedAt: row.CreatedAt,
		})
	}
	return items, nil
}

// ListStudentDailyAttendances returns the per-day rows of one student inside a period.
func (r *PostgresRepository) ListStudentDailyAttendances(ctx context.Context, studentID, schoolID int64, month, year int16, scope StudentReadScope) ([]StudentDailyAttendance, error) {
	rows, err := r.queries.ListStudentDailyAttendances(ctx, db.ListStudentDailyAttendancesParams{
		StudentID: studentID, SchoolID: schoolID, Bulan: month, Tahun: year,
		TeacherUserID: scope.TeacherUserID, ClassID: scope.ClassID, ClassSubjectID: scope.ClassSubjectID,
	})
	if err != nil {
		return nil, err
	}

	items := make([]StudentDailyAttendance, 0, len(rows))
	for _, row := range rows {
		items = append(items, StudentDailyAttendance{
			Tanggal: row.Tanggal.Format("2006-01-02"), Status: row.Status, Keterangan: row.Keterangan,
			SessionID: row.SessionID, ClassID: row.ClassID, ClassSubjectID: row.ClassSubjectID,
			IsLocked: row.IsLocked, PeriodLocked: row.PeriodLocked, Revision: row.Revision,
		})
	}
	return items, nil
}

// StudentRecapStatus reports the lock state of one recap row inside the school scope.
func (r *PostgresRepository) StudentRecapStatus(ctx context.Context, id, schoolID int64) (string, error) {
	return r.queries.StudentAttendanceRecapStatus(ctx, db.StudentAttendanceRecapStatusParams{
		ID: id, SchoolID: schoolID,
	})
}

func (r *PostgresRepository) VerifyStudentRecap(ctx context.Context, id, schoolID, userID int64, revision string) (Verification, error) {
	var result Verification
	err := database.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		qtx := r.queries.WithTx(tx)
		if _, err := qtx.LockStudentRecapClass(ctx, db.LockStudentRecapClassParams{ID: id, SchoolID: schoolID}); err != nil {
			return err
		}
		row, err := qtx.VerifyStudentAttendanceRecap(ctx, db.VerifyStudentAttendanceRecapParams{
			ID: id, SchoolID: schoolID, UserID: &userID, SourceRevision: revision,
		})
		if err != nil {
			return err
		}
		result = Verification{ID: row.ID, Status: row.StatusKunci, VerifiedBy: row.VerifiedBy}
		return nil
	})
	if err != nil {
		return Verification{}, err
	}
	return result, nil
}

func (r *PostgresRepository) GenerateStaffRecaps(ctx context.Context, schoolID int64, month, year int16) error {
	_, err := r.queries.GenerateStaffAttendanceRecaps(ctx, db.GenerateStaffAttendanceRecapsParams{
		Bulan: month, Tahun: year, SchoolID: schoolID,
	})
	return err
}

func (r *PostgresRepository) ListStaffRecaps(ctx context.Context, schoolID int64, month, year int16) ([]StaffRecap, error) {
	rows, err := r.queries.ListStaffAttendanceRecaps(ctx, db.ListStaffAttendanceRecapsParams{
		SchoolID: schoolID, Bulan: month, Tahun: year,
	})
	if err != nil {
		return nil, err
	}
	items := make([]StaffRecap, 0, len(rows))
	for _, row := range rows {
		items = append(items, StaffRecap{
			ID: row.ID, StaffID: row.StaffID, StaffName: row.StaffName, NIP: row.Nip,
			Month: row.Bulan, Year: row.Tahun, TotalWorkdays: row.TotalHariKerja,
			TotalHadir: row.TotalHadir, TotalTerlambat: row.TotalTerlambat,
			TotalIzin: row.TotalIzin, TotalSakit: row.TotalSakit, TotalAlpa: row.TotalAlpa,
			TotalMissing: row.TotalBelumTercatat, SourceRevision: row.SourceRevision,
			AttendanceRate: row.PersentaseHadir, Status: row.StatusKunci,
			VerifiedBy: row.VerifiedBy, CreatedAt: row.CreatedAt,
		})
	}
	return items, nil
}

func (r *PostgresRepository) StaffRecapStatus(ctx context.Context, id, schoolID int64) (string, error) {
	return r.queries.StaffAttendanceRecapStatus(ctx, db.StaffAttendanceRecapStatusParams{
		ID: id, SchoolID: schoolID,
	})
}

func (r *PostgresRepository) VerifyStaffRecap(ctx context.Context, id, schoolID, userID int64, revision string) (Verification, error) {
	var result Verification
	err := database.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		qtx := r.queries.WithTx(tx)
		if _, err := qtx.LockRecapSchool(ctx, schoolID); err != nil {
			return err
		}
		period, err := qtx.StaffAttendanceRecapPeriod(ctx, db.StaffAttendanceRecapPeriodParams{ID: id, SchoolID: schoolID})
		if err != nil {
			return err
		}
		if _, err := qtx.GenerateStaffAttendanceRecaps(ctx, db.GenerateStaffAttendanceRecapsParams{
			Bulan: period.Bulan, Tahun: period.Tahun, SchoolID: schoolID,
		}); err != nil {
			return err
		}
		row, err := qtx.VerifyStaffAttendanceRecap(ctx, db.VerifyStaffAttendanceRecapParams{
			ID: id, SchoolID: schoolID, UserID: &userID, SourceRevision: revision,
		})
		if err != nil {
			return err
		}
		result = Verification{ID: row.ID, Status: row.StatusKunci, VerifiedBy: row.VerifiedBy}
		return nil
	})
	if err != nil {
		return Verification{}, err
	}
	return result, nil
}

func (r *PostgresRepository) ListTeacherAttendanceSessions(ctx context.Context, schoolID int64, month, year *int16) ([]TeacherAttendanceSession, error) {
	rows, err := r.queries.ListTeacherAttendanceSessions(ctx, db.ListTeacherAttendanceSessionsParams{SchoolID: schoolID, Bulan: month, Tahun: year})
	if err != nil {
		return nil, err
	}
	items := make([]TeacherAttendanceSession, 0, len(rows))
	for _, row := range rows {
		items = append(items, TeacherAttendanceSession{
			SessionID: row.SessionID, Tanggal: row.Tanggal.Format("2006-01-02"), Month: row.Bulan, Year: row.Tahun,
			ClassID: row.ClassID, ClassName: row.ClassName, TeacherID: row.TeacherID, TeacherName: row.TeacherName,
			SubjectName: "Presensi Harian", IsLocked: true, TotalRecorded: row.TotalRecorded,
			TotalHadir: row.TotalHadir, TotalSakit: row.TotalSakit, TotalIzin: row.TotalIzin, TotalAlpa: row.TotalAlpa,
		})
	}
	return items, nil
}
