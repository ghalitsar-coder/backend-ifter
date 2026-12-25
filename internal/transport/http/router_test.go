package httptransport

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"github.com/ghalitsar-coder/backend-ifter/internal/attendance"
	"github.com/ghalitsar-coder/backend-ifter/internal/auth"
	"github.com/ghalitsar-coder/backend-ifter/internal/config"
	"github.com/ghalitsar-coder/backend-ifter/internal/discipline"
	"github.com/ghalitsar-coder/backend-ifter/internal/dispensation"
	"github.com/ghalitsar-coder/backend-ifter/internal/platform/metrics"
	"github.com/ghalitsar-coder/backend-ifter/internal/qrattendance"
	"github.com/ghalitsar-coder/backend-ifter/internal/recap"
)

func testLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

type fakeReadiness struct {
	err error
}

func (f fakeReadiness) Ping(context.Context) error {
	return f.err
}

func testDeps() Deps {
	return Deps{
		Config: &config.Config{
			App: config.AppConfig{Name: "test", Env: "test"},
			HTTP: config.HTTPConfig{
				MaxBodyBytes:      1 << 20,
				RateLimitRequests: 100,
				RateLimitWindow:   time.Minute,
			},
		},
		Logger:    testLogger(),
		Metrics:   metrics.New(),
		Readiness: fakeReadiness{},
		Version:   "test",
	}
}

func TestRouterStatusEndpoints(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := New(testDeps())

	tests := []struct {
		method string
		path   string
		want   int
	}{
		{http.MethodGet, "/healthz", http.StatusOK},
		{http.MethodGet, "/readyz", http.StatusOK},
		{http.MethodGet, "/", http.StatusOK},
		{http.MethodGet, "/v1/version", http.StatusOK},
		{http.MethodGet, "/metrics", http.StatusOK},
		{http.MethodGet, "/missing", http.StatusNotFound},
		{http.MethodPost, "/healthz", http.StatusMethodNotAllowed},
	}

	for _, tt := range tests {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, httptest.NewRequest(tt.method, tt.path, nil))
			if rec.Code != tt.want {
				t.Fatalf("status = %d, want %d", rec.Code, tt.want)
			}
		})
	}
}

func TestRouterMetricsExposed(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := New(testDeps())

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))

	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	if !strings.Contains(rec.Body.String(), "go_goroutines") {
		t.Error("metrics body does not contain go_goroutines")
	}
}

func TestRouterReadinessFailure(t *testing.T) {
	gin.SetMode(gin.TestMode)
	deps := testDeps()
	deps.Readiness = fakeReadiness{err: errors.New("database down")}

	rec := httptest.NewRecorder()
	New(deps).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/readyz", nil))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusServiceUnavailable)
	}
}

