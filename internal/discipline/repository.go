package discipline

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ghalitsar-coder/backend-ifter/internal/db"
	"github.com/ghalitsar-coder/backend-ifter/internal/platform/database"
)

type Repository interface {
	StaffIDByUserID(ctx context.Context, userID int64) (int64, error)
	ClassInSchool(ctx context.Context, classID, schoolID int64) (bool, error)
	StudentInSchool(ctx context.Context, studentID, schoolID int64) (bool, error)

	ListViolationTypes(ctx context.Context, schoolID int64, includeInactive bool) ([]ViolationType, error)
	GetViolationTypeByID(ctx context.Context, id, schoolID int64) (ViolationType, error)
	CreateViolationType(ctx context.Context, schoolID int64, in UpsertViolationTypeInput, isActive bool) (ViolationType, error)
	UpdateViolationType(ctx context.Context, schoolID, id int64, in UpsertViolationTypeInput, isActive bool) (ViolationType, error)
	DeleteViolationType(ctx context.Context, schoolID, id int64) error

	RecordViolation(ctx context.Context, schoolID int64, in RecordViolationInput, poin int32, tanggal time.Time) (StudentViolation, error)
	ListViolations(ctx context.Context, schoolID int64, filter ListViolationsFilter) ([]StudentViolation, error)
	UpdateViolation(ctx context.Context, schoolID, id int64, in UpdateViolationInput, poin int32, tanggal time.Time) (StudentViolation, error)
	UpdateFollowup(ctx context.Context, schoolID, id int64, followup string) (StudentViolation, error)
	DeleteViolation(ctx context.Context, schoolID, id int64) error

	GetStudentSummary(ctx context.Context, schoolID, studentID int64) (StudentSummary, error)
	ListSchoolStudents(ctx context.Context, schoolID int64, classID *int64) ([]SchoolStudent, error)
	ListWatchlist(ctx context.Context, schoolID, minPoints int64, teacherUserID *int64) ([]WatchlistStudent, error)

	CreateInspectionWithViolations(ctx context.Context, schoolID, inspectorID int64, in CreateInspectionInput, tanggal time.Time, defaultPoints map[int64]int32) (DisciplineInspection, error)
	ListInspections(ctx context.Context, schoolID int64, filter ListInspectionsFilter) ([]DisciplineInspection, error)
	UpdateInspection(ctx context.Context, schoolID, id int64, in UpdateInspectionInput, tanggal time.Time, defaultPoints map[int64]int32) (DisciplineInspection, error)
	DeleteInspection(ctx context.Context, schoolID, id int64) error
	ListClassStudents(ctx context.Context, schoolID, classID int64) ([]ClassStudent, error)

	ListCounselingRecords(ctx context.Context, schoolID int64, filter ListCounselingFilter) ([]CounselingRecord, error)
	CreateCounselingRecord(ctx context.Context, schoolID int64, counselorID *int64, in CreateCounselingInput, tanggal time.Time) (CounselingRecord, error)
	UpdateCounselingRecord(ctx context.Context, schoolID, id int64, in UpdateCounselingInput, tanggal time.Time) (CounselingRecord, error)
	DeleteCounselingRecord(ctx context.Context, schoolID, id, expectedRevision int64) error

	ListParentSummons(ctx context.Context, schoolID int64, filter ListSummonsFilter) ([]ParentSummons, error)
	CreateParentSummons(ctx context.Context, schoolID int64, createdBy *int64, in CreateParentSummonsInput, tanggalSurat, jadwal time.Time) (ParentSummons, error)
	UpdateParentSummons(ctx context.Context, schoolID, id int64, in UpdateParentSummonsInput, tanggalSurat, jadwal time.Time) (ParentSummons, error)
	UpdateParentSummonsStatus(ctx context.Context, schoolID, id int64, status string, catatanHasil *string) (ParentSummons, error)
	DeleteParentSummons(ctx context.Context, schoolID, id int64) error
}

type PostgresRepository struct {
	pool    *pgxpool.Pool
	queries *db.Queries
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool, queries: db.New(pool)}
}

func mapPGError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && (pgErr.Code == "23505" || pgErr.Code == "23503") {
		return ErrConflict
	}
	return err
}

func (r *PostgresRepository) StaffIDByUserID(ctx context.Context, userID int64) (int64, error) {
	return r.queries.StaffIDByUserID(ctx, userID)
}

func (r *PostgresRepository) ClassInSchool(ctx context.Context, classID, schoolID int64) (bool, error) {
	return r.queries.ClassInSchool(ctx, db.ClassInSchoolParams{ClassID: classID, SchoolID: schoolID})
}

func (r *PostgresRepository) StudentInSchool(ctx context.Context, studentID, schoolID int64) (bool, error) {
	return r.queries.StudentInSchool(ctx, db.StudentInSchoolParams{StudentID: studentID, SchoolID: schoolID})
}

func mapViolationType(row db.ViolationType) ViolationType {
	return ViolationType{
		ID:          row.ID,
		SchoolID:    row.SchoolID,
		Kode:        row.Kode,
		Nama:        row.Nama,
		Kategori:    row.Kategori,
		PoinDefault: row.PoinDefault,
		IsActive:    row.IsActive,
		CreatedAt:   row.CreatedAt,
	}
}

