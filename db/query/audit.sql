-- name: StartAuditEvent :one
INSERT INTO school_audit_events (school_id, actor_id, action, resource_id, request_id)
VALUES ($1, $2, $3, $4, $5) RETURNING id;

-- name: FinishAuditEvent :execrows
UPDATE school_audit_events SET status = $3 WHERE school_id = $1 AND id = $2 AND status IS NULL;

-- name: AuditEventsBefore :many
SELECT id, actor_id, action, resource_id, request_id, status, created_at
FROM school_audit_events WHERE school_id = $1 AND (sqlc.arg(before_id)::bigint = 0 OR id < sqlc.arg(before_id))
ORDER BY id DESC LIMIT 50;
