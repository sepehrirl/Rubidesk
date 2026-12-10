package main

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestIdentityStoreAuthenticatesOnlyActiveSessions(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil { t.Fatalf("sqlmock.New: %v", err) }
	defer db.Close()

	store := newIdentityStore(db)
	token := "rdb_test_token_long"
	digest := digestAccessToken(token)
	mock.ExpectQuery("SELECT s.user_id").
		WithArgs(digest).
		WillReturnRows(sqlmock.NewRows([]string{"user_id"}).AddRow("usr_internal_1"))

	userID, err := store.authenticate(context.Background(), token)
	if err != nil { t.Fatalf("authenticate: %v", err) }
	if userID != "usr_internal_1" { t.Fatalf("unexpected identity: %q", userID) }
	if err := mock.ExpectationsWereMet(); err != nil { t.Fatal(err) }
}

func TestIdentityStoreRejectsMissingAndExpiredSessions(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil { t.Fatalf("sqlmock.New: %v", err) }
	defer db.Close()

	store := newIdentityStore(db)
	if _, err := store.authenticate(context.Background(), ""); !errors.Is(err, errInvalidAccessToken) {
		t.Fatalf("empty token should be rejected, got %v", err)
	}

	mock.ExpectQuery("SELECT s.user_id").
		WithArgs(digestAccessToken("expired_token_value")).
		WillReturnError(sql.ErrNoRows)
	if _, err := store.authenticate(context.Background(), "expired_token_value"); !errors.Is(err, errInvalidAccessToken) {
		t.Fatalf("expired or unknown token should be rejected, got %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil { t.Fatal(err) }
}

func TestIdentityStoreRevokesOnlyMatchingActiveSession(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil { t.Fatalf("sqlmock.New: %v", err) }
	defer db.Close()

	store := newIdentityStore(db)
	token := "rdb_test_token_long"
	mock.ExpectExec("UPDATE app_sessions").
		WithArgs(digestAccessToken(token), sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := store.revoke(context.Background(), token); err != nil {
		t.Fatalf("revoke: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil { t.Fatal(err) }
}

func TestSessionExpiryIsBounded(t *testing.T) {
	now := time.Now()
	expiry := accessTokenExpiry(now)
	if !expiry.After(now) || expiry.Sub(now) > 31*24*time.Hour {
		t.Fatalf("unexpected session expiry: %v", expiry)
	}
}

func TestNormalizeUsername(t *testing.T) {
	display, key, err := normalizeUsername("  Sepehr_10 ")
	if err != nil { t.Fatalf("normalizeUsername: %v", err) }
	if display != "Sepehr_10" || key != "sepehr_10" {
		t.Fatalf("unexpected normalized username: %q %q", display, key)
	}
	for _, invalid := range []string{"ab", "bad name", "name/segment", "نام"} {
		if _, _, err := normalizeUsername(invalid); err == nil {
			t.Fatalf("expected username %q to be rejected", invalid)
		}
	}
}

func TestOpenIdentityDBRejectsNonPostgresURLs(t *testing.T) {
	for _, value := range []string{"", "sqlite:///tmp/db", "https://example.com", "postgres://"} {
		if _, err := openIdentityDB(context.Background(), value); err == nil {
			t.Fatalf("expected invalid database URL %q to be rejected", value)
		}
	}
}
