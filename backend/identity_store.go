package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

var (
	errInvalidCredentials = errors.New("invalid credentials")
	errInvalidAccessToken = errors.New("invalid or expired access token")
	errInvalidUsername    = errors.New("invalid username")
)

const accessSessionLifetime = 30 * 24 * time.Hour

type identityStore struct {
	db *sql.DB
}

func newIdentityStore(db *sql.DB) *identityStore {
	return &identityStore{db: db}
}

func accessTokenExpiry(now time.Time) time.Time {
	return now.UTC().Add(accessSessionLifetime)
}

// register creates the app identity and its first session atomically.
// The plaintext access token is returned once and must never be persisted.
func (s *identityStore) register(ctx context.Context, username, password string) (string, string, error) {
	username, usernameKey, err := normalizeUsername(username)
	if err != nil {
		return "", "", err
	}
	passwordHash, err := hashPassword(password)
	if err != nil {
		return "", "", err
	}
	userID, err := randomID()
	if err != nil {
		return "", "", err
	}
	token, digest, err := newAccessToken()
	if err != nil {
		return "", "", err
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return "", "", fmt.Errorf("begin registration: %w", err)
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx,
		"INSERT INTO app_users (id, username, username_key, password_hash) VALUES ($1, $2, $3, $4)",
		"usr_"+userID, username, usernameKey, passwordHash,
	); err != nil {
		return "", "", fmt.Errorf("create app user: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		"INSERT INTO app_sessions (token_digest, user_id, expires_at) VALUES ($1, $2, $3)",
		digest, "usr_"+userID, accessTokenExpiry(time.Now()),
	); err != nil {
		return "", "", fmt.Errorf("create initial session: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return "", "", fmt.Errorf("commit registration: %w", err)
	}
	return "usr_" + userID, token, nil
}

func (s *identityStore) login(ctx context.Context, username, password string) (string, string, error) {
	_, usernameKey, err := normalizeUsername(username)
	if err != nil || len(password) < minPasswordBytes || len(password) > maxPasswordBytes {
		return "", "", errInvalidCredentials
	}

	var userID, passwordHash string
	err = s.db.QueryRowContext(ctx,
		"SELECT id, password_hash FROM app_users WHERE username_key = $1 AND disabled_at IS NULL",
		usernameKey,
	).Scan(&userID, &passwordHash)
	if err != nil || !verifyPassword(passwordHash, password) {
		return "", "", errInvalidCredentials
	}

	token, digest, err := newAccessToken()
	if err != nil {
		return "", "", err
	}
	if _, err := s.db.ExecContext(ctx,
		"INSERT INTO app_sessions (token_digest, user_id, expires_at) VALUES ($1, $2, $3)",
		digest, userID, accessTokenExpiry(time.Now()),
	); err != nil {
		return "", "", fmt.Errorf("create login session: %w", err)
	}
	return userID, token, nil
}

func (s *identityStore) authenticate(ctx context.Context, token string) (string, error) {
	if len(token) < 16 || len(token) > 256 {
		return "", errInvalidAccessToken
	}
	var userID string
	err := s.db.QueryRowContext(ctx,
		"SELECT s.user_id FROM app_sessions s JOIN app_users u ON u.id = s.user_id WHERE s.token_digest = $1 AND s.revoked_at IS NULL AND s.expires_at > NOW() AND u.disabled_at IS NULL",
		digestAccessToken(token),
	).Scan(&userID)
	if err != nil {
		return "", errInvalidAccessToken
	}
	return userID, nil
}

func (s *identityStore) revoke(ctx context.Context, token string) error {
	if len(token) < 16 || len(token) > 256 {
		return errInvalidAccessToken
	}
	result, err := s.db.ExecContext(ctx,
		"UPDATE app_sessions SET revoked_at = $2 WHERE token_digest = $1 AND revoked_at IS NULL",
		digestAccessToken(token), time.Now().UTC(),
	)
	if err != nil {
		return fmt.Errorf("revoke session: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("read revoked session result: %w", err)
	}
	if affected != 1 {
		return errInvalidAccessToken
	}
	return nil
}

func normalizeUsername(username string) (string, string, error) {
	username = strings.TrimSpace(username)
	if len(username) < 3 || len(username) > 32 {
		return "", "", errInvalidUsername
	}
	for _, r := range username {
		if !((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') ||
			(r >= '0' && r <= '9') || r == '_' || r == '-' || r == '.') {
			return "", "", errInvalidUsername
		}
	}
	return username, strings.ToLower(username), nil
}
