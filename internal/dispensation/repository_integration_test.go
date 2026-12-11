package dispensation

import (
	"context"
	"errors"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"os"
	"testing"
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
	defer pool.Close()
	svc := NewService(NewPostgresRepository(pool))
	tu := Actor{SchoolID: 1, UserID: 2, Roles: []string{"tu"}}
	wali := Actor{SchoolID: 1, UserID: 1, Roles: []string{"guru"}}
	other := Actor{SchoolID: 1, UserID: 2, Roles: []string{"guru"}}
	foreign := Actor{SchoolID: 999, UserID: 1, Roles: []string{"guru"}}
	in := Submission{ClassID: 1, StudentID: 1, RequestID: uuid.NewString(), Category: "sakit", StartsOn: "2026-08-19", EndsOn: "2026-08-20", Filename: "surat.pdf", Document: []byte("%PDF-1.7 local fixture")}
	if _, err := svc.Submit(ctx, wali, in); !errors.Is(err, ErrForbidden) {
		t.Fatalf("teacher submit: %v", err)
	}
	foreignTU := tu
	foreignTU.SchoolID = 999
	if _, err := svc.Submit(ctx, foreignTU, in); !errors.Is(err, ErrNotFound) {
		t.Fatalf("foreign enrollment: %v", err)
	}
	row, err := svc.Submit(ctx, tu, in)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _, _ = pool.Exec(ctx, "DELETE FROM dispensation_requests WHERE id=$1 AND school_id=1", row.ID) }()
	repeat, err := svc.Submit(ctx, tu, in)
	if err != nil || row.ID != repeat.ID {
		t.Fatal("duplicate submission", err)
	}
	in.Note = "changed"
	if _, err := svc.Submit(ctx, tu, in); !errors.Is(err, ErrConflict) {
		t.Fatal("changed replay", err)
	}
	for _, a := range []Actor{other, foreign} {
		rows, err := svc.ListReview(ctx, a, "pending", nil)
		if err != nil || len(rows.Items) != 0 {
			t.Fatal("unexpected review queue", err)
		}
		if _, err := svc.Document(ctx, a, row.ID); !errors.Is(err, ErrNotFound) {
			t.Fatal("unauthorized attachment", err)
		}
	}
	decision := Decision{Status: "approved"}
	if _, err := svc.Decide(ctx, tu, row.ID, decision); !errors.Is(err, ErrForbidden) {
		t.Fatal("TU approved letter", err)
	}
	for _, a := range []Actor{other, foreign} {
		if _, err := svc.Decide(ctx, a, row.ID, decision); !errors.Is(err, ErrNotFound) {
			t.Fatal("unassigned approval", err)
		}
	}
	for range 2 {
		saved, err := svc.Decide(ctx, wali, row.ID, decision)
		if err != nil || saved.Status != "approved" {
			t.Fatal("approval", err)
		}
	}
	if _, err := svc.Decide(ctx, wali, row.ID, Decision{Status: "rejected", Reason: "late"}); !errors.Is(err, ErrConflict) {
		t.Fatal("terminal decision changed", err)
	}
	fresh := NewService(NewPostgresRepository(pool))
	records, err := fresh.ListReview(ctx, wali, "approved", nil)
	if err != nil || len(records.Items) == 0 || records.Items[0].ID != row.ID {
		t.Fatal("reload", err)
	}
	doc, err := fresh.Document(ctx, wali, row.ID)
	if err != nil || string(doc.Content) != string(in.Document) {
		t.Fatal("attachment mismatch", err)
	}
}