func (r *PostgresRepository) ListViolationTypes(ctx context.Context, schoolID int64, includeInactive bool) ([]ViolationType, error) {
	rows, err := r.queries.ListViolationTypes(ctx, db.ListViolationTypesParams{
		SchoolID:        schoolID,
		IncludeInactive: includeInactive,
	})
	if err != nil {
		return nil, err
	}
	res := make([]ViolationType, 0, len(rows))
	for _, row := range rows {
		res = append(res, mapViolationType(row))
	}
	return res, nil
}

func (r *PostgresRepository) GetViolationTypeByID(ctx context.Context, id, schoolID int64) (ViolationType, error) {
	row, err := r.queries.GetViolationTypeByID(ctx, db.GetViolationTypeByIDParams{
		ID:       id,
		SchoolID: schoolID,
	})
	if err != nil {
		return ViolationType{}, mapPGError(err)
	}
	return mapViolationType(row), nil
}

func (r *PostgresRepository) CreateViolationType(ctx context.Context, schoolID int64, in UpsertViolationTypeInput, isActive bool) (ViolationType, error) {
	row, err := r.queries.CreateViolationType(ctx, db.CreateViolationTypeParams{
		SchoolID:    schoolID,
		Kode:        in.Kode,
		Nama:        in.Nama,
		Kategori:    in.Kategori,
		PoinDefault: in.PoinDefault,
		IsActive:    isActive,
	})
	if err != nil {
		return ViolationType{}, mapPGError(err)
	}
	return mapViolationType(row), nil
}

func (r *PostgresRepository) UpdateViolationType(ctx context.Context, schoolID, id int64, in UpsertViolationTypeInput, isActive bool) (ViolationType, error) {
	row, err := r.queries.UpdateViolationType(ctx, db.UpdateViolationTypeParams{
		Kode:        in.Kode,
		Nama:        in.Nama,
		Kategori:    in.Kategori,
		PoinDefault: in.PoinDefault,
		IsActive:    isActive,
		ID:          id,
		SchoolID:    schoolID,
	})
	if err != nil {
		return ViolationType{}, mapPGError(err)
	}
	return mapViolationType(row), nil
}

func (r *PostgresRepository) DeleteViolationType(ctx context.Context, schoolID, id int64) error {
	count, err := r.queries.CountStudentViolationsByType(ctx, db.CountStudentViolationsByTypeParams{
		ViolationTypeID: id,
		SchoolID:        schoolID,
	})
	if err != nil {
		return err
	}
	if count > 0 {
		return ErrConflict
	}
	affected, err := r.queries.DeleteViolationType(ctx, db.DeleteViolationTypeParams{
		ID:       id,
		SchoolID: schoolID,
	})
	if err != nil {
		return mapPGError(err)
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

func getViolationDetail(ctx context.Context, q *db.Queries, schoolID, id int64) (StudentViolation, error) {
	it, err := q.GetStudentViolationByID(ctx, db.GetStudentViolationByIDParams{
		ID:       id,
		SchoolID: schoolID,
	})
	if err != nil {
		return StudentViolation{}, err
	}
	return StudentViolation{
		ID:                it.ID,
		SchoolID:          it.SchoolID,
		InspectionID:      it.InspectionID,
		StudentID:         it.StudentID,
		ViolationTypeID:   it.ViolationTypeID,
		Poin:              it.Poin,
		Keterangan:        it.Keterangan,
		TindakLanjut:      it.TindakLanjut,
		Tanggal:           Date(it.Tanggal),
		CreatedAt:         it.CreatedAt,
		NIS:               it.Nis,
		StudentName:       it.StudentName,
		NamaKelas:         it.NamaKelas,
		IncidentClassID:   it.IncidentClassID,
		IncidentGrade:     it.IncidentGrade,
		ViolationCode:     it.ViolationCode,
		ViolationName:     it.ViolationName,
		ViolationCategory: it.ViolationCategory,
	}, nil
}

func (r *PostgresRepository) RecordViolation(ctx context.Context, schoolID int64, in RecordViolationInput, poin int32, tanggal time.Time) (StudentViolation, error) {
	params := db.RecordStudentViolationParams{
		SchoolID:        schoolID,
		InspectionID:    in.InspectionID,
		StudentID:       in.StudentID,
		ViolationTypeID: in.ViolationTypeID,
		Poin:            poin,
		Keterangan:      in.Keterangan,
		TindakLanjut:    in.TindakLanjut,
		Tanggal:         tanggal,
	}
	var result StudentViolation
	err := database.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		qtx := r.queries.WithTx(tx)
		var classID *int64
		if in.InspectionID != nil {
			inspection, err := qtx.LockDisciplineInspection(ctx, db.LockDisciplineInspectionParams{ID: *in.InspectionID, SchoolID: schoolID})
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrInvalidInspection
			}
			if err != nil {
				return err
			}
			if !inspection.Tanggal.Equal(tanggal) {
				return ErrInvalidInspection
			}
			classID = &inspection.ClassID
		}
		enrolledClass, err := lockDisciplineStudentClass(ctx, qtx, schoolID, in.StudentID, classID, tanggal)
		if err != nil {
			return err
		}
		if in.InspectionID == nil {
			params.IncidentClassID = &enrolledClass
		}
		row, err := qtx.RecordStudentViolation(ctx, params)
		if err != nil {
			return err
		}
		result, err = getViolationDetail(ctx, qtx, schoolID, row.ID)
		return err
	})
	if err != nil {
		return StudentViolation{}, mapPGError(err)
	}
	return result, nil
}

