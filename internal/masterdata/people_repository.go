package masterdata

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ghalitsar-coder/backend-ifter/internal/db"
	"github.com/ghalitsar-coder/backend-ifter/internal/platform/database"
)

type PeoplePostgresRepository struct {
	pool    *pgxpool.Pool
	queries *db.Queries
}

func NewPeoplePostgresRepository(pool *pgxpool.Pool) *PeoplePostgresRepository {
	return &PeoplePostgresRepository{pool: pool, queries: db.New(pool)}
}

func (r *PeoplePostgresRepository) ListStudents(ctx context.Context, schoolID int64) ([]Student, error) {
	rows, err := r.queries.ListSchoolMasterStudents(ctx, db.ListSchoolMasterStudentsParams{SchoolID: &schoolID})
	if err != nil {
		return nil, fmt.Errorf("list school students: %w", err)
	}
	students := make([]Student, 0, len(rows))
	for _, row := range rows {
		students = append(students, masterStudent(row))
	}
	return students, nil
}

func (r *PeoplePostgresRepository) ListStaff(ctx context.Context, schoolID int64) ([]Staff, error) {
	rows, err := r.queries.ListSchoolMasterStaff(ctx, db.ListSchoolMasterStaffParams{SchoolID: schoolID})
	if err != nil {
		return nil, fmt.Errorf("list school staff: %w", err)
	}
	staff := make([]Staff, 0, len(rows))
	for _, row := range rows {
		staff = append(staff, masterStaff(row))
	}
	return staff, nil
}

func (r *PeoplePostgresRepository) ResetStaffPassword(ctx context.Context, schoolID, staffID, expectedAuthVersion int64, passwordHash string) (Staff, error) {
	var result Staff
	err := database.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		count, err := q.ResetSchoolMasterStaffPassword(ctx, db.ResetSchoolMasterStaffPasswordParams{
			PasswordHash: passwordHash, StaffID: staffID, SchoolID: schoolID, ExpectedAuthVersion: expectedAuthVersion,
		})
		if err != nil {
			return err
		}
		rows, err := q.ListSchoolMasterStaff(ctx, db.ListSchoolMasterStaffParams{SchoolID: schoolID, StaffID: &staffID})
		if err != nil {
			return err
		}
		if len(rows) != 1 || !rows[0].IsActive {
			return ErrNotFound
		}
		if _, err := normalizeStaffRoles(rows[0].Roles); err != nil {
			return ErrNotFound
		}
		if count != 1 {
			return ErrConflict
		}
		result = masterStaff(rows[0])
		return nil
	})
	if err != nil {
		return Staff{}, fmt.Errorf("reset school staff password: %w", err)
	}
	return result, nil
}

func (r *PeoplePostgresRepository) UpdateStaffAccess(ctx context.Context, schoolID, staffID int64, in StaffAccessInput) (Staff, error) {
	var result Staff
	err := database.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		userID, err := q.LockSchoolStaffAccess(ctx, db.LockSchoolStaffAccessParams{SchoolID: schoolID, StaffID: staffID})
		if database.IsNotFound(err) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		readStaff := func() (Staff, error) {
			rows, err := q.ListSchoolMasterStaff(ctx, db.ListSchoolMasterStaffParams{SchoolID: schoolID, StaffID: &staffID})
			if err != nil {
				return Staff{}, err
			}
			if len(rows) != 1 {
				return Staff{}, ErrNotFound
			}
			return masterStaff(rows[0]), nil
		}
		current, err := readStaff()
		if err != nil {
			return err
		}
		if _, err := normalizeStaffRoles(current.Roles); err != nil {
			return ErrNotFound
		}
		if current.AuthVersion != in.ExpectedAuthVersion || !current.IsActive {
			return ErrConflict
		}
		if in.Deactivate {
			if err := q.DeactivateStaffUser(ctx, userID); err != nil {
				return err
			}
			if err := q.DeactivateStaffProfile(ctx, staffID); err != nil {
				return err
			}
		} else if !slices.Equal(current.Roles, in.Roles) {
			// The role-removal trigger rotates auth_version, including for an expansion of access.
			if err := q.ClearStaffAccessRoles(ctx, userID); err != nil {
				return err
			}
			count, err := q.GrantSchoolMasterStaffRoles(ctx, db.GrantSchoolMasterStaffRolesParams{SchoolID: schoolID, UserID: userID, RoleCodes: in.Roles})
			if err != nil {
				return err
			}
			if count != int64(len(in.Roles)) {
				return ErrInvalidRelation
			}
		}
		result, err = readStaff()
		return err
	})
	if err != nil {
		return Staff{}, fmt.Errorf("update staff access: %w", err)
	}
	return result, nil
}

