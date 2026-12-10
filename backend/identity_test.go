package main

import (
	"strings"
	"testing"
)

func TestPasswordHashRoundTrip(t *testing.T) {
	hash, err := hashPassword("correct horse battery staple")
	if err != nil {
		t.Fatalf("hashPassword: %v", err)
	}
	if hash == "" || strings.Contains(hash, "correct horse") {
		t.Fatal("password hash must be non-empty and must not contain the password")
	}
	if !verifyPassword(hash, "correct horse battery staple") {
		t.Fatal("expected correct password to verify")
	}
	if verifyPassword(hash, "incorrect password") {
		t.Fatal("incorrect password must not verify")
	}
}

func TestPasswordHashRejectsWeakOrOversizedInput(t *testing.T) {
	for _, password := range []string{"short", strings.Repeat("x", maxPasswordBytes+1)} {
		if _, err := hashPassword(password); err == nil {
			t.Fatalf("expected password of length %d to be rejected", len(password))
		}
	}
}

func TestOpaqueAccessTokenIsRandomAndOnlyDigestIsStored(t *testing.T) {
	first, firstDigest, err := newAccessToken()
	if err != nil {
		t.Fatalf("newAccessToken: %v", err)
	}
	second, secondDigest, err := newAccessToken()
	if err != nil {
		t.Fatalf("newAccessToken: %v", err)
	}
	if first == second || firstDigest == secondDigest {
		t.Fatal("independent access tokens must be unique")
	}
	if first == firstDigest || len(firstDigest) != 64 {
		t.Fatal("store a SHA-256 digest, not the bearer token")
	}
	if digestAccessToken(first) != firstDigest {
		t.Fatal("token digest is not deterministic")
	}
}
