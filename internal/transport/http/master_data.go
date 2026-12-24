package httptransport

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/ghalitsar-coder/backend-ifter/internal/masterdata"
	"github.com/ghalitsar-coder/backend-ifter/internal/transport/http/middleware"
	"github.com/ghalitsar-coder/backend-ifter/internal/transport/http/response"
)

type masterDataHandler struct {
	academic *masterdata.AcademicService
	people   *masterdata.PeopleService
	log      *slog.Logger
}

func (h *masterDataHandler) mount(secured *gin.RouterGroup) {
	routes := secured.Group("/master-data", middleware.RequireRoles("admin"))
	routes.GET("", h.overview)
	routes.PUT("/school", h.updateSchool)
	routes.POST("/academic-years", masterCreate(h, h.academic.CreateAcademicYear))
	routes.PUT("/academic-years/:id", masterUpdate(h, h.academic.UpdateAcademicYear))
	routes.DELETE("/academic-years/:id", masterDelete(h, h.academic.DeleteAcademicYear))
	routes.PUT("/academic-years/:id/active", h.activateAcademicYear)
	routes.POST("/classes", masterCreate(h, h.academic.CreateClass))
	routes.PUT("/classes/:id", masterUpdate(h, h.academic.UpdateClass))
	routes.DELETE("/classes/:id", masterDelete(h, h.academic.DeleteClass))
	routes.PUT("/classes/:id/homeroom", masterUpdate(h, h.setHomeroom))
	routes.DELETE("/classes/:id/subjects/:subject_id", h.unassignSubject)
	routes.POST("/students", masterCreate(h, h.people.CreateStudent))
	routes.PUT("/students/:id", masterUpdate(h, h.people.UpdateStudent))
	routes.DELETE("/students/:id", masterDelete(h, h.people.DeactivateStudent))
	routes.PUT("/students/:id/enrollment", masterUpdate(h, h.people.ChangeEnrollment))
	routes.POST("/staff", masterCreate(h, h.people.CreateStaff))
	routes.PUT("/staff/:id", masterUpdate(h, h.people.UpdateStaffProfile))
	routes.PUT("/staff/:id/access", masterUpdate(h, h.people.UpdateStaffAccess))
	routes.POST("/staff/:id/password-reset", h.resetStaffPassword)
	routes.POST("/subjects", masterCreate(h, h.academic.CreateSubject))
	routes.PUT("/subjects/:id", masterUpdate(h, h.academic.UpdateSubject))
	routes.PUT("/classes/:id/subjects/:subject_id", h.assignSubject)
	routes.POST("/holidays", masterCreate(h, h.academic.CreateHoliday))
	routes.PUT("/holidays/:id", masterUpdate(h, h.academic.UpdateHoliday))
	routes.DELETE("/holidays/:id", masterDelete(h, h.academic.DeleteHoliday))
}

func (h *masterDataHandler) resetStaffPassword(c *gin.Context) {
	id, ok := parsePositiveID(c, "id")
	if !ok {
		return
	}
	input, ok := readMasterInput[masterdata.StaffPasswordResetInput](c)
	if !ok {
		return
	}
	claims, _ := middleware.CurrentClaims(c)
	staff, err := h.people.ResetStaffPassword(c.Request.Context(), claims.SchoolID, id, input)
	if err == nil {
		h.log.Info("staff_password_reset", "request_id", response.RequestID(c), "school_id", claims.SchoolID,
			"operator_id", claims.Subject, "staff_id", id)
	}
	h.respond(c, http.StatusOK, staff, err)
}

func (h *masterDataHandler) overview(c *gin.Context) {
	claims, _ := middleware.CurrentClaims(c)
	ctx := c.Request.Context()
	academic, err := h.academic.Overview(ctx, claims.SchoolID)
	if err != nil {
		h.writeError(c, err)
		return
	}
	students, err := h.people.ListStudents(ctx, claims.SchoolID)
	if err != nil {
		h.writeError(c, err)
		return
	}
	staff, err := h.people.ListStaff(ctx, claims.SchoolID)
	if err != nil {
		h.writeError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, struct {
		masterdata.AcademicOverview
		Students []masterdata.Student `json:"students"`
		Staff    []masterdata.Staff   `json:"staff"`
	}{AcademicOverview: academic, Students: students, Staff: staff})
}

func (h *masterDataHandler) updateSchool(c *gin.Context) {
	input, ok := readMasterInput[masterdata.SchoolUpdateInput](c)
	if !ok {
		return
	}
	claims, _ := middleware.CurrentClaims(c)
	school, err := h.academic.UpdateSchool(c.Request.Context(), claims.SchoolID, input)
	h.respond(c, http.StatusOK, school, err)
}

