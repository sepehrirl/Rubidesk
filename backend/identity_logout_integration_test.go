package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestLogoutRevokesIdentityAndStopsOnlyItsTenant(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	const token = "rdb_logout_integration_token"
	mock.ExpectQuery("SELECT s.user_id").
		WithArgs(digestAccessToken(token)).
		WillReturnRows(sqlmock.NewRows([]string{"user_id"}).AddRow("usr-alice"))
	mock.ExpectExec("UPDATE app_sessions").
		WithArgs(digestAccessToken(token), sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(0, 1))

	dataDir := t.TempDir()
	manager := newTenantAccountManager(dataDir, "root-secret")
	alice, err := manager.tenant("usr-alice")
	if err != nil {
		t.Fatal(err)
	}
	bob, err := manager.tenant("usr-bob")
	if err != nil {
		t.Fatal(err)
	}
	alice.mu.Lock()
	alice.auth = authSnapshot{Status: "authenticated", AttemptID: "alice-attempt"}
	alice.mu.Unlock()
	bob.mu.Lock()
	bob.auth = authSnapshot{Status: "authenticated", AttemptID: "bob-attempt"}
	bob.mu.Unlock()

	aliceSession, err := manager.sessionFile("usr-alice")
	if err != nil {
		t.Fatal(err)
	}
	bobSession, err := manager.sessionFile("usr-bob")
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{aliceSession, bobSession} {
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("encrypted-session-placeholder"), 0600); err != nil {
			t.Fatal(err)
		}
	}

	s := &service{
		apiToken: "worker-secret",
		identity: newIdentityStore(db),
		limiter: newRateLimiter(5, time.Minute),
		tenantAccounts: manager,
	}
	req := httptest.NewRequest(http.MethodPost, "/v1/app/logout", strings.NewReader(""))
	req.Header.Set("X-RubiDesk-Worker-Token", "worker-secret")
	req.Header.Set("Authorization", "Bearer "+token)
	recorder := httptest.NewRecorder()
	s.routes().ServeHTTP(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("logout returned %d: %s", recorder.Code, recorder.Body.String())
	}
	alice.mu.RLock()
	aliceStatus := alice.auth.Status
	alice.mu.RUnlock()
	bob.mu.RLock()
	bobStatus := bob.auth.Status
	bob.mu.RUnlock()
	if aliceStatus != "signed_out" {
		t.Fatalf("Alice status after logout = %q, want signed_out", aliceStatus)
	}
	if bobStatus != "authenticated" {
		t.Fatalf("Bob status after Alice logout = %q, want authenticated", bobStatus)
	}
	if _, err := os.Stat(aliceSession); !os.IsNotExist(err) {
		t.Fatalf("Alice session should be deleted, stat error = %v", err)
	}
	if info, err := os.Stat(bobSession); err != nil || !info.Mode().IsRegular() {
		t.Fatalf("Bob session should remain untouched, info=%v err=%v", info, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
