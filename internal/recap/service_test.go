package recap

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
)

type fakeRepository struct {
	generateFn      func(context.Context, int64, int16, int16) error
	listFn          func(context.Context, int64, int16, int16) ([]StudentRecap, error)
	liveFn          func(context.Context, int64, int16, int16) ([]StudentRecap, error)
	dailyFn         func(context.Context, int64, int64, int16, int16) ([]StudentDailyAttendance, error)
	statusFn        func(context.Context, int64, int64) (string, error)
	verifyFn        func(context.Context, int64, int64, int64) (Verification, error)
	staffGenerateFn func(context.Context, int64, int16, int16) error
	staffListFn     func(context.Context, int64, int16, int16) ([]StaffRecap, error)
	staffStatusFn   func(context.Context, int64, int64) (string, error)
	staffVerifyFn   func(context.Context, int64, int64, int64) (Verification, error)
}

func (f fakeRepository) GenerateStudentRecaps(ctx context.Context, schoolID int64, month, year int16) error {
	return f.generateFn(ctx, schoolID, month, year)
}

func (f fakeRepository) ListStudentRecaps(ctx context.Context, schoolID int64, month, year int16) ([]StudentRecap, error) {
	return f.listFn(ctx, schoolID, month, year)
}

func (f fakeRepository) ListStudentRecapsLive(ctx context.Context, schoolID int64, month, year int16, _ StudentReadScope) ([]StudentRecap, error) {
	if f.liveFn == nil {
		return f.listFn(ctx, schoolID, month, year)
	}
	return f.liveFn(ctx, schoolID, month, year)
}

func (f fakeRepository) ListStudentDailyAttendances(ctx context.Context, studentID, schoolID int64, month, year int16, _ StudentReadScope) ([]StudentDailyAttendance, error) {
	if f.dailyFn == nil {
		return nil, nil
	}
	return f.dailyFn(ctx, studentID, schoolID, month, year)
}

func (f fakeRepository) StudentRecapStatus(ctx context.Context, id, schoolID int64) (string, error) {
	return f.statusFn(ctx, id, schoolID)
}

func (f fakeRepository) VerifyStudentRecap(ctx context.Context, id, schoolID, userID int64, _ string) (Verification, error) {
	return f.verifyFn(ctx, id, schoolID, userID)
}

func (f fakeRepository) GenerateStaffRecaps(ctx context.Context, schoolID int64, month, year int16) error {
	return f.staffGenerateFn(ctx, schoolID, month, year)
}

func (f fakeRepository) ListStaffRecaps(ctx context.Context, schoolID int64, month, year int16) ([]StaffRecap, error) {
	return f.staffListFn(ctx, schoolID, month, year)
}

func (f fakeRepository) StaffRecapStatus(ctx context.Context, id, schoolID int64) (string, error) {
	return f.staffStatusFn(ctx, id, schoolID)
}

func (f fakeRepository) VerifyStaffRecap(ctx context.Context, id, schoolID, userID int64, _ string) (Verification, error) {
	return f.staffVerifyFn(ctx, id, schoolID, userID)
}

func TestGenerateStudentRecapsValidatesPeriodBeforeRepository(t *testing.T) {
	svc := NewService(fakeRepository{})
	tests := []struct {
		name   string
		school int64
		month  int
		year   int
		want   error
	}{
		{name: "missing school", school: 0, month: 10, year: 2026, want: ErrForbidden},
		{name: "invalid month", school: 1, month: 13, year: 2026, want: ErrInvalidPeriod},
		{name: "invalid year", school: 1, month: 10, year: 0, want: ErrInvalidPeriod},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := svc.GenerateStudentRecaps(context.Background(), tt.school, tt.month, tt.year)
			if !errors.Is(err, tt.want) {
				t.Fatalf("error = %v, want %v", err, tt.want)
			}
		})
	}
}

func TestGenerateStudentRecapsUsesSchoolAndReturnsList(t *testing.T) {
	var gotSchool int64
	var gotMonth, gotYear int16
	want := []StudentRecap{{ID: 8, StudentID: 2, Month: 10, Year: 2026, Status: "draft"}}
	svc := NewService(fakeRepository{
		generateFn: func(_ context.Context, schoolID int64, month, year int16) error {
			gotSchool, gotMonth, gotYear = schoolID, month, year
			return nil
		},
		listFn: func(_ context.Context, schoolID int64, month, year int16) ([]StudentRecap, error) {
			if schoolID != gotSchool || month != gotMonth || year != gotYear {
				t.Fatalf("list scope = %d/%d/%d, generation scope = %d/%d/%d", schoolID, month, year, gotSchool, gotMonth, gotYear)
			}
			return want, nil
		},
	})

	got, err := svc.GenerateStudentRecaps(context.Background(), 12, 10, 2026)
	if err != nil {
		t.Fatalf("GenerateStudentRecaps() error = %v", err)
	}
	if gotSchool != 12 || gotMonth != 10 || gotYear != 2026 || len(got) != 1 || got[0].ID != want[0].ID {
		t.Fatalf("generation/result = %d/%d/%d, %+v", gotSchool, gotMonth, gotYear, got)
	}
}

