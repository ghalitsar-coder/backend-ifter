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

func (r *AcademicRepository) UpdateClass(ctx context.Context, schoolID, classID int64, in ClassUpdateInput) (Class, error) {
	return writeAcademic(ctx, r, schoolID, func(q *db.Queries) (Class, error) {
		row, err := q.UpdateMasterClass(ctx, db.UpdateMasterClassParams{
			ID: classID, SchoolID: schoolID, NamaKelas: in.NamaKelas, Tingkat: in.Tingkat,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return Class{}, ErrNotFound
		}
		return mapClass(row), err
	})
}

// DeleteClass deactivates a class once it is empty and untouched by attendance or discipline
// records. Hard-deleting is impossible: most relations reference classes with ON DELETE RESTRICT.
func (r *AcademicRepository) DeleteClass(ctx context.Context, schoolID, classID int64) (Class, error) {
	return writeAcademic(ctx, r, schoolID, func(q *db.Queries) (Class, error) {
		occupied, err := q.MasterClassHasActiveStudents(ctx, classID)
		if err != nil {
			return Class{}, err
		}
		if occupied {
			return Class{}, ErrConflict
		}
		activity, err := q.MasterClassHasActivity(ctx, classID)
		if err != nil {
			return Class{}, err
		}
		if activity {
			return Class{}, ErrConflict
		}
		row, err := q.DeactivateMasterClass(ctx, db.DeactivateMasterClassParams{ID: classID, SchoolID: schoolID})
		if errors.Is(err, pgx.ErrNoRows) {
			return Class{}, ErrNotFound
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
		return mapSubject(row), err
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
		if !year.IsActive {
			// Only the active period is writable; past terms stay an archive.
			return Holiday{}, ErrInvalidRelation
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

// UpdateAcademicYear rewrites the period dates. A term that overlaps another
// non-demo period is rejected as a conflict, matching the create path.
func (r *AcademicRepository) UpdateAcademicYear(ctx context.Context, schoolID, id int64, in AcademicYearInput, starts, ends time.Time) (AcademicYear, error) {
	return writeAcademic(ctx, r, schoolID, func(q *db.Queries) (AcademicYear, error) {
		row, err := q.UpdateMasterAcademicYear(ctx, db.UpdateMasterAcademicYearParams{
			ID: id, SchoolID: schoolID, Nama: in.Nama, Semester: in.Semester, TglMulai: starts, TglSelesai: ends,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return AcademicYear{}, ErrConflict
		}
		return mapAcademicYear(row), err
	})
}

// DeleteAcademicYear removes an archived period. The active period and any
// period that still owns classes are refused with a conflict.
func (r *AcademicRepository) DeleteAcademicYear(ctx context.Context, schoolID, id int64) (AcademicYear, error) {
	return writeAcademic(ctx, r, schoolID, func(q *db.Queries) (AcademicYear, error) {
		current, err := q.MasterAcademicYearByID(ctx, db.MasterAcademicYearByIDParams{ID: id, SchoolID: schoolID})
		if errors.Is(err, pgx.ErrNoRows) {
			return AcademicYear{}, ErrNotFound
		}
		if err != nil {
			return AcademicYear{}, err
		}
		if current.IsActive {
			return AcademicYear{}, ErrConflict
		}
		occupied, err := q.MasterAcademicYearHasClasses(ctx, id)
		if err != nil {
			return AcademicYear{}, err
		}
		if occupied {
			return AcademicYear{}, ErrConflict
		}
		row, err := q.DeleteMasterAcademicYear(ctx, db.DeleteMasterAcademicYearParams{ID: id, SchoolID: schoolID})
		if errors.Is(err, pgx.ErrNoRows) {
			return AcademicYear{}, ErrNotFound
		}
		return mapAcademicYear(row), err
	})
}

// UpdateSubject edits a subject owned by this school. Shared subjects
// (school_id NULL) are read-only for every school.
func (r *AcademicRepository) UpdateSubject(ctx context.Context, schoolID, id int64, in SubjectUpdateInput) (Subject, error) {
	return writeAcademic(ctx, r, schoolID, func(q *db.Queries) (Subject, error) {
		row, err := q.UpdateMasterSubject(ctx, db.UpdateMasterSubjectParams{
			ID: id, SchoolID: &schoolID, Kode: in.Kode, Nama: in.Nama, IsActive: in.IsActive,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return Subject{}, ErrNotFound
		}
		return mapSubject(row), err
	})
}

// DeleteAssignment detaches a subject teacher from a class. Attendance
// sessions that already reference the assignment block the removal.
func (r *AcademicRepository) DeleteAssignment(ctx context.Context, schoolID, classID, subjectID int64) (SubjectAssignment, error) {
	return writeAcademic(ctx, r, schoolID, func(q *db.Queries) (SubjectAssignment, error) {
		if _, err := q.MasterClassByID(ctx, db.MasterClassByIDParams{ID: classID, SchoolID: schoolID}); err != nil {
			return SubjectAssignment{}, err
		}
		current, err := q.MasterClassAssignment(ctx, db.MasterClassAssignmentParams{
			ClassID: classID, SubjectID: subjectID, SchoolID: schoolID,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return SubjectAssignment{}, ErrNotFound
		}
		if err != nil {
			return SubjectAssignment{}, err
		}
		used, err := q.MasterAssignmentHasSessions(ctx, &current.ID)
		if err != nil {
			return SubjectAssignment{}, err
		}
		if used {
			return SubjectAssignment{}, ErrConflict
		}
		row, err := q.DeleteMasterSubjectAssignment(ctx, db.DeleteMasterSubjectAssignmentParams{
			ID: current.ID, SchoolID: schoolID,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return SubjectAssignment{}, ErrNotFound
		}
		return SubjectAssignment{
			ID: row.ID, ClassID: row.ClassID, SubjectID: row.SubjectID, TeacherID: row.TeacherID,
		}, err
	})
}

// UpdateHoliday keeps the same period and locked-month rules as the create path.
func (r *AcademicRepository) UpdateHoliday(ctx context.Context, schoolID, id int64, in HolidayInput, date time.Time) (Holiday, error) {
	return writeAcademic(ctx, r, schoolID, func(q *db.Queries) (Holiday, error) {
		existing, err := q.MasterHolidayByID(ctx, db.MasterHolidayByIDParams{ID: id, SchoolID: schoolID})
		if errors.Is(err, pgx.ErrNoRows) {
			return Holiday{}, ErrNotFound
		}
		if err != nil {
			return Holiday{}, err
		}
		locked, err := q.MasterStaffRecapMonthLocked(ctx, db.MasterStaffRecapMonthLockedParams{SchoolID: schoolID, Tanggal: date})
		if err != nil {
			return Holiday{}, err
		}
		if locked {
			return Holiday{}, ErrPeriodLocked
		}
		row, err := q.UpdateMasterHoliday(ctx, db.UpdateMasterHolidayParams{
			ID: id, SchoolID: schoolID, Tanggal: date, Keterangan: in.Keterangan, Jenis: in.Jenis,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			// The date left the period's range or the period is no longer active.
			return Holiday{}, ErrInvalidRelation
		}
		if err != nil {
			return Holiday{}, err
		}
		if row.AcademicYearID != existing.AcademicYearID {
			return Holiday{}, ErrInvalidRelation
		}
		return Holiday{
			ID: row.ID, AcademicYearID: row.AcademicYearID, Tanggal: row.Tanggal.Format(time.DateOnly),
			Keterangan: row.Keterangan, Jenis: row.Jenis,
		}, nil
	})
}

func (r *AcademicRepository) DeleteHoliday(ctx context.Context, schoolID, id int64) (Holiday, error) {
	return writeAcademic(ctx, r, schoolID, func(q *db.Queries) (Holiday, error) {
		existing, err := q.MasterHolidayByID(ctx, db.MasterHolidayByIDParams{ID: id, SchoolID: schoolID})
		if errors.Is(err, pgx.ErrNoRows) {
			return Holiday{}, ErrNotFound
		}
		if err != nil {
			return Holiday{}, err
		}
		locked, err := q.MasterStaffRecapMonthLocked(ctx, db.MasterStaffRecapMonthLockedParams{SchoolID: schoolID, Tanggal: existing.Tanggal})
		if err != nil {
			return Holiday{}, err
		}
		if locked {
			return Holiday{}, ErrPeriodLocked
		}
		row, err := q.DeleteMasterHoliday(ctx, db.DeleteMasterHolidayParams{ID: id, SchoolID: schoolID})
		if errors.Is(err, pgx.ErrNoRows) {
			return Holiday{}, ErrInvalidRelation
		}
		if err != nil {
			return Holiday{}, err
		}
		return Holiday{
			ID: row.ID, AcademicYearID: row.AcademicYearID, Tanggal: row.Tanggal.Format(time.DateOnly),
			Keterangan: row.Keterangan, Jenis: row.Jenis,
		}, nil
	})
}

func (r *AcademicRepository) UpdateSchool(ctx context.Context, schoolID int64, in SchoolUpdateInput) (AcademicSchool, error) {
	var result AcademicSchool
	err := database.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		q := r.queries.WithTx(tx)
		if _, err := q.LockRecapSchool(ctx, schoolID); err != nil {
			return err
		}
		row, err := q.UpdateMasterSchool(ctx, db.UpdateMasterSchoolParams{
			SchoolID: schoolID, Nama: in.Nama, Jenjang: in.Jenjang, TimeZone: in.TimeZone,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		result = AcademicSchool{ID: row.ID, Nama: row.Nama, Jenjang: row.Jenjang, TimeZone: row.TimeZone}
		return nil
	})
	if err != nil {
		return AcademicSchool{}, academicDatabaseError(err)
	}
	return result, nil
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

func mapSubject(row db.Subject) Subject {
	return Subject{
		ID: row.ID, Kode: row.Kode, Nama: row.Nama,
		IsActive: row.IsActive, IsShared: row.SchoolID == nil,
	}
}
