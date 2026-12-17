package dispensation

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ghalitsar-coder/backend-ifter/internal/db"
	"github.com/ghalitsar-coder/backend-ifter/internal/platform/database"
)

type PostgresRepository struct {
	pool  *pgxpool.Pool
	query *db.Queries
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool, query: db.New(pool)}
}

func (r *PostgresRepository) students(ctx context.Context, actor Actor) ([]Student, error) {
	rows, err := r.query.LetterStudents(ctx, db.LetterStudentsParams{SchoolID: &actor.SchoolID, UserID: actor.UserID})
	if err != nil {
		return nil, err
	}
	items := make([]Student, 0, len(rows))
	for _, row := range rows {
		items = append(items, Student{StudentID: row.StudentID, ClassID: row.ClassID, Name: row.Nama, ClassName: row.NamaKelas})
	}
	return items, nil
}

func (r *PostgresRepository) submit(ctx context.Context, actor Actor, in preparedSubmission) (Record, error) {
	return r.write(ctx, actor.SchoolID, func(q *db.Queries) (db.DispensationMetadatum, error) {
		if _, err := q.LetterHomeroom(ctx, db.LetterHomeroomParams{ID: in.ClassID, SchoolID: actor.SchoolID, ID_2: actor.UserID}); err != nil {
			return db.DispensationMetadatum{}, err
		}
		existing, err := q.DispensationByRequestID(ctx, db.DispensationByRequestIDParams{
			SchoolID: actor.SchoolID, SubmittedBy: actor.UserID, RequestID: in.requestID,
		})
		if err == nil {
			if existing.ClassID != in.ClassID || existing.StudentID != in.StudentID || existing.Category != in.Category ||
				!existing.StartsOn.Equal(in.starts) || !existing.EndsOn.Equal(in.ends) || existing.Note != in.Note ||
				existing.Filename != in.Filename || existing.DocumentHash != in.hash {
				return db.DispensationMetadatum{}, ErrConflict
			}
			return existing, nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return db.DispensationMetadatum{}, err
		}
		anchor, err := q.LetterEnrollment(ctx, db.LetterEnrollmentParams{SchoolID: actor.SchoolID, ClassID: in.ClassID, StudentID: in.StudentID})
		if err != nil {
			return db.DispensationMetadatum{}, err
		}
		if in.starts.Before(anchor.TglMulai) || in.ends.After(anchor.TglSelesai) ||
			in.starts.Before(anchor.TglMasuk) {
			return db.DispensationMetadatum{}, ErrInvalidDate
		}
		overlaps, err := q.DispensationOverlaps(ctx, db.DispensationOverlapsParams{
			SchoolID: actor.SchoolID, StudentID: in.StudentID, StartsOn: in.starts, EndsOn: in.ends,
		})
		if err != nil {
			return db.DispensationMetadatum{}, err
		}
		if overlaps {
			return db.DispensationMetadatum{}, ErrConflict
		}
		id, err := q.InsertDispensation(ctx, db.InsertDispensationParams{
			SchoolID: actor.SchoolID, StudentID: in.StudentID, ClassID: in.ClassID, SubmittedBy: actor.UserID,
			RequestID: in.requestID, Category: in.Category, StartsOn: in.starts, EndsOn: in.ends, Note: in.Note,
			Filename: in.Filename, MimeType: in.mimeType, DocumentHash: in.hash, Document: in.Document,
		})
		if err != nil {
			return db.DispensationMetadatum{}, err
		}
		return q.DispensationByID(ctx, db.DispensationByIDParams{SchoolID: actor.SchoolID, ID: id})
	})
}

func (r *PostgresRepository) listReview(ctx context.Context, actor Actor, status string, beforeID *int64) (ReviewPage, error) {
	rows, err := r.query.ListReviewDispensations(ctx, db.ListReviewDispensationsParams{SchoolID: actor.SchoolID, UserID: actor.UserID, Status: status, BeforeID: beforeID})
	if err != nil {
		return ReviewPage{}, err
	}
	page := ReviewPage{Items: records(rows)}
	if len(page.Items) > 50 {
		page.Items = page.Items[:50]
		cursor := page.Items[49].ID
		page.NextBeforeID = &cursor
	}
	return page, nil
}

func (r *PostgresRepository) decide(ctx context.Context, actor Actor, id int64, in Decision) (Record, error) {
	return r.write(ctx, actor.SchoolID, func(q *db.Queries) (db.DispensationMetadatum, error) {
		key := db.DispensationByIDParams{SchoolID: actor.SchoolID, ID: id}
		existing, err := q.DispensationByID(ctx, key)
		if err != nil {
			return db.DispensationMetadatum{}, err
		}
		if _, err := q.LetterHomeroom(ctx, db.LetterHomeroomParams{ID: existing.ClassID, SchoolID: actor.SchoolID, ID_2: actor.UserID}); err != nil {
			return db.DispensationMetadatum{}, err
		}
		if existing.SubmittedBy == actor.UserID {
			return db.DispensationMetadatum{}, ErrForbidden
		}
		if existing.Status != "pending" {
			reason := ""
			if existing.DecisionReason != nil {
				reason = *existing.DecisionReason
			}
			if existing.Status == in.Status && reason == in.Reason {
				return existing, nil
			}
			return db.DispensationMetadatum{}, ErrConflict
		}
		params := db.DecideDispensationParams{ID: id, SchoolID: actor.SchoolID, Status: in.Status, DecidedBy: &actor.UserID}
		if in.Reason != "" {
			params.Reason = &in.Reason
		}
		changed, err := q.DecideDispensation(ctx, params)
		if err != nil {
			return db.DispensationMetadatum{}, err
		}
		if changed != 1 {
			return db.DispensationMetadatum{}, ErrConflict
		}
		return q.DispensationByID(ctx, key)
	})
}

func (r *PostgresRepository) document(ctx context.Context, actor Actor, id int64) (Document, error) {
	row, err := r.query.DispensationDocument(ctx, db.DispensationDocumentParams{
		SchoolID: actor.SchoolID, ID: id, UserID: actor.UserID,
	})
	return Document{Filename: row.Filename, MimeType: row.MimeType, Content: row.Document}, scopedError(err)
}

func (r *PostgresRepository) write(ctx context.Context, schoolID int64, change func(*db.Queries) (db.DispensationMetadatum, error)) (Record, error) {
	var row db.DispensationMetadatum
	err := database.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		q := r.query.WithTx(tx)
		if _, err := q.LockRecapSchool(ctx, schoolID); err != nil {
			return err
		}
		var err error
		row, err = change(q)
		return err
	})
	if err != nil {
		return Record{}, scopedError(err)
	}
	return record(row), nil
}

func scopedError(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	return err
}

func records(rows []db.DispensationMetadatum) []Record {
	items := make([]Record, 0, len(rows))
	for _, row := range rows {
		items = append(items, record(row))
	}
	return items
}

func record(row db.DispensationMetadatum) Record {
	out := Record{
		ID: row.ID, StudentID: row.StudentID, StudentName: row.StudentName,
		ClassID: row.ClassID, ClassName: row.ClassName, Category: row.Category, StartsOn: row.StartsOn.Format(time.DateOnly),
		EndsOn: row.EndsOn.Format(time.DateOnly), Note: row.Note, Filename: row.Filename, DocumentSize: row.DocumentSize,
		Status: row.Status, DecisionReason: row.DecisionReason, CreatedAt: row.CreatedAt,
	}
	if row.DecidedAt.Valid {
		out.DecidedAt = &row.DecidedAt.Time
	}
	return out
}
