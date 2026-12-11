package httptransport

import (
	"context"
	"github.com/ghalitsar-coder/backend-ifter/internal/audit"
	"github.com/ghalitsar-coder/backend-ifter/internal/transport/http/middleware"
	"github.com/ghalitsar-coder/backend-ifter/internal/transport/http/response"
	"github.com/gin-gonic/gin"
	"log/slog"
	"net/http"
	"strconv"
	"time"
)

type auditStore interface {
	Start(context.Context, int64, int64, string, *int64, string) (int64, error)
	Finish(context.Context, int64, int64, int32) error
	List(context.Context, int64, int64) ([]audit.Event, error)
}

func auditMutations(store auditStore, log *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Method == http.MethodGet || c.Request.Method == http.MethodHead {
			c.Next()
			return
		}
		claims, _ := middleware.CurrentClaims(c)
		actor, err := strconv.ParseInt(claims.Subject, 10, 64)
		if err != nil || actor <= 0 {
			response.Error(c, 403, "invalid_subject", "invalid account")
			return
		}
		var resource *int64
		if id, err := strconv.ParseInt(c.Param("id"), 10, 64); err == nil && id > 0 {
			resource = &id
		}
		id, err := store.Start(c.Request.Context(), claims.SchoolID, actor, c.Request.Method+" "+c.FullPath(), resource, response.RequestID(c))
		if err != nil {
			log.Error("audit_start_failed", "error", err)
			response.Error(c, 503, "audit_unavailable", "audit service unavailable")
			return
		}
		// An interrupted request stays pending. Never report a successful mutation twice.
		c.Next()
		ctx, cancel := context.WithTimeout(context.WithoutCancel(c.Request.Context()), 3*time.Second)
		defer cancel()
		if err := store.Finish(ctx, claims.SchoolID, id, int32(c.Writer.Status())); err != nil {
			log.Error("audit_finish_failed", "event_id", id, "error", err)
		}
	}
}

func listAudit(store auditStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		before, err := strconv.ParseInt(c.DefaultQuery("before", "0"), 10, 64)
		if err != nil || before < 0 {
			response.Error(c, 422, "invalid_cursor", "before must be a nonnegative event id")
			return
		}
		claims, _ := middleware.CurrentClaims(c)
		rows, err := store.List(c.Request.Context(), claims.SchoolID, before)
		if err != nil {
			response.Error(c, 503, "audit_unavailable", "audit service unavailable")
			return
		}
		response.JSON(c, 200, rows)
	}
}