func (r *PeoplePostgresRepository) CreateStudent(ctx context.Context, schoolID int64, in StudentInput, date time.Time) (Student, error) {
	var created Student
	err := database.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		if err := lockMasterEnrollmentClass(ctx, q, schoolID, in.ClassID, date); err != nil {
			return err
		}
		id, err := q.CreateSchoolMasterStudent(ctx, db.CreateSchoolMasterStudentParams{
			SchoolID: &schoolID, Nis: &in.NIS, Nisn: in.NISN, Nama: in.Nama,
			JenisKelamin: in.JenisKelamin, NoHpOrtu: in.NoHPOrtu,
		})
		if err != nil {
			return err
		}
		if err := addMasterEnrollment(ctx, q, schoolID, id, in.ClassID, date); err != nil {
			return err
		}
		created, err = readMasterStudent(ctx, q, schoolID, id)
		return err
	})
	if err != nil {
		return Student{}, fmt.Errorf("create school student and enrollment: %w", mapPeopleWriteError(err))
	}
	return created, nil
}

func (r *PeoplePostgresRepository) UpdateStudent(ctx context.Context, schoolID, studentID int64, in StudentUpdateInput) (Student, error) {
	var result Student
	err := database.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		if _, err := q.LockSchoolMasterStudent(ctx, db.LockSchoolMasterStudentParams{
			StudentID: studentID, SchoolID: &schoolID,
		}); database.IsNotFound(err) {
			return ErrNotFound
		} else if err != nil {
			return err
		}
		nis := in.NIS
		count, err := q.UpdateSchoolMasterStudent(ctx, db.UpdateSchoolMasterStudentParams{
			StudentID: studentID, SchoolID: &schoolID, Nis: &nis, Nisn: in.NISN, Nama: in.Nama,
			JenisKelamin: in.JenisKelamin, NoHpOrtu: in.NoHPOrtu,
		})
		if err != nil {
			return err
		}
		if count != 1 {
			return ErrConflict
		}
		result, err = readMasterStudent(ctx, q, schoolID, studentID)
		return err
	})
	if err != nil {
		return Student{}, fmt.Errorf("update school student: %w", mapPeopleWriteError(err))
	}
	return result, nil
}

func (r *PeoplePostgresRepository) DeactivateStudent(ctx context.Context, schoolID, studentID int64) (Student, error) {
	var result Student
	err := database.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		if _, err := q.LockSchoolMasterStudent(ctx, db.LockSchoolMasterStudentParams{
			StudentID: studentID, SchoolID: &schoolID,
		}); database.IsNotFound(err) {
			return ErrNotFound
		} else if err != nil {
			return err
		}
		if _, err := q.CloseSchoolMasterStudentEnrollments(ctx, db.CloseSchoolMasterStudentEnrollmentsParams{
			Status: "keluar", StudentID: studentID, SchoolID: &schoolID,
		}); err != nil {
			return err
		}
		count, err := q.DeactivateSchoolMasterStudent(ctx, db.DeactivateSchoolMasterStudentParams{
			StudentID: studentID, SchoolID: &schoolID,
		})
		if err != nil {
			return err
		}
		if count != 1 {
			return ErrConflict
		}
		result, err = readMasterStudent(ctx, q, schoolID, studentID)
		return err
	})
	if err != nil {
		return Student{}, fmt.Errorf("deactivate school student: %w", mapPeopleWriteError(err))
	}
	return result, nil
}

