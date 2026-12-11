package dispensation

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"path"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"
)

const MaxDocumentBytes = 512 * 1024

var (
	ErrForbidden    = errors.New("dispensation access is forbidden")
	ErrNotFound     = errors.New("dispensation resource not found")
	ErrInvalidInput = errors.New("invalid dispensation details")
	ErrInvalidDate  = errors.New("dates must fall within enrollment and the active academic period")
	ErrInvalidFile  = errors.New("choose a PDF, JPG or PNG document")
	ErrFileTooLarge = errors.New("document exceeds 512 KiB")
	ErrConflict     = errors.New("the request already exists or has a different decision")
)

type Actor struct {
	SchoolID int64
	UserID   int64
	Roles    []string
}

func (a Actor) canSubmit() bool {
	return a.SchoolID > 0 && a.UserID > 0 && slices.Contains(a.Roles, "tu")
}

func (a Actor) canReview() bool {
	return a.SchoolID > 0 && a.UserID > 0 && slices.Contains(a.Roles, "guru")
}

type Submission struct {
	ClassID   int64  `json:"class_id"`
	StudentID int64  `json:"student_id"`
	RequestID string `json:"request_id"`
	Category  string `json:"category"`
	StartsOn  string `json:"starts_on"`
	EndsOn    string `json:"ends_on"`
	Note      string `json:"note"`
	Filename  string `json:"filename"`
	Document  []byte `json:"document"`
}

type preparedSubmission struct {
	Submission
	requestID uuid.UUID
	starts    time.Time
	ends      time.Time
	mimeType  string
	hash      string
}

type Decision struct {
	Status string `json:"status"`
	Reason string `json:"reason"`
}

type Record struct {
	ID int64 `json:"id"`

	StudentID      int64      `json:"student_id"`
	StudentName    string     `json:"student_name"`
	ClassID        int64      `json:"class_id"`
	ClassName      string     `json:"class_name"`
	Category       string     `json:"category"`
	StartsOn       string     `json:"starts_on"`
	EndsOn         string     `json:"ends_on"`
	Note           string     `json:"note"`
	Filename       string     `json:"filename"`
	DocumentSize   int32      `json:"document_size"`
	Status         string     `json:"status"`
	DecidedAt      *time.Time `json:"decided_at"`
	DecisionReason *string    `json:"decision_reason"`
	CreatedAt      time.Time  `json:"created_at"`
}

type ReviewPage struct {
	Items        []Record `json:"items"`
	NextBeforeID *int64   `json:"next_before_id"`
}

type Student struct {
	StudentID int64  `json:"student_id"`
	ClassID   int64  `json:"class_id"`
	Name      string `json:"nama"`
	ClassName string `json:"nama_kelas"`
}

type Document struct {
	Filename string `json:"filename"`
	MimeType string `json:"mime_type"`
	Content  []byte `json:"content"`
}

type Service struct {
	repo *PostgresRepository
}

func NewService(repo *PostgresRepository) *Service { return &Service{repo: repo} }

func (s *Service) Submit(ctx context.Context, actor Actor, in Submission) (Record, error) {
	if !actor.canSubmit() {
		return Record{}, ErrForbidden
	}
	prepared, err := prepareSubmission(in)
	if err != nil {
		return Record{}, err
	}
	return s.repo.submit(ctx, actor, prepared)
}

func prepareSubmission(in Submission) (preparedSubmission, error) {
	in.Note = strings.TrimSpace(in.Note)
	in.Filename = strings.TrimSpace(path.Base(strings.ReplaceAll(in.Filename, "\\", "/")))
	id, err := uuid.Parse(in.RequestID)
	if err != nil || id == uuid.Nil || in.ClassID <= 0 || in.StudentID <= 0 || (in.Category != "izin" && in.Category != "sakit") || !validNote(in.Note) {
		return preparedSubmission{}, ErrInvalidInput
	}
	starts, startErr := time.Parse(time.DateOnly, in.StartsOn)
	ends, endErr := time.Parse(time.DateOnly, in.EndsOn)
	if startErr != nil || endErr != nil || starts.Year() < 1 || ends.Before(starts) {
		return preparedSubmission{}, ErrInvalidDate
	}
	if len(in.Document) > MaxDocumentBytes {
		return preparedSubmission{}, ErrFileTooLarge
	}
	if in.Filename == "" || in.Filename == "." || in.Filename == ".." || in.Filename == "/" || utf8.RuneCountInString(in.Filename) > 255 || strings.ContainsFunc(in.Filename, unicode.IsControl) {
		return preparedSubmission{}, ErrInvalidFile
	}
	mimeType := ""
	switch {
	case bytes.HasPrefix(in.Document, []byte("%PDF-")):
		mimeType = "application/pdf"
	case bytes.HasPrefix(in.Document, []byte{0xff, 0xd8, 0xff}):
		mimeType = "image/jpeg"
	case bytes.HasPrefix(in.Document, []byte{137, 80, 78, 71, 13, 10, 26, 10}):
		mimeType = "image/png"
	default:
		return preparedSubmission{}, ErrInvalidFile
	}
	hash := sha256.Sum256(in.Document)
	return preparedSubmission{Submission: in, requestID: id, starts: starts, ends: ends, mimeType: mimeType, hash: hex.EncodeToString(hash[:])}, nil
}

func validNote(value string) bool {
	return utf8.RuneCountInString(value) <= 1000 && !strings.ContainsRune(value, 0)
}

func (s *Service) Students(ctx context.Context, actor Actor) ([]Student, error) {
	if !actor.canSubmit() {
		return nil, ErrForbidden
	}
	return s.repo.students(ctx, actor.SchoolID)
}
func (s *Service) ListReview(ctx context.Context, actor Actor, status string, beforeID *int64) (ReviewPage, error) {
	if !actor.canReview() && !actor.canSubmit() {
		return ReviewPage{}, ErrForbidden
	}
	if (status != "pending" && status != "approved" && status != "rejected") || (beforeID != nil && *beforeID <= 0) {
		return ReviewPage{}, ErrInvalidInput
	}
	return s.repo.listReview(ctx, actor, status, beforeID)
}

func (s *Service) Decide(ctx context.Context, actor Actor, id int64, in Decision) (Record, error) {
	if !actor.canReview() {
		return Record{}, ErrForbidden
	}
	in.Reason = strings.TrimSpace(in.Reason)
	if id <= 0 || (in.Status != "approved" && in.Status != "rejected") || !validNote(in.Reason) || (in.Status == "rejected" && in.Reason == "") {
		return Record{}, ErrInvalidInput
	}
	return s.repo.decide(ctx, actor, id, in)
}

func (s *Service) Document(ctx context.Context, actor Actor, id int64) (Document, error) {
	if !actor.canReview() && !actor.canSubmit() {
		return Document{}, ErrForbidden
	}
	if id <= 0 {
		return Document{}, ErrInvalidInput
	}
	return s.repo.document(ctx, actor, id)
}
