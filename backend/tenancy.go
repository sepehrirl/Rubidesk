package main

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"path/filepath"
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
