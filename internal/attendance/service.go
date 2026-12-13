package attendance

import (
	"context"
	"errors"
	"fmt"

	"github.com/ghalitsar-coder/backend-ifter/internal/platform/database"
)

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

// CreateSession returns the same session for the same class, date and subject.
func (s *Service) CreateSession(ctx context.Context, actor Actor, in CreateSessionInput) (Session, error) {
	if in.ClassID <= 0 {
		return Session{}, ErrInvalidClass
	}
	if actor.SchoolID <= 0 {
		return Session{}, ErrForbidden
	}
	if in.ClassSubjectID != nil && *in.ClassSubjectID <= 0 {
		return Session{}, ErrInvalidSubject
	}
	tanggal, err := ParseDate(in.Tanggal)
	if err != nil {
		return Session{}, err
	}
	if !actor.Teacher {
		return Session{}, ErrForbidden
	}

	staffID, err := s.staffID(ctx, actor)
	if err != nil {
		return Session{}, err
	}
	allowed, err := s.repo.CanRecord(ctx, staffID, in.ClassID, actor.SchoolID, in.ClassSubjectID)
	if err != nil {
		return Session{}, fmt.Errorf("check class ownership: %w", err)
	}
	if !allowed {
		return Session{}, ErrForbidden
	}

	created, err := s.repo.CreateSession(ctx, in.ClassID, staffID, actor.SchoolID, in.ClassSubjectID, tanggal.Time())
	if database.IsNotFound(err) {
		return Session{}, ErrForbidden
	}
	if err != nil {
		return Session{}, fmt.Errorf("create attendance session: %w", err)
	}
	return created, nil
}

func (s *Service) GetSession(ctx context.Context, actor Actor, id int64) (SessionDetail, error) {
	if !actor.ReadSchool && !actor.Manage && !actor.Teacher {
		return SessionDetail{}, ErrForbidden
	}
	session, err := s.getSession(ctx, actor.SchoolID, id)
	if err != nil {
		return SessionDetail{}, err
	}
	assignmentErr := s.authorize(ctx, actor, session)
	if assignmentErr != nil {
		schoolReader := actor.ReadSchool || actor.Manage
		if !schoolReader || !(errors.Is(assignmentErr, ErrForbidden) || errors.Is(assignmentErr, ErrNotStaff)) {
			return SessionDetail{}, assignmentErr
		}
	}

	rows, err := s.repo.ListAttendances(ctx, session.ID, actor.SchoolID)
	if err != nil {
		return SessionDetail{}, fmt.Errorf("list attendances: %w", err)
	}
	if assignmentErr != nil {
		for i := range rows {
			rows[i].ApprovedLetter = ""
		}
	}
	return SessionDetail{Session: session, Attendances: rows}, nil
}

func (s *Service) Record(ctx context.Context, actor Actor, in RecordInput) (SessionDetail, error) {
	if err := validateEntries(in.Attendances); err != nil {
		return SessionDetail{}, err
	}

	session, err := s.getSession(ctx, actor.SchoolID, in.SessionID)
	if err != nil {
		return SessionDetail{}, err
	}
	if err := s.authorize(ctx, actor, session); err != nil {
		return SessionDetail{}, err
	}
	if session.IsLocked {
		return SessionDetail{}, ErrLocked
	}

	rows, err := s.repo.RecordAttendances(ctx, actor.SchoolID, session, in.Attendances)
	if database.IsNotFound(err) {
		return SessionDetail{}, ErrNotFound
	}
	if err != nil {
		return SessionDetail{}, fmt.Errorf("record attendance: %w", err)
	}
	return SessionDetail{Session: session, Attendances: rows}, nil
}

func (s *Service) Lock(ctx context.Context, actor Actor, id int64) (Session, error) {
	session, err := s.getSession(ctx, actor.SchoolID, id)
	if err != nil {
		return Session{}, err
	}
	if err := s.authorize(ctx, actor, session); err != nil {
		return Session{}, err
	}

	locked, err := s.repo.LockSession(ctx, actor.SchoolID, session)
	if err != nil {
		if database.IsNotFound(err) {
			return Session{}, ErrNotFound
		}
		return Session{}, fmt.Errorf("lock attendance session: %w", err)
	}
	return locked, nil
}

// ListClasses exposes school-wide reference data only to roles with directory
// access. A teacher receives the classes they teach or supervise.
func (s *Service) ListClasses(ctx context.Context, actor Actor) ([]Class, error) {
	var staffID *int64
	if !actor.ReadSchool && !actor.Manage && !actor.ClassDirectory {
		if !actor.Teacher {
			return nil, ErrForbidden
		}
		id, err := s.staffID(ctx, actor)
		if err != nil {
			return nil, err
		}
		staffID = &id
	}
	classes, err := s.repo.ListClasses(ctx, actor.SchoolID, staffID)
	if err != nil {
		return nil, fmt.Errorf("list classes: %w", err)
	}
	return classes, nil
}

func (s *Service) getSession(ctx context.Context, schoolID, id int64) (Session, error) {
	session, err := s.repo.GetSession(ctx, id, schoolID)
	if database.IsNotFound(err) {
		return Session{}, ErrNotFound
	}
	if err != nil {
		return Session{}, fmt.Errorf("get attendance session: %w", err)
	}
	return session, nil
}

func (s *Service) staffID(ctx context.Context, actor Actor) (int64, error) {
	staffID, err := s.repo.StaffIDByUserID(ctx, actor.UserID, actor.SchoolID)
	if err != nil {
		if database.IsNotFound(err) {
			return 0, ErrNotStaff
		}
		return 0, fmt.Errorf("resolve staff: %w", err)
	}
	return staffID, nil
}

func (s *Service) authorize(ctx context.Context, actor Actor, session Session) error {
	if !actor.Teacher {
		return ErrForbidden
	}
	staffID, err := s.staffID(ctx, actor)
	if err != nil {
		return err
	}
	allowed, err := s.repo.CanRecord(ctx, staffID, session.ClassID, actor.SchoolID, session.ClassSubjectID)
	if err != nil {
		return fmt.Errorf("check class ownership: %w", err)
	}
	if !allowed {
		return ErrForbidden
	}
	return nil
}

func validateEntries(entries []AttendanceInput) error {
	if len(entries) == 0 {
		return ErrEmptyAttendances
	}
	seen := make(map[int64]struct{}, len(entries))
	for _, entry := range entries {
		if entry.StudentID <= 0 {
			return ErrInvalidStudent
		}
		if !validStatus(entry.Status) {
			return ErrInvalidStatus
		}
		if _, duplicate := seen[entry.StudentID]; duplicate {
			return ErrDuplicateStudent
		}
		if entry.Revision == nil || *entry.Revision < 0 {
			return ErrInvalidRevision
		}
		seen[entry.StudentID] = struct{}{}
	}
	return nil
}

func (s *Service) HomeroomStudents(ctx context.Context, actor Actor) ([]HomeroomStudent, error) {
	if !actor.Teacher || actor.SchoolID <= 0 || actor.UserID <= 0 {
		return nil, ErrForbidden
	}
	return s.repo.HomeroomStudents(ctx, actor.SchoolID, actor.UserID)
}
