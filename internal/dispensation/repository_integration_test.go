package dispensation

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/ghalitsar-coder/backend-ifter/internal/attendance"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestLetterLifecycleOnEnrolledStudent(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("requires seeded TEST_DATABASE_URL")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	svc := NewService(NewPostgresRepository(pool))
	tu := Actor{SchoolID: 1, UserID: 2, Roles: []string{"tu"}}
	wali := Actor{SchoolID: 1, UserID: 1, Roles: []string{"guru"}}
	other := Actor{SchoolID: 1, UserID: 2, Roles: []string{"guru"}}
	foreign := Actor{SchoolID: 999, UserID: 1, Roles: []string{"guru"}}
	in := Submission{ClassID: 1, StudentID: 1, RequestID: uuid.NewString(), Category: "sakit", StartsOn: "2026-08-19", EndsOn: "2026-08-20", Filename: "surat.pdf", Document: []byte("%PDF-1.7 local fixture")}
	if _, err := svc.Submit(ctx, tu, in); !errors.Is(err, ErrForbidden) {
		t.Fatalf("TU submitted a letter: %v", err)
	}
	if _, err := svc.Students(ctx, tu); !errors.Is(err, ErrForbidden) {
		t.Fatalf("TU listed letter students: %v", err)
	}
	for _, a := range []Actor{other, foreign} {
		students, err := svc.Students(ctx, a)
		if err != nil || len(students) != 0 {
			t.Fatalf("unexpected student options for %+v: %v, %v", a, students, err)
		}
		if _, err := svc.Submit(ctx, a, in); !errors.Is(err, ErrNotFound) {
			t.Fatalf("submission outside homeroom: %v", err)
		}
	}
	students, err := svc.Students(ctx, wali)
	if err != nil || len(students) == 0 {
		t.Fatalf("missing homeroom students: %v", err)
	}
	for _, student := range students {
		if student.ClassID != in.ClassID {
			t.Fatalf("student from another class: %+v", student)
		}
	}
	row, err := svc.Submit(ctx, wali, in)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _, _ = pool.Exec(ctx, "DELETE FROM dispensation_requests WHERE id=$1 AND school_id=1", row.ID) }()
	if row.Status != "approved" || row.DecidedAt == nil {
		t.Fatalf("upload did not return an approved letter: %+v", row)
	}
	var recordedBy, approvedBy int64
	if err := pool.QueryRow(ctx, "SELECT submitted_by, decided_by FROM dispensation_requests WHERE id=$1", row.ID).Scan(&recordedBy, &approvedBy); err != nil || recordedBy != wali.UserID || approvedBy != wali.UserID {
		t.Fatalf("unexpected audit identity: author=%d approver=%d err=%v", recordedBy, approvedBy, err)
	}
	repeat, err := svc.Submit(ctx, wali, in)
	if err != nil || row.ID != repeat.ID || repeat.DecidedAt == nil || !row.DecidedAt.Equal(*repeat.DecidedAt) {
		t.Fatal("duplicate submission", err)
	}
	in.Note = "changed"
	if _, err := svc.Submit(ctx, wali, in); !errors.Is(err, ErrConflict) {
		t.Fatal("changed replay", err)
	}
	for _, a := range []Actor{other, foreign} {
		rows, err := svc.ListReview(ctx, a, "approved", nil)
		if err != nil || len(rows.Items) != 0 {
			t.Fatal("unexpected review queue", err)
		}
		if _, err := svc.Document(ctx, a, row.ID); !errors.Is(err, ErrNotFound) {
			t.Fatal("unauthorized attachment", err)
		}
	}
	roster := attendance.NewPostgresRepository(pool)
	checkLetter := func(date, want string) {
		t.Helper()
		dateValue, err := time.Parse(time.DateOnly, date)
		if err != nil {
			t.Fatal(err)
		}
		session, err := roster.CreateSession(ctx, 1, 1, 1, nil, dateValue)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _, _ = pool.Exec(ctx, "DELETE FROM attendance_sessions WHERE id=$1", session.ID) })
		rows, err := roster.ListAttendances(ctx, session.ID, 1)
		if err != nil || len(rows) == 0 {
			t.Fatalf("roster: %v", err)
		}
		found := false
		for _, r := range rows {
			expected := ""
			if r.StudentID == 1 {
				expected = want
				found = true
			}
			if r.ApprovedLetter != expected || r.Status != nil {
				t.Fatalf("unexpected roster indicator: %+v", r)
			}
		}
		schoolView, err := attendance.NewService(roster).GetSession(ctx, attendance.Actor{UserID: 2, SchoolID: 1, ReadSchool: true}, session.ID)
		if err != nil {
			t.Fatal(err)
		}
		for _, student := range schoolView.Attendances {
			if student.ApprovedLetter != "" {
				t.Fatal("school-wide roster exposed letter")
			}
		}
		if !found {
			t.Fatal("missing student")
		}
	}
	checkLetter(in.StartsOn, "sakit")
	checkLetter(in.EndsOn, "sakit")
	checkLetter("2026-08-21", "")
	fresh := NewService(NewPostgresRepository(pool))
	records, err := fresh.ListReview(ctx, wali, "approved", nil)
	if err != nil || len(records.Items) == 0 || records.Items[0].ID != row.ID {
		t.Fatal("reload", err)
	}
	doc, err := fresh.Document(ctx, wali, row.ID)
	if err != nil || string(doc.Content) != string(in.Document) {
		t.Fatal("attachment mismatch", err)
	}
	if _, err := fresh.Document(ctx, tu, row.ID); !errors.Is(err, ErrForbidden) {
		t.Fatalf("TU accessed an attachment: %v", err)
	}
	// TU submissions created before direct approval still require a homeroom decision.
	var legacyID int64
	err = pool.QueryRow(ctx, `INSERT INTO dispensation_requests
		(school_id, class_id, student_id, submitted_by, request_id, category, starts_on, ends_on,
		 filename, mime_type, document_hash, document, status)
		SELECT school_id, class_id, student_id, $2, $3, 'izin', DATE '2026-08-24', DATE '2026-08-24',
		 filename, mime_type, document_hash, document, 'pending'
		FROM dispensation_requests WHERE id=$1 RETURNING id`, row.ID, tu.UserID, uuid.NewString()).Scan(&legacyID)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = pool.Exec(ctx, "DELETE FROM dispensation_requests WHERE id=$1", legacyID) })
	pending, err := svc.ListReview(ctx, wali, "pending", nil)
	if err != nil || len(pending.Items) == 0 || pending.Items[0].ID != legacyID {
		t.Fatalf("legacy pending review: %+v, %v", pending, err)
	}
	decision := Decision{Status: "approved"}
	for _, a := range []Actor{other, foreign} {
		if _, err := svc.Decide(ctx, a, legacyID, decision); !errors.Is(err, ErrNotFound) {
			t.Fatalf("unassigned approval: %v", err)
		}
	}
	for range 2 {
		saved, err := svc.Decide(ctx, wali, legacyID, decision)
		if err != nil || saved.Status != "approved" {
			t.Fatalf("legacy approval: %+v, %v", saved, err)
		}
	}
	if _, err := svc.Decide(ctx, wali, legacyID, Decision{Status: "rejected", Reason: "late"}); !errors.Is(err, ErrConflict) {
		t.Fatalf("terminal decision changed: %v", err)
	}
}
