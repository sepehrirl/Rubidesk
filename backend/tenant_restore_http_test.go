package main

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/AbolfazlZarei-dev/ParsRubika-bot-go/v4/storage"
)

func TestRestoreRouteUsesOnlyAuthenticatedUsersSavedSession(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	aliceToken := "rdb_restore_alice_token_123456"
	bobToken := "rdb_restore_bob_token_123456"
	mock.ExpectQuery("app_sessions").WithArgs(digestAccessToken(aliceToken)).
		WillReturnRows(sqlmock.NewRows([]string{"user_id"}).AddRow("usr-alice"))
	mock.ExpectQuery("app_sessions").WithArgs(digestAccessToken(bobToken)).
		WillReturnRows(sqlmock.NewRows([]string{"user_id"}).AddRow("usr-bob"))

	manager := newTenantAccountManager(t.TempDir(), "root-secret")
	aliceSession, err := manager.sessionFile("usr-alice")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(aliceSession), 0700); err != nil {
		t.Fatal(err)
	}
	store, err := storage.NewSQLiteStoreWithPassphrase(strings.TrimSuffix(aliceSession, storage.SQLiteSuffix), manager.sessionPassphrase("usr-alice"))
	if err != nil {
		t.Fatalf("create Alice session: %v", err)
	}
	if err := store.Save(storage.Record{
		Phone: "09120000000",
		Auth: strings.Repeat("a", 32),
		GUID: "alice-guid",
		UserAgent: "RubiDesk integration test",
		PrivateKey: "alice-private-key",
	}); err != nil {
		t.Fatalf("save Alice session: %v", err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}

	launched := make(chan string, 1)
	manager.launch = func(ctx context.Context, userID string, tenant *tenantAccount, attemptID, phone string) {
		launched <- userID
		<-ctx.Done()
	}
	s := &service{
		apiToken: "worker-secret",
		identity: newIdentityStore(db),
		limiter: newRateLimiter(5, time.Minute),
		tenantAccounts: manager,
	}

	aliceResponse := tenantRequest(s, http.MethodPost, "/v1/auth/restore", aliceToken, nil)
	if aliceResponse.Code != http.StatusAccepted || !strings.Contains(aliceResponse.Body.String(), "restoring") {
		t.Fatalf("Alice restore returned %d %s", aliceResponse.Code, aliceResponse.Body.String())
	}
	select {
	case userID := <-launched:
		if userID != "usr-alice" {
			t.Fatalf("restore launched for %q, want Alice", userID)
		}
	case <-time.After(time.Second):
		t.Fatal("Alice restore runner was not launched")
	}

	bobResponse := tenantRequest(s, http.MethodPost, "/v1/auth/restore", bobToken, nil)
	if bobResponse.Code != http.StatusAccepted || !strings.Contains(bobResponse.Body.String(), "signed_out") {
		t.Fatalf("Bob without a saved session got %d %s", bobResponse.Code, bobResponse.Body.String())
	}
	select {
	case userID := <-launched:
		t.Fatalf("Bob unexpectedly launched a restore runner for %q", userID)
	default:
	}

	manager.StopAll()
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