func (r *PostgresRepository) ListViolations(ctx context.Context, schoolID int64, filter ListViolationsFilter) ([]StudentViolation, error) {
	rows, err := r.queries.ListStudentViolations(ctx, db.ListStudentViolationsParams{
		SchoolID:  schoolID,
		StudentID: filter.StudentID,
		ClassID:   filter.ClassID,
		Kategori:  filter.Kategori,
	})
	if err != nil {
		return nil, err
	}
	res := make([]StudentViolation, 0, len(rows))
	for _, row := range rows {
		res = append(res, StudentViolation{
			ID:                row.ID,
			SchoolID:          row.SchoolID,
			InspectionID:      row.InspectionID,
			StudentID:         row.StudentID,
			ViolationTypeID:   row.ViolationTypeID,
			Poin:              row.Poin,
			Keterangan:        row.Keterangan,
			TindakLanjut:      row.TindakLanjut,
			Tanggal:           Date(row.Tanggal),
			CreatedAt:         row.CreatedAt,
			NIS:               row.Nis,
			StudentName:       row.StudentName,
			NamaKelas:         row.NamaKelas,
			IncidentClassID:   row.IncidentClassID,
			IncidentGrade:     row.IncidentGrade,
			ViolationCode:     row.ViolationCode,
			ViolationName:     row.ViolationName,
			ViolationCategory: row.ViolationCategory,
		})
	}
	return res, nil
}

func (r *PostgresRepository) UpdateViolation(ctx context.Context, schoolID, id int64, in UpdateViolationInput, poin int32, tanggal time.Time) (StudentViolation, error) {
	var result StudentViolation
	err := database.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		qtx := r.queries.WithTx(tx)
		existing, err := qtx.GetStudentViolationByID(ctx, db.GetStudentViolationByIDParams{ID: id, SchoolID: schoolID})
		if err != nil {
			return err
		}
		if existing.InspectionID != nil {
			inspection, err := qtx.LockDisciplineInspection(ctx, db.LockDisciplineInspectionParams{ID: *existing.InspectionID, SchoolID: schoolID})
			if err != nil {
				return err
			}
			if !inspection.Tanggal.Equal(tanggal) {
				return ErrInvalidInspection
			}
		}
		if in.Poin == nil && existing.ViolationTypeID == in.ViolationTypeID {
			poin = existing.Poin
		}
		row, err := qtx.UpdateStudentViolation(ctx, db.UpdateStudentViolationParams{
			ViolationTypeID: in.ViolationTypeID,
			Poin:            poin,
			Keterangan:      in.Keterangan,
			TindakLanjut:    in.TindakLanjut,
			Tanggal:         tanggal,
			ID:              id,
			SchoolID:        schoolID,
		})
		if err != nil {
			return err
		}
		result, err = getViolationDetail(ctx, qtx, schoolID, row.ID)
		return err
	})
	if err != nil {
		return StudentViolation{}, mapPGError(err)
	}
	return result, nil
}

func (r *PostgresRepository) UpdateFollowup(ctx context.Context, schoolID, id int64, followup string) (StudentViolation, error) {
	var result StudentViolation
	err := database.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		qtx := r.queries.WithTx(tx)
		row, err := qtx.UpdateStudentViolationFollowup(ctx, db.UpdateStudentViolationFollowupParams{
			TindakLanjut: &followup,
			ID:           id,
			SchoolID:     schoolID,
		})
		if err != nil {
			return err
		}
		result, err = getViolationDetail(ctx, qtx, schoolID, row.ID)
		return err
	})
	if err != nil {
		return StudentViolation{}, mapPGError(err)
	}
	return result, nil
}

