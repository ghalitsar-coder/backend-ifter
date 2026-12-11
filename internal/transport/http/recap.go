package httptransport

import (
	"errors"
	"log/slog"
	"net/http"
	"slices"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/ghalitsar-coder/backend-ifter/internal/platform/database"
	"github.com/ghalitsar-coder/backend-ifter/internal/recap"
	"github.com/ghalitsar-coder/backend-ifter/internal/transport/http/middleware"
	"github.com/ghalitsar-coder/backend-ifter/internal/transport/http/response"
)

type recapHandler struct {
	service *recap.Service
	log     *slog.Logger
}

func newRecapHandler(service *recap.Service, log *slog.Logger) *recapHandler {
	return &recapHandler{service: service, log: log}
}

type recapPeriodRequest struct {
	Month int `json:"bulan" binding:"required"`
	Year  int `json:"tahun" binding:"required"`
}

type verifyRecapRequest struct {
	Revision string `json:"revision" binding:"required"`
}

func (h *recapHandler) GenerateStudentRecaps(c *gin.Context) {
	_, schoolID, ok := recapActor(c)
	if !ok {
		return
	}
	var req recapPeriodRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusUnprocessableEntity, "invalid_request", "bulan and tahun are required")
		return
	}
	items, err := h.service.GenerateStudentRecaps(c.Request.Context(), schoolID, req.Month, req.Year)
	if err != nil {
		h.writeError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, items)
}

func (h *recapHandler) ListStudentRecaps(c *gin.Context) {
	userID, schoolID, ok := recapActor(c)
	if !ok {
		return
	}
	month, monthErr := strconv.Atoi(c.Query("bulan"))
	year, yearErr := strconv.Atoi(c.Query("tahun"))
	if monthErr != nil || yearErr != nil {
		response.Error(c, http.StatusUnprocessableEntity, "invalid_period", "bulan and tahun are required integers")
		return
	}
	items, err := h.service.ListStudentRecaps(c.Request.Context(), schoolID, month, year, recapReadScope(c, userID))
	if err != nil {
		h.writeError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, items)
}

// ListStudentDailyAttendances returns the per-day attendance of one student for a period.
func (h *recapHandler) ListStudentDailyAttendances(c *gin.Context) {
	userID, schoolID, ok := recapActor(c)
	if !ok {
		return
	}
	studentID, idErr := strconv.ParseInt(c.Param("id"), 10, 64)
	if idErr != nil || studentID <= 0 {
		response.Error(c, http.StatusUnprocessableEntity, "invalid_id", "student id must be a positive integer")
		return
	}
	month, monthErr := strconv.Atoi(c.Query("bulan"))
	year, yearErr := strconv.Atoi(c.Query("tahun"))
	if monthErr != nil || yearErr != nil {
		response.Error(c, http.StatusUnprocessableEntity, "invalid_period", "bulan and tahun are required integers")
		return
	}
	scope := recapReadScope(c, userID)
	for key, dest := range map[string]**int64{"class_id": &scope.ClassID, "class_subject_id": &scope.ClassSubjectID} {
		if raw, present := c.GetQuery(key); present {
			id, err := strconv.ParseInt(raw, 10, 64)
			if err != nil || id <= 0 {
				h.writeError(c, recap.ErrInvalidID)
				return
			}
			*dest = &id
		}
	}
	items, err := h.service.ListStudentDailyAttendances(c.Request.Context(), studentID, schoolID, month, year, scope)
	if err != nil {
		h.writeError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, items)
}

func (h *recapHandler) VerifyStudentRecap(c *gin.Context) {
	userID, schoolID, ok := recapActor(c)
	if !ok {
		return
	}
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.Error(c, http.StatusBadRequest, "invalid_id", "id must be a positive integer")
		return
	}
	var req verifyRecapRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.writeError(c, recap.ErrInvalidRevision)
		return
	}
	verified, err := h.service.VerifyStudentRecap(c.Request.Context(), id, schoolID, userID, req.Revision)
	if err != nil {
		h.writeError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, verified)
}

func (h *recapHandler) GenerateStaffRecaps(c *gin.Context) {
	_, schoolID, ok := recapActor(c)
	if !ok {
		return
	}
	var req recapPeriodRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusUnprocessableEntity, "invalid_request", "bulan and tahun are required")
		return
	}
	items, err := h.service.GenerateStaffRecaps(c.Request.Context(), schoolID, req.Month, req.Year)
	if err != nil {
		h.writeError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, items)
}