func TestRouterRequestIDAndErrorEnvelope(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := New(testDeps())

	req := httptest.NewRequest(http.MethodGet, "/missing", nil)
	req.Header.Set("X-Request-ID", "req-123")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if got := rec.Header().Get("X-Request-ID"); got != "req-123" {
		t.Errorf("X-Request-ID = %q, want req-123", got)
	}

	var body struct {
		Error struct {
			Code      string `json:"code"`
			RequestID string `json:"request_id"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body.Error.Code != "not_found" {
		t.Errorf("error.code = %q, want not_found", body.Error.Code)
	}
	if body.Error.RequestID != "req-123" {
		t.Errorf("error.request_id = %q, want req-123", body.Error.RequestID)
	}
}

// fakeLoginRepository serves one stored user so the login route is tested
// without a database.
type fakeLoginRepository struct{ user auth.User }

func (f fakeLoginRepository) FindByUsername(context.Context, string) (auth.User, error) {
	return f.user, nil
}

// classesRepository satisfies attendance.Repository with only the read this
// test needs. Any other method would panic, which is fine: no other route is
// called.
type classesRepository struct{ attendance.Repository }

func (classesRepository) ListClasses(context.Context, int64, *int64) ([]attendance.Class, error) {
	return []attendance.Class{{ID: 1, NamaKelas: "1A", Tingkat: 1}}, nil
}

func (classesRepository) StaffIDByUserID(context.Context, int64, int64) (int64, error) {
	return 1, nil
}

func (classesRepository) GetSession(context.Context, int64, int64) (attendance.Session, error) {
	return attendance.Session{ID: 1, ClassID: 1}, nil
}

func (classesRepository) ListAttendances(context.Context, int64, int64) ([]attendance.Attendance, error) {
	return []attendance.Attendance{}, nil
}

func TestStudentAttendanceWriteRoutesRequireGuru(t *testing.T) {
	deps := testAuthDeps(t)
	router := New(deps)
	for _, role := range []string{"tu", "admin"} {
		t.Run(role, func(t *testing.T) {
			token, err := deps.Tokens.(*auth.TokenService).Issue("1", []string{role}, 1)
			if err != nil {
				t.Fatal(err)
			}
			for _, endpoint := range []struct {
				method, path, body string
				status             int
			}{
				{http.MethodGet, "/v1/attendance-sessions/1", "", http.StatusOK},
				{http.MethodPost, "/v1/attendance-sessions", `{}`, http.StatusForbidden},
				{http.MethodPut, "/v1/attendance-sessions/1/attendances", `{}`, http.StatusForbidden},
				{http.MethodPost, "/v1/attendance-sessions/invalid/lock", "", http.StatusForbidden},
			} {
				rec := httptest.NewRecorder()
				router.ServeHTTP(rec, jsonRequest(endpoint.method, endpoint.path, endpoint.body, "Bearer "+token))
				if rec.Code != endpoint.status {
					t.Errorf("%s %s = %d, want %d: %s", endpoint.method, endpoint.path, rec.Code, endpoint.status, rec.Body)
				}
			}
		})
	}
}

func TestLetterSubmissionRequiresGuru(t *testing.T) {
	deps := testAuthDeps(t)
	deps.Letters = dispensation.NewService(nil)
	router := New(deps)

	for _, tc := range []struct {
		role string
		want int
	}{
		{role: "guru", want: http.StatusUnprocessableEntity},
		{role: "tu", want: http.StatusForbidden},
	} {
		t.Run(tc.role, func(t *testing.T) {
			token, err := deps.Tokens.(*auth.TokenService).Issue("1", []string{tc.role}, 1)
			if err != nil {
				t.Fatal(err)
			}
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, jsonRequest(http.MethodPost, "/v1/letters", `{}`, "Bearer "+token))
			if rec.Code != tc.want {
				t.Fatalf("POST /v1/letters = %d, want %d: %s", rec.Code, tc.want, rec.Body)
			}
		})
	}
}

func testAuthDeps(t *testing.T) Deps {
	t.Helper()
	gin.SetMode(gin.TestMode)

	deps := testDeps()
	hash, err := bcrypt.GenerateFromPassword([]byte("guru123"), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("generate hash: %v", err)
	}

	tokens := auth.NewTokenService(config.AuthConfig{
		JWTSecret:      strings.Repeat("k", 32),
		JWTIssuer:      "test-issuer",
		JWTAudience:    "test-audience",
		AccessTokenTTL: time.Hour,
	})
	deps.Tokens = tokens
	deps.Sessions = auth.NewSessionService(&routerSessionRepository{
		roles:   []string{"guru", "tu", "admin", "kepala_sekolah", "kesiswaan"},
		revoked: make(map[uuid.UUID]bool),
	})
	deps.Auth = auth.NewLoginService(
		fakeLoginRepository{user: auth.User{
			ID:           1,
			SchoolID:     1,
			AuthVersion:  1,
			Username:     "guru1",
			PasswordHash: string(hash),
			IsActive:     true,
			Nama:         "Ibu Sari",
			Roles:        []string{"guru"},
		}},
		tokens,
	)
	deps.Attendance = attendance.NewService(classesRepository{})
	return deps
}

type routerSessionRepository struct {
	roles     []string
	revoked   map[uuid.UUID]bool
	err       error
	revokeErr error
}

func (r *routerSessionRepository) FindSessionRoles(_ context.Context, _, _, _ int64, tokenID uuid.UUID) ([]string, error) {
	if r.revoked[tokenID] {
		return nil, nil
	}
	return r.roles, r.err
}

func (r *routerSessionRepository) RevokeSessionToken(_ context.Context, tokenID uuid.UUID, _ time.Time) error {
	if r.revokeErr != nil {
		return r.revokeErr
	}
	r.revoked[tokenID] = true
	return nil
}

func TestRouterChecksLiveSessionAndRevokesOnLogout(t *testing.T) {
	deps := testAuthDeps(t)
	sessions := &routerSessionRepository{roles: []string{"guru"}, revoked: make(map[uuid.UUID]bool)}
	deps.Sessions = auth.NewSessionService(sessions)
	raw, err := deps.Tokens.(*auth.TokenService).Issue("1", []string{"guru", "admin"}, 1)
	if err != nil {
		t.Fatal(err)
	}
	router := New(deps)
	request := func(method, path string, want int) {
		t.Helper()
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, jsonRequest(method, path, "", "Bearer "+raw))
		if rec.Code != want {
			t.Fatalf("%s %s = %d, want %d: %s", method, path, rec.Code, want, rec.Body)
		}
		if method == http.MethodPost && want == http.StatusOK {
			var body struct {
				Data struct {
					Revoked bool `json:"revoked"`
				} `json:"data"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || !body.Data.Revoked {
				t.Fatalf("logout response must acknowledge revocation in an envelope: %s (%v)", rec.Body, err)
			}
		}
	}
	request(http.MethodGet, "/v1/auth/session", http.StatusOK)
	request(http.MethodGet, "/v1/admin/ping", http.StatusForbidden)
	sessions.err = errors.New("database unavailable")
	request(http.MethodGet, "/v1/auth/session", http.StatusServiceUnavailable)
	sessions.err = nil
	sessions.revokeErr = errors.New("database unavailable")
	request(http.MethodPost, "/v1/auth/logout", http.StatusServiceUnavailable)
	request(http.MethodGet, "/v1/auth/session", http.StatusOK)
	sessions.revokeErr = nil
	request(http.MethodPost, "/v1/auth/logout", http.StatusOK)
	request(http.MethodGet, "/v1/auth/session", http.StatusUnauthorized)
	request(http.MethodGet, "/v1/classes", http.StatusUnauthorized)
}

func TestRouterDoesNotRegisterProtectedRoutesWithoutSessionStore(t *testing.T) {
	deps := testAuthDeps(t)
	deps.Sessions = nil
	raw, err := deps.Tokens.(*auth.TokenService).Issue("1", []string{"admin"}, 1)
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	New(deps).ServeHTTP(rec, jsonRequest(http.MethodGet, "/v1/admin/ping", "", "Bearer "+raw))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("admin ping without session store = %d, want %d", rec.Code, http.StatusNotFound)
	}
}

