package attendance

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

type fakeRepository struct {
	staffFn   func(ctx context.Context, userID int64) (int64, error)
	canFn     func(ctx context.Context, staffID, classID, schoolID int64, subjectID *int64) (bool, error)
	classFn   func(ctx context.Context, classID, schoolID int64) (bool, error)
	createFn  func(ctx context.Context, classID, recordedBy int64, subjectID *int64, tanggal time.Time) (Session, error)
	getFn     func(ctx context.Context, id, schoolID int64) (Session, error)
	listFn    func(ctx context.Context, sessionID, classID int64) ([]Attendance, error)
	recordFn  func(ctx context.Context, sessionID int64, attendances []AttendanceInput) error
	lockFn    func(ctx context.Context, id int64) (Session, error)
	classesFn func(ctx context.Context, schoolID int64) ([]Class, error)
	canCalled bool
}

func (f *fakeRepository) StaffIDByUserID(ctx context.Context, userID, _ int64) (int64, error) {
	return f.staffFn(ctx, userID)
}

func (f *fakeRepository) CanRecord(ctx context.Context, staffID, classID, schoolID int64, subjectID *int64) (bool, error) {
	f.canCalled = true
	return f.canFn(ctx, staffID, classID, schoolID, subjectID)
}

func (f *fakeRepository) ClassInSchool(ctx context.Context, classID, schoolID int64) (bool, error) {
	return f.classFn(ctx, classID, schoolID)
}

func (f *fakeRepository) CreateSession(ctx context.Context, classID, recordedBy, _ int64, subjectID *int64, tanggal time.Time) (Session, error) {
	return f.createFn(ctx, classID, recordedBy, subjectID, tanggal)
}

func (f *fakeRepository) GetSession(ctx context.Context, id, schoolID int64) (Session, error) {
	return f.getFn(ctx, id, schoolID)
}

func (f *fakeRepository) ListAttendances(ctx context.Context, sessionID, schoolID int64) ([]Attendance, error) {
	return f.listFn(ctx, sessionID, schoolID)
}

func (f *fakeRepository) RecordAttendances(ctx context.Context, _ int64, session Session, attendances []AttendanceInput) ([]Attendance, error) {
	if err := f.recordFn(ctx, session.ID, attendances); err != nil {
		return nil, err
	}
	return f.listFn(ctx, session.ID, session.ClassID)
}

func (f *fakeRepository) LockSession(ctx context.Context, _ int64, session Session) (Session, error) {
	return f.lockFn(ctx, session.ID)
}

func (f *fakeRepository) ListClasses(ctx context.Context, schoolID int64, _ *int64) ([]Class, error) {
	return f.classesFn(ctx, schoolID)
}

func TestCreateSessionValidatesInputBeforeRepository(t *testing.T) {
	// All repo funcs are nil: invalid input must fail first.
	svc := NewService(&fakeRepository{})
	tests := []CreateSessionInput{
		{ClassID: 0, Tanggal: "2026-10-24"},
		{ClassID: 1, ClassSubjectID: ptr(int64(0)), Tanggal: "2026-10-24"},
		{ClassID: 1, Tanggal: "24-10-2026"},
	}
	for _, in := range tests {
		if _, err := svc.CreateSession(context.Background(), Actor{UserID: 1, SchoolID: 1, Teacher: true}, in); !errors.Is(err, ErrInvalidClass) &&
			!errors.Is(err, ErrInvalidSubject) && !errors.Is(err, ErrInvalidDate) {
			t.Errorf("CreateSession(%+v) error = %v, want a validation error", in, err)
		}
	}
}

func TestCreateSessionRequiresLinkedStaff(t *testing.T) {
	svc := NewService(&fakeRepository{
		staffFn: func(context.Context, int64) (int64, error) { return 0, pgx.ErrNoRows },
	})

	_, err := svc.CreateSession(context.Background(), Actor{UserID: 9, SchoolID: 1, Teacher: true}, CreateSessionInput{ClassID: 1, Tanggal: "2026-10-24"})
	if !errors.Is(err, ErrNotStaff) {
		t.Fatalf("error = %v, want ErrNotStaff", err)
	}
}

func TestCreateSessionRejectsAReader(t *testing.T) {
	svc := NewService(&fakeRepository{
		staffFn: func(context.Context, int64) (int64, error) {
			t.Fatal("reader must not reach attendance writes")
			return 0, nil
		},
	})
	input := CreateSessionInput{ClassID: 1, Tanggal: "2026-10-24"}
	if _, err := svc.CreateSession(context.Background(), Actor{UserID: 1, SchoolID: 1}, input); !errors.Is(err, ErrForbidden) {
		t.Fatalf("CreateSession(reader) error = %v, want forbidden", err)
	}
}

