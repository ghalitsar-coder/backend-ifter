package httptransport

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/ghalitsar-coder/backend-ifter/internal/attendance"
	"github.com/ghalitsar-coder/backend-ifter/internal/auth"
	"github.com/ghalitsar-coder/backend-ifter/internal/config"
	"github.com/ghalitsar-coder/backend-ifter/internal/discipline"
	"github.com/ghalitsar-coder/backend-ifter/internal/dispensation"
	"github.com/ghalitsar-coder/backend-ifter/internal/masterdata"
	"github.com/ghalitsar-coder/backend-ifter/internal/platform/metrics"
	"github.com/ghalitsar-coder/backend-ifter/internal/qrattendance"
	"github.com/ghalitsar-coder/backend-ifter/internal/recap"
	"github.com/ghalitsar-coder/backend-ifter/internal/staffattendance"
	"github.com/ghalitsar-coder/backend-ifter/internal/transport/http/middleware"
	"github.com/ghalitsar-coder/backend-ifter/internal/transport/http/response"
)

// Readiness is satisfied by the database pool.
type Readiness interface {
	Ping(ctx context.Context) error
}

type Deps struct {
	Letters         *dispensation.Service
	Audit           auditStore
	Config          *config.Config
	Logger          *slog.Logger
	Metrics         *metrics.Metrics
	Readiness       Readiness
	Tokens          middleware.TokenParser
	Sessions        *auth.SessionService
	Auth            *auth.LoginService
	Attendance      *attendance.Service
	Discipline      *discipline.Service
	Academic        *masterdata.AcademicService
	People          *masterdata.PeopleService
	Recaps          *recap.Service
	QRAttendance    *qrattendance.Service
	StaffAttendance *staffattendance.Service
	Version         string
}