func (r *PeoplePostgresRepository) ChangeEnrollment(ctx context.Context, schoolID, studentID int64, in EnrollmentInput, date time.Time) (Student, error) {
	var result Student
	err := database.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		err := changeMasterEnrollment(ctx, q, schoolID, studentID, in, date)
		if err != nil {
			return err
		}
		result, err = readMasterStudent(ctx, q, schoolID, studentID)
		return err
	})
	if err != nil {
		return Student{}, fmt.Errorf("change school student enrollment: %w", mapPeopleWriteError(err))
	}
	return result, nil
}

func changeMasterEnrollment(ctx context.Context, q *db.Queries, schoolID, studentID int64, in EnrollmentInput, date time.Time) error {
	// An ordinary row update lock serializes two administrators reassigning
	// this student and remains compatible with attendance's foreign-key reads.
	if _, err := q.LockSchoolMasterStudent(ctx, db.LockSchoolMasterStudentParams{
		StudentID: studentID, SchoolID: &schoolID,
	}); err != nil {
		if database.IsNotFound(err) {
			return ErrNotFound
		}
		return err
	}
	current, err := q.GetSchoolMasterStudentEnrollment(ctx, db.GetSchoolMasterStudentEnrollmentParams{
		StudentID: studentID, SchoolID: &schoolID,
	})
	if err != nil && !database.IsNotFound(err) {
		return err
	}
	hasCurrent := err == nil
	if hasCurrent && current.ClassID == in.ClassID && current.TglMasuk.Equal(date) {
		// Replaying the same move succeeds even when the original expected
		// class has now been retired.
		return nil
	}
	if hasCurrent != (in.ExpectedClassID != nil) ||
		(hasCurrent && (*in.ExpectedClassID != current.ClassID || current.ClassID == in.ClassID)) {
		return ErrConflict
	}
	if hasCurrent && date.Before(current.TglMasuk) {
		return ErrInvalidRelation
	}
	if err := lockMasterEnrollmentClass(ctx, q, schoolID, in.ClassID, date); err != nil {
		return err
	}
	if hasCurrent {
		rows, err := q.CloseSchoolMasterStudentEnrollment(ctx, db.CloseSchoolMasterStudentEnrollmentParams{
			EnrollmentID: current.ID, SchoolID: &schoolID,
		})
		if err != nil {
			return err
		}
		if rows != 1 {
			return ErrConflict
		}
	}
	// An archived class/student pair conflicts rather than rewriting the old
	// enrollment date. The transaction then restores the current assignment.
	return addMasterEnrollment(ctx, q, schoolID, studentID, in.ClassID, date)
}

func (r *PeoplePostgresRepository) CreateStaff(ctx context.Context, schoolID int64, in StaffInput, passwordHash string) (Staff, error) {
	var created Staff
	err := database.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		userID, err := q.CreateSchoolMasterStaffUser(ctx, db.CreateSchoolMasterStaffUserParams{
			SchoolID: schoolID, Username: in.Username, PasswordHash: passwordHash,
		})
		if err != nil {
			return err
		}
		staffID, err := q.CreateSchoolMasterStaffProfile(ctx, db.CreateSchoolMasterStaffProfileParams{
			SchoolID: schoolID, UserID: userID, Nama: in.Nama, Nip: in.NIP, Jabatan: in.Jabatan, NoHp: in.NoHP,
		})
		if err != nil {
			return err
		}
		granted, err := q.GrantSchoolMasterStaffRoles(ctx, db.GrantSchoolMasterStaffRolesParams{
			SchoolID: schoolID, UserID: userID, RoleCodes: in.Roles,
		})
		if err != nil {
			return err
		}
		if granted != int64(len(in.Roles)) {
			return ErrInvalidRelation
		}
		rows, err := q.ListSchoolMasterStaff(ctx, db.ListSchoolMasterStaffParams{SchoolID: schoolID, StaffID: &staffID})
		if err != nil {
			return err
		}
		if len(rows) != 1 {
			return ErrNotFound
		}
		created = masterStaff(rows[0])
		return nil
	})
	if err != nil {
		return Staff{}, fmt.Errorf("provision school staff: %w", mapPeopleWriteError(err))
	}
	return created, nil
}

