package masterdata

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ghalitsar-coder/backend-ifter/internal/db"
	"github.com/ghalitsar-coder/backend-ifter/internal/platform/database"
)

type AcademicRepository struct {
	pool    *pgxpool.Pool
	queries *db.Queries
}

func NewAcademicRepository(pool *pgxpool.Pool) *AcademicRepository {
	return &AcademicRepository{pool: pool, queries: db.New(pool)}
}

func (r *AcademicRepository) Overview(ctx context.Context, schoolID int64) (AcademicOverview, error) {
	raw, err := r.queries.MasterAcademicOverview(ctx, schoolID)
	if err != nil {
		return AcademicOverview{}, academicDatabaseError(err)
	}
	var overview AcademicOverview
	if err := json.Unmarshal([]byte(raw), &overview); err != nil {
		return AcademicOverview{}, fmt.Errorf("decode academic overview: %w", err)
	}
	return overview, nil
}

func (r *AcademicRepository) CreateAcademicYear(ctx context.Context, schoolID int64, in AcademicYearInput, starts, ends time.Time) (AcademicYear, error) {
	return writeAcademic(ctx, r, schoolID, func(q *db.Queries) (AcademicYear, error) {
		row, err := q.InsertMasterAcademicYear(ctx, db.InsertMasterAcademicYearParams{
			SchoolID: schoolID, Nama: in.Nama, Semester: in.Semester, TglMulai: starts, TglSelesai: ends,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return AcademicYear{}, fmt.Errorf("%w: term dates overlap", ErrConflict)
		}
		return mapAcademicYear(row), err
	})
}

func (r *AcademicRepository) ActivateAcademicYear(ctx context.Context, schoolID, id int64) (AcademicYear, error) {
	return writeAcademic(ctx, r, schoolID, func(q *db.Queries) (AcademicYear, error) {
		row, err := q.MasterAcademicYearByID(ctx, db.MasterAcademicYearByIDParams{ID: id, SchoolID: schoolID})
		if err != nil || row.IsActive {
			return mapAcademicYear(row), err
		}
		if err := q.DeactivateOtherMasterAcademicYears(ctx, db.DeactivateOtherMasterAcademicYearsParams{ID: id, SchoolID: schoolID}); err != nil {
			return AcademicYear{}, err
		}
		row, err = q.ActivateMasterAcademicYear(ctx, db.ActivateMasterAcademicYearParams{ID: id, SchoolID: schoolID})
		return mapAcademicYear(row), err
	})
}

func (r *AcademicRepository) CreateClass(ctx context.Context, schoolID int64, in ClassInput) (Class, error) {
	return writeAcademic(ctx, r, schoolID, func(q *db.Queries) (Class, error) {
		row, err := q.InsertMasterClass(ctx, db.InsertMasterClassParams{
			SchoolID: schoolID, AcademicYearID: in.AcademicYearID, NamaKelas: in.NamaKelas, Tingkat: in.Tingkat,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return Class{}, ErrInvalidRelation
		}
		return mapClass(row), err
	})
}

func (r *AcademicRepository) SetHomeroom(ctx context.Context, schoolID, classID int64, staffID *int64, onlyIfEmpty bool) (Class, error) {
	return writeAcademic(ctx, r, schoolID, func(q *db.Queries) (Class, error) {
		current, err := q.MasterClassByID(ctx, db.MasterClassByIDParams{ID: classID, SchoolID: schoolID})
		if err != nil {
			return Class{}, err
		}
		if staffID != nil {
			if err := requireAcademicTeacher(ctx, q, schoolID, *staffID); err != nil {
				return Class{}, err
			}
		}
		if current.WaliKelasID == staffID || (current.WaliKelasID != nil && staffID != nil && *current.WaliKelasID == *staffID) {
			return mapClass(current), nil
		}
		if onlyIfEmpty && current.WaliKelasID != nil {
			return Class{}, ErrConflict
		}
		row, err := q.SetMasterClassHomeroom(ctx, db.SetMasterClassHomeroomParams{ID: classID, SchoolID: schoolID, StaffID: staffID})
		return mapClass(row), err
	})
}

func (r *AcademicRepository) CreateSubject(ctx context.Context, schoolID int64, in SubjectInput) (Subject, error) {
	return writeAcademic(ctx, r, schoolID, func(q *db.Queries) (Subject, error) {
		row, err := q.InsertMasterSubject(ctx, db.InsertMasterSubjectParams{SchoolID: schoolID, Kode: in.Kode, Nama: in.Nama})
		return Subject{ID: row.ID, Kode: row.Kode, Nama: row.Nama}, err
	})
}

func (r *AcademicRepository) AssignSubject(ctx context.Context, schoolID, classID, subjectID, teacherID int64, onlyIfEmpty bool) (SubjectAssignment, error) {
	return writeAcademic(ctx, r, schoolID, func(q *db.Queries) (SubjectAssignment, error) {
		if _, err := q.MasterClassByID(ctx, db.MasterClassByIDParams{ID: classID, SchoolID: schoolID}); err != nil {
			return SubjectAssignment{}, err
		}
		if err := requireAcademicTeacher(ctx, q, schoolID, teacherID); err != nil {
			return SubjectAssignment{}, err
		}
		if onlyIfEmpty {
			teacher, err := q.MasterAssignmentTeacher(ctx, db.MasterAssignmentTeacherParams{ClassID: classID, SubjectID: subjectID, SchoolID: schoolID})
			if err == nil && teacher != teacherID {
				return SubjectAssignment{}, ErrConflict
			}
			if err != nil && !errors.Is(err, pgx.ErrNoRows) {
				return SubjectAssignment{}, err
			}
		}
		row, err := q.UpsertMasterSubjectAssignment(ctx, db.UpsertMasterSubjectAssignmentParams{
			ClassID: classID, SubjectID: subjectID, TeacherID: teacherID, SchoolID: schoolID,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return SubjectAssignment{}, ErrInvalidRelation
		}
		return SubjectAssignment{ID: row.ID, ClassID: row.ClassID, SubjectID: row.SubjectID, TeacherID: row.TeacherID}, err
	})
}

func (r *AcademicRepository) CreateHoliday(ctx context.Context, schoolID int64, in HolidayInput, date time.Time) (Holiday, error) {
	return writeAcademic(ctx, r, schoolID, func(q *db.Queries) (Holiday, error) {
		year, err := q.MasterAcademicYearByID(ctx, db.MasterAcademicYearByIDParams{ID: in.AcademicYearID, SchoolID: schoolID})
		if errors.Is(err, pgx.ErrNoRows) {
			return Holiday{}, ErrInvalidRelation
		}
		if err != nil {
			return Holiday{}, err
		}
		if date.Before(year.TglMulai) || date.After(year.TglSelesai) {
			return Holiday{}, ErrInvalidRelation
		}
		locked, err := q.MasterStaffRecapMonthLocked(ctx, db.MasterStaffRecapMonthLockedParams{SchoolID: schoolID, Tanggal: date})
		if err != nil {
			return Holiday{}, err
		}
		if locked {
			return Holiday{}, ErrPeriodLocked
		}
		row, err := q.InsertMasterHoliday(ctx, db.InsertMasterHolidayParams{
			SchoolID: schoolID, AcademicYearID: in.AcademicYearID, Tanggal: date, Keterangan: in.Keterangan, Jenis: in.Jenis,
		})
		return Holiday{ID: row.ID, AcademicYearID: row.AcademicYearID, Tanggal: row.Tanggal.Format(time.DateOnly), Keterangan: row.Keterangan, Jenis: row.Jenis}, err
	})
}

func requireAcademicTeacher(ctx context.Context, q *db.Queries, schoolID, staffID int64) error {
	eligible, err := q.MasterEligibleTeacher(ctx, db.MasterEligibleTeacherParams{SchoolID: schoolID, StaffID: staffID})
	if err != nil {
		return err
	}
	if !eligible {
		return ErrInvalidRelation
	}
	return nil
}

func writeAcademic[T any](ctx context.Context, r *AcademicRepository, schoolID int64, write func(*db.Queries) (T, error)) (T, error) {
	var result T
	err := database.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		q := r.queries.WithTx(tx)
		if _, err := q.LockRecapSchool(ctx, schoolID); err != nil {
			return err
		}
		var err error
		result, err = write(q)
		return err
	})
	if err != nil {
		var empty T
		return empty, academicDatabaseError(err)
	}
	return result, nil
}

func academicDatabaseError(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505":
			return ErrConflict
		case "23503":
			return ErrInvalidRelation
		}
	}
	return err
}

func mapAcademicYear(row db.AcademicYear) AcademicYear {
	return AcademicYear{ID: row.ID, Nama: row.Nama, Semester: row.Semester, TglMulai: row.TglMulai.Format(time.DateOnly), TglSelesai: row.TglSelesai.Format(time.DateOnly), IsActive: row.IsActive}
}

func mapClass(row db.Class) Class {
	return Class{ID: row.ID, AcademicYearID: row.AcademicYearID, NamaKelas: row.NamaKelas, Tingkat: row.Tingkat, WaliKelasID: row.WaliKelasID}
}
