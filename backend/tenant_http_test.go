package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

func tenantRequest(s *service, method, path, userToken string, body *strings.Reader) *httptest.ResponseRecorder {
	var requestBody *strings.Reader
	if body == nil { requestBody = strings.NewReader("") } else { requestBody = body }
	req := httptest.NewRequest(method, path, requestBody)
	req.Header.Set("X-RubiDesk-Worker-Token", "worker-secret")
	if userToken != "" { req.Header.Set("Authorization", "Bearer "+userToken) }
	recorder := httptest.NewRecorder()
	s.routes().ServeHTTP(recorder, req)
	return recorder
}

func TestTenantAPIRequiresBothWorkerAndUserIdentity(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil { t.Fatal(err) }
	defer db.Close()
	s := &service{apiToken:"worker-secret", identity:newIdentityStore(db), limiter:newRateLimiter(10, time.Minute), tenantAccounts:newTenantAccountManager(t.TempDir(), "root-secret")}
	handler := s.routes()

	req := httptest.NewRequest(http.MethodGet, "/v1/auth/status", nil)
	req.Header.Set("Authorization", "Bearer worker-secret")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, req)
	if recorder.Code != http.StatusUnauthorized { t.Fatalf("bridge bearer without Worker header got %d, want 401", recorder.Code) }

	req = httptest.NewRequest(http.MethodGet, "/v1/auth/status", nil)
	req.Header.Set("X-RubiDesk-Worker-Token", "worker-secret")
	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, req)
	if recorder.Code != http.StatusUnauthorized { t.Fatalf("Worker credential without app identity got %d, want 401", recorder.Code) }
	if err := mock.ExpectationsWereMet(); err != nil { t.Fatal(err) }
}

func TestTenantStatusAndVerificationCannotCrossUsers(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil { t.Fatal(err) }
	defer db.Close()

	aliceToken, bobToken := "rdb_alice_test_token_123456", "rdb_bob_test_token_123456"
	mock.ExpectQuery("app_sessions").WithArgs(digestAccessToken(bobToken)).WillReturnRows(sqlmock.NewRows([]string{"user_id"}).AddRow("usr-bob"))
	mock.ExpectQuery("app_sessions").WithArgs(digestAccessToken(bobToken)).WillReturnRows(sqlmock.NewRows([]string{"user_id"}).AddRow("usr-bob"))
	mock.ExpectQuery("app_sessions").WithArgs(digestAccessToken(aliceToken)).WillReturnRows(sqlmock.NewRows([]string{"user_id"}).AddRow("usr-alice"))

	manager := newTenantAccountManager(t.TempDir(), "root-secret")
	alice, err := manager.tenant("usr-alice")
	if err != nil { t.Fatal(err) }
	alice.mu.Lock()
	alice.auth = authSnapshot{Status:"awaiting_verification", AttemptID:"attempt-alice", ChallengeID:"challenge-alice"}
	alice.challenge = &pendingChallenge{id:"challenge-alice", answer:make(chan string, 1)}
	alice.mu.Unlock()

	s := &service{apiToken:"worker-secret", identity:newIdentityStore(db), limiter:newRateLimiter(10, time.Minute), tenantAccounts:manager}

	bobStatus := tenantRequest(s, http.MethodGet, "/v1/auth/status", bobToken, nil)
	if bobStatus.Code != http.StatusOK || !strings.Contains(bobStatus.Body.String(), "signed_out") {
		t.Fatalf("Bob must see only his own empty status; got %d %s; unmet SQL expectations: %v", bobStatus.Code, bobStatus.Body.String(), mock.ExpectationsWereMet())
	}

	bobVerify := tenantRequest(s, http.MethodPost, "/v1/auth/verify", bobToken, strings.NewReader(`{"attempt_id":"attempt-alice","challenge_id":"challenge-alice","code":"12345"}`))
	if bobVerify.Code != http.StatusConflict { t.Fatalf("Bob submitting Alice challenge got %d, want 409", bobVerify.Code) }
	select {
	case answer := <-alice.challenge.answer:
		t.Fatalf("Bob's request reached Alice's challenge with code %q", answer)
	default:
	}

	aliceVerify := tenantRequest(s, http.MethodPost, "/v1/auth/verify", aliceToken, strings.NewReader(`{"attempt_id":"attempt-alice","challenge_id":"challenge-alice","code":"12345"}`))
	if aliceVerify.Code != http.StatusAccepted { t.Fatalf("Alice submitting her challenge got %d: %s", aliceVerify.Code, aliceVerify.Body.String()) }
	if got := <-alice.challenge.answer; got != "12345" { t.Fatalf("Alice challenge received %q", got) }

	if err := mock.ExpectationsWereMet(); err != nil { t.Fatal(err) }
}


func TestTenantAPIIsRateLimitedPerAuthenticatedUser(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil { t.Fatal(err) }
	defer db.Close()
	token := "rdb_rate_limit_test_token_123456"
	for i := 0; i < 2; i++ {
		mock.ExpectQuery("app_sessions").WithArgs(digestAccessToken(token)).
			WillReturnRows(sqlmock.NewRows([]string{"user_id"}).AddRow("usr-limited"))
	}
	s := &service{
		apiToken: "worker-secret",
		identity: newIdentityStore(db),
		tenantLimiter: newRateLimiter(1, time.Minute),
		tenantAccounts: newTenantAccountManager(t.TempDir(), "root-secret"),
	}
	first := tenantRequest(s, http.MethodGet, "/v1/auth/status", token, nil)
	if first.Code != http.StatusOK { t.Fatalf("first request status = %d, want 200", first.Code) }
	second := tenantRequest(s, http.MethodGet, "/v1/auth/status", token, nil)
	if second.Code != http.StatusTooManyRequests { t.Fatalf("second request status = %d, want 429", second.Code) }
	if second.Header().Get("Retry-After") != "60" { t.Fatalf("Retry-After = %q, want 60", second.Header().Get("Retry-After")) }
	if err := mock.ExpectationsWereMet(); err != nil { t.Fatal(err) }
}