func New(d Deps) *gin.Engine {
	gin.SetMode(ginMode(d.Config.App.Env))
	r := gin.New()
	r.HandleMethodNotAllowed = true
	r.RemoteIPHeaders = []string{"X-Forwarded-For"}

	if err := r.SetTrustedProxies(d.Config.HTTP.TrustedProxies); err != nil {
		d.Logger.Warn("invalid_trusted_proxies", "error", err)
		_ = r.SetTrustedProxies(nil)
	}

	r.Use(
		middleware.RequestID(),
		middleware.Metrics(d.Metrics),
		middleware.AccessLog(d.Logger),
		middleware.Recovery(d.Logger),
		middleware.CORS(d.Config.HTTP.AllowedOrigins),
	)

	r.GET("/healthz", func(c *gin.Context) {
		response.JSON(c, http.StatusOK, gin.H{"status": "ok"})
	})
	r.GET("/readyz", func(c *gin.Context) {
		if d.Readiness == nil {
			response.Error(c, http.StatusServiceUnavailable, "not_ready", "service is not ready")
			return
		}
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()
		if err := d.Readiness.Ping(ctx); err != nil {
			d.Logger.Warn("readiness_check_failed", "request_id", response.RequestID(c), "error", err)
			response.Error(c, http.StatusServiceUnavailable, "not_ready", "service is not ready")
			return
		}
		response.JSON(c, http.StatusOK, gin.H{"status": "ok"})
	})
	r.GET("/metrics", gin.WrapH(d.Metrics.Handler()))
	r.GET("/", func(c *gin.Context) {
		response.JSON(c, http.StatusOK, gin.H{
			"name":    d.Config.App.Name,
			"version": d.Version,
			"env":     d.Config.App.Env,
		})
	})

	v1 := r.Group("/v1")
	v1.Use(middleware.BodyLimit(d.Config.HTTP.MaxBodyBytes))
	limit := d.Config.HTTP.RateLimitRequests
	window := d.Config.HTTP.RateLimitWindow
	v1.GET("/version", middleware.RateLimit(limit, window), func(c *gin.Context) {
		response.JSON(c, http.StatusOK, gin.H{"version": d.Version})
	})

	// Login is public with body and rate limits.
	h := newAuthHandler(d.Auth, d.Sessions, d.Logger)
	if d.Auth != nil {
		v1.POST("/auth/login", middleware.RateLimit(limit, window), h.Login)
	}

	// Secured routes validate the access token and the current account state.
	hasAuthentication := d.Tokens != nil && d.Sessions != nil
	authentication := []gin.HandlerFunc{
		middleware.Authenticate(d.Tokens, d.Logger),
		middleware.ValidateSession(d.Sessions, d.Logger),
		middleware.RateLimitAccount(limit, window),
	}
	if d.Audit != nil {
		authentication = append(authentication, auditMutations(d.Audit, d.Logger))
	}
	if hasAuthentication {
		secured := v1.Group("")
		secured.Use(authentication...)

		if d.Audit != nil {
			secured.GET("/audit-log", middleware.RequireRoles("admin"), listAudit(d.Audit))
		}
		if d.Letters != nil {
			mountLetters(secured, d.Letters)
		}
		secured.GET("/auth/session", h.Session)
		secured.POST("/auth/logout", h.Logout)

		if d.StaffAttendance != nil {
			staffAttendanceHandler{service: d.StaffAttendance, log: d.Logger}.mount(secured)
		}

		if d.Academic != nil && d.People != nil {
			master := &masterDataHandler{academic: d.Academic, people: d.People, log: d.Logger}
			master.mount(secured)
		}

		if d.Attendance != nil {
			attendanceHandler := newAttendanceHandler(d.Attendance, d.Logger)
			write := middleware.RequireRoles("guru")
			secured.GET("/homeroom/students", middleware.RequireRoles("guru"), attendanceHandler.HomeroomStudents)
			secured.GET("/classes", attendanceHandler.ListClasses)
			secured.POST("/attendance-sessions", write, attendanceHandler.CreateSession)
			secured.GET("/attendance-sessions/:id", attendanceHandler.GetSession)
			secured.PUT("/attendance-sessions/:id/attendances", write, attendanceHandler.Record)
			secured.POST("/attendance-sessions/:id/lock", write, attendanceHandler.Lock)
		}

		if d.Discipline != nil {
			disciplineHandler := newDisciplineHandler(d.Discipline, d.Logger)
			kesiswaanOnly := middleware.RequireRoles("kesiswaan")
			readDiscipline := middleware.RequireRoles("kesiswaan", "kepala_sekolah", "kepsek")
			secured.GET("/discipline/types", readDiscipline, disciplineHandler.ListViolationTypes)
			secured.POST("/discipline/types", kesiswaanOnly, disciplineHandler.CreateViolationType)
			secured.PUT("/discipline/types/:id", kesiswaanOnly, disciplineHandler.UpdateViolationType)
			secured.DELETE("/discipline/types/:id", kesiswaanOnly, disciplineHandler.DeleteViolationType)

			secured.GET("/discipline/records", readDiscipline, disciplineHandler.ListViolations)
			secured.POST("/discipline/records", kesiswaanOnly, disciplineHandler.RecordViolation)
			secured.PUT("/discipline/records/:id", kesiswaanOnly, disciplineHandler.UpdateViolation)
			secured.PATCH("/discipline/records/:id/followup", kesiswaanOnly, disciplineHandler.UpdateFollowup)
			secured.DELETE("/discipline/records/:id", kesiswaanOnly, disciplineHandler.DeleteViolation)

			secured.GET("/discipline/inspections", readDiscipline, disciplineHandler.ListInspections)
			secured.POST("/discipline/inspections", kesiswaanOnly, disciplineHandler.CreateInspection)
			secured.PUT("/discipline/inspections/:id", kesiswaanOnly, disciplineHandler.UpdateInspection)
			secured.DELETE("/discipline/inspections/:id", kesiswaanOnly, disciplineHandler.DeleteInspection)

			secured.GET("/discipline/students", readDiscipline, disciplineHandler.ListSchoolStudents)
			secured.GET("/discipline/students/:id/summary", readDiscipline, disciplineHandler.GetStudentSummary)
			secured.GET("/discipline/watchlist", middleware.RequireRoles("guru", "kesiswaan", "kepala_sekolah", "kepsek"), disciplineHandler.ListWatchlist)
			secured.GET("/discipline/classes/:id/students", readDiscipline, disciplineHandler.ListClassStudents)

			secured.GET("/discipline/counseling", readDiscipline, disciplineHandler.ListCounselingRecords)
			secured.POST("/discipline/counseling", kesiswaanOnly, disciplineHandler.CreateCounselingRecord)
			secured.PUT("/discipline/counseling/:id", kesiswaanOnly, disciplineHandler.UpdateCounselingRecord)
			secured.DELETE("/discipline/counseling/:id", kesiswaanOnly, disciplineHandler.DeleteCounselingRecord)

			secured.GET("/discipline/summons", readDiscipline, disciplineHandler.ListParentSummons)
			secured.POST("/discipline/summons", kesiswaanOnly, disciplineHandler.CreateParentSummons)
			secured.PUT("/discipline/summons/:id", kesiswaanOnly, disciplineHandler.UpdateParentSummons)
			secured.PATCH("/discipline/summons/:id/status", kesiswaanOnly, disciplineHandler.UpdateParentSummonsStatus)
			secured.DELETE("/discipline/summons/:id", kesiswaanOnly, disciplineHandler.DeleteParentSummons)
		}

		secured.GET("/admin/ping", middleware.RequireRoles("admin"), func(c *gin.Context) {
			response.JSON(c, http.StatusOK, gin.H{"status": "ok"})
		})
	}
	if d.Recaps != nil && hasAuthentication {
		secured := v1.Group("")
		secured.Use(authentication...)
		recapHandler := newRecapHandler(d.Recaps, d.Logger)
		// Teachers may read student monthly recaps for class history; generate/verify stay TU/admin.
		readStudentRecaps := middleware.RequireRoles("guru", "tu", "admin", "kepala_sekolah", "kepsek")
		readStaffRecaps := middleware.RequireRoles("tu", "admin", "kepala_sekolah", "kepsek")
		tu := middleware.RequireRoles("tu", "admin")
		secured.POST("/recaps/students", tu, recapHandler.GenerateStudentRecaps)
		secured.GET("/recaps/students/sources", tu, recapHandler.ListTeacherAttendanceSessions)
		secured.GET("/recaps/students", readStudentRecaps, recapHandler.ListStudentRecaps)
		secured.GET("/recaps/students/:id/daily", readStudentRecaps, recapHandler.ListStudentDailyAttendances)
		secured.POST("/recaps/students/:id/verify", tu, recapHandler.VerifyStudentRecap)
		secured.POST("/recaps/staff", tu, recapHandler.GenerateStaffRecaps)
		secured.GET("/recaps/staff", readStaffRecaps, recapHandler.ListStaffRecaps)
		secured.POST("/recaps/staff/:id/verify", tu, recapHandler.VerifyStaffRecap)
	}
	if d.QRAttendance != nil && hasAuthentication {
		secured := v1.Group("")
		secured.Use(authentication...)
		qrHandler := newQRAttendanceHandler(d.QRAttendance, d.Logger)
		tu := middleware.RequireRoles("tu")
		secured.GET("/staff/qr-sessions/time-zone", tu, qrHandler.TimeZone)
		secured.POST("/staff/qr-sessions", tu, qrHandler.CreateSession)
		secured.GET("/staff/qr-sessions/active", tu, qrHandler.ActiveSession)
		secured.GET("/staff/qr-sessions/:id/code", tu, qrHandler.CurrentCode)
		secured.POST("/staff/qr-sessions/:id/close", tu, qrHandler.CloseSession)
		secured.POST("/staff/attendance/scan", qrHandler.Scan)
	}

	r.NoRoute(func(c *gin.Context) {
		response.Error(c, http.StatusNotFound, "not_found", "route not found")
	})
	r.NoMethod(func(c *gin.Context) {
		response.Error(c, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed")
	})

	return r
}

func ginMode(env string) string {
	if env == "production" {
		return gin.ReleaseMode
	}
	return gin.DebugMode
}
