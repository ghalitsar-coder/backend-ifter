package httptransport

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/ghalitsar-coder/backend-ifter/internal/auth"
	"github.com/ghalitsar-coder/backend-ifter/internal/staffattendance"
)

type routeStaffAttendanceRepository struct {
	staffattendance.Repository
	schoolID, userID int64
}

func (*routeStaffAttendanceRepository) SchoolTimeZone(context.Context, int64) (string, error) {
	return "Asia/Jakarta", nil
}

func (r *routeStaffAttendanceRepository) ListPersonal(_ context.Context, schoolID, userID int64, _, _ time.Time) ([]staffattendance.Record, error) {
	r.schoolID, r.userID = schoolID, userID
	return []staffattendance.Record{{Date: "2026-12-01", Status: "sakit", Method: "manual"}}, nil
}

func TestStaffAttendanceRoutesEnforceRole(t *testing.T) {
	deps := testAuthDeps(t)
	repo := &routeStaffAttendanceRepository{}
	deps.StaffAttendance = staffattendance.NewService(repo)
	router := New(deps)
	for _, tc := range []struct {
		name          string
		roles         []string
		manualStatus  int
		historyStatus int
	}{
		{name: "guru", roles: []string{"guru"}, manualStatus: http.StatusForbidden, historyStatus: http.StatusOK},
		{name: "tu", roles: []string{"tu"}, manualStatus: http.StatusUnprocessableEntity, historyStatus: http.StatusForbidden},
		{name: "admin", roles: []string{"admin"}, manualStatus: http.StatusForbidden, historyStatus: http.StatusForbidden},
		{name: "guru and tu", roles: []string{"guru", "tu"}, manualStatus: http.StatusUnprocessableEntity, historyStatus: http.StatusOK},
	} {
		t.Run(tc.name, func(t *testing.T) {
			token, err := deps.Tokens.(*auth.TokenService).Issue("42", tc.roles, 7)
			if err != nil {
				t.Fatal(err)
			}
			for _, req := range []struct {
				method, path, payload string
				status                int
			}{
				{http.MethodGet, "/v1/staff/attendance/daily?tanggal=invalid", "", tc.manualStatus},
				{http.MethodPut, "/v1/staff/attendance/daily/11", `{}`, tc.manualStatus},
				{http.MethodGet, "/v1/staff/attendance/me?bulan=12&tahun=2026&school_id=9&staff_id=99", "", tc.historyStatus},
			} {
				rec := httptest.NewRecorder()
				router.ServeHTTP(rec, jsonRequest(req.method, req.path, req.payload, "Bearer "+token))
				if rec.Code != req.status {
					t.Errorf("%s %s = %d, want %d: %s", req.method, req.path, rec.Code, req.status, rec.Body)
				}
				if req.status == http.StatusOK {
					var body struct {
						Data staffattendance.PersonalHistory `json:"data"`
					}
					if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || len(body.Data.Records) != 1 {
						t.Fatalf("missing personal attendance envelope: %s (%v)", rec.Body, err)
					}
					if repo.schoolID != 7 || repo.userID != 42 {
						t.Fatalf("history lookup used school/user %d/%d, want claims 7/42", repo.schoolID, repo.userID)
					}
				}
			}
		})
	}
}