func (r *PeoplePostgresRepository) UpdateStaffProfile(ctx context.Context, schoolID, staffID int64, in StaffProfileInput) (Staff, error) {
	var result Staff
	err := database.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		count, err := q.UpdateSchoolMasterStaffProfile(ctx, db.UpdateSchoolMasterStaffProfileParams{
			StaffID: staffID, SchoolID: schoolID, Nama: in.Nama, Nip: in.NIP, Jabatan: in.Jabatan, NoHp: in.NoHP,
		})
		if err != nil {
			return err
		}
		if count != 1 {
			return ErrNotFound
		}
		rows, err := q.ListSchoolMasterStaff(ctx, db.ListSchoolMasterStaffParams{SchoolID: schoolID, StaffID: &staffID})
		if err != nil {
			return err
		}
		if len(rows) != 1 {
			return ErrNotFound
		}
		result = masterStaff(rows[0])
		return nil
	})
	if err != nil {
		return Staff{}, fmt.Errorf("update school staff profile: %w", mapPeopleWriteError(err))
	}
	return result, nil
}

func lockMasterEnrollmentClass(ctx context.Context, q *db.Queries, schoolID, classID int64, date time.Time) error {
	_, err := q.LockMasterEnrollmentClass(ctx, db.LockMasterEnrollmentClassParams{
		SchoolID: schoolID, ClassID: classID, TglMasuk: date,
	})
	if database.IsNotFound(err) {
		return ErrInvalidRelation
	}
	return err
}

func addMasterEnrollment(ctx context.Context, q *db.Queries, schoolID, studentID, classID int64, date time.Time) error {
	rows, err := q.AddSchoolMasterStudentEnrollment(ctx, db.AddSchoolMasterStudentEnrollmentParams{
		SchoolID: &schoolID, StudentID: studentID, ClassID: classID, TglMasuk: date,
	})
	if err != nil {
		return err
	}
	if rows != 1 {
		return ErrInvalidRelation
	}
	return nil
}

func readMasterStudent(ctx context.Context, q *db.Queries, schoolID, studentID int64) (Student, error) {
	rows, err := q.ListSchoolMasterStudents(ctx, db.ListSchoolMasterStudentsParams{
		SchoolID: &schoolID, StudentID: &studentID,
	})
	if err != nil {
		return Student{}, err
	}
	if len(rows) != 1 {
		return Student{}, ErrNotFound
	}
	return masterStudent(rows[0]), nil
}

func masterStudent(row db.ListSchoolMasterStudentsRow) Student {
	student := Student{
		ID: row.ID, NIS: row.Nis, NISN: row.Nisn, Nama: row.Nama,
		JenisKelamin: row.JenisKelamin, NoHPOrtu: row.NoHpOrtu, IsActive: row.IsActive,
	}
	if row.ClassID != 0 {
		student.ClassID = &row.ClassID
		student.TglMasuk = &row.TglMasuk
	}
	return student
}

func masterStaff(row db.ListSchoolMasterStaffRow) Staff {
	return Staff{
		ID: row.ID, Username: row.Username, Nama: row.Nama, NIP: row.Nip, Jabatan: row.Jabatan,
		NoHP: row.NoHp, Roles: row.Roles, IsActive: row.IsActive,
		AuthVersion: row.AuthVersion,
	}
}

func mapPeopleWriteError(err error) error {
	switch {
	case database.IsUniqueViolation(err):
		return ErrConflict
	case database.IsForeignKeyViolation(err):
		return ErrInvalidRelation
	default:
		return err
	}
}
