package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestValidPhone(t *testing.T) {
	tests := []struct {
		name  string
		phone string
		valid bool
	}{
		{name: "international", phone: "+989123456789", valid: true},
		{name: "local", phone: "09123456789", valid: true},
		{name: "formatted", phone: "+49 151-23456789", valid: true},
		{name: "too short", phone: "12345", valid: false},
		{name: "letters", phone: "0912abc4567", valid: false},
		{name: "empty", phone: "", valid: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := validPhone(tt.phone); got != tt.valid {
				t.Fatalf("validPhone(%q) = %v, want %v", tt.phone, got, tt.valid)
			}
		})
	}
}

func TestValidObjectGUID(t *testing.T) {
	if !validObjectGUID("u0ExampleGUID") {
		t.Fatal("expected ordinary GUID to be accepted")
	}
	for _, value := range []string{"", "abc", "g0/../../etc", "g0bad\nheader"} {
		if validObjectGUID(value) {
			t.Fatalf("expected %q to be rejected", value)
		}
	}
}


func TestProtectedRoutesRequireBearerTokenAndKeepTenantRoutesDisabled(t *testing.T) {
	s := &service{
		apiToken: "test-secret-token",
		auth:     authSnapshot{Status: "signed_out"},
	}
	handler := s.routes()

	tests := []struct {
		name       string
		token      string
		wantStatus int
	}{
		{name: "missing token", wantStatus: http.StatusUnauthorized},
		{name: "wrong token", token: "wrong-token", wantStatus: http.StatusUnauthorized},
		{name: "valid bridge token still cannot access global account", token: "test-secret-token", wantStatus: http.StatusServiceUnavailable},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/v1/auth/status", nil)
			if tt.token != "" {
				req.Header.Set("Authorization", "Bearer "+tt.token)
			}
			recorder := httptest.NewRecorder()
			handler.ServeHTTP(recorder, req)
			if recorder.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", recorder.Code, tt.wantStatus)
			}
		})
	}
}

func TestHealthEndpointRemainsPublic(t *testing.T) {
	s := &service{apiToken: "test-secret-token"}
	recorder := httptest.NewRecorder()
	s.routes().ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/health", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("health status = %d, want %d", recorder.Code, http.StatusOK)
	}
}

func TestAllRubikaAccountRoutesAreDisabledUntilTenantIsolationExists(t *testing.T) {
	s := &service{apiToken: "bridge-secret"}
	tests := []struct{ method, path string }{
		{http.MethodPost, "/v1/auth/start"},
		{http.MethodGet, "/v1/auth/status"},
		{http.MethodPost, "/v1/auth/verify"},
		{http.MethodGet, "/v1/chats"},
		{http.MethodGet, "/v1/chats/chat-guid/messages"},
		{http.MethodPost, "/v1/messages"},
	}
	for _, tt := range tests {
		req := httptest.NewRequest(tt.method, tt.path, nil)
		req.Header.Set("Authorization", "Bearer bridge-secret")
		recorder := httptest.NewRecorder()
		s.routes().ServeHTTP(recorder, req)
		if recorder.Code != http.StatusServiceUnavailable {
			t.Errorf("%s %s returned %d, want 503", tt.method, tt.path, recorder.Code)
		}
		if !strings.Contains(recorder.Body.String(), "multi_user_isolation_not_ready") {
			t.Errorf("%s %s did not return the isolation safety code: %s", tt.method, tt.path, recorder.Body.String())
		}
	}
}
