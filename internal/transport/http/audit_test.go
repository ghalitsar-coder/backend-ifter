package httptransport

import (
	"context"
	"errors"
	"net/http/httptest"
	"testing"

	"github.com/ghalitsar-coder/backend-ifter/internal/audit"
	"github.com/ghalitsar-coder/backend-ifter/internal/auth"
)

type auditFixture struct {
	starts, finishes int
	status           int32
	school           int64
	err              error
}

func (f *auditFixture) Start(_ context.Context, school, actor int64, action string, resource *int64, req string) (int64, error) {
	f.starts++
	f.school = school
	return int64(f.starts), f.err
}
func (f *auditFixture) Finish(_ context.Context, school, id int64, status int32) error {
	f.finishes++
	f.status = status
	return f.err
}
func (f *auditFixture) List(_ context.Context, school, before int64) ([]audit.Event, error) {
	f.school = school
	return []audit.Event{}, f.err
}

func TestAuditPermissionsAndWriteFailures(t *testing.T) {
	d := testAuthDeps(t)
	f := &auditFixture{}
	d.Audit = f
	router := New(d)
	call := func(role, method, path string, want int) {
		t.Helper()
		token, err := d.Tokens.(*auth.TokenService).Issue("1", []string{role}, 2)
		if err != nil {
			t.Fatal(err)
		}
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, jsonRequest(method, path, "{}", "Bearer "+token))
		if rec.Code != want {
			t.Fatalf("%s %s = %d, want %d", method, path, rec.Code, want)
		}
	}
	call("guru", "GET", "/v1/audit-log", 403)
	call("tu", "GET", "/v1/audit-log", 403)
	call("admin", "GET", "/v1/audit-log?school_id=99", 200)
	if f.school != 2 {
		t.Fatal("school was not taken from token")
	}
	for range 2 {
		call("tu", "POST", "/v1/attendance-sessions", 403)
	}
	if f.starts != 2 || f.finishes != 2 || f.status != 403 {
		t.Fatalf("unexpected audit results: %+v", f)
	}
	f.err = errors.New("storage unavailable")
	call("admin", "GET", "/v1/audit-log", 503)
	call("tu", "POST", "/v1/attendance-sessions", 503)
	if f.finishes != 2 {
		t.Fatal("business handler ran when audit start failed")
	}
}
