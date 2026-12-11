package audit

import (
	"context"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestAuditPersistenceAndIsolation(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	r := NewRepository(tx)
	id, err := r.Start(ctx, 1, 1, "PUT /v1/test/:id", nil, "audit-test")
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Finish(ctx, 999, id, 200); err == nil {
		t.Fatal("foreign tenant finalized event")
	}
	if err := r.Finish(ctx, 1, id, 200); err != nil {
		t.Fatal(err)
	}
	if err := r.Finish(ctx, 1, id, 403); err == nil {
		t.Fatal("finalized status overwritten")
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	defer func() { _, _ = pool.Exec(ctx, "DELETE FROM school_audit_events WHERE school_id=1 AND id=$1", id) }()
	reloaded := NewRepository(pool)
	rows, err := reloaded.List(ctx, 1, id+1)
	if err != nil || len(rows) == 0 || rows[0].ID != id || rows[0].Status == nil || *rows[0].Status != 200 {
		t.Fatalf("reload failed: %v", err)
	}
	outside, err := reloaded.List(ctx, 999, id+1)
	if err != nil || len(outside) != 0 {
		t.Fatalf("foreign rows: %v", err)
	}
}