func TestVerifyStudentRecapMapsLockedAndOutOfTenant(t *testing.T) {
	tests := []struct {
		name      string
		status    string
		statusErr error
		want      error
	}{
		{name: "already locked", status: "dikunci", want: ErrLocked},
		{name: "not in tenant", statusErr: pgx.ErrNoRows, want: ErrNotFound},
		{name: "stale draft", status: "draft", want: ErrStale},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := NewService(fakeRepository{
				verifyFn: func(context.Context, int64, int64, int64) (Verification, error) {
					return Verification{}, pgx.ErrNoRows
				},
				statusFn: func(context.Context, int64, int64) (string, error) {
					return tt.status, tt.statusErr
				},
			})
			_, err := svc.VerifyStudentRecap(context.Background(), 8, 12, 4, strings.Repeat("a", 64))
			if !errors.Is(err, tt.want) {
				t.Fatalf("error = %v, want %v", err, tt.want)
			}
		})
	}
}

func TestGenerateStaffRecapsUsesSchoolAndReturnsList(t *testing.T) {
	var gotSchool int64
	var gotMonth, gotYear int16
	want := []StaffRecap{{ID: 9, StaffID: 2, Month: 10, Year: 2026, Status: "draft"}}
	svc := NewService(fakeRepository{
		staffGenerateFn: func(_ context.Context, schoolID int64, month, year int16) error {
			gotSchool, gotMonth, gotYear = schoolID, month, year
			return nil
		},
		staffListFn: func(_ context.Context, schoolID int64, month, year int16) ([]StaffRecap, error) {
			if schoolID != gotSchool || month != gotMonth || year != gotYear {
				t.Fatalf("list scope = %d/%d/%d, generation scope = %d/%d/%d", schoolID, month, year, gotSchool, gotMonth, gotYear)
			}
			return want, nil
		},
	})

	got, err := svc.GenerateStaffRecaps(context.Background(), 12, 10, 2026)
	if err != nil {
		t.Fatalf("GenerateStaffRecaps() error = %v", err)
	}
	if gotSchool != 12 || gotMonth != 10 || gotYear != 2026 || len(got) != 1 || got[0].ID != want[0].ID {
		t.Fatalf("generation/result = %d/%d/%d, %+v", gotSchool, gotMonth, gotYear, got)
	}
}

func TestListStudentRecapsReadsLiveAttendance(t *testing.T) {
	liveCalled := false
	want := []StudentRecap{{ID: 0, StudentID: 5, TotalHadir: 17, Status: "draft"}}
	svc := NewService(fakeRepository{
		listFn: func(context.Context, int64, int16, int16) ([]StudentRecap, error) {
			t.Fatal("ListStudentRecaps must read the live aggregation, not the snapshot table")
			return nil, nil
		},
		liveFn: func(_ context.Context, schoolID int64, month, year int16) ([]StudentRecap, error) {
			liveCalled = true
			if schoolID != 12 || month != 10 || year != 2026 {
				t.Fatalf("scope = %d/%d/%d", schoolID, month, year)
			}
			return want, nil
		},
	})

	got, err := svc.ListStudentRecaps(context.Background(), 12, 10, 2026, StudentReadScope{})
	if err != nil {
		t.Fatalf("ListStudentRecaps() error = %v", err)
	}
	if !liveCalled || len(got) != 1 || got[0].TotalHadir != 17 {
		t.Fatalf("liveCalled = %v, result = %+v", liveCalled, got)
	}
}

func TestListStudentDailyAttendancesUsesStudentAndPeriod(t *testing.T) {
	var gotStudent, gotSchool int64
	var gotMonth, gotYear int16
	want := []StudentDailyAttendance{{Tanggal: "2026-10-02", Status: "alpa"}}
	svc := NewService(fakeRepository{
		dailyFn: func(_ context.Context, studentID, schoolID int64, month, year int16) ([]StudentDailyAttendance, error) {
			gotStudent, gotSchool, gotMonth, gotYear = studentID, schoolID, month, year
			return want, nil
		},
	})

	got, err := svc.ListStudentDailyAttendances(context.Background(), 42, 12, 10, 2026, StudentReadScope{})
	if err != nil {
		t.Fatalf("ListStudentDailyAttendances() error = %v", err)
	}
	if gotStudent != 42 || gotSchool != 12 || gotMonth != 10 || gotYear != 2026 {
		t.Fatalf("scope = %d/%d/%d/%d", gotStudent, gotSchool, gotMonth, gotYear)
	}
	if len(got) != 1 || got[0].Status != "alpa" {
		t.Fatalf("result = %+v", got)
	}
}

func TestListStudentDailyAttendancesRejectsUnknownStudent(t *testing.T) {
	svc := NewService(fakeRepository{
		dailyFn: func(context.Context, int64, int64, int16, int16) ([]StudentDailyAttendance, error) {
			t.Fatal("repository must not be reached for an invalid student id")
			return nil, nil
		},
	})

	if _, err := svc.ListStudentDailyAttendances(context.Background(), 0, 12, 10, 2026, StudentReadScope{}); !errors.Is(err, ErrInvalidID) {
		t.Fatalf("error = %v, want ErrInvalidID", err)
	}
}

func (f fakeRepository) ListTeacherAttendanceSessions(context.Context, int64, *int16, *int16) ([]TeacherAttendanceSession, error) {
	return []TeacherAttendanceSession{}, nil
}