func TestCreateSessionEnforcesTeacherOwnership(t *testing.T) {
	svc := NewService(&fakeRepository{
		staffFn: func(context.Context, int64) (int64, error) { return 5, nil },
		canFn:   func(context.Context, int64, int64, int64, *int64) (bool, error) { return false, nil },
	})

	_, err := svc.CreateSession(context.Background(), Actor{UserID: 1, SchoolID: 1, Teacher: true}, CreateSessionInput{ClassID: 2, Tanggal: "2026-10-24"})
	if !errors.Is(err, ErrForbidden) {
		t.Fatalf("error = %v, want ErrForbidden", err)
	}
}

func TestAttendanceWritesRequireTeacherAssignmentEvenWithSchoolReadAccess(t *testing.T) {
	ctx := context.Background()
	repo := &fakeRepository{
		staffFn:  func(context.Context, int64) (int64, error) { return 5, nil },
		classFn:  func(context.Context, int64, int64) (bool, error) { return true, nil },
		canFn:    func(context.Context, int64, int64, int64, *int64) (bool, error) { return false, nil },
		getFn:    func(context.Context, int64, int64) (Session, error) { return Session{ID: 1, ClassID: 2}, nil },
		listFn:   func(context.Context, int64, int64) ([]Attendance, error) { return []Attendance{}, nil },
		createFn: func(context.Context, int64, int64, *int64, time.Time) (Session, error) { return Session{}, nil },
		recordFn: func(context.Context, int64, []AttendanceInput) error { return nil },
		lockFn:   func(context.Context, int64) (Session, error) { return Session{}, nil },
	}
	svc := NewService(repo)
	for _, teacher := range []bool{false, true} {
		actor := Actor{UserID: 1, SchoolID: 1, Manage: true, Teacher: teacher}
		if _, err := svc.GetSession(ctx, actor, 1); err != nil {
			t.Errorf("school-wide detail read for Teacher=%t: %v", teacher, err)
		}
		if _, err := svc.CreateSession(ctx, actor, CreateSessionInput{ClassID: 2, Tanggal: "2026-10-24"}); !errors.Is(err, ErrForbidden) {
			t.Errorf("create for Teacher=%t error = %v, want forbidden", teacher, err)
		}
		if _, err := svc.Record(ctx, actor, RecordInput{SessionID: 1, Attendances: []AttendanceInput{
			{StudentID: 1, Status: "hadir", Revision: ptr(int64(0))},
		}}); !errors.Is(err, ErrForbidden) {
			t.Errorf("record for Teacher=%t error = %v, want forbidden", teacher, err)
		}
		if _, err := svc.Lock(ctx, actor, 1); !errors.Is(err, ErrForbidden) {
			t.Errorf("lock for Teacher=%t error = %v, want forbidden", teacher, err)
		}
	}
}

func TestCreateSessionPassesSubject(t *testing.T) {
	subjectID := int64(7)
	var got *int64
	svc := NewService(&fakeRepository{
		staffFn: func(context.Context, int64) (int64, error) { return 5, nil },
		canFn:   func(context.Context, int64, int64, int64, *int64) (bool, error) { return true, nil },
		createFn: func(_ context.Context, classID, recordedBy int64, subject *int64, tanggal time.Time) (Session, error) {
			got = subject
			return Session{ID: 1}, nil
		},
	})

	if _, err := svc.CreateSession(context.Background(), Actor{UserID: 1, SchoolID: 1, Teacher: true}, CreateSessionInput{ClassID: 2, ClassSubjectID: &subjectID, Tanggal: "2026-10-24"}); err != nil {
		t.Fatalf("CreateSession() error = %v", err)
	}
	if got == nil || *got != subjectID {
		t.Errorf("subject = %v, want %d", got, subjectID)
	}
}

func TestRecordValidatesEntries(t *testing.T) {
	svc := NewService(&fakeRepository{})
	tests := [][]AttendanceInput{
		nil,
		{{StudentID: 1, Status: "bolos"}},
		{{StudentID: 0, Status: "hadir"}},
		{{StudentID: 1, Status: "hadir", Revision: ptr(int64(0))}, {StudentID: 1, Status: "izin", Revision: ptr(int64(0))}},
	}
	for _, entries := range tests {
		_, err := svc.Record(context.Background(), Actor{UserID: 1, SchoolID: 1, Teacher: true}, RecordInput{SessionID: 1, Attendances: entries})
		if !errors.Is(err, ErrEmptyAttendances) && !errors.Is(err, ErrInvalidStatus) &&
			!errors.Is(err, ErrInvalidStudent) && !errors.Is(err, ErrDuplicateStudent) {
			t.Errorf("Record(%+v) error = %v, want a validation error", entries, err)
		}
	}
}

