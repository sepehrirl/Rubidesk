package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestRateLimiterAllowsLimitThenRejectsUntilWindowExpires(t *testing.T) {
	limiter := newRateLimiter(2, time.Minute)
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	limiter.now = func() time.Time { return now }
	if !limiter.allow("login:127.0.0.1") || !limiter.allow("login:127.0.0.1") {
		t.Fatal("first two requests should be allowed")
	}
	if limiter.allow("login:127.0.0.1") {
		t.Fatal("request above limit must be rejected")
	}
	now = now.Add(time.Minute)
	if !limiter.allow("login:127.0.0.1") {
		t.Fatal("request should be allowed after window expires")
	}
}

func TestRateLimiterSeparatesActionsAndClients(t *testing.T) {
	limiter := newRateLimiter(1, time.Minute)
	if !limiter.allow("login:127.0.0.1") || !limiter.allow("register:127.0.0.1") || !limiter.allow("login:127.0.0.2") {
		t.Fatal("limits should be scoped by action and client")
	}
}

func TestIdentityLogoutRequiresWorkerCredential(t *testing.T) {
	s := &service{apiToken:"bridge-secret"}
	recorder := httptest.NewRecorder()
	s.routes().ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/v1/app/logout", nil))
	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("without Worker credential got %d, want 401", recorder.Code)
	}
}

func TestIdentityRoutesRequireWorkerCredential(t *testing.T) {
	s := &service{apiToken:"worker-secret", limiter:newRateLimiter(5, time.Minute)}
	for _, path := range []string{"/v1/app/register", "/v1/app/login", "/v1/app/logout"} {
		recorder := httptest.NewRecorder()
		s.routes().ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, path, nil))
		if recorder.Code != http.StatusUnauthorized {
			t.Fatalf("%s without Worker credential returned %d, want 401", path, recorder.Code)
		}
	}
}
