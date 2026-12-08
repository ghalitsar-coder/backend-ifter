package httptransport

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/ghalitsar-coder/backend-ifter/internal/masterdata"
	"github.com/ghalitsar-coder/backend-ifter/internal/transport/http/middleware"
	"github.com/ghalitsar-coder/backend-ifter/internal/transport/http/response"
)

type masterHandler struct {
	service *masterdata.Service
	log     *slog.Logger
}

func newMasterHandler(service *masterdata.Service, log *slog.Logger) *masterHandler {
	return &masterHandler{service: service, log: log}
}

// ---------- tahun ajaran ----------

func (h *masterHandler) ListAcademicYears(c *gin.Context) {
	schoolID, ok := h.school(c)
	if !ok {
		return
	}
	items, err := h.service.ListAcademicYears(c.Request.Context(), schoolID)
	if err != nil {
		h.writeError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, items)
}

func (h *masterHandler) GetAcademicYear(c *gin.Context) {
	schoolID, ok := h.school(c)
	if !ok {
		return
	}
	id, ok := pathID(c)
	if !ok {
		return
	}
	item, err := h.service.GetAcademicYear(c.Request.Context(), schoolID, id)
	if err != nil {
		h.writeError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, item)
}

func (h *masterHandler) CreateAcademicYear(c *gin.Context) {
	schoolID, ok := h.school(c)
	if !ok {
		return
	}
	var in masterdata.AcademicYearInput
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Error(c, http.StatusUnprocessableEntity, "invalid_request", "body must contain nama, semester, tgl_mulai and tgl_selesai")
		return
	}
	item, err := h.service.CreateAcademicYear(c.Request.Context(), schoolID, in)
	if err != nil {
		h.writeError(c, err)
		return
	}
	response.JSON(c, http.StatusCreated, item)
}

func (h *masterHandler) UpdateAcademicYear(c *gin.Context) {
	schoolID, ok := h.school(c)
	if !ok {
		return
	}
	id, ok := pathID(c)
	if !ok {
		return
	}
	var in masterdata.AcademicYearInput
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Error(c, http.StatusUnprocessableEntity, "invalid_request", "body must contain nama, semester, tgl_mulai and tgl_selesai")
		return
	}
	item, err := h.service.UpdateAcademicYear(c.Request.Context(), schoolID, id, in)
	if err != nil {
		h.writeError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, item)
}

func (h *masterHandler) ActivateAcademicYear(c *gin.Context) {
	schoolID, ok := h.school(c)
	if !ok {
		return
	}
	id, ok := pathID(c)
	if !ok {
		return
	}
	item, err := h.service.ActivateAcademicYear(c.Request.Context(), schoolID, id)
	if err != nil {
		h.writeError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, item)
}

func (h *masterHandler) DeleteAcademicYear(c *gin.Context) {
	schoolID, ok := h.school(c)
	if !ok {
		return
	}
	id, ok := pathID(c)
	if !ok {
		return
	}
	if err := h.service.DeleteAcademicYear(c.Request.Context(), schoolID, id); err != nil {
		h.writeError(c, err)
		return
	}
	response.NoContent(c)
}

// ---------- kelas ----------

func (h *masterHandler) ListClasses(c *gin.Context) {
	schoolID, ok := h.school(c)
	if !ok {
		return
	}
	academicYearID, ok := optionalQueryInt64(c, "academic_year_id")
	if !ok {
		return
	}
	tingkat, ok := optionalQueryInt16(c, "tingkat")
	if !ok {
		return
	}
	isActive, ok := optionalQueryBool(c, "is_active")
	if !ok {
		return
	}
	items, err := h.service.ListClasses(c.Request.Context(), schoolID, academicYearID, tingkat, isActive)
	if err != nil {
		h.writeError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, items)
}

func (h *masterHandler) GetClass(c *gin.Context) {
	schoolID, ok := h.school(c)
	if !ok {
		return
	}
	id, ok := pathID(c)
	if !ok {
		return
	}
	item, err := h.service.GetClass(c.Request.Context(), schoolID, id)
	if err != nil {
		h.writeError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, item)
}

