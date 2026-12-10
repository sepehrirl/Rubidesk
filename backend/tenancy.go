package main

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"path/filepath"
	"os"
	"strings"
	"unicode"
	"unicode/utf8"
)

var errInvalidUserIdentity = errors.New("invalid user identity")

// userStorageDir derives an opaque, deterministic storage directory from an
// authenticated internal user ID. Callers must never pass a client-supplied
// header or request field as userID; it must come from verified authentication.
func userStorageDir(dataDir, userID string) (string, error) {
	if strings.TrimSpace(dataDir) == "" || strings.TrimSpace(userID) == "" ||
		len(userID) > 256 || !utf8.ValidString(userID) {
		return "", errInvalidUserIdentity
	}
	for _, r := range userID {
		if unicode.IsControl(r) {
			return "", errInvalidUserIdentity
		}
	}

	sum := sha256.Sum256([]byte(userID))
	opaqueID := hex.EncodeToString(sum[:])
	return filepath.Join(dataDir, "users", opaqueID), nil
}


// ensurePrivateTenantDir creates tenant storage beneath the trusted data root
// and enforces owner-only permissions on both the tenant namespace and leaf.
// Existing symlinks are rejected rather than followed.
func ensurePrivateTenantDir(dataDir, userID string) (string, error) {
	dir, err := userStorageDir(dataDir, userID)
	if err != nil {
		return "", err
	}
	usersDir := filepath.Dir(dir)
	for _, candidate := range []string{usersDir, dir} {
		if err := os.MkdirAll(candidate, 0700); err != nil {
			return "", err
		}
		info, err := os.Lstat(candidate)
		if err != nil {
			return "", err
		}
		if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
			return "", errors.New("tenant storage path is not a real directory")
		}
		if err := os.Chmod(candidate, 0700); err != nil {
			return "", err
		}
	}
	return dir, nil
}