func (h *masterDataHandler) unassignSubject(c *gin.Context) {
	classID, ok := parsePositiveID(c, "id")
	if !ok {
		return
	}
	subjectID, ok := parsePositiveID(c, "subject_id")
	if !ok {
		return
	}
	claims, _ := middleware.CurrentClaims(c)
	err := h.academic.UnassignSubject(c.Request.Context(), claims.SchoolID, classID, subjectID)
	h.respond(c, http.StatusOK, struct {
		ClassID   int64 `json:"class_id"`
		SubjectID int64 `json:"subject_id"`
	}{ClassID: classID, SubjectID: subjectID}, err)
}

func (h *masterDataHandler) activateAcademicYear(c *gin.Context) {
	id, ok := parsePositiveID(c, "id")
	if !ok {
		return
	}
	claims, _ := middleware.CurrentClaims(c)
	year, err := h.academic.ActivateAcademicYear(c.Request.Context(), claims.SchoolID, id)
	h.respond(c, http.StatusOK, year, err)
}

type masterHomeroomInput struct {
	OnlyIfEmpty bool            `json:"only_if_empty"`
	StaffID     json.RawMessage `json:"staff_id"`
}

func (h *masterDataHandler) setHomeroom(ctx context.Context, schoolID, classID int64, input masterHomeroomInput) (masterdata.Class, error) {
	var staffID *int64
	if err := json.Unmarshal(input.StaffID, &staffID); err != nil {
		return masterdata.Class{}, masterdata.ErrInvalidInput
	}
	return h.academic.SetHomeroom(ctx, schoolID, classID, staffID, input.OnlyIfEmpty)
}

type masterAssignmentInput struct {
	OnlyIfEmpty bool  `json:"only_if_empty"`
	TeacherID   int64 `json:"teacher_id"`
}

func (h *masterDataHandler) assignSubject(c *gin.Context) {
	classID, ok := parsePositiveID(c, "id")
	if !ok {
		return
	}
	subjectID, ok := parsePositiveID(c, "subject_id")
	if !ok {
		return
	}
	input, ok := readMasterInput[masterAssignmentInput](c)
	if !ok {
		return
	}
	claims, _ := middleware.CurrentClaims(c)
	assignment, err := h.academic.AssignSubject(c.Request.Context(), claims.SchoolID, classID, subjectID, input.TeacherID, input.OnlyIfEmpty)
	h.respond(c, http.StatusOK, assignment, err)
}

func masterCreate[I, O any](h *masterDataHandler, create func(context.Context, int64, I) (O, error)) gin.HandlerFunc {
	return func(c *gin.Context) {
		input, ok := readMasterInput[I](c)
		if !ok {
			return
		}
		claims, _ := middleware.CurrentClaims(c)
		value, err := create(c.Request.Context(), claims.SchoolID, input)
		h.respond(c, http.StatusCreated, value, err)
	}
}

func masterUpdate[I, O any](h *masterDataHandler, update func(context.Context, int64, int64, I) (O, error)) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := parsePositiveID(c, "id")
		if !ok {
			return
		}
		input, ok := readMasterInput[I](c)
		if !ok {
			return
		}
		claims, _ := middleware.CurrentClaims(c)
		value, err := update(c.Request.Context(), claims.SchoolID, id, input)
		h.respond(c, http.StatusOK, value, err)
	}
}

func masterDelete[O any](h *masterDataHandler, remove func(context.Context, int64, int64) (O, error)) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := parsePositiveID(c, "id")
		if !ok {
			return
		}
		claims, _ := middleware.CurrentClaims(c)
		value, err := remove(c.Request.Context(), claims.SchoolID, id)
		h.respond(c, http.StatusOK, value, err)
	}
}

func readMasterInput[I any](c *gin.Context) (I, bool) {
	var input *I
	decoder := json.NewDecoder(c.Request.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil || input == nil || !errors.Is(decoder.Decode(new(json.RawMessage)), io.EOF) {
		response.Error(c, http.StatusUnprocessableEntity, "invalid_request", "the request must contain one valid master data object")
		var empty I
		return empty, false
	}
	return *input, true
}

func (h *masterDataHandler) respond(c *gin.Context, status int, data any, err error) {
	if err != nil {
		h.writeError(c, err)
		return
	}
	response.JSON(c, status, data)
}

func (h *masterDataHandler) writeError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, masterdata.ErrInvalidInput):
		response.Error(c, http.StatusUnprocessableEntity, "invalid_master_data", "check the required fields and their format")
	case errors.Is(err, masterdata.ErrInvalidRelation):
		response.Error(c, http.StatusUnprocessableEntity, "invalid_master_relation", "check the selected school records and academic dates")
	case errors.Is(err, masterdata.ErrNotFound):
		response.Error(c, http.StatusNotFound, "not_found", "record not found")
	case errors.Is(err, masterdata.ErrConflict):
		response.Error(c, http.StatusConflict, "master_conflict", "record already exists or has changed")
	case errors.Is(err, masterdata.ErrPeriodLocked):
		response.Error(c, http.StatusConflict, "period_locked", "attendance has been verified for this period")
	default:
		h.log.Error("master_data_request_failed", "request_id", response.RequestID(c), "error", err)
		response.Error(c, http.StatusInternalServerError, "internal_error", "internal server error")
	}
}