func (h *masterHandler) CreateClass(c *gin.Context) {
	schoolID, ok := h.school(c)
	if !ok {
		return
	}
	var in masterdata.ClassInput
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Error(c, http.StatusUnprocessableEntity, "invalid_request", "body must contain academic_year_id, nama_kelas and tingkat")
		return
	}
	item, err := h.service.CreateClass(c.Request.Context(), schoolID, in)
	if err != nil {
		h.writeError(c, err)
		return
	}
	response.JSON(c, http.StatusCreated, item)
}

func (h *masterHandler) UpdateClass(c *gin.Context) {
	schoolID, ok := h.school(c)
	if !ok {
		return
	}
	id, ok := pathID(c)
	if !ok {
		return
	}
	var in masterdata.ClassInput
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Error(c, http.StatusUnprocessableEntity, "invalid_request", "body must contain academic_year_id, nama_kelas and tingkat")
		return
	}
	item, err := h.service.UpdateClass(c.Request.Context(), schoolID, id, in)
	if err != nil {
		h.writeError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, item)
}

func (h *masterHandler) DeleteClass(c *gin.Context) {
	schoolID, ok := h.school(c)
	if !ok {
		return
	}
	id, ok := pathID(c)
	if !ok {
		return
	}
	if err := h.service.DeleteClass(c.Request.Context(), schoolID, id); err != nil {
		h.writeError(c, err)
		return
	}
	response.NoContent(c)
}

// ---------- guru ----------

func (h *masterHandler) ListStaff(c *gin.Context) {
	schoolID, ok := h.school(c)
	if !ok {
		return
	}
	q := c.Query("q")
	jabatan := c.Query("jabatan")
	isActive, ok := optionalQueryBool(c, "is_active")
	if !ok {
		return
	}
	items, err := h.service.ListStaff(c.Request.Context(), schoolID, &q, &jabatan, isActive)
	if err != nil {
		h.writeError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, items)
}

func (h *masterHandler) GetStaff(c *gin.Context) {
	schoolID, ok := h.school(c)
	if !ok {
		return
	}
	id, ok := pathID(c)
	if !ok {
		return
	}
	item, err := h.service.GetStaff(c.Request.Context(), schoolID, id)
	if err != nil {
		h.writeError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, item)
}

func (h *masterHandler) CreateStaff(c *gin.Context) {
	schoolID, ok := h.school(c)
	if !ok {
		return
	}
	var in masterdata.StaffInput
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Error(c, http.StatusUnprocessableEntity, "invalid_request", "body must contain nama")
		return
	}
	item, err := h.service.CreateStaff(c.Request.Context(), schoolID, in)
	if err != nil {
		h.writeError(c, err)
		return
	}
	response.JSON(c, http.StatusCreated, item)
}

func (h *masterHandler) UpdateStaff(c *gin.Context) {
	schoolID, ok := h.school(c)
	if !ok {
		return
	}
	id, ok := pathID(c)
	if !ok {
		return
	}
	var in masterdata.StaffInput
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Error(c, http.StatusUnprocessableEntity, "invalid_request", "body must contain nama")
		return
	}
	item, err := h.service.UpdateStaff(c.Request.Context(), schoolID, id, in)
	if err != nil {
		h.writeError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, item)
}

func (h *masterHandler) DeleteStaff(c *gin.Context) {
	schoolID, ok := h.school(c)
	if !ok {
		return
	}
	id, ok := pathID(c)
	if !ok {
		return
	}
	if err := h.service.DeleteStaff(c.Request.Context(), schoolID, id); err != nil {
		h.writeError(c, err)
		return
	}
	response.NoContent(c)
}