func (r *PostgresRepository) DeleteViolation(ctx context.Context, schoolID, id int64) error {
	affected, err := r.queries.DeleteStudentViolation(ctx, db.DeleteStudentViolationParams{
		ID:       id,
		SchoolID: schoolID,
	})
	if err != nil {
		return mapPGError(err)
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *PostgresRepository) GetStudentSummary(ctx context.Context, schoolID, studentID int64) (StudentSummary, error) {
	row, err := r.queries.GetStudentPointsSummary(ctx, db.GetStudentPointsSummaryParams{
		StudentID: studentID,
		SchoolID:  schoolID,
	})
	if err != nil {
		return StudentSummary{}, err
	}
	return StudentSummary{
		StudentID:      studentID,
		TotalPoints:    row.TotalPoints,
		TotalIncidents: row.TotalIncidents,
		StatusSP:       CalculateSPStatus(row.TotalPoints),
	}, nil
}

func (r *PostgresRepository) ListSchoolStudents(ctx context.Context, schoolID int64, classID *int64) ([]SchoolStudent, error) {
	rows, err := r.queries.ListSchoolStudents(ctx, db.ListSchoolStudentsParams{
		SchoolID: schoolID,
		ClassID:  classID,
	})
	if err != nil {
		return nil, err
	}
	res := make([]SchoolStudent, 0, len(rows))
	for _, row := range rows {
		res = append(res, SchoolStudent{
			ID:           row.ID,
			NIS:          row.Nis,
			Nama:         row.Nama,
			JenisKelamin: row.JenisKelamin,
			NoHpOrtu:     row.NoHpOrtu,
			ClassID:      row.ClassID,
			NamaKelas:    row.NamaKelas,
			Tingkat:      row.Tingkat,
		})
	}
	return res, nil
}

func (r *PostgresRepository) ListWatchlist(ctx context.Context, schoolID, minPoints int64, teacherUserID *int64) ([]WatchlistStudent, error) {
	rows, err := r.queries.ListStudentsWatchlist(ctx, db.ListStudentsWatchlistParams{
		SchoolID:      schoolID,
		MinPoints:     minPoints,
		TeacherUserID: teacherUserID,
	})
	if err != nil {
		return nil, err
	}
	res := make([]WatchlistStudent, 0, len(rows))
	for _, row := range rows {
		res = append(res, WatchlistStudent{
			StudentID:         row.StudentID,
			NIS:               row.Nis,
			StudentName:       row.StudentName,
			NoHpOrtu:          row.NoHpOrtu,
			ClassID:           row.ClassID,
			NamaKelas:         row.NamaKelas,
			TotalPoints:       row.TotalPoints,
			TotalIncidents:    row.TotalIncidents,
			LastViolationDate: Date(row.LastViolationDate),
			StatusSP:          CalculateSPStatus(row.TotalPoints),
		})
	}
	return res, nil
}

func (r *PostgresRepository) CreateInspectionWithViolations(ctx context.Context, schoolID, inspectorID int64, in CreateInspectionInput, tanggal time.Time, defaultPoints map[int64]int32) (DisciplineInspection, error) {
	var result DisciplineInspection
	err := database.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		qtx := r.queries.WithTx(tx)
		allowed, err := qtx.DisciplineInspectorInSchool(ctx, db.DisciplineInspectorInSchoolParams{StaffID: inspectorID, SchoolID: schoolID})
		if err != nil {
			return err
		}
		if !allowed {
			return ErrNotStaff
		}
		if _, err := qtx.LockDisciplineClassInSchool(ctx, db.LockDisciplineClassInSchoolParams{ClassID: in.ClassID, SchoolID: schoolID}); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrInvalidClass
			}
			return err
		}

		inspection, err := qtx.CreateDisciplineInspection(ctx, db.CreateDisciplineInspectionParams{
			SchoolID: schoolID, ClassID: in.ClassID, InspectorID: inspectorID,
			Tanggal: tanggal, JumlahDiperiksa: in.JumlahDiperiksa, Catatan: in.Catatan,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			id, err := qtx.FindDisciplineInspectionByClassDate(ctx, db.FindDisciplineInspectionByClassDateParams{ClassID: in.ClassID, Tanggal: tanggal, SchoolID: schoolID})
			if err != nil {
				return err
			}
			result, err = loadInspection(ctx, qtx, schoolID, id)
			if err != nil {
				return err
			}
			if !matchesInspectionRetry(result, in) {
				return ErrConflict
			}
			return nil
		}
		if err != nil {
			return err
		}
		if err := reconcileInspection(ctx, qtx, inspection, tanggal, nil, in.Violations, defaultPoints); err != nil {
			return err
		}
		result, err = loadInspection(ctx, qtx, schoolID, inspection.ID)
		return err
	})
	if err != nil {
		return DisciplineInspection{}, mapPGError(err)
	}
	return result, nil
}

type inspectionViolationKey struct {
	studentID       int64
	violationTypeID int64
}

func matchesInspectionRetry(existing DisciplineInspection, in CreateInspectionInput) bool {
	if existing.JumlahDiperiksa != in.JumlahDiperiksa || !equalOptionalNote(existing.Catatan, in.Catatan) {
		return false
	}
	saved := make(map[inspectionViolationKey]StudentViolation, len(existing.Violations))
	for _, v := range existing.Violations {
		saved[inspectionViolationKey{v.StudentID, v.ViolationTypeID}] = v
	}
	requested := make(map[inspectionViolationKey]struct{}, len(in.Violations))
	for _, item := range in.Violations {
		key := inspectionViolationKey{item.StudentID, item.ViolationTypeID}
		v, ok := saved[key]
		if !ok || (item.Poin != nil && *item.Poin != v.Poin) ||
			(item.Keterangan != nil && !equalOptionalNote(item.Keterangan, v.Keterangan)) {
			return false
		}
		requested[key] = struct{}{}
	}
	return len(saved) == len(requested)
}

func equalOptionalNote(a, b *string) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