func TestRecordRequiresRevision(t *testing.T) {
	svc := NewService(&fakeRepository{})
	for _, revision := range []*int64{nil, ptr(int64(-1))} {
		in := RecordInput{SessionID: 1, Attendances: []AttendanceInput{{StudentID: 1, Status: "hadir", Revision: revision}}}
		if _, err := svc.Record(context.Background(), Actor{SchoolID: 1, Teacher: true}, in); !errors.Is(err, ErrInvalidRevision) {
			t.Fatalf("Record() with revision %v error = %v, want ErrInvalidRevision", revision, err)
		}
	}
}

func TestGetSessionRejectsOutsideAssignment(t *testing.T) {
	svc := NewService(&fakeRepository{
		getFn:   func(context.Context, int64, int64) (Session, error) { return Session{ClassID: 1}, nil },
		staffFn: func(context.Context, int64) (int64, error) { return 2, nil },
		canFn:   func(context.Context, int64, int64, int64, *int64) (bool, error) { return false, nil },
	})
	if _, err := svc.GetSession(context.Background(), Actor{SchoolID: 1, Teacher: true}, 1); !errors.Is(err, ErrForbidden) {
		t.Fatalf("GetSession() outside assignment error = %v, want ErrForbidden", err)
	}
	if _, err := svc.GetSession(context.Background(), Actor{SchoolID: 1, ClassDirectory: true}, 1); !errors.Is(err, ErrForbidden) {
		t.Fatalf("GetSession() by directory-only role error = %v, want ErrForbidden", err)
	}
}

func TestRecordMapsNotFoundAndLocked(t *testing.T) {
	svc := NewService(&fakeRepository{
		staffFn: func(context.Context, int64) (int64, error) { return 5, nil },
		getFn:   func(context.Context, int64, int64) (Session, error) { return Session{}, pgx.ErrNoRows },
	})
	in := RecordInput{SessionID: 1, Attendances: []AttendanceInput{{StudentID: 1, Status: "hadir", Revision: ptr(int64(0))}}}
	if _, err := svc.Record(context.Background(), Actor{UserID: 1, SchoolID: 1, Teacher: true}, in); !errors.Is(err, ErrNotFound) {
		t.Errorf("missing session error = %v, want ErrNotFound", err)
	}

	svc = NewService(&fakeRepository{
		staffFn: func(context.Context, int64) (int64, error) { return 5, nil },
		getFn:   func(context.Context, int64, int64) (Session, error) { return Session{ID: 1, IsLocked: true}, nil },
		canFn:   func(context.Context, int64, int64, int64, *int64) (bool, error) { return true, nil },
	})
	if _, err := svc.Record(context.Background(), Actor{UserID: 1, SchoolID: 1, Teacher: true}, in); !errors.Is(err, ErrLocked) {
		t.Errorf("locked session error = %v, want ErrLocked", err)
	}
}

func TestRecordRejectsUnenrolledStudent(t *testing.T) {
	svc := NewService(&fakeRepository{
		staffFn:  func(context.Context, int64) (int64, error) { return 5, nil },
		getFn:    func(context.Context, int64, int64) (Session, error) { return Session{ID: 1, ClassID: 2}, nil },
		canFn:    func(context.Context, int64, int64, int64, *int64) (bool, error) { return true, nil },
		recordFn: func(context.Context, int64, []AttendanceInput) error { return ErrStudentNotEnrolled },
	})

	_, err := svc.Record(context.Background(), Actor{UserID: 1, SchoolID: 1, Teacher: true}, RecordInput{
		SessionID:   1,
		Attendances: []AttendanceInput{{StudentID: 1, Status: "hadir", Revision: ptr(int64(0))}},
	})
	if !errors.Is(err, ErrStudentNotEnrolled) {
		t.Fatalf("error = %v, want ErrStudentNotEnrolled", err)
	}
}