func (h *masterHandler) CreateStaffAccount(c *gin.Context) {
	schoolID, ok := h.school(c)
	if !ok {
		return
	}
	id, ok := pathID(c)
	if !ok {
		return
	}
	var in masterdata.StaffAccountInput
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Error(c, http.StatusUnprocessableEntity, "invalid_request", "body must contain username and password")
		return
	}
	account, err := h.service.CreateStaffAccount(c.Request.Context(), schoolID, id, in)
	if err != nil {
		h.writeError(c, err)
		return
	}
	response.JSON(c, http.StatusCreated, account)
}

// ---------- siswa ----------

func (h *masterHandler) ListStudents(c *gin.Context) {
	schoolID, ok := h.school(c)
	if !ok {
		return
	}
	classID, ok := optionalQueryInt64(c, "class_id")
	if !ok {
		return
	}
	isActive, ok := optionalQueryBool(c, "is_active")
	if !ok {
		return
	}
	page, ok := optionalQueryInt(c, "page", 1)
	if !ok {
		return
	}
	limit, ok := optionalQueryInt(c, "limit", masterdata.DefaultStudentPageSize)
	if !ok {
		return
	}
	result, err := h.service.ListStudents(c.Request.Context(), schoolID, masterdata.StudentFilter{
		Q: c.Query("q"), ClassID: classID, IsActive: isActive, Page: page, Limit: limit,
	})
	if err != nil {
		h.writeError(c, err)
		return
	}
	total := result.Total
	response.JSONMeta(c, http.StatusOK, result.Items, &response.Meta{
		Page: result.Page, PerPage: result.Limit, Total: &total,
	})
}

func (h *masterHandler) GetStudent(c *gin.Context) {
	schoolID, ok := h.school(c)
	if !ok {
		return
	}
	id, ok := pathID(c)
	if !ok {
		return
	}
	item, err := h.service.GetStudent(c.Request.Context(), schoolID, id)
	if err != nil {
		h.writeError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, item)
}

func (h *masterHandler) CreateStudent(c *gin.Context) {
	schoolID, ok := h.school(c)
	if !ok {
		return
	}
	var in masterdata.StudentInput
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Error(c, http.StatusUnprocessableEntity, "invalid_request", "body must contain nama and jenis_kelamin")
		return
	}
	item, err := h.service.CreateStudent(c.Request.Context(), schoolID, in)
	if err != nil {
		h.writeError(c, err)
		return
	}
	response.JSON(c, http.StatusCreated, item)
}

func (h *masterHandler) UpdateStudent(c *gin.Context) {
	schoolID, ok := h.school(c)
	if !ok {
		return
	}
	id, ok := pathID(c)
	if !ok {
		return
	}
	var in masterdata.StudentInput
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Error(c, http.StatusUnprocessableEntity, "invalid_request", "body must contain nama and jenis_kelamin")
		return
	}
	item, err := h.service.UpdateStudent(c.Request.Context(), schoolID, id, in)
	if err != nil {
		h.writeError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, item)
}

func (h *masterHandler) DeleteStudent(c *gin.Context) {
	schoolID, ok := h.school(c)
	if !ok {
		return
	}
	id, ok := pathID(c)
	if !ok {
		return
	}
	if err := h.service.DeleteStudent(c.Request.Context(), schoolID, id); err != nil {
		h.writeError(c, err)
		return
	}
	response.NoContent(c)
}

func (h *masterHandler) ImportStudents(c *gin.Context) {
	schoolID, ok := h.school(c)
	if !ok {
		return
	}
	var in masterdata.ImportInput
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Error(c, http.StatusUnprocessableEntity, "invalid_request", "body must contain students")
		return
	}
	result, err := h.service.ImportStudents(c.Request.Context(), schoolID, in)
	if err != nil {
		h.writeError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, result)
}

// ---------- mapel ----------

func (h *masterHandler) ListSubjects(c *gin.Context) {
	schoolID, ok := h.school(c)
	if !ok {
		return
	}
	q := c.Query("q")
	isActive, ok := optionalQueryBool(c, "is_active")
	if !ok {
		return
	}
	items, err := h.service.ListSubjects(c.Request.Context(), schoolID, &q, isActive)
	if err != nil {
		h.writeError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, items)
}

