package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestUserStorageDirIsStableAndIsolated(t *testing.T) {
	root := t.TempDir()

	alice, err := userStorageDir(root, "user-alice")
	if err != nil {
		t.Fatalf("userStorageDir(alice): %v", err)
	}
	aliceAgain, err := userStorageDir(root, "user-alice")
	if err != nil {
		t.Fatalf("userStorageDir(alice again): %v", err)
	}
	bob, err := userStorageDir(root, "user-bob")
	if err != nil {
		t.Fatalf("userStorageDir(bob): %v", err)
	}

	if alice != aliceAgain {
		t.Fatalf("same user must resolve to same storage directory: %q != %q", alice, aliceAgain)
	}
	if alice == bob {
		t.Fatal("different users must never share a storage directory")
	}
	if !strings.HasPrefix(alice, filepath.Join(root, "users")+string(filepath.Separator)) {
		t.Fatalf("user storage directory escaped tenant root: %q", alice)
	}
	if strings.Contains(alice, "user-alice") {
		t.Fatal("storage path must not expose the raw user identifier")
	}
}

func TestUserStorageDirRejectsInvalidIdentity(t *testing.T) {
	for _, userID := range []string{"", " ", "user\nname"} {
		if _, err := userStorageDir(t.TempDir(), userID); err == nil {
			t.Fatalf("expected invalid user ID %q to be rejected", userID)
		}
	}
}

func TestTenantAccountManagerKeepsUserStateSeparate(t *testing.T) {
	manager := newTenantAccountManager(t.TempDir(), "high-entropy-test-root-secret")
	alice, err := manager.tenant("usr-alice")
	if err != nil { t.Fatal(err) }
	bob, err := manager.tenant("usr-bob")
	if err != nil { t.Fatal(err) }
	if alice == bob { t.Fatal("different users must have distinct tenant state") }

	alice.mu.Lock()
	alice.auth = authSnapshot{Status:"awaiting_verification", AttemptID:"attempt-a", ChallengeID:"challenge-a"}
	alice.challenge = &pendingChallenge{id:"challenge-a", answer:make(chan string, 1)}
	alice.mu.Unlock()

	if _, err := manager.Status("usr-bob"); err != nil { t.Fatal(err) }
	bobStatus, _ := manager.Status("usr-bob")
	if bobStatus.Status != "signed_out" { t.Fatalf("bob status = %q, want signed_out", bobStatus.Status) }
	if err := manager.Verify("usr-bob", "attempt-a", "challenge-a", "12345"); err == nil {
		t.Fatal("bob must not submit verification for alice's challenge")
	}
	if err := manager.Verify("usr-alice", "attempt-a", "challenge-a", "12345"); err != nil {
		t.Fatalf("alice should be able to submit her challenge: %v", err)
	}
	if got := <-alice.challenge.answer; got != "12345" { t.Fatalf("alice challenge answer = %q", got) }
}

func TestTenantSessionPassphrasesAreUserSpecificAndStable(t *testing.T) {
	manager := newTenantAccountManager(t.TempDir(), "high-entropy-test-root-secret")
	aliceFirst := manager.sessionPassphrase("usr-alice")
	aliceAgain := manager.sessionPassphrase("usr-alice")
	bob := manager.sessionPassphrase("usr-bob")
	if aliceFirst == "" || aliceFirst != aliceAgain { t.Fatal("same user must receive stable non-empty session key") }
	if aliceFirst == bob { t.Fatal("different users must receive different session keys") }
}