func TestRecordStoresAndReturnsRoster(t *testing.T) {
	var stored []AttendanceInput
	svc := NewService(&fakeRepository{
		staffFn: func(context.Context, int64) (int64, error) { return 5, nil },
		getFn:   func(context.Context, int64, int64) (Session, error) { return Session{ID: 1, ClassID: 2}, nil },
		canFn:   func(context.Context, int64, int64, int64, *int64) (bool, error) { return true, nil },
		recordFn: func(_ context.Context, _ int64, entries []AttendanceInput) error {
			stored = entries
			return nil
		},
		listFn: func(context.Context, int64, int64) ([]Attendance, error) {
			status := "hadir"
			return []Attendance{{StudentID: 1, Nama: "Aisyah", Status: &status}}, nil
		},
	})

	detail, err := svc.Record(context.Background(), Actor{UserID: 1, SchoolID: 1, Teacher: true}, RecordInput{
		SessionID:   1,
		Attendances: []AttendanceInput{{StudentID: 1, Status: "hadir", Revision: ptr(int64(0))}},
	})
	if err != nil {
		t.Fatalf("Record() error = %v", err)
	}
	if len(stored) != 1 || stored[0].Status != "hadir" {
		t.Errorf("stored = %+v, want one hadir entry", stored)
	}
	if len(detail.Attendances) != 1 || detail.Attendances[0].Nama != "Aisyah" {
		t.Errorf("detail = %+v, want Aisyah", detail)
	}
}

func TestLockRequiresOwnership(t *testing.T) {
	svc := NewService(&fakeRepository{
		staffFn: func(context.Context, int64) (int64, error) { return 5, nil },
		getFn:   func(context.Context, int64, int64) (Session, error) { return Session{ID: 1, ClassID: 2}, nil },
		canFn:   func(context.Context, int64, int64, int64, *int64) (bool, error) { return false, nil },
	})

	if _, err := svc.Lock(context.Background(), Actor{UserID: 1, SchoolID: 1, Teacher: true}, 1); !errors.Is(err, ErrForbidden) {
		t.Fatalf("error = %v, want ErrForbidden", err)
	}
}

func TestGetSessionReturnsRoster(t *testing.T) {
	svc := NewService(&fakeRepository{
		getFn: func(context.Context, int64, int64) (Session, error) {
			return Session{ID: 1, ClassID: 2, Tanggal: Date(time.Date(2026, 10, 24, 0, 0, 0, 0, time.UTC))}, nil
		},
		listFn: func(context.Context, int64, int64) ([]Attendance, error) {
			return []Attendance{{StudentID: 1, Nama: "Aisyah"}}, nil
		},
	})

	detail, err := svc.GetSession(context.Background(), Actor{SchoolID: 1, ReadSchool: true}, 1)
	if err != nil {
		t.Fatalf("GetSession() error = %v", err)
	}
	if len(detail.Attendances) != 1 || detail.Session.ClassID != 2 {
		t.Errorf("detail = %+v, want class 2 with one student", detail)
	}
}

func TestGetSessionMapsNotFound(t *testing.T) {
	svc := NewService(&fakeRepository{
		getFn: func(context.Context, int64, int64) (Session, error) { return Session{}, pgx.ErrNoRows },
	})
	if _, err := svc.GetSession(context.Background(), Actor{SchoolID: 1, ReadSchool: true}, 1); !errors.Is(err, ErrNotFound) {
		t.Fatalf("error = %v, want ErrNotFound", err)
	}
}

func TestLockReturnsLockedSession(t *testing.T) {
	svc := NewService(&fakeRepository{
		staffFn: func(context.Context, int64) (int64, error) { return 5, nil },
		getFn:   func(context.Context, int64, int64) (Session, error) { return Session{ID: 1, ClassID: 2}, nil },
		canFn:   func(context.Context, int64, int64, int64, *int64) (bool, error) { return true, nil },
		lockFn: func(context.Context, int64) (Session, error) {
			return Session{ID: 1, ClassID: 2, IsLocked: true}, nil
		},
	})

	locked, err := svc.Lock(context.Background(), Actor{UserID: 1, SchoolID: 1, Teacher: true}, 1)
	if err != nil {
		t.Fatalf("Lock() error = %v", err)
	}
	if !locked.IsLocked {
		t.Error("Lock() returned an unlocked session")
	}
}

func TestListClassesReturnsRepositoryRows(t *testing.T) {
	wali := "Ibu Sari"
	svc := NewService(&fakeRepository{
		classesFn: func(context.Context, int64) ([]Class, error) {
			return []Class{{ID: 1, NamaKelas: "1A", Tingkat: 1, WaliKelas: &wali}}, nil
		},
	})

	classes, err := svc.ListClasses(context.Background(), Actor{SchoolID: 1, ReadSchool: true})
	if err != nil {
		t.Fatalf("ListClasses() error = %v", err)
	}
	if len(classes) != 1 || classes[0].NamaKelas != "1A" || classes[0].WaliKelas == nil || *classes[0].WaliKelas != wali {
		t.Errorf("classes = %+v, want one class 1A with wali Ibu Sari", classes)
	}
}

func ptr[T any](v T) *T { return &v }

func (*fakeRepository) HomeroomStudents(context.Context, int64, int64) ([]HomeroomStudent, error) {
	panic("unexpected roster query")
}
