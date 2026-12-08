package httptransport

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ghalitsar-coder/backend-ifter/internal/auth"
)

func TestAuthenticatedRateLimitSeparatesAccountsBehindOneProxy(t *testing.T) {
	deps := testAuthDeps(t)
	deps.Config.HTTP.RateLimitRequests = 2
	tokens := deps.Tokens.(*auth.TokenService)
	first, err := tokens.Issue("1", []string{"guru"}, 1)
	if err != nil {
		t.Fatal(err)
	}
	second, err := tokens.Issue("2", []string{"guru"}, 1)
	if err != nil {
		t.Fatal(err)
	}

	router := New(deps)
	request := func(token, forwardedFor string) *httptest.ResponseRecorder {
		recorder := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/v1/auth/session", nil)
		req.RemoteAddr = "127.0.0.1:20000"
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("X-Forwarded-For", forwardedFor)
		router.ServeHTTP(recorder, req)
		return recorder
	}

	for i := range 2 {
		if response := request(first, "192.0.2.10"); response.Code != http.StatusOK {
			t.Fatalf("request %d: got %d, body %s", i, response.Code, response.Body)
		}
	}
	if response := request(first, "192.0.2.11"); response.Code != http.StatusTooManyRequests || response.Header().Get("Retry-After") == "" {
		t.Fatalf("first account above quota: got %d, headers %v", response.Code, response.Header())
	}
	if response := request(second, "192.0.2.10"); response.Code != http.StatusOK {
		t.Fatalf("second account shares IP and school: got %d, body %s", response.Code, response.Body)
	}

	public := httptest.NewRecorder()
	login := jsonRequest(http.MethodPost, "/v1/auth/login", `{"username":"guru1","password":"guru123"}`, "")
	login.RemoteAddr = "127.0.0.1:20000"
	router.ServeHTTP(public, login)
	if public.Code != http.StatusOK {
		t.Fatalf("authenticated traffic consumed the separate login budget: got %d", public.Code)
	}
}

func TestLoginIgnoresForwardedAddressFromUntrustedPeer(t *testing.T) {
	deps := testAuthDeps(t)
	deps.Config.HTTP.RateLimitRequests = 1
	router := New(deps)
	login := func(address string) int {
		req := jsonRequest(http.MethodPost, "/v1/auth/login", `{"username":"guru1","password":"wrong"}`, "")
		req.RemoteAddr = "127.0.0.1:20000"
		req.Header.Set("X-Forwarded-For", address)
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, req)
		return recorder.Code
	}
	if status := login("192.0.2.10"); status != http.StatusUnauthorized {
		t.Fatalf("first login failure got %d", status)
	}
	if status := login("192.0.2.11"); status != http.StatusTooManyRequests {
		t.Fatalf("untrusted X-Forwarded-For changed the rate limit bucket: got %d", status)
	}
}
