package httptransport

import (
	"errors"
	"github.com/ghalitsar-coder/backend-ifter/internal/dispensation"
	"github.com/ghalitsar-coder/backend-ifter/internal/transport/http/middleware"
	"github.com/ghalitsar-coder/backend-ifter/internal/transport/http/response"
	"github.com/gin-gonic/gin"
	"strconv"
)

func mountLetters(secured *gin.RouterGroup, s *dispensation.Service) {
	group := secured.Group("/letters", middleware.RequireRoles("tu", "guru"))
	group.GET("/students", middleware.RequireRoles("tu"), func(c *gin.Context) { v, e := s.Students(c.Request.Context(), letterActor(c)); letterResult(c, v, e) })
	group.GET("", func(c *gin.Context) {
		var before *int64
		if c.Query("before") != "" {
			id, e := strconv.ParseInt(c.Query("before"), 10, 64)
			if e != nil || id <= 0 {
				letterResult(c, nil, dispensation.ErrInvalidInput)
				return
			}
			before = &id
		}
		v, e := s.ListReview(c.Request.Context(), letterActor(c), c.DefaultQuery("status", "pending"), before)
		letterResult(c, v, e)
	})
	group.POST("", middleware.RequireRoles("tu"), func(c *gin.Context) {
		var in dispensation.Submission
		if c.ShouldBindJSON(&in) != nil {
			letterResult(c, nil, dispensation.ErrInvalidInput)
			return
		}
		v, e := s.Submit(c.Request.Context(), letterActor(c), in)
		letterResult(c, v, e)
	})
	group.PUT("/:id/decision", middleware.RequireRoles("guru"), func(c *gin.Context) {
		id, ok := parsePositiveID(c, "id")
		if !ok {
			return
		}
		var in dispensation.Decision
		if c.ShouldBindJSON(&in) != nil {
			letterResult(c, nil, dispensation.ErrInvalidInput)
			return
		}
		v, e := s.Decide(c.Request.Context(), letterActor(c), id, in)
		letterResult(c, v, e)
	})
	group.GET("/:id/document", func(c *gin.Context) {
		id, ok := parsePositiveID(c, "id")
		if !ok {
			return
		}
		v, e := s.Document(c.Request.Context(), letterActor(c), id)
		letterResult(c, v, e)
	})
}
func letterActor(c *gin.Context) dispensation.Actor {
	claims, _ := middleware.CurrentClaims(c)
	id, _ := strconv.ParseInt(claims.Subject, 10, 64)
	return dispensation.Actor{SchoolID: claims.SchoolID, UserID: id, Roles: claims.Roles}
}
func letterResult(c *gin.Context, v any, e error) {
	switch {
	case e == nil:
		response.JSON(c, 200, v)
	case errors.Is(e, dispensation.ErrForbidden):
		response.Error(c, 403, "forbidden", e.Error())
	case errors.Is(e, dispensation.ErrNotFound):
		response.Error(c, 404, "not_found", e.Error())
	case errors.Is(e, dispensation.ErrConflict):
		response.Error(c, 409, "conflict", e.Error())
	case errors.Is(e, dispensation.ErrInvalidInput), errors.Is(e, dispensation.ErrInvalidDate), errors.Is(e, dispensation.ErrInvalidFile), errors.Is(e, dispensation.ErrFileTooLarge):
		response.Error(c, 422, "invalid_letter", e.Error())
	default:
		response.Error(c, 500, "internal_error", "letter operation failed")
	}
}