func lockDisciplineStudentClass(ctx context.Context, q *db.Queries, schoolID, studentID int64, classID *int64, tanggal time.Time) (int64, error) {
	id, err := q.LockDisciplineStudentInSchool(ctx, db.LockDisciplineStudentInSchoolParams{
		StudentID: studentID, SchoolID: schoolID, ClassID: classID, Tanggal: tanggal,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, ErrInvalidStudent
	}
	return id, err
}

func reconcileInspection(ctx context.Context, q *db.Queries, inspection db.DisciplineInspection, tanggal time.Time, existing []StudentViolation, items []CreateInspectionViolationItem, defaultPoints map[int64]int32) error {
	known := make(map[inspectionViolationKey]StudentViolation, len(existing))
	for _, violation := range existing {
		known[inspectionViolationKey{violation.StudentID, violation.ViolationTypeID}] = violation
	}
	wanted := make(map[inspectionViolationKey]struct{}, len(items))
	additions := make([]CreateInspectionViolationItem, 0, len(items))
	noteUpdates := make([]struct {
		existing StudentViolation
		note     *string
	}, 0)
	for _, item := range items {
		key := inspectionViolationKey{item.StudentID, item.ViolationTypeID}
		if _, duplicate := wanted[key]; duplicate {
			continue
		}
		wanted[key] = struct{}{}
		if cur, exists := known[key]; exists {
			if item.Keterangan != nil {
				curNote := ""
				if cur.Keterangan != nil {
					curNote = strings.TrimSpace(*cur.Keterangan)
				}
				nextNote := strings.TrimSpace(*item.Keterangan)
				if nextNote != "" && nextNote != curNote {
					noteCopy := nextNote
					noteUpdates = append(noteUpdates, struct {
						existing StudentViolation
						note     *string
					}{existing: cur, note: &noteCopy})
				}
			}
			continue
		}
		if _, err := lockDisciplineStudentClass(ctx, q, inspection.SchoolID, item.StudentID, &inspection.ClassID, tanggal); err != nil {
			return err
		}
		additions = append(additions, item)
	}

	for _, upd := range noteUpdates {
		if _, err := q.UpdateStudentViolation(ctx, db.UpdateStudentViolationParams{
			ID:              upd.existing.ID,
			SchoolID:        inspection.SchoolID,
			ViolationTypeID: upd.existing.ViolationTypeID,
			Poin:            upd.existing.Poin,
			Keterangan:      upd.note,
			TindakLanjut:    upd.existing.TindakLanjut,
			Tanggal:         tanggal,
		}); err != nil {
			return err
		}
	}

	keptIDs := make([]int64, 0, len(existing))
	for _, violation := range existing {
		key := inspectionViolationKey{violation.StudentID, violation.ViolationTypeID}
		if _, keep := wanted[key]; items == nil || keep {
			keptIDs = append(keptIDs, violation.ID)
			continue
		}
		removed, err := q.RemoveUnfollowedInspectionViolation(ctx, db.RemoveUnfollowedInspectionViolationParams{
			ID: violation.ID, SchoolID: inspection.SchoolID, InspectionID: &inspection.ID,
		})
		if err != nil {
			return err
		}
		if removed == 0 {
			return ErrInspectionFollowup
		}
	}
	if len(keptIDs) > 0 && !inspection.Tanggal.Equal(tanggal) {
		if err := q.MoveInspectionViolationDates(ctx, db.MoveInspectionViolationDatesParams{Tanggal: tanggal, SchoolID: inspection.SchoolID, Ids: keptIDs}); err != nil {
			return err
		}
	}

	for _, item := range additions {
		poin := defaultPoints[item.ViolationTypeID]
		if item.Poin != nil {
			poin = *item.Poin
		}
		if _, err := q.RecordStudentViolation(ctx, db.RecordStudentViolationParams{
			SchoolID: inspection.SchoolID, InspectionID: &inspection.ID,
			StudentID: item.StudentID, ViolationTypeID: item.ViolationTypeID,
			Poin: poin, Keterangan: item.Keterangan, Tanggal: tanggal,
		}); err != nil {
			return err
		}
	}
	return nil
}

func loadInspection(ctx context.Context, q *db.Queries, schoolID, id int64) (DisciplineInspection, error) {
	detail, err := q.GetDisciplineInspection(ctx, db.GetDisciplineInspectionParams{ID: id, SchoolID: schoolID})
	if err != nil {
		return DisciplineInspection{}, err
	}
	list := []DisciplineInspection{{
		ID: detail.ID, SchoolID: detail.SchoolID, ClassID: detail.ClassID, InspectorID: detail.InspectorID,
		Tanggal: Date(detail.Tanggal), JumlahDiperiksa: detail.JumlahDiperiksa, Catatan: detail.Catatan,
		CreatedAt: detail.CreatedAt, NamaKelas: detail.NamaKelas, InspectorName: detail.InspectorName,
	}}
	if err := attachInspectionViolations(ctx, q, schoolID, list); err != nil {
		return DisciplineInspection{}, err
	}
	return list[0], nil
}

func attachInspectionViolations(ctx context.Context, q *db.Queries, schoolID int64, inspections []DisciplineInspection) error {
	if len(inspections) == 0 {
		return nil
	}
	ids := make([]int64, 0, len(inspections))
	idxMap := make(map[int64]int, len(inspections))
	for i := range inspections {
		inspections[i].Violations = []StudentViolation{}
		ids = append(ids, inspections[i].ID)
		idxMap[inspections[i].ID] = i
	}
	rows, err := q.ListViolationsByInspectionIDs(ctx, db.ListViolationsByInspectionIDsParams{
		SchoolID:      schoolID,
		InspectionIds: ids,
	})
	if err != nil {
		return err
	}
	for _, row := range rows {
		if row.InspectionID == nil {
			continue
		}
		idx, ok := idxMap[*row.InspectionID]
		if !ok {
			continue
		}
		inspections[idx].Violations = append(inspections[idx].Violations, StudentViolation{
			ID:                row.ID,
			SchoolID:          row.SchoolID,
			InspectionID:      row.InspectionID,
			StudentID:         row.StudentID,
			ViolationTypeID:   row.ViolationTypeID,
			Poin:              row.Poin,
			Keterangan:        row.Keterangan,
			TindakLanjut:      row.TindakLanjut,
			Tanggal:           Date(row.Tanggal),
			CreatedAt:         row.CreatedAt,
			NIS:               row.Nis,
			StudentName:       row.StudentName,
			NamaKelas:         &row.NamaKelas,
			IncidentClassID:   &row.IncidentClassID,
			IncidentGrade:     &row.IncidentGrade,
			ViolationCode:     row.ViolationCode,
			ViolationName:     row.ViolationName,
			ViolationCategory: row.ViolationCategory,
		})
	}
	return nil
}

func (r *PostgresRepository) ListInspections(ctx context.Context, schoolID int64, filter ListInspectionsFilter) ([]DisciplineInspection, error) {
	var pgDate pgtype.Date
	if filter.Tanggal != nil {
		pgDate = pgtype.Date{
			Time:  filter.Tanggal.Time(),
			Valid: true,
		}
	}
	rows, err := r.queries.ListDisciplineInspections(ctx, db.ListDisciplineInspectionsParams{
		SchoolID: schoolID,
		ClassID:  filter.ClassID,
		Tanggal:  pgDate,
	})
	if err != nil {
		return nil, err
	}
	res := make([]DisciplineInspection, 0, len(rows))
	for _, row := range rows {
		res = append(res, DisciplineInspection{
			ID:              row.ID,
			SchoolID:        row.SchoolID,
			ClassID:         row.ClassID,
			InspectorID:     row.InspectorID,
			Tanggal:         Date(row.Tanggal),
			JumlahDiperiksa: row.JumlahDiperiksa,
			Catatan:         row.Catatan,
			CreatedAt:       row.CreatedAt,
			NamaKelas:       row.NamaKelas,
			InspectorName:   row.InspectorName,
			Violations:      []StudentViolation{},
		})
	}
	if err := attachInspectionViolations(ctx, r.queries, schoolID, res); err != nil {
		return nil, err
	}
	return res, nil
}

func (r *PostgresRepository) UpdateInspection(ctx context.Context, schoolID, id int64, in UpdateInspectionInput, tanggal time.Time, defaultPoints map[int64]int32) (DisciplineInspection, error) {
	var result DisciplineInspection
	err := database.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		qtx := r.queries.WithTx(tx)
		current, err := qtx.LockDisciplineInspection(ctx, db.LockDisciplineInspectionParams{ID: id, SchoolID: schoolID})
		if err != nil {
			return err
		}
		existing, err := loadInspection(ctx, qtx, schoolID, id)
		if err != nil {
			return err
		}
		if in.Violations == nil {
			students := make(map[int64]struct{})
			for _, violation := range existing.Violations {
				students[violation.StudentID] = struct{}{}
			}
			if int64(in.JumlahDiperiksa) < int64(len(students)) {
				return ErrInvalidCheckedCount
			}
		}
		if err := reconcileInspection(ctx, qtx, current, tanggal, existing.Violations, in.Violations, defaultPoints); err != nil {
			return err
		}
		if _, err = qtx.UpdateDisciplineInspection(ctx, db.UpdateDisciplineInspectionParams{
			Tanggal: tanggal, JumlahDiperiksa: in.JumlahDiperiksa, Catatan: in.Catatan,
			ID: id, SchoolID: schoolID,
		}); err != nil {
			return err
		}
		result, err = loadInspection(ctx, qtx, schoolID, id)
		return err
	})
	if err != nil {
		return DisciplineInspection{}, mapPGError(err)
	}
	return result, nil
}

