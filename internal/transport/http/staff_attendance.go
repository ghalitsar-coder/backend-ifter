package httptransport

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/ghalitsar-coder/backend-ifter/internal/staffattendance"
	"github.com/ghalitsar-coder/backend-ifter/internal/transport/http/middleware"
	"github.com/ghalitsar-coder/backend-ifter/internal/transport/http/response"
)

type staffAttendanceHandler struct {
	service *staffattendance.Service
	log     *slog.Logger
}

func (h staffAttendanceHandler) mount(secured *gin.RouterGroup) {
	group := secured.Group("/staff/attendance")
	tu := middleware.RequireRoles("tu")
	group.GET("/daily", tu, h.daily)
	group.PUT("/daily/:id", tu, h.putManual)
	group.GET("/me", middleware.RequireRoles("guru"), h.personal)
}

func (h staffAttendanceHandler) daily(c *gin.Context) {
	_, schoolID, ok := qrActor(c)
	if !ok {
		return
	}
	value, err := h.service.Daily(c.Request.Context(), schoolID, c.Query("tanggal"))
	h.respond(c, value, err)
}

func (h staffAttendanceHandler) putManual(c *gin.Context) {
	userID, schoolID, ok := qrActor(c)
	if !ok {
		return
	}
	id, ok := parsePositiveID(c, "id")
	if !ok {
		return
	}
	var input staffattendance.ManualInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Error(c, http.StatusUnprocessableEntity, "invalid_request", "expected one staff attendance object")
		return
	}
	value, err := h.service.PutManual(c.Request.Context(), schoolID, userID, id, input)
	h.respond(c, value, err)
}

func (h staffAttendanceHandler) personal(c *gin.Context) {
	userID, schoolID, ok := qrActor(c)
	if !ok {
		return
	}
	month, monthErr := strconv.Atoi(c.DefaultQuery("bulan", "0"))
	year, yearErr := strconv.Atoi(c.DefaultQuery("tahun", "0"))
	if monthErr != nil || yearErr != nil {
		h.respond(c, nil, staffattendance.ErrInvalidPeriod)
		return
	}
	value, err := h.service.Personal(c.Request.Context(), schoolID, userID, month, year)
	h.respond(c, value, err)
}

func (h staffAttendanceHandler) respond(c *gin.Context, value any, err error) {
	switch {
	case err == nil:
		response.JSON(c, http.StatusOK, value)
	case errors.Is(err, staffattendance.ErrInvalidDate):
		response.Error(c, http.StatusUnprocessableEntity, "invalid_date", err.Error())
	case errors.Is(err, staffattendance.ErrInvalidPeriod):
		response.Error(c, http.StatusUnprocessableEntity, "invalid_period", err.Error())
	case errors.Is(err, staffattendance.ErrInvalidStatus):
		response.Error(c, http.StatusUnprocessableEntity, "invalid_status", err.Error())
	case errors.Is(err, staffattendance.ErrInvalidNote):
		response.Error(c, http.StatusUnprocessableEntity, "invalid_note", err.Error())
	case errors.Is(err, staffattendance.ErrInvalidRevision):
		response.Error(c, http.StatusUnprocessableEntity, "invalid_revision", err.Error())
	case errors.Is(err, staffattendance.ErrConflict):
		response.Error(c, http.StatusConflict, "attendance_conflict", "staff attendance changed since it was displayed")
	case errors.Is(err, staffattendance.ErrNotFound):
		response.Error(c, http.StatusNotFound, "not_found", "active staff or school not found")
	case errors.Is(err, staffattendance.ErrPeriodLocked):
		response.Error(c, http.StatusConflict, "recap_locked", "staff attendance recap is locked")
	default:
		h.log.Error("staff_attendance_request_failed", "request_id", response.RequestID(c), "error", err)
		response.Error(c, http.StatusInternalServerError, "internal_error", "internal server error")
	}
}
