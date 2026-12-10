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