func (r *PostgresRepository) DeleteInspection(ctx context.Context, schoolID, id int64) error {
	affected, err := r.queries.DeleteDisciplineInspection(ctx, db.DeleteDisciplineInspectionParams{
		ID:       id,
		SchoolID: schoolID,
	})
	if err != nil {
		return mapPGError(err)
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *PostgresRepository) ListClassStudents(ctx context.Context, schoolID, classID int64) ([]ClassStudent, error) {
	rows, err := r.queries.ListClassStudentsForInspection(ctx, db.ListClassStudentsForInspectionParams{
		ClassID:  classID,
		SchoolID: schoolID,
	})
	if err != nil {
		return nil, err
	}
	res := make([]ClassStudent, 0, len(rows))
	for _, row := range rows {
		res = append(res, ClassStudent{
			ID:           row.ID,
			NIS:          row.Nis,
			Nama:         row.Nama,
			JenisKelamin: row.JenisKelamin,
			NamaKelas:    row.NamaKelas,
		})
	}
	return res, nil
}

func mapCounselingRow(row db.GetCounselingRecordRow) CounselingRecord {
	return CounselingRecord{
		ID:            row.ID,
		SchoolID:      row.SchoolID,
		StudentID:     row.StudentID,
		CounselorID:   row.CounselorID,
		Tanggal:       Date(row.Tanggal),
		Topik:         row.Topik,
		Catatan:       row.Catatan,
		TindakLanjut:  row.TindakLanjut,
		Status:        row.Status,
		CreatedAt:     row.CreatedAt,
		NIS:           row.Nis,
		StudentName:   row.StudentName,
		NamaKelas:     row.NamaKelas,
		CounselorName: row.CounselorName,
		Revision:      row.Revision,
	}
}

func (r *PostgresRepository) ListCounselingRecords(ctx context.Context, schoolID int64, filter ListCounselingFilter) ([]CounselingRecord, error) {
	rows, err := r.queries.ListCounselingRecords(ctx, db.ListCounselingRecordsParams{
		SchoolID:  schoolID,
		StudentID: filter.StudentID,
		Status:    filter.Status,
	})
	if err != nil {
		return nil, err
	}
	res := make([]CounselingRecord, 0, len(rows))
	for _, row := range rows {
		res = append(res, CounselingRecord{
			ID:            row.ID,
			SchoolID:      row.SchoolID,
			StudentID:     row.StudentID,
			CounselorID:   row.CounselorID,
			Tanggal:       Date(row.Tanggal),
			Topik:         row.Topik,
			Catatan:       row.Catatan,
			TindakLanjut:  row.TindakLanjut,
			Status:        row.Status,
			CreatedAt:     row.CreatedAt,
			NIS:           row.Nis,
			StudentName:   row.StudentName,
			NamaKelas:     row.NamaKelas,
			CounselorName: row.CounselorName,
			Revision:      row.Revision,
		})
	}
	return res, nil
}

func (r *PostgresRepository) CreateCounselingRecord(ctx context.Context, schoolID int64, counselorID *int64, in CreateCounselingInput, tanggal time.Time) (CounselingRecord, error) {
	var row db.GetCounselingRecordRow
	err := database.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		qtx := r.queries.WithTx(tx)
		if _, err := lockDisciplineStudentClass(ctx, qtx, schoolID, in.StudentID, nil, tanggal); err != nil {
			return err
		}
		id, err := qtx.CreateCounselingRecord(ctx, db.CreateCounselingRecordParams{
			SchoolID: schoolID, StudentID: in.StudentID, CounselorID: counselorID, Tanggal: tanggal,
			Topik: in.Topik, Catatan: in.Catatan, TindakLanjut: in.TindakLanjut, Status: in.Status,
		})
		if err != nil {
			return err
		}
		row, err = qtx.GetCounselingRecord(ctx, db.GetCounselingRecordParams{ID: id, SchoolID: schoolID})
		return err
	})
	if err != nil {
		return CounselingRecord{}, mapPGError(err)
	}
	return mapCounselingRow(row), nil
}