func (h *masterHandler) GetSubject(c *gin.Context) {
	schoolID, ok := h.school(c)
	if !ok {
		return
	}
	id, ok := pathID(c)
	if !ok {
		return
	}
	item, err := h.service.GetSubject(c.Request.Context(), schoolID, id)
	if err != nil {
		h.writeError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, item)
}

func (h *masterHandler) CreateSubject(c *gin.Context) {
	schoolID, ok := h.school(c)
	if !ok {
		return
	}
	var in masterdata.SubjectInput
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Error(c, http.StatusUnprocessableEntity, "invalid_request", "body must contain kode and nama")
		return
	}
	item, err := h.service.CreateSubject(c.Request.Context(), schoolID, in)
	if err != nil {
		h.writeError(c, err)
		return
	}
	response.JSON(c, http.StatusCreated, item)
}

func (h *masterHandler) UpdateSubject(c *gin.Context) {
	schoolID, ok := h.school(c)
	if !ok {
		return
	}
	id, ok := pathID(c)
	if !ok {
		return
	}
	var in masterdata.SubjectInput
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Error(c, http.StatusUnprocessableEntity, "invalid_request", "body must contain kode and nama")
		return
	}
	item, err := h.service.UpdateSubject(c.Request.Context(), schoolID, id, in)
	if err != nil {
		h.writeError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, item)
}

func (h *masterHandler) DeleteSubject(c *gin.Context) {
	schoolID, ok := h.school(c)
	if !ok {
		return
	}
	id, ok := pathID(c)
	if !ok {
		return
	}
	if err := h.service.DeleteSubject(c.Request.Context(), schoolID, id); err != nil {
		h.writeError(c, err)
		return
	}
	response.NoContent(c)
}

// ---------- penugasan guru ----------

func (h *masterHandler) ListClassSubjects(c *gin.Context) {
	schoolID, ok := h.school(c)
	if !ok {
		return
	}
	classID, ok := optionalQueryInt64(c, "class_id")
	if !ok {
		return
	}
	teacherID, ok := optionalQueryInt64(c, "teacher_id")
	if !ok {
		return
	}
	items, err := h.service.ListClassSubjects(c.Request.Context(), schoolID, classID, teacherID)
	if err != nil {
		h.writeError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, items)
}

func (h *masterHandler) CreateClassSubject(c *gin.Context) {
	schoolID, ok := h.school(c)
	if !ok {
		return
	}
	var in masterdata.ClassSubjectInput
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Error(c, http.StatusUnprocessableEntity, "invalid_request", "body must contain class_id, subject_id and teacher_id")
		return
	}
	item, err := h.service.CreateClassSubject(c.Request.Context(), schoolID, in)
	if err != nil {
		h.writeError(c, err)
		return
	}
	response.JSON(c, http.StatusCreated, item)
}

func (h *masterHandler) DeleteClassSubject(c *gin.Context) {
	schoolID, ok := h.school(c)
	if !ok {
		return
	}
	id, ok := pathID(c)
	if !ok {
		return
	}
	if err := h.service.DeleteClassSubject(c.Request.Context(), schoolID, id); err != nil {
		h.writeError(c, err)
		return
	}
	response.NoContent(c)
}

// ---------- hari libur ----------

func (h *masterHandler) ListHolidays(c *gin.Context) {
	schoolID, ok := h.school(c)
	if !ok {
		return
	}
	academicYearID, ok := optionalQueryInt64(c, "academic_year_id")
	if !ok {
		return
	}
	bulanRaw, ok := optionalQueryInt32(c, "bulan")
	if !ok {
		return
	}
	tahunRaw, ok := optionalQueryInt32(c, "tahun")
	if !ok {
		return
	}
	items, err := h.service.ListHolidays(c.Request.Context(), schoolID, academicYearID, bulanRaw, tahunRaw)
	if err != nil {
		h.writeError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, items)
}

