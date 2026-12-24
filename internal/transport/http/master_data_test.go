package httptransport

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ghalitsar-coder/backend-ifter/internal/auth"
	"github.com/ghalitsar-coder/backend-ifter/internal/masterdata"
)

func TestMasterDataRequiresAdminAcrossAllRoutes(t *testing.T) {
	deps := testAuthDeps(t)
	deps.Academic = new(masterdata.AcademicService)
	deps.People = new(masterdata.PeopleService)
	router := New(deps)
	endpoints := []struct {
		method string
		path   string
	}{
		{http.MethodGet, ""},
		{http.MethodPut, "/school"},
		{http.MethodPost, "/academic-years"},
		{http.MethodPut, "/academic-years/1"},
		{http.MethodDelete, "/academic-years/1"},
		{http.MethodPut, "/academic-years/1/active"},
		{http.MethodPost, "/classes"},
		{http.MethodPut, "/classes/1"},
		{http.MethodDelete, "/classes/1"},
		{http.MethodPut, "/classes/1/homeroom"},
		{http.MethodDelete, "/classes/1/subjects/1"},
		{http.MethodPost, "/students"},
		{http.MethodPut, "/students/1"},
		{http.MethodDelete, "/students/1"},
		{http.MethodPut, "/students/1/enrollment"},
		{http.MethodPost, "/staff"},
		{http.MethodPut, "/staff/1"},
		{http.MethodPut, "/staff/1/access"},
		{http.MethodPost, "/staff/1/password-reset"},
		{http.MethodPost, "/subjects"},
		{http.MethodPut, "/subjects/1"},
		{http.MethodPut, "/classes/1/subjects/1"},
		{http.MethodPost, "/holidays"},
		{http.MethodPut, "/holidays/1"},
		{http.MethodDelete, "/holidays/1"},
	}
	tokens := deps.Tokens.(*auth.TokenService)
	for _, role := range []string{"guru", "tu", "kesiswaan", "kepala_sekolah"} {
		t.Run(role, func(t *testing.T) {
			token, err := tokens.Issue("1", []string{role}, 1)
			if err != nil {
				t.Fatal(err)
			}
			for _, endpoint := range endpoints {
				rec := httptest.NewRecorder()
				router.ServeHTTP(rec, jsonRequest(endpoint.method, "/v1/master-data"+endpoint.path, "{}", "Bearer "+token))
				if rec.Code != http.StatusForbidden {
					t.Errorf("%s %s = %d, want %d", endpoint.method, endpoint.path, rec.Code, http.StatusForbidden)
				}
			}
		})
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, jsonRequest(http.MethodGet, "/v1/master-data", "", ""))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("anonymous master overview = %d, want 401", rec.Code)
	}
}

func TestMasterDataRejectsUnrecognizedInputBeforeMutation(t *testing.T) {
	deps := testAuthDeps(t)
	deps.Academic = new(masterdata.AcademicService)
	deps.People = new(masterdata.PeopleService)
	token, err := deps.Tokens.(*auth.TokenService).Issue("1", []string{"admin"}, 1)
	if err != nil {
		t.Fatal(err)
	}
	router := New(deps)
	for _, body := range []string{`null`, `{"school_id":2}`, `{} {}`} {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, jsonRequest(http.MethodPost, "/v1/master-data/classes", body, "Bearer "+token))
		if rec.Code != http.StatusUnprocessableEntity {
			t.Errorf("malformed body %q got %d, want 422", body, rec.Code)
		}
	}
}