func TestRouterLoginIsPublicAndClassesRequireBearer(t *testing.T) {
	router := New(testAuthDeps(t))

	var login struct {
		Data struct {
			Token string   `json:"token"`
			Nama  string   `json:"nama"`
			Roles []string `json:"roles"`
		} `json:"data"`
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, jsonRequest(http.MethodPost, "/v1/auth/login", `{"username":"guru1","password":"guru123"}`, ""))
	if rec.Code != http.StatusOK {
		t.Fatalf("login status = %d, want %d: %s", rec.Code, http.StatusOK, rec.Body.String())
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &login); err != nil {
		t.Fatalf("decode login body: %v", err)
	}
	if login.Data.Token == "" || login.Data.Nama != "Ibu Sari" || len(login.Data.Roles) != 1 {
		t.Fatalf("login data = %+v, want a token, name and one role", login.Data)
	}

	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, jsonRequest(http.MethodGet, "/v1/classes", "", ""))
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("classes without a bearer token = %d, want %d", rec.Code, http.StatusUnauthorized)
	}

	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, jsonRequest(http.MethodGet, "/v1/classes", "", "Bearer "+login.Data.Token))
	if rec.Code != http.StatusOK {
		t.Fatalf("classes with the issued token = %d, want %d: %s", rec.Code, http.StatusOK, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"nama_kelas":"1A"`) {
		t.Errorf("classes body = %s, want the seeded class", rec.Body.String())
	}
}

func TestRouterLoginRejectsBadPassword(t *testing.T) {
	router := New(testAuthDeps(t))

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, jsonRequest(http.MethodPost, "/v1/auth/login", `{"username":"guru1","password":"salah"}`, ""))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d: %s", rec.Code, http.StatusUnauthorized, rec.Body.String())
	}

	var body struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode error body: %v", err)
	}
	if body.Error.Code != "invalid_credentials" {
		t.Errorf("error.code = %q, want invalid_credentials", body.Error.Code)
	}
}

type routeRecapRepository struct{}

func (routeRecapRepository) GenerateStudentRecaps(context.Context, int64, int16, int16) error {
	return nil
}

func (routeRecapRepository) ListStudentRecaps(context.Context, int64, int16, int16) ([]recap.StudentRecap, error) {
	return []recap.StudentRecap{}, nil
}

func (routeRecapRepository) ListStudentRecapsLive(context.Context, int64, int16, int16, recap.StudentReadScope) ([]recap.StudentRecap, error) {
	return []recap.StudentRecap{}, nil
}

func (routeRecapRepository) ListStudentDailyAttendances(context.Context, int64, int64, int16, int16, recap.StudentReadScope) ([]recap.StudentDailyAttendance, error) {
	return []recap.StudentDailyAttendance{}, nil
}

func (routeRecapRepository) StudentRecapStatus(context.Context, int64, int64) (string, error) {
	return "draft", nil
}

func (routeRecapRepository) VerifyStudentRecap(context.Context, int64, int64, int64, string) (recap.Verification, error) {
	return recap.Verification{}, nil
}

func (routeRecapRepository) GenerateStaffRecaps(context.Context, int64, int16, int16) error {
	return nil
}

func (routeRecapRepository) ListStaffRecaps(context.Context, int64, int16, int16) ([]recap.StaffRecap, error) {
	return []recap.StaffRecap{}, nil
}

func (routeRecapRepository) StaffRecapStatus(context.Context, int64, int64) (string, error) {
	return "draft", nil
}

func (routeRecapRepository) VerifyStaffRecap(context.Context, int64, int64, int64, string) (recap.Verification, error) {
	return recap.Verification{}, nil
}

func TestStudentRecapRoutesRequireTUOrAdmin(t *testing.T) {
	deps := testAuthDeps(t)
	deps.Recaps = recap.NewService(routeRecapRepository{})
	router := New(deps)

	var login struct {
		Data struct {
			Token string `json:"token"`
		} `json:"data"`
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, jsonRequest(http.MethodPost, "/v1/auth/login", `{"username":"guru1","password":"guru123"}`, ""))
	if rec.Code != http.StatusOK {
		t.Fatalf("login status = %d, want %d: %s", rec.Code, http.StatusOK, rec.Body.String())
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &login); err != nil {
		t.Fatalf("decode login: %v", err)
	}

	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, jsonRequest(http.MethodPost, "/v1/recaps/students", `{"bulan":10,"tahun":2026}`, "Bearer "+login.Data.Token))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("guru generate status = %d, want %d: %s", rec.Code, http.StatusForbidden, rec.Body.String())
	}

	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, jsonRequest(http.MethodGet, "/v1/recaps/students?bulan=10&tahun=2026", "", "Bearer "+login.Data.Token))
	if rec.Code != http.StatusOK {
		t.Fatalf("guru list status = %d, want %d: %s", rec.Code, http.StatusOK, rec.Body.String())
	}

	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, jsonRequest(http.MethodGet, "/v1/recaps/students/3/daily?bulan=10&tahun=2026", "", "Bearer "+login.Data.Token))
	if rec.Code != http.StatusOK {
		t.Fatalf("guru daily status = %d, want %d: %s", rec.Code, http.StatusOK, rec.Body.String())
	}

	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, jsonRequest(http.MethodGet, "/v1/recaps/students/3/daily?bulan=10&tahun=2026", "", ""))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("anonymous daily status = %d, want %d: %s", rec.Code, http.StatusUnauthorized, rec.Body.String())
	}

	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, jsonRequest(http.MethodGet, "/v1/recaps/students?bulan=10&tahun=2026", "", ""))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("anonymous recap status = %d, want %d: %s", rec.Code, http.StatusUnauthorized, rec.Body.String())
	}
}

func TestStaffRecapRoutesRequireTUOrAdmin(t *testing.T) {
	deps := testAuthDeps(t)
	deps.Recaps = recap.NewService(routeRecapRepository{})
	router := New(deps)

	var login struct {
		Data struct {
			Token string `json:"token"`
		} `json:"data"`
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, jsonRequest(http.MethodPost, "/v1/auth/login", `{"username":"guru1","password":"guru123"}`, ""))
	if rec.Code != http.StatusOK {
		t.Fatalf("login status = %d, want %d: %s", rec.Code, http.StatusOK, rec.Body.String())
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &login); err != nil {
		t.Fatalf("decode login: %v", err)
	}

	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, jsonRequest(http.MethodPost, "/v1/recaps/staff", `{"bulan":10,"tahun":2026}`, "Bearer "+login.Data.Token))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("guru recap status = %d, want %d: %s", rec.Code, http.StatusForbidden, rec.Body.String())
	}
}

type routeQRRepository struct{}

func (routeQRRepository) SchoolTimeZone(context.Context, int64) (string, error) {
	return "Asia/Jakarta", nil
}

func (routeQRRepository) FindOpenSession(_ context.Context, schoolID int64, _ time.Time, _ string) (qrattendance.SessionRecord, error) {
	return qrattendance.SessionRecord{Session: qrattendance.Session{ID: 1, Status: "aktif"}, SchoolID: schoolID, TokenSecret: "hidden"}, nil
}

func (routeQRRepository) CreateSession(_ context.Context, schoolID, creatorID int64, secret string, input qrattendance.CreateSessionInput, date time.Time, openAt, closeAt string, lateAfter *string) (qrattendance.SessionRecord, error) {
	return qrattendance.SessionRecord{
		Session:  qrattendance.Session{ID: 1, Date: date.Format("2006-01-02"), Type: input.Type, OpenAt: openAt, CloseAt: closeAt, LateAfter: lateAfter, RotationSeconds: 30, Status: "aktif"},
		SchoolID: schoolID, CreatedBy: creatorID, TokenSecret: secret,
	}, nil
}

func (routeQRRepository) GetSession(context.Context, int64, int64) (qrattendance.SessionRecord, error) {
	return qrattendance.SessionRecord{}, nil
}

func (routeQRRepository) CloseSession(context.Context, int64, int64) error             { return nil }
func (routeQRRepository) FindActiveStaff(context.Context, int64, int64) (int64, error) { return 1, nil }
func (routeQRRepository) CheckIn(context.Context, int64, int64, int64, time.Time, time.Time, string) error {
	return nil
}
func (routeQRRepository) CheckOut(context.Context, int64, int64, int64, time.Time, time.Time) error {
	return nil
}

func TestQRSessionCreationRequiresTUOrAdmin(t *testing.T) {
	deps := testAuthDeps(t)
	deps.QRAttendance = qrattendance.NewService(routeQRRepository{})
	secret := strings.Repeat("q", 32)
	tokens := auth.NewTokenService(config.AuthConfig{JWTSecret: secret, JWTIssuer: "test-issuer", JWTAudience: "test-audience", AccessTokenTTL: time.Hour})
	deps.Tokens = tokens
	teacherToken, err := tokens.Issue("1", []string{"guru"}, 1)
	if err != nil {
		t.Fatalf("issue teacher token: %v", err)
	}
	tuToken, err := tokens.Issue("2", []string{"tu"}, 1)
	if err != nil {
		t.Fatalf("issue TU token: %v", err)
	}
	adminToken, err := tokens.Issue("3", []string{"admin"}, 1)
	if err != nil {
		t.Fatalf("issue admin token: %v", err)
	}
	router := New(deps)
	body := `{"tanggal":"2097-11-16","tipe_sesi":"masuk","jam_buka":"07:00","jam_tutup":"09:00"}`

	for _, testCase := range []struct {
		token  string
		status int
	}{
		{"", http.StatusUnauthorized},
		{teacherToken, http.StatusForbidden},
		{adminToken, http.StatusForbidden},
		{tuToken, http.StatusOK},
	} {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, jsonRequest(http.MethodGet, "/v1/staff/qr-sessions/active", "", "Bearer "+testCase.token))
		if rec.Code != testCase.status || strings.Contains(rec.Body.String(), "hidden") {
			t.Fatalf("active session status = %d, want %d: %s", rec.Code, testCase.status, rec.Body.String())
		}
	}

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, jsonRequest(http.MethodPost, "/v1/staff/qr-sessions", body, "Bearer "+teacherToken))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("guru create QR status = %d, want %d: %s", rec.Code, http.StatusForbidden, rec.Body.String())
	}

	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, jsonRequest(http.MethodPost, "/v1/staff/qr-sessions", body, "Bearer "+adminToken))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("admin create QR status = %d, want %d: %s", rec.Code, http.StatusForbidden, rec.Body.String())
	}

	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, jsonRequest(http.MethodPost, "/v1/staff/qr-sessions", body, "Bearer "+tuToken))
	if rec.Code != http.StatusCreated {
		t.Fatalf("TU create QR status = %d, want %d: %s", rec.Code, http.StatusCreated, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), "token_secret") || strings.Contains(rec.Body.String(), "TokenSecret") {
		t.Fatalf("QR session response leaked its secret: %s", rec.Body.String())
	}

	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, jsonRequest(http.MethodPost, "/v1/staff/attendance/scan", `{"payload":"bad"}`, ""))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("anonymous scan status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}

type routeDisciplineRepository struct{}

func (routeDisciplineRepository) StaffIDByUserID(context.Context, int64) (int64, error) {
	return 1, nil
}
func (routeDisciplineRepository) ClassInSchool(context.Context, int64, int64) (bool, error) {
	return true, nil
}
func (routeDisciplineRepository) StudentInSchool(context.Context, int64, int64) (bool, error) {
	return true, nil
}
func (routeDisciplineRepository) ListViolationTypes(context.Context, int64, bool) ([]discipline.ViolationType, error) {
	return []discipline.ViolationType{{ID: 1, SchoolID: 1, Kode: "ATR-01", Nama: "Seragam", PoinDefault: 3}}, nil
}
func (routeDisciplineRepository) GetViolationTypeByID(context.Context, int64, int64) (discipline.ViolationType, error) {
	return discipline.ViolationType{ID: 1, SchoolID: 1, Kode: "ATR-01", Nama: "Seragam", PoinDefault: 3}, nil
}
func (routeDisciplineRepository) CreateViolationType(_ context.Context, schoolID int64, in discipline.UpsertViolationTypeInput, isActive bool) (discipline.ViolationType, error) {
	return discipline.ViolationType{ID: 1, SchoolID: schoolID, Kode: in.Kode, Nama: in.Nama, Kategori: in.Kategori, PoinDefault: in.PoinDefault, IsActive: isActive}, nil
}
func (routeDisciplineRepository) UpdateViolationType(_ context.Context, schoolID, id int64, in discipline.UpsertViolationTypeInput, isActive bool) (discipline.ViolationType, error) {
	return discipline.ViolationType{ID: id, SchoolID: schoolID, Kode: in.Kode, Nama: in.Nama, Kategori: in.Kategori, PoinDefault: in.PoinDefault, IsActive: isActive}, nil
}
func (routeDisciplineRepository) DeleteViolationType(context.Context, int64, int64) error {
	return nil
}
func (routeDisciplineRepository) RecordViolation(_ context.Context, schoolID int64, in discipline.RecordViolationInput, poin int32, _ time.Time) (discipline.StudentViolation, error) {
	return discipline.StudentViolation{ID: 1, SchoolID: schoolID, StudentID: in.StudentID, Poin: poin}, nil
}
func (routeDisciplineRepository) ListViolations(context.Context, int64, discipline.ListViolationsFilter) ([]discipline.StudentViolation, error) {
	return []discipline.StudentViolation{}, nil
}
func (routeDisciplineRepository) UpdateViolation(_ context.Context, schoolID, id int64, in discipline.UpdateViolationInput, poin int32, _ time.Time) (discipline.StudentViolation, error) {
	return discipline.StudentViolation{ID: id, SchoolID: schoolID, ViolationTypeID: in.ViolationTypeID, Poin: poin}, nil
}
func (routeDisciplineRepository) GetStudentSummary(_ context.Context, _ int64, studentID int64) (discipline.StudentSummary, error) {
	return discipline.StudentSummary{StudentID: studentID}, nil
}
func (routeDisciplineRepository) ListSchoolStudents(context.Context, int64, *int64) ([]discipline.SchoolStudent, error) {
	return []discipline.SchoolStudent{}, nil
}
func (routeDisciplineRepository) ListWatchlist(context.Context, int64, int64, *int64) ([]discipline.WatchlistStudent, error) {
	return []discipline.WatchlistStudent{}, nil
}
func (routeDisciplineRepository) UpdateFollowup(_ context.Context, schoolID, id int64, followup string) (discipline.StudentViolation, error) {
	return discipline.StudentViolation{ID: id, SchoolID: schoolID, TindakLanjut: &followup}, nil
}
func (routeDisciplineRepository) DeleteViolation(context.Context, int64, int64) error {
	return nil
}
func (routeDisciplineRepository) CreateInspectionWithViolations(_ context.Context, schoolID, inspectorID int64, in discipline.CreateInspectionInput, _ time.Time, _ map[int64]int32) (discipline.DisciplineInspection, error) {
	return discipline.DisciplineInspection{ID: 1, SchoolID: schoolID, ClassID: in.ClassID, InspectorID: inspectorID}, nil
}
func (routeDisciplineRepository) ListInspections(context.Context, int64, discipline.ListInspectionsFilter) ([]discipline.DisciplineInspection, error) {
	return []discipline.DisciplineInspection{}, nil
}
func (routeDisciplineRepository) UpdateInspection(_ context.Context, schoolID, id int64, in discipline.UpdateInspectionInput, _ time.Time, _ map[int64]int32) (discipline.DisciplineInspection, error) {
	return discipline.DisciplineInspection{ID: id, SchoolID: schoolID, JumlahDiperiksa: in.JumlahDiperiksa, Catatan: in.Catatan}, nil
}
func (routeDisciplineRepository) DeleteInspection(context.Context, int64, int64) error {
	return nil
}
func (routeDisciplineRepository) ListClassStudents(context.Context, int64, int64) ([]discipline.ClassStudent, error) {
	return []discipline.ClassStudent{}, nil
}
func (routeDisciplineRepository) ListCounselingRecords(context.Context, int64, discipline.ListCounselingFilter) ([]discipline.CounselingRecord, error) {
	return []discipline.CounselingRecord{}, nil
}
func (routeDisciplineRepository) CreateCounselingRecord(_ context.Context, schoolID int64, counselorID *int64, in discipline.CreateCounselingInput, _ time.Time) (discipline.CounselingRecord, error) {
	return discipline.CounselingRecord{ID: 1, SchoolID: schoolID, StudentID: in.StudentID, CounselorID: counselorID, Topik: in.Topik, Status: in.Status}, nil
}
func (routeDisciplineRepository) UpdateCounselingRecord(_ context.Context, schoolID, id int64, in discipline.UpdateCounselingInput, _ time.Time) (discipline.CounselingRecord, error) {
	return discipline.CounselingRecord{ID: id, SchoolID: schoolID, Topik: in.Topik, Status: in.Status}, nil
}
func (routeDisciplineRepository) DeleteCounselingRecord(context.Context, int64, int64, int64) error {
	return nil
}
func (routeDisciplineRepository) ListParentSummons(context.Context, int64, discipline.ListSummonsFilter) ([]discipline.ParentSummons, error) {
	return []discipline.ParentSummons{}, nil
}
func (routeDisciplineRepository) CreateParentSummons(_ context.Context, schoolID int64, createdBy *int64, in discipline.CreateParentSummonsInput, _ time.Time, jadwal time.Time) (discipline.ParentSummons, error) {
	return discipline.ParentSummons{ID: 1, SchoolID: schoolID, StudentID: in.StudentID, CreatedBy: createdBy, NomorSurat: in.NomorSurat, JadwalPertemuan: jadwal, Ruangan: in.Ruangan, Alasan: in.Alasan, Status: in.Status}, nil
}
func (routeDisciplineRepository) UpdateParentSummons(_ context.Context, schoolID, id int64, in discipline.UpdateParentSummonsInput, _ time.Time, jadwal time.Time) (discipline.ParentSummons, error) {
	return discipline.ParentSummons{ID: id, SchoolID: schoolID, NomorSurat: in.NomorSurat, JadwalPertemuan: jadwal, Ruangan: in.Ruangan, Alasan: in.Alasan}, nil
}
func (routeDisciplineRepository) UpdateParentSummonsStatus(_ context.Context, schoolID, id int64, status string, catatan *string) (discipline.ParentSummons, error) {
	return discipline.ParentSummons{ID: id, SchoolID: schoolID, Status: status, CatatanHasil: catatan}, nil
}
func (routeDisciplineRepository) DeleteParentSummons(context.Context, int64, int64) error {
	return nil
}

func TestDisciplineRoutesRequireKesiswaan(t *testing.T) {
	deps := testAuthDeps(t)
	deps.Config.HTTP.RateLimitRequests = 500
	deps.Discipline = discipline.NewService(routeDisciplineRepository{})
	secret := strings.Repeat("d", 32)
	tokens := auth.NewTokenService(config.AuthConfig{JWTSecret: secret, JWTIssuer: "test-issuer", JWTAudience: "test-audience", AccessTokenTTL: time.Hour})
	deps.Tokens = tokens

	guruToken, err := tokens.Issue("1", []string{"guru"}, 1)
	if err != nil {
		t.Fatalf("issue guru token: %v", err)
	}
	adminToken, err := tokens.Issue("2", []string{"admin"}, 1)
	if err != nil {
		t.Fatalf("issue admin token: %v", err)
	}
	tuToken, err := tokens.Issue("3", []string{"tu"}, 1)
	if err != nil {
		t.Fatalf("issue tu token: %v", err)
	}
	kepsekToken, err := tokens.Issue("4", []string{"kepala_sekolah"}, 1)
	if err != nil {
		t.Fatalf("issue kepsek token: %v", err)
	}
	kesiswaanToken, err := tokens.Issue("5", []string{"kesiswaan"}, 1)
	if err != nil {
		t.Fatalf("issue kesiswaan token: %v", err)
	}

	router := New(deps)
	recordBody := `{"student_id":1,"violation_type_id":1,"tanggal":"2026-11-22"}`
	updateRecordBody := `{"violation_type_id":1,"tanggal":"2026-11-22","poin":5}`
	typeBody := `{"kode":"ATR-99","nama":"Topi Hilang","kategori":"atribut","poin_default":3}`
	inspectionBody := `{"class_id":1,"tanggal":"2026-11-22","jumlah_diperiksa":25,"violations":[]}`
	updateInspectionBody := `{"tanggal":"2026-11-22","jumlah_diperiksa":26}`
	followupBody := `{"tindak_lanjut":"Pembinaan"}`
	counselingBody := `{"expected_revision":1,"student_id":1,"tanggal":"2026-11-22","topik":"Pembinaan","status":"scheduled"}`
	summonsBody := `{"student_id":1,"tanggal_surat":"2026-11-22","jadwal_pertemuan":"2026-11-25T09:00","ruangan":"Ruang BK","alasan":"Konseling"}`
	updateSummonsBody := `{"tanggal_surat":"2026-11-22","jadwal_pertemuan":"2026-11-25T10:00","ruangan":"Ruang BK","alasan":"Konseling lanjutan"}`
	summonsStatusBody := `{"status":"sent"}`

	denied := []struct {
		name  string
		token string
	}{
		{"guru", guruToken},
		{"admin", adminToken},
		{"tu", tuToken},
	}

	for _, actor := range denied {
		endpoints := []struct {
			method string
			path   string
			body   string
		}{
			{http.MethodGet, "/v1/discipline/types", ""},
			{http.MethodPost, "/v1/discipline/types", typeBody},
			{http.MethodPut, "/v1/discipline/types/1", typeBody},
			{http.MethodDelete, "/v1/discipline/types/1", ""},
			{http.MethodGet, "/v1/discipline/records", ""},
			{http.MethodPost, "/v1/discipline/records", recordBody},
			{http.MethodPut, "/v1/discipline/records/1", updateRecordBody},
			{http.MethodPatch, "/v1/discipline/records/1/followup", followupBody},
			{http.MethodDelete, "/v1/discipline/records/1", ""},
			{http.MethodGet, "/v1/discipline/inspections", ""},
			{http.MethodPost, "/v1/discipline/inspections", inspectionBody},
			{http.MethodPut, "/v1/discipline/inspections/1", updateInspectionBody},
			{http.MethodDelete, "/v1/discipline/inspections/1", ""},
			{http.MethodGet, "/v1/discipline/students", ""},
			{http.MethodGet, "/v1/discipline/students/1/summary", ""},
			{http.MethodGet, "/v1/discipline/watchlist", ""},
			{http.MethodGet, "/v1/discipline/classes/1/students", ""},
			{http.MethodGet, "/v1/discipline/counseling", ""},
			{http.MethodPost, "/v1/discipline/counseling", counselingBody},
			{http.MethodPut, "/v1/discipline/counseling/1", counselingBody},
			{http.MethodDelete, "/v1/discipline/counseling/1?expected_revision=1", ""},
			{http.MethodGet, "/v1/discipline/summons", ""},
			{http.MethodPost, "/v1/discipline/summons", summonsBody},
			{http.MethodPut, "/v1/discipline/summons/1", updateSummonsBody},
			{http.MethodPatch, "/v1/discipline/summons/1/status", summonsStatusBody},
			{http.MethodDelete, "/v1/discipline/summons/1", ""},
		}
		for _, ep := range endpoints {
			if actor.name == "guru" && ep.method == http.MethodGet && ep.path == "/v1/discipline/watchlist" {
				continue
			}
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, jsonRequest(ep.method, ep.path, ep.body, "Bearer "+actor.token))
			if rec.Code != http.StatusForbidden {
				t.Errorf("%s %s %s = %d, want %d: %s", actor.name, ep.method, ep.path, rec.Code, http.StatusForbidden, rec.Body.String())
			}
		}
	}

	kepsekEndpoints := []struct {
		method string
		path   string
		body   string
		want   int
	}{
		{http.MethodGet, "/v1/discipline/types", "", http.StatusOK},
		{http.MethodPost, "/v1/discipline/types", typeBody, http.StatusForbidden},
		{http.MethodPut, "/v1/discipline/types/1", typeBody, http.StatusForbidden},
		{http.MethodDelete, "/v1/discipline/types/1", "", http.StatusForbidden},
		{http.MethodGet, "/v1/discipline/records", "", http.StatusOK},
		{http.MethodPost, "/v1/discipline/records", recordBody, http.StatusForbidden},
		{http.MethodPut, "/v1/discipline/records/1", updateRecordBody, http.StatusForbidden},
		{http.MethodPatch, "/v1/discipline/records/1/followup", followupBody, http.StatusForbidden},
		{http.MethodDelete, "/v1/discipline/records/1", "", http.StatusForbidden},
		{http.MethodGet, "/v1/discipline/inspections", "", http.StatusOK},
		{http.MethodPost, "/v1/discipline/inspections", inspectionBody, http.StatusForbidden},
		{http.MethodPut, "/v1/discipline/inspections/1", updateInspectionBody, http.StatusForbidden},
		{http.MethodDelete, "/v1/discipline/inspections/1", "", http.StatusForbidden},
		{http.MethodGet, "/v1/discipline/students", "", http.StatusOK},
		{http.MethodGet, "/v1/discipline/students/1/summary", "", http.StatusOK},
		{http.MethodGet, "/v1/discipline/watchlist", "", http.StatusOK},
		{http.MethodGet, "/v1/discipline/classes/1/students", "", http.StatusOK},
		{http.MethodGet, "/v1/discipline/counseling", "", http.StatusOK},
		{http.MethodPost, "/v1/discipline/counseling", counselingBody, http.StatusForbidden},
		{http.MethodPut, "/v1/discipline/counseling/1", counselingBody, http.StatusForbidden},
		{http.MethodDelete, "/v1/discipline/counseling/1?expected_revision=1", "", http.StatusForbidden},
		{http.MethodGet, "/v1/discipline/summons", "", http.StatusOK},
		{http.MethodPost, "/v1/discipline/summons", summonsBody, http.StatusForbidden},
		{http.MethodPut, "/v1/discipline/summons/1", updateSummonsBody, http.StatusForbidden},
		{http.MethodPatch, "/v1/discipline/summons/1/status", summonsStatusBody, http.StatusForbidden},
		{http.MethodDelete, "/v1/discipline/summons/1", "", http.StatusForbidden},
	}
	for _, ep := range kepsekEndpoints {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, jsonRequest(ep.method, ep.path, ep.body, "Bearer "+kepsekToken))
		if rec.Code != ep.want {
			t.Errorf("kepala_sekolah %s %s = %d, want %d: %s", ep.method, ep.path, rec.Code, ep.want, rec.Body.String())
		}
	}

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, jsonRequest(http.MethodGet, "/v1/discipline/watchlist", "", "Bearer "+guruToken))
	if rec.Code != http.StatusOK {
		t.Errorf("guru GET /v1/discipline/watchlist = %d, want %d: %s", rec.Code, http.StatusOK, rec.Body.String())
	}

	allowed := []struct {
		method string
		path   string
		body   string
		want   int
	}{
		{http.MethodGet, "/v1/discipline/types", "", http.StatusOK},
		{http.MethodPost, "/v1/discipline/types", typeBody, http.StatusCreated},
		{http.MethodPut, "/v1/discipline/types/1", typeBody, http.StatusOK},
		{http.MethodDelete, "/v1/discipline/types/1", "", http.StatusOK},
		{http.MethodGet, "/v1/discipline/records", "", http.StatusOK},
		{http.MethodPost, "/v1/discipline/records", recordBody, http.StatusCreated},
		{http.MethodPut, "/v1/discipline/records/1", updateRecordBody, http.StatusOK},
		{http.MethodPatch, "/v1/discipline/records/1/followup", followupBody, http.StatusOK},
		{http.MethodDelete, "/v1/discipline/records/1", "", http.StatusOK},
		{http.MethodGet, "/v1/discipline/inspections", "", http.StatusOK},
		{http.MethodPost, "/v1/discipline/inspections", inspectionBody, http.StatusCreated},
		{http.MethodPut, "/v1/discipline/inspections/1", updateInspectionBody, http.StatusOK},
		{http.MethodDelete, "/v1/discipline/inspections/1", "", http.StatusOK},
		{http.MethodGet, "/v1/discipline/students", "", http.StatusOK},
		{http.MethodGet, "/v1/discipline/students/1/summary", "", http.StatusOK},
		{http.MethodGet, "/v1/discipline/watchlist", "", http.StatusOK},
		{http.MethodGet, "/v1/discipline/classes/1/students", "", http.StatusOK},
		{http.MethodGet, "/v1/discipline/counseling", "", http.StatusOK},
		{http.MethodPost, "/v1/discipline/counseling", counselingBody, http.StatusCreated},
		{http.MethodPut, "/v1/discipline/counseling/1", counselingBody, http.StatusOK},
		{http.MethodDelete, "/v1/discipline/counseling/1?expected_revision=1", "", http.StatusOK},
		{http.MethodGet, "/v1/discipline/summons", "", http.StatusOK},
		{http.MethodPost, "/v1/discipline/summons", summonsBody, http.StatusCreated},
		{http.MethodPut, "/v1/discipline/summons/1", updateSummonsBody, http.StatusOK},
		{http.MethodPatch, "/v1/discipline/summons/1/status", summonsStatusBody, http.StatusOK},
		{http.MethodDelete, "/v1/discipline/summons/1", "", http.StatusOK},
	}
	for _, ep := range allowed {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, jsonRequest(ep.method, ep.path, ep.body, "Bearer "+kesiswaanToken))
		if rec.Code != ep.want {
			t.Errorf("kesiswaan %s %s = %d, want %d: %s", ep.method, ep.path, rec.Code, ep.want, rec.Body.String())
		}
	}
}

func TestRouterRejectsRetiredSchoolRegistration(t *testing.T) {
	deps := testAuthDeps(t)
	adminToken, err := deps.Tokens.(*auth.TokenService).Issue("1", []string{"admin"}, 1)
	if err != nil {
		t.Fatal(err)
	}
	router := New(deps)
	adminAuthorization := "Bearer " + adminToken
	admin := httptest.NewRecorder()
	router.ServeHTTP(admin, jsonRequest(http.MethodGet, "/v1/admin/ping", "", adminAuthorization))
	if admin.Code != http.StatusOK {
		t.Fatalf("admin route status = %d, want 200: %s", admin.Code, admin.Body)
	}

	body := `{"school_name":"SD Baru","npsn":"20501234","jenjang":"SD","admin_name":"Admin Uji","email":"baru@sekolah.test","phone":"081234567890","password":"only-a-test-password"}`
	for _, authorization := range []string{"", adminAuthorization, adminAuthorization} {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, jsonRequest(http.MethodPost, "/v1/auth/register", body, authorization))
		if rec.Code != http.StatusNotFound {
			t.Fatalf("retired registration status = %d, want 404", rec.Code)
		}
		var envelope struct {
			Error struct {
				Code string `json:"code"`
			} `json:"error"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil || envelope.Error.Code != "not_found" {
			t.Fatalf("expected not_found envelope, got %s (%v)", rec.Body, err)
		}
	}
}

