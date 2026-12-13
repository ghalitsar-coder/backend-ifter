package attendance

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ghalitsar-coder/backend-ifter/internal/db"
	"github.com/ghalitsar-coder/backend-ifter/internal/platform/database"
)

// Repository is the persistence contract the service depends on. Tests use a
// fake; production uses PostgresRepository.
type Repository interface {
	StaffIDByUserID(ctx context.Context, userID, schoolID int64) (int64, error)
	CanRecord(ctx context.Context, staffID, classID, schoolID int64, classSubjectID *int64) (bool, error)
	ClassInSchool(ctx context.Context, classID, schoolID int64) (bool, error)
	CreateSession(ctx context.Context, classID, recordedBy, schoolID int64, classSubjectID *int64, tanggal time.Time) (Session, error)
	GetSession(ctx context.Context, id, schoolID int64) (Session, error)
	ListAttendances(ctx context.Context, sessionID, schoolID int64) ([]Attendance, error)
	RecordAttendances(ctx context.Context, schoolID int64, session Session, attendances []AttendanceInput) ([]Attendance, error)
	LockSession(ctx context.Context, schoolID int64, session Session) (Session, error)
	HomeroomStudents(context.Context, int64, int64) ([]HomeroomStudent, error)
	ListClasses(ctx context.Context, schoolID int64, staffID *int64) ([]Class, error)
}

type PostgresRepository struct {
	pool    *pgxpool.Pool
	queries *db.Queries
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool, queries: db.New(pool)}
}

func (r *PostgresRepository) StaffIDByUserID(ctx context.Context, userID, schoolID int64) (int64, error) {
	return r.queries.StaffIDForAttendanceActor(ctx, db.StaffIDForAttendanceActorParams{UserID: userID, SchoolID: schoolID})
}

func (r *PostgresRepository) CanRecord(ctx context.Context, staffID, classID, schoolID int64, classSubjectID *int64) (bool, error) {
	return r.queries.CanRecordAttendance(ctx, db.CanRecordAttendanceParams{
		ClassID:        classID,
		SchoolID:       schoolID,
		ClassSubjectID: classSubjectID,
		StaffID:        staffID,
	})
}

func (r *PostgresRepository) ClassInSchool(ctx context.Context, classID, schoolID int64) (bool, error) {
	return r.queries.ClassInSchool(ctx, db.ClassInSchoolParams{ClassID: classID, SchoolID: schoolID})
}

func (r *PostgresRepository) CreateSession(ctx context.Context, classID, recordedBy, schoolID int64, classSubjectID *int64, tanggal time.Time) (Session, error) {
	var result db.AttendanceSession
	err := database.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		queries := db.New(tx)
		if _, err := queries.LockAttendanceClass(ctx, db.LockAttendanceClassParams{ClassID: classID, SchoolID: schoolID}); err != nil {
			return err
		}
		var err error
		result, err = queries.FindAttendanceSessionByDate(ctx, db.FindAttendanceSessionByDateParams{
			ClassID: classID, ClassSubjectID: classSubjectID, Tanggal: tanggal,
		})
		if !database.IsNotFound(err) {
			return err
		}
		if err := checkWritablePeriod(ctx, queries, classID, schoolID, tanggal); err != nil {
			return err
		}
		if classSubjectID != nil {
			valid, err := queries.ClassHasAttendanceSubject(ctx, db.ClassHasAttendanceSubjectParams{
				ClassID: classID, SchoolID: schoolID, SubjectID: *classSubjectID,
			})
			if err != nil {
				return err
			}
			if !valid {
				return ErrInvalidSubject
			}
		}
		result, err = queries.CreateAttendanceSession(ctx, db.CreateAttendanceSessionParams{
			ClassID: classID, ClassSubjectID: classSubjectID, RecordedBy: recordedBy, Tanggal: tanggal,
		})
		if err != nil {
			return err
		}
		populated, err := queries.AttendanceRosterPopulated(ctx, result.ID)
		if err == nil && !populated {
			return ErrEmptyRoster
		}
		return err
	})
	if err != nil {
		return Session{}, err
	}
	return toSession(result), nil
}

func (r *PostgresRepository) GetSession(ctx context.Context, id, schoolID int64) (Session, error) {
	row, err := r.queries.GetAttendanceSession(ctx, db.GetAttendanceSessionParams{ID: id, SchoolID: schoolID})
	if err != nil {
		return Session{}, err
	}
	return toSession(row), nil
}

func (r *PostgresRepository) ListAttendances(ctx context.Context, sessionID, schoolID int64) ([]Attendance, error) {
	return listAttendances(ctx, r.queries, sessionID, schoolID)
}

func listAttendances(ctx context.Context, queries *db.Queries, sessionID, schoolID int64) ([]Attendance, error) {
	rows, err := queries.ListSessionAttendances(ctx, db.ListSessionAttendancesParams{SessionID: sessionID, SchoolID: schoolID})
	if err != nil {
		return nil, err
	}
	attendances := make([]Attendance, 0, len(rows))
	for _, row := range rows {
		attendances = append(attendances, Attendance{
			StudentID:      row.StudentID,
			NIS:            row.Nis,
			Nama:           row.Nama,
			Status:         row.Status,
			Keterangan:     row.Keterangan,
			Revision:       row.Revision,
			ApprovedLetter: row.ApprovedLetter,
		})
	}
	return attendances, nil
}

