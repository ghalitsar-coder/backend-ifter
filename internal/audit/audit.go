package audit

import (
	"context"
	"errors"
	"github.com/ghalitsar-coder/backend-ifter/internal/db"
	"time"
)

type Event struct {
	ID         int64     `json:"id"`
	ActorID    int64     `json:"actor_id"`
	Action     string    `json:"action"`
	ResourceID *int64    `json:"resource_id"`
	RequestID  string    `json:"request_id"`
	Status     *int32    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
}

type Repository struct{ queries *db.Queries }

func NewRepository(conn db.DBTX) *Repository { return &Repository{db.New(conn)} }

func (r *Repository) Start(ctx context.Context, school, actor int64, action string, resource *int64, request string) (int64, error) {
	return r.queries.StartAuditEvent(ctx, db.StartAuditEventParams{SchoolID: school, ActorID: actor, Action: action, ResourceID: resource, RequestID: request})
}
func (r *Repository) Finish(ctx context.Context, school, id int64, status int32) error {
	count, err := r.queries.FinishAuditEvent(ctx, db.FinishAuditEventParams{SchoolID: school, ID: id, Status: &status})
	if err == nil && count != 1 {
		return errors.New("audit entry missing or already finalized")
	}
	return err
}
func (r *Repository) List(ctx context.Context, school, before int64) ([]Event, error) {
	rows, err := r.queries.AuditEventsBefore(ctx, db.AuditEventsBeforeParams{SchoolID: school, BeforeID: before})
	if err != nil {
		return nil, err
	}
	events := make([]Event, 0, len(rows))
	for _, row := range rows {
		events = append(events, Event(row))
	}
	return events, nil
}