func (h *masterHandler) CreateHoliday(c *gin.Context) {
	schoolID, ok := h.school(c)
	if !ok {
		return
	}
	var in masterdata.HolidayInput
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Error(c, http.StatusUnprocessableEntity, "invalid_request", "body must contain academic_year_id, tanggal, keterangan and jenis")
		return
	}
	item, err := h.service.CreateHoliday(c.Request.Context(), schoolID, in)
	if err != nil {
		h.writeError(c, err)
		return
	}
	response.JSON(c, http.StatusCreated, item)
}

func (h *masterHandler) UpdateHoliday(c *gin.Context) {
	schoolID, ok := h.school(c)
	if !ok {
		return
	}
	id, ok := pathID(c)
	if !ok {
		return
	}
	var in masterdata.HolidayInput
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Error(c, http.StatusUnprocessableEntity, "invalid_request", "body must contain academic_year_id, tanggal, keterangan and jenis")
		return
	}
	item, err := h.service.UpdateHoliday(c.Request.Context(), schoolID, id, in)
	if err != nil {
		h.writeError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, item)
}

func (h *masterHandler) DeleteHoliday(c *gin.Context) {
	schoolID, ok := h.school(c)
	if !ok {
		return
	}
	id, ok := pathID(c)
	if !ok {
		return
	}
	if err := h.service.DeleteHoliday(c.Request.Context(), schoolID, id); err != nil {
		h.writeError(c, err)
		return
	}
	response.NoContent(c)
}

// ---------- enrollment ----------

func (h *masterHandler) ListEnrollments(c *gin.Context) {
	schoolID, ok := h.school(c)
	if !ok {
		return
	}
	classID, ok := optionalQueryInt64(c, "class_id")
	if !ok {
		return
	}
	studentID, ok := optionalQueryInt64(c, "student_id")
	if !ok {
		return
	}
	var status *string
	if raw := c.Query("status"); raw != "" {
		status = &raw
	}
	items, err := h.service.ListEnrollments(c.Request.Context(), schoolID, classID, studentID, status)
	if err != nil {
		h.writeError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, items)
}

func (h *masterHandler) EnrollStudent(c *gin.Context) {
	schoolID, ok := h.school(c)
	if !ok {
		return
	}
	id, ok := pathID(c)
	if !ok {
		return
	}
	var in masterdata.EnrollmentInput
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Error(c, http.StatusUnprocessableEntity, "invalid_request", "body must contain class_id")
		return
	}
	item, err := h.service.EnrollStudent(c.Request.Context(), schoolID, id, in)
	if err != nil {
		h.writeError(c, err)
		return
	}
	response.JSON(c, http.StatusCreated, item)
}

func (h *masterHandler) EnrollStudentFromBody(c *gin.Context) {
	schoolID, ok := h.school(c)
	if !ok {
		return
	}
	var in masterdata.EnrollmentInput
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Error(c, http.StatusUnprocessableEntity, "invalid_request", "body must contain class_id and student_id")
		return
	}
	if in.StudentID <= 0 {
		response.Error(c, http.StatusUnprocessableEntity, "invalid_request", "student_id is required")
		return
	}
	item, err := h.service.EnrollStudent(c.Request.Context(), schoolID, in.StudentID, in)
	if err != nil {
		h.writeError(c, err)
		return
	}
	response.JSON(c, http.StatusCreated, item)
}