// RecordAttendances applies the batch if every supplied row still has the
// expected revision. The class lock serializes it with recap verification.
func (r *PostgresRepository) RecordAttendances(ctx context.Context, schoolID int64, session Session, attendances []AttendanceInput) ([]Attendance, error) {
	var rows []Attendance
	err := database.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		queries := db.New(tx)
		actual, err := lockSessionForMutation(ctx, queries, session, schoolID)
		if err != nil {
			return err
		}
		if actual.IsLocked {
			return ErrLocked
		}
		if err := checkWritablePeriod(ctx, queries, actual.ClassID, schoolID, actual.Tanggal); err != nil {
			return err
		}
		ids := make([]int64, 0, len(attendances))
		for _, entry := range attendances {
			ids = append(ids, entry.StudentID)
		}
		enrolled, err := queries.CountAttendanceRosterStudents(ctx, db.CountAttendanceRosterStudentsParams{
			SessionID: actual.ID, StudentIds: ids,
		})
		if err != nil {
			return err
		}
		if enrolled != int64(len(ids)) {
			return ErrStudentNotEnrolled
		}
		for _, entry := range attendances {
			if err := recordAttendance(ctx, queries, actual.ID, entry); err != nil {
				return err
			}
		}
		rows, err = listAttendances(ctx, queries, actual.ID, schoolID)
		return err
	})
	return rows, err
}

func recordAttendance(ctx context.Context, queries *db.Queries, sessionID int64, entry AttendanceInput) error {
	if entry.Revision == nil || *entry.Revision < 0 {
		return ErrInvalidRevision
	}
	var affected int64
	var err error
	if *entry.Revision == 0 {
		affected, err = queries.InsertStudentAttendance(ctx, db.InsertStudentAttendanceParams{
			SessionID: sessionID, StudentID: entry.StudentID, Status: entry.Status, Keterangan: entry.Keterangan,
		})
	} else {
		affected, err = queries.UpdateStudentAttendanceAtRevision(ctx, db.UpdateStudentAttendanceAtRevisionParams{
			SessionID: sessionID, StudentID: entry.StudentID, Status: entry.Status, Keterangan: entry.Keterangan,
			ExpectedRevision: *entry.Revision,
		})
	}
	if err != nil {
		return err
	}
	if affected != 1 {
		return ErrConflict
	}
	return nil
}

func (r *PostgresRepository) LockSession(ctx context.Context, schoolID int64, session Session) (Session, error) {
	var row db.AttendanceSession
	err := database.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		queries := db.New(tx)
		var err error
		row, err = lockSessionForMutation(ctx, queries, session, schoolID)
		if err != nil || row.IsLocked {
			return err
		}
		if err := checkWritablePeriod(ctx, queries, row.ClassID, schoolID, row.Tanggal); err != nil {
			return err
		}
		ready, err := queries.AttendanceSessionReadyToLock(ctx, row.ID)
		if err != nil {
			return err
		}
		if ready == nil || !*ready {
			return ErrIncomplete
		}
		row, err = queries.LockAttendanceSession(ctx, row.ID)
		return err
	})
	if err != nil {
		return Session{}, err
	}
	return toSession(row), nil
}

func lockSessionForMutation(ctx context.Context, queries *db.Queries, session Session, schoolID int64) (db.AttendanceSession, error) {
	if _, err := queries.LockAttendanceClass(ctx, db.LockAttendanceClassParams{ClassID: session.ClassID, SchoolID: schoolID}); err != nil {
		return db.AttendanceSession{}, err
	}
	return queries.GetAttendanceSessionForMutation(ctx, db.GetAttendanceSessionForMutationParams{
		ID: session.ID, ClassID: session.ClassID, SchoolID: schoolID,
	})
}

func checkWritablePeriod(ctx context.Context, queries *db.Queries, classID, schoolID int64, tanggal time.Time) error {
	allowed, err := queries.ClassAttendanceDateAllowed(ctx, db.ClassAttendanceDateAllowedParams{ClassID: classID, SchoolID: schoolID, Tanggal: tanggal})
	if err != nil {
		return err
	}
	if !allowed {
		return ErrDateOutsidePeriod
	}
	locked, err := queries.ClassAttendanceMonthLocked(ctx, db.ClassAttendanceMonthLockedParams{ClassID: classID, SchoolID: schoolID, Tanggal: tanggal})
	if err != nil {
		return err
	}
	if locked {
		return ErrRecapLocked
	}
	return nil
}

func (r *PostgresRepository) ListClasses(ctx context.Context, schoolID int64, staffID *int64) ([]Class, error) {
	rows, err := r.queries.ListActiveClasses(ctx, db.ListActiveClassesParams{SchoolID: schoolID, StaffID: staffID})
	if err != nil {
		return nil, err
	}
	classes := make([]Class, 0, len(rows))
	for _, row := range rows {
		classes = append(classes, Class{
			ID:        row.ID,
			NamaKelas: row.NamaKelas,
			Tingkat:   int(row.Tingkat),
			WaliKelas: row.WaliKelas,
		})
	}
	return classes, nil
}

func toSession(row db.AttendanceSession) Session {
	return Session{
		ID:             row.ID,
		ClassID:        row.ClassID,
		ClassSubjectID: row.ClassSubjectID,
		RecordedBy:     row.RecordedBy,
		Tanggal:        Date(row.Tanggal),
		IsLocked:       row.IsLocked,
		CreatedAt:      row.CreatedAt,
	}
}

func (r *PostgresRepository) HomeroomStudents(ctx context.Context, schoolID, userID int64) ([]HomeroomStudent, error) {
	rows, err := r.queries.ListHomeroomStudents(ctx, db.ListHomeroomStudentsParams{SchoolID: schoolID, UserID: userID})
	if err != nil {
		return nil, err
	}
	out := make([]HomeroomStudent, 0, len(rows))
	for _, row := range rows {
		out = append(out, HomeroomStudent{ID: row.ID, Name: row.Nama, NIS: row.Nis, NISN: row.Nisn, ClassID: row.ClassID, ClassName: row.NamaKelas})
	}
	return out, nil
}