func (h *recapHandler) ListStaffRecaps(c *gin.Context) {
	_, schoolID, ok := recapActor(c)
	if !ok {
		return
	}
	month, monthErr := strconv.Atoi(c.Query("bulan"))
	year, yearErr := strconv.Atoi(c.Query("tahun"))
	if monthErr != nil || yearErr != nil {
		response.Error(c, http.StatusUnprocessableEntity, "invalid_period", "bulan and tahun are required integers")
		return
	}
	items, err := h.service.ListStaffRecaps(c.Request.Context(), schoolID, month, year)
	if err != nil {
		h.writeError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, items)
}

func (h *recapHandler) VerifyStaffRecap(c *gin.Context) {
	userID, schoolID, ok := recapActor(c)
	if !ok {
		return
	}
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.Error(c, http.StatusBadRequest, "invalid_id", "id must be a positive integer")
		return
	}
	var req verifyRecapRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.writeError(c, recap.ErrInvalidRevision)
		return
	}
	verified, err := h.service.VerifyStaffRecap(c.Request.Context(), id, schoolID, userID, req.Revision)
	if err != nil {
		h.writeError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, verified)
}

func recapActor(c *gin.Context) (int64, int64, bool) {
	claims, ok := middleware.CurrentClaims(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "unauthorized", "authentication required")
		return 0, 0, false
	}
	userID, err := strconv.ParseInt(claims.Subject, 10, 64)
	if err != nil || userID <= 0 {
		response.Error(c, http.StatusForbidden, "invalid_subject", "token subject must be a user id")
		return 0, 0, false
	}
	if claims.SchoolID <= 0 {
		response.Error(c, http.StatusForbidden, "invalid_school", "token must carry a school id")
		return 0, 0, false
	}
	return userID, claims.SchoolID, true
}

func recapReadScope(c *gin.Context, userID int64) recap.StudentReadScope {
	claims, _ := middleware.CurrentClaims(c)
	for _, role := range []string{"tu", "admin", "kepala_sekolah", "kepsek"} {
		if slices.Contains(claims.Roles, role) {
			return recap.StudentReadScope{}
		}
	}
	return recap.StudentReadScope{TeacherUserID: &userID}
}

func (h *recapHandler) writeError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, recap.ErrForbidden):
		response.Error(c, http.StatusForbidden, "forbidden", "school scope is required")
	case errors.Is(err, recap.ErrInvalidPeriod):
		response.Error(c, http.StatusUnprocessableEntity, "invalid_period", "bulan must be 1-12 and tahun must be a valid year")
	case errors.Is(err, recap.ErrInvalidID):
		response.Error(c, http.StatusBadRequest, "invalid_id", "id must be a positive integer")
	case errors.Is(err, recap.ErrInvalidRevision):
		response.Error(c, http.StatusUnprocessableEntity, "invalid_revision", "a reviewed recap revision is required")
	case errors.Is(err, recap.ErrNotFound), database.IsNotFound(err):
		response.Error(c, http.StatusNotFound, "not_found", "student attendance recap not found")
	case errors.Is(err, recap.ErrLocked):
		response.Error(c, http.StatusConflict, "locked", "student attendance recap is already locked")
	case errors.Is(err, recap.ErrNoAttendance):
		response.Error(c, http.StatusConflict, "student_recap_empty", "no finalized student attendance in this period")
	case errors.Is(err, recap.ErrStale):
		response.Error(c, http.StatusConflict, "recap_stale", "review the current source and verify a completed period with finalized attendance")
	default:
		h.log.Error("student_recap_request_failed", "request_id", response.RequestID(c), "error", err)
		response.Error(c, http.StatusInternalServerError, "internal_error", "internal server error")
	}
}

func (h *recapHandler) ListTeacherAttendanceSessions(c *gin.Context) {
	_, schoolID, ok := recapActor(c)
	if !ok {
		return
	}
	var period struct {
		Month *int `form:"bulan"`
		Year  *int `form:"tahun"`
	}
	if err := c.ShouldBindQuery(&period); err != nil {
		h.writeError(c, recap.ErrInvalidPeriod)
		return
	}
	items, err := h.service.ListTeacherAttendanceSessions(c.Request.Context(), schoolID, period.Month, period.Year)
	if err != nil {
		h.writeError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, items)
}