func jsonRequest(method, path, body, authorization string) *http.Request {
	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, path, reader)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if authorization != "" {
		req.Header.Set("Authorization", authorization)
	}
	return req
}

func (routeRecapRepository) ListTeacherAttendanceSessions(context.Context, int64, *int16, *int16) ([]recap.TeacherAttendanceSession, error) {
	return []recap.TeacherAttendanceSession{}, nil
}

func TestTeacherAttendanceSourceRoute(t *testing.T) {
	deps := testAuthDeps(t)
	deps.Recaps = recap.NewService(routeRecapRepository{})
	router := New(deps)
	for _, tc := range []struct {
		role, query string
		status      int
	}{
		{"tu", "", http.StatusOK}, {"admin", "?bulan=11&tahun=1997", http.StatusOK},
		{"guru", "", http.StatusForbidden}, {"kepala_sekolah", "", http.StatusForbidden},
		{"tu", "?bulan=11", http.StatusUnprocessableEntity}, {"tu", "?bulan=abc&tahun=1997", http.StatusUnprocessableEntity},
		{"tu", "?bulan=0&tahun=0", http.StatusUnprocessableEntity},
	} {
		token, err := deps.Tokens.(*auth.TokenService).Issue("1", []string{tc.role}, 1)
		if err != nil {
			t.Fatal(err)
		}
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, jsonRequest(http.MethodGet, "/v1/recaps/students/sources"+tc.query, "", "Bearer "+token))
		if rec.Code != tc.status {
			t.Errorf("%s %q: status %d, want %d: %s", tc.role, tc.query, rec.Code, tc.status, rec.Body.String())
		}
	}
}

func (*routerSessionRepository) DashboardProfile(context.Context, int64, int64) (auth.DashboardProfile, error) {
	return auth.DashboardProfile{}, nil
}