func (r *PostgresRepository) UpdateCounselingRecord(ctx context.Context, schoolID, id int64, in UpdateCounselingInput, tanggal time.Time) (CounselingRecord, error) {
	var row db.GetCounselingRecordRow
	err := database.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		q := r.queries.WithTx(tx)
		_, err := q.UpdateCounselingRecord(ctx, db.UpdateCounselingRecordParams{
			Tanggal: tanggal, Topik: in.Topik, Catatan: in.Catatan, TindakLanjut: in.TindakLanjut,
			Status: in.Status, ID: id, SchoolID: schoolID, ExpectedRevision: in.ExpectedRevision,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return counselingConflict(ctx, q, schoolID, id)
		}
		if err != nil {
			return err
		}
		row, err = q.GetCounselingRecord(ctx, db.GetCounselingRecordParams{ID: id, SchoolID: schoolID})
		return err
	})
	if err != nil {
		return CounselingRecord{}, mapPGError(err)
	}
	return mapCounselingRow(row), nil
}

func counselingConflict(ctx context.Context, q *db.Queries, schoolID, id int64) error {
	_, err := q.GetCounselingRecord(ctx, db.GetCounselingRecordParams{ID: id, SchoolID: schoolID})
	if err != nil {
		return mapPGError(err)
	}
	return ErrConflict
}

func (r *PostgresRepository) DeleteCounselingRecord(ctx context.Context, schoolID, id, expectedRevision int64) error {
	affected, err := r.queries.DeleteCounselingRecord(ctx, db.DeleteCounselingRecordParams{ID: id, SchoolID: schoolID, ExpectedRevision: expectedRevision})
	if err != nil {
		return mapPGError(err)
	}
	if affected == 0 {
		return counselingConflict(ctx, r.queries, schoolID, id)
	}
	return nil
}

func ptrTime(ts pgtype.Timestamptz) *time.Time {
	if !ts.Valid {
		return nil
	}
	t := ts.Time
	return &t
}

func mapParentSummonsRow(row db.GetParentSummonsRow) ParentSummons {
	return ParentSummons{
		SchoolName: row.SchoolName, SchoolNPSN: row.SchoolNpsn, SchoolTimezone: row.SchoolTimezone,
		PrincipalName: row.PrincipalName, PrincipalNIP: row.PrincipalNip, CreatorNIP: row.CreatorNip,
		ID:              row.ID,
		SchoolID:        row.SchoolID,
		StudentID:       row.StudentID,
		CreatedBy:       row.CreatedBy,
		NomorSurat:      row.NomorSurat,
		TanggalSurat:    Date(row.TanggalSurat),
		JadwalPertemuan: row.JadwalPertemuan,
		Ruangan:         row.Ruangan,
		Alasan:          row.Alasan,
		NamaOrtu:        row.NamaOrtu,
		NoHpOrtu:        row.NoHpOrtu,
		Status:          row.Status,
		SentAt:          ptrTime(row.SentAt),
		CompletedAt:     ptrTime(row.CompletedAt),
		CatatanHasil:    row.CatatanHasil,
		CreatedAt:       row.CreatedAt,
		NIS:             row.Nis,
		StudentName:     row.StudentName,
		NamaKelas:       row.NamaKelas,
		CreatedByName:   row.CreatedByName,
		TotalPoints:     row.TotalPoints,
	}
}

func (r *PostgresRepository) ListParentSummons(ctx context.Context, schoolID int64, filter ListSummonsFilter) ([]ParentSummons, error) {
	rows, err := r.queries.ListParentSummons(ctx, db.ListParentSummonsParams{
		SchoolID:  schoolID,
		StudentID: filter.StudentID,
		Status:    filter.Status,
	})
	if err != nil {
		return nil, err
	}
	res := make([]ParentSummons, 0, len(rows))
	for _, row := range rows {
		res = append(res, mapParentSummonsRow(db.GetParentSummonsRow(row)))
	}
	return res, nil
}