func (h *masterHandler) UpdateEnrollmentStatus(c *gin.Context) {
	schoolID, ok := h.school(c)
	if !ok {
		return
	}
	id, ok := pathID(c)
	if !ok {
		return
	}
	var body struct {
		Status string `json:"status"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		response.Error(c, http.StatusUnprocessableEntity, "invalid_request", "body must contain status")
		return
	}
	item, err := h.service.UpdateEnrollmentStatus(c.Request.Context(), schoolID, id, body.Status)
	if err != nil {
		h.writeError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, item)
}

// ---------- helpers ----------

func (h *masterHandler) school(c *gin.Context) (int64, bool) {
	claims, ok := middleware.CurrentClaims(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "unauthorized", "authentication required")
		return 0, false
	}
	if claims.SchoolID <= 0 {
		response.Error(c, http.StatusForbidden, "invalid_school", "token must carry a school id")
		return 0, false
	}
	return claims.SchoolID, true
}

func pathID(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.Error(c, http.StatusBadRequest, "invalid_id", "id must be a positive integer")
		return 0, false
	}
	return id, true
}

func optionalQueryInt64(c *gin.Context, key string) (*int64, bool) {
	raw := c.Query(key)
	if raw == "" {
		return nil, true
	}
	value, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || value <= 0 {
		response.Error(c, http.StatusUnprocessableEntity, "invalid_request", key+" must be a positive integer")
		return nil, false
	}
	return &value, true
}

func optionalQueryInt32(c *gin.Context, key string) (*int32, bool) {
	raw := c.Query(key)
	if raw == "" {
		return nil, true
	}
	value, err := strconv.ParseInt(raw, 10, 32)
	if err != nil {
		response.Error(c, http.StatusUnprocessableEntity, "invalid_request", key+" must be an integer")
		return nil, false
	}
	converted := int32(value)
	return &converted, true
}

func optionalQueryInt16(c *gin.Context, key string) (*int16, bool) {
	raw := c.Query(key)
	if raw == "" {
		return nil, true
	}
	value, err := strconv.ParseInt(raw, 10, 16)
	if err != nil {
		response.Error(c, http.StatusUnprocessableEntity, "invalid_request", key+" must be an integer")
		return nil, false
	}
	converted := int16(value)
	return &converted, true
}

func optionalQueryInt(c *gin.Context, key string, fallback int) (int, bool) {
	raw := c.Query(key)
	if raw == "" {
		return fallback, true
	}
	value, err := strconv.Atoi(raw)
	if err != nil || value <= 0 {
		response.Error(c, http.StatusUnprocessableEntity, "invalid_request", key+" must be a positive integer")
		return 0, false
	}
	return value, true
}

func optionalQueryBool(c *gin.Context, key string) (*bool, bool) {
	raw := c.Query(key)
	if raw == "" {
		return nil, true
	}
	switch raw {
	case "true":
		value := true
		return &value, true
	case "false":
		value := false
		return &value, true
	default:
		response.Error(c, http.StatusUnprocessableEntity, "invalid_request", key+" must be true or false")
		return nil, false
	}
}

func (h *masterHandler) writeError(c *gin.Context, err error) {
	var fieldErr masterdata.FieldError
	var conflictErr masterdata.ConflictError

	switch {
	case errors.Is(err, masterdata.ErrForbidden):
		response.Error(c, http.StatusForbidden, "forbidden", "school scope is required")
	case errors.Is(err, masterdata.ErrInvalidID):
		response.Error(c, http.StatusBadRequest, "invalid_id", "id must be a positive integer")
	case errors.As(err, &fieldErr):
		message := fieldErr.Message
		if fieldErr.Field != "" {
			message = fieldErr.Field + " " + fieldErr.Message
		}
		response.Error(c, http.StatusUnprocessableEntity, "invalid_request", message)
	case errors.As(err, &conflictErr):
		response.Error(c, http.StatusConflict, "conflict", conflictErr.Message)
	case errors.Is(err, masterdata.ErrConflict), errors.Is(err, masterdata.ErrDuplicateField):
		response.Error(c, http.StatusConflict, "conflict", err.Error())
	case errors.Is(err, masterdata.ErrNotFound):
		response.Error(c, http.StatusNotFound, "not_found", "resource not found")
	case errors.Is(err, masterdata.ErrInvalidInput):
		response.Error(c, http.StatusUnprocessableEntity, "invalid_request", "invalid input")
	default:
		h.log.Error("master_data_request_failed",
			"request_id", response.RequestID(c),
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			"error", err,
		)
		response.Error(c, http.StatusInternalServerError, "internal_error", "internal server error")
	}
}