func (r *PostgresRepository) CreateParentSummons(ctx context.Context, schoolID int64, createdBy *int64, in CreateParentSummonsInput, tanggalSurat, jadwal time.Time) (ParentSummons, error) {
	var row db.GetParentSummonsRow
	err := database.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		qtx := r.queries.WithTx(tx)
		// Serialize issuance with retries before reading a request key or reserving a number.
		if _, err := qtx.LockRecapSchool(ctx, schoolID); err != nil {
			return err
		}
		if _, err := lockDisciplineStudentClass(ctx, qtx, schoolID, in.StudentID, nil, tanggalSurat); err != nil {
			return err
		}
		args := db.CreateParentSummonsParams{
			SchoolID: schoolID, StudentID: in.StudentID, CreatedBy: createdBy, RequestKey: in.RequestKey,
			TanggalSurat: tanggalSurat, JadwalPertemuan: jadwal, Ruangan: in.Ruangan,
			Alasan: in.Alasan, NamaOrtu: in.NamaOrtu, NoHpOrtu: in.NoHpOrtu, Status: in.Status,
		}
		if in.RequestKey != nil {
			payload, err := json.Marshal(args)
			if err != nil {
				return err
			}
			digest := fmt.Sprintf("%x", sha256.Sum256(payload))
			args.RequestHash = &digest
		}
		id, err := issueParentSummons(ctx, qtx, args)
		if err != nil {
			return err
		}
		row, err = qtx.GetParentSummons(ctx, db.GetParentSummonsParams{ID: id, SchoolID: schoolID})
		return err
	})
	if err != nil {
		return ParentSummons{}, mapPGError(err)
	}
	return mapParentSummonsRow(row), nil
}

// The counter and issued letter commit together. The uniqueness constraints
// arbitrate concurrent retries and numbers already held by legacy records.
func issueParentSummons(ctx context.Context, q *db.Queries, args db.CreateParentSummonsParams) (int64, error) {
	period := time.Date(args.TanggalSurat.Year(), args.TanggalSurat.Month(), 1, 0, 0, 0, 0, time.UTC)
	for {
		if args.RequestKey != nil {
			existing, err := q.GetSummonsByRequest(ctx, db.GetSummonsByRequestParams{SchoolID: args.SchoolID, RequestKey: args.RequestKey})
			if err == nil {
				if existing.RequestHash == nil || *existing.RequestHash != *args.RequestHash {
					return 0, ErrConflict
				}
				return existing.ID, nil
			}
			if !errors.Is(err, pgx.ErrNoRows) {
				return 0, err
			}
		}
		serial, err := q.AllocateSummonsSequence(ctx, db.AllocateSummonsSequenceParams{SchoolID: args.SchoolID, Period: period})
		if err != nil {
			return 0, err
		}
		args.NomorSurat = fmt.Sprintf("%03d/KESISWAAN/%02d/%04d", serial, period.Month(), period.Year())
		id, err := q.CreateParentSummons(ctx, args)
		if !errors.Is(err, pgx.ErrNoRows) {
			return id, err
		}
	}
}

func (r *PostgresRepository) UpdateParentSummons(ctx context.Context, schoolID, id int64, in UpdateParentSummonsInput, tanggalSurat, jadwal time.Time) (ParentSummons, error) {
	updatedID, err := r.queries.UpdateParentSummons(ctx, db.UpdateParentSummonsParams{
		TanggalSurat:    tanggalSurat,
		JadwalPertemuan: jadwal,
		Ruangan:         in.Ruangan,
		Alasan:          in.Alasan,
		NamaOrtu:        in.NamaOrtu,
		NoHpOrtu:        in.NoHpOrtu,
		CatatanHasil:    in.CatatanHasil,
		ID:              id,
		SchoolID:        schoolID,
	})
	if err != nil {
		return ParentSummons{}, mapPGError(err)
	}
	row, err := r.queries.GetParentSummons(ctx, db.GetParentSummonsParams{ID: updatedID, SchoolID: schoolID})
	if err != nil {
		return ParentSummons{}, mapPGError(err)
	}
	return mapParentSummonsRow(row), nil
}

func (r *PostgresRepository) UpdateParentSummonsStatus(ctx context.Context, schoolID, id int64, status string, catatanHasil *string) (ParentSummons, error) {
	updatedID, err := r.queries.UpdateParentSummonsStatus(ctx, db.UpdateParentSummonsStatusParams{
		Status:       status,
		CatatanHasil: catatanHasil,
		ID:           id,
		SchoolID:     schoolID,
	})
	if err != nil {
		return ParentSummons{}, mapPGError(err)
	}
	row, err := r.queries.GetParentSummons(ctx, db.GetParentSummonsParams{ID: updatedID, SchoolID: schoolID})
	if err != nil {
		return ParentSummons{}, mapPGError(err)
	}
	return mapParentSummonsRow(row), nil
}

func (r *PostgresRepository) DeleteParentSummons(ctx context.Context, schoolID, id int64) error {
	affected, err := r.queries.DeleteParentSummons(ctx, db.DeleteParentSummonsParams{
		ID:       id,
		SchoolID: schoolID,
	})
	if err != nil {
		return mapPGError(err)
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}
