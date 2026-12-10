package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/AbolfazlZarei-dev/ParsRubika-bot-go/v4/storage"
	parsrubikaerrors "github.com/AbolfazlZarei-dev/ParsRubika-bot-go/v4/core/errors"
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


func TestTenantStopDoesNotAffectOtherUsers(t *testing.T) {
	manager := newTenantAccountManager(t.TempDir(), "high-entropy-test-root-secret")
	alice, err := manager.tenant("usr-alice")
	if err != nil { t.Fatal(err) }
	bob, err := manager.tenant("usr-bob")
	if err != nil { t.Fatal(err) }

	alice.mu.Lock()
	alice.auth = authSnapshot{Status:"awaiting_verification", AttemptID:"alice-attempt", ChallengeID:"alice-challenge"}
	alice.challenge = &pendingChallenge{id:"alice-challenge", answer:make(chan string, 1)}
	alice.mu.Unlock()
	bob.mu.Lock()
	bob.auth = authSnapshot{Status:"awaiting_verification", AttemptID:"bob-attempt", ChallengeID:"bob-challenge"}
	bob.challenge = &pendingChallenge{id:"bob-challenge", answer:make(chan string, 1)}
	bob.mu.Unlock()

	manager.Stop("usr-alice")
	aliceStatus, _ := manager.Status("usr-alice")
	bobStatus, _ := manager.Status("usr-bob")
	if aliceStatus.Status != "signed_out" { t.Fatalf("Alice status = %q, want signed_out", aliceStatus.Status) }
	if bobStatus.Status != "awaiting_verification" || bobStatus.ChallengeID != "bob-challenge" {
		t.Fatalf("stopping Alice changed Bob's state: %+v", bobStatus)
	}
}


func TestTenantRegistryHasHardCapacity(t *testing.T) {
	manager := newTenantAccountManager(t.TempDir(), "root-secret")
	manager.maxUsers = 2
	if _, err := manager.tenant("user-a"); err != nil { t.Fatal(err) }
	if _, err := manager.tenant("user-b"); err != nil { t.Fatal(err) }
	if _, err := manager.tenant("user-c"); err != errTenantCapacityReached {
		t.Fatalf("third tenant error = %v, want capacity error", err)
	}
	// Existing users remain available even after the registry reaches capacity.
	if _, err := manager.tenant("user-a"); err != nil {
		t.Fatalf("existing tenant rejected at capacity: %v", err)
	}
}


func TestTenantSessionFileDetectionIsPerUser(t *testing.T) {
	manager := newTenantAccountManager(t.TempDir(), "root-secret")
	alicePath, err := manager.sessionFile("usr-alice")
	if err != nil { t.Fatal(err) }
	bobPath, err := manager.sessionFile("usr-bob")
	if err != nil { t.Fatal(err) }
	if filepath.Ext(alicePath) != ".session" { t.Fatalf("extension = %q", filepath.Ext(alicePath)) }
	if alicePath == bobPath { t.Fatal("users share a session path") }
	if manager.hasSavedSession("usr-alice") { t.Fatal("missing session reported as present") }
	if err := os.MkdirAll(filepath.Dir(alicePath), 0700); err != nil { t.Fatal(err) }
	if err := os.WriteFile(alicePath, []byte("encrypted-placeholder"), 0600); err != nil { t.Fatal(err) }
	if !manager.hasSavedSession("usr-alice") { t.Fatal("Alice's session was not detected") }
	if manager.hasSavedSession("usr-bob") { t.Fatal("Alice's session leaked into Bob's namespace") }
}

func TestTenantLogoutRemovesOnlyOwnSessionFile(t *testing.T) {
	manager := newTenantAccountManager(t.TempDir(), "root-secret")
	for _, userID := range []string{"usr-alice", "usr-bob"} {
		path, err := manager.sessionFile(userID)
		if err != nil { t.Fatal(err) }
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil { t.Fatal(err) }
		if err := os.WriteFile(path, []byte("encrypted-placeholder"), 0600); err != nil { t.Fatal(err) }
	}
	manager.Stop("usr-alice")
	if manager.hasSavedSession("usr-alice") { t.Fatal("Alice's session survived logout") }
	if !manager.hasSavedSession("usr-bob") { t.Fatal("Alice's logout removed Bob's session") }
}


// TestTenantSQLiteSessionSurvivesManagerRestart verifies the actual encrypted
// SQLite store, not just the existence of a placeholder file. A fresh manager
// derives the same per-user key and can reopen the same persisted session.
func TestTenantSQLiteSessionSurvivesManagerRestart(t *testing.T) {
	root := t.TempDir()
	const rootSecret = "high-entropy-test-root-secret"
	const userID = "usr-alice"
	managerBeforeRestart := newTenantAccountManager(root, rootSecret)

	sessionPath, err := managerBeforeRestart.sessionFile(userID)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(sessionPath), 0700); err != nil {
		t.Fatal(err)
	}

	store, err := storage.NewSQLiteStoreWithPassphrase(
		strings.TrimSuffix(sessionPath, storage.SQLiteSuffix),
		managerBeforeRestart.sessionPassphrase(userID),
	)
	if err != nil {
		t.Fatalf("open encrypted SQLite session: %v", err)
	}
	want := storage.Record{
		Phone: "09120000000",
		Auth: "test-auth-secret-that-must-not-be-plaintext",
		GUID: "test-user-guid",
		UserAgent: "RubiDesk test",
		PrivateKey: "test-private-key-material",
	}
	if err := store.Save(want); err != nil {
		t.Fatalf("save encrypted session: %v", err)
	}
	if err := store.Close(); err != nil {
		t.Fatalf("close session store: %v", err)
	}

	onDisk, err := os.ReadFile(sessionPath)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(onDisk), want.Auth) || strings.Contains(string(onDisk), want.PrivateKey) {
		t.Fatal("SQLite file contains session secrets in plaintext")
	}

	// Simulate a process restart: the new manager has no in-memory tenant state.
	managerAfterRestart := newTenantAccountManager(root, rootSecret)
	if !managerAfterRestart.hasSavedSession(userID) {
		t.Fatal("new manager did not detect persisted session")
	}
	reopened, err := storage.NewSQLiteStoreWithPassphrase(
		strings.TrimSuffix(sessionPath, storage.SQLiteSuffix),
		managerAfterRestart.sessionPassphrase(userID),
	)
	if err != nil {
		t.Fatalf("reopen encrypted SQLite session after restart: %v", err)
	}
	defer reopened.Close()

	got, err := reopened.Load()
	if err != nil {
		t.Fatalf("load session after restart: %v", err)
	}
	if got == nil {
		t.Fatal("expected persisted session record after restart")
	}
	if *got != want {
		t.Fatalf("restored session record mismatch: got %+v, want %+v", *got, want)
	}

	// A different tenant key must not decrypt Alice's persisted session.
	wrongKeyStore, err := storage.NewSQLiteStoreWithPassphrase(
		strings.TrimSuffix(sessionPath, storage.SQLiteSuffix),
		managerAfterRestart.sessionPassphrase("usr-bob"),
	)
	if err != nil {
		t.Fatalf("open session with other tenant key: %v", err)
	}
	defer wrongKeyStore.Close()
	if _, err := wrongKeyStore.Load(); err == nil {
		t.Fatal("different tenant's derived key unexpectedly decrypted Alice's session")
	}
}


// TestTenantRestoreStartsExactlyOnceWithoutPhone verifies the lifecycle
// coordinator after a process restart without invoking the live Rubika network.
func TestTenantRestoreStartsExactlyOnceWithoutPhone(t *testing.T) {
	manager := newTenantAccountManager(t.TempDir(), "root-secret")
	type launchCall struct {
		ctx context.Context
		userID string
		attemptID string
		phone string
	}
	launched := make(chan launchCall, 2)
	var restoreCtx context.Context
	manager.launch = func(ctx context.Context, userID string, tenant *tenantAccount, attemptID, phone string) {
		restoreCtx = ctx
		launched <- launchCall{ctx: ctx, userID: userID, attemptID: attemptID, phone: phone}
	}

	const userID = "usr-alice"
	sessionPath, err := manager.sessionFile(userID)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(sessionPath), 0700); err != nil {
		t.Fatal(err)
	}
	store, err := storage.NewSQLiteStoreWithPassphrase(strings.TrimSuffix(sessionPath, storage.SQLiteSuffix), manager.sessionPassphrase(userID))
	if err != nil { t.Fatal(err) }
	if err := store.Save(storage.Record{Phone:"09120000000", Auth:"persisted-auth", GUID:"persisted-guid", UserAgent:"RubiDesk test", PrivateKey:"persisted-private-key"}); err != nil { t.Fatal(err) }
	if err := store.Close(); err != nil { t.Fatal(err) }

	first, err := manager.Restore(userID)
	if err != nil {
		t.Fatalf("first restore: %v", err)
	}
	if first.Status != "restoring" || first.AttemptID == "" {
		t.Fatalf("first restore snapshot = %+v, want restoring with attempt ID", first)
	}

	select {
	case call := <-launched:
		if call.ctx == nil || call.userID != userID || call.attemptID != first.AttemptID {
			t.Fatalf("restore launch had wrong identity/context: %+v", call)
		}
		if call.phone != "" {
			t.Fatalf("restore passed phone %q; it must not initiate fresh phone login", call.phone)
		}
	case <-time.After(time.Second):
		t.Fatal("restore did not launch account recovery")
	}

	// Concurrent status polling and explicit Restore calls must reuse the
	// in-flight attempt rather than start another account runner.
	second, err := manager.Restore(userID)
	if err != nil {
		t.Fatalf("second restore while in progress: %v", err)
	}
	if second.Status != "restoring" || second.AttemptID != first.AttemptID {
		t.Fatalf("second restore = %+v, want same in-flight attempt %+v", second, first)
	}
	status, err := manager.Status(userID)
	if err != nil {
		t.Fatalf("status during restore: %v", err)
	}
	if status.Status != "restoring" || status.AttemptID != first.AttemptID {
		t.Fatalf("status = %+v, want same restoring attempt %+v", status, first)
	}

	select {
	case duplicate := <-launched:
		t.Fatalf("restore launched a duplicate runner: %+v", duplicate)
	case <-time.After(30 * time.Millisecond):
	}

	manager.Stop(userID)
	select {
	case <-restoreCtx.Done():
	case <-time.After(time.Second):
		t.Fatal("restore context was not cancelled by logout")
	}
}

func TestTenantRestoreWithoutSavedSessionDoesNotLaunch(t *testing.T) {
	manager := newTenantAccountManager(t.TempDir(), "root-secret")
	launched := make(chan struct{}, 1)
	manager.launch = func(context.Context, string, *tenantAccount, string, string) {
		launched <- struct{}{}
	}

	snapshot, err := manager.Restore("usr-no-session")
	if err != nil {
		t.Fatalf("restore without saved session: %v", err)
	}
	if snapshot.Status != "signed_out" {
		t.Fatalf("status = %q, want signed_out", snapshot.Status)
	}
	select {
	case <-launched:
		t.Fatal("restore without a saved session launched account recovery")
	default:
	}
}


// TestTenantSavedSessionValidationRejectsCorruptDatabase ensures a file that
// merely exists is not treated as a recoverable session when SQLite cannot
// read it.
func TestTenantSavedSessionValidationRejectsCorruptDatabase(t *testing.T) {
	manager := newTenantAccountManager(t.TempDir(), "root-secret")
	path, err := manager.sessionFile("usr-corrupt")
	if err != nil { t.Fatal(err) }
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil { t.Fatal(err) }
	if err := os.WriteFile(path, []byte("this is not a SQLite database"), 0600); err != nil { t.Fatal(err) }
	if err := manager.validateSavedSession("usr-corrupt"); err == nil {
		t.Fatal("corrupt session database was accepted")
	}
}

// TestTenantSavedSessionValidationRejectsWrongPassphrase ensures an encrypted
// session cannot be mistaken for an empty or fresh account when its key differs.
func TestTenantSavedSessionValidationRejectsWrongPassphrase(t *testing.T) {
	root := t.TempDir()
	manager := newTenantAccountManager(root, "expected-root-secret")
	path, err := manager.sessionFile("usr-wrong-key")
	if err != nil { t.Fatal(err) }
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil { t.Fatal(err) }
	store, err := storage.NewSQLiteStoreWithPassphrase(strings.TrimSuffix(path, storage.SQLiteSuffix), "different-root-secret")
	if err != nil { t.Fatal(err) }
	if err := store.Save(storage.Record{Phone:"09120000000", Auth:"auth-secret", GUID:"guid", UserAgent:"test", PrivateKey:"private-key"}); err != nil { t.Fatal(err) }
	if err := store.Close(); err != nil { t.Fatal(err) }
	if err := manager.validateSavedSession("usr-wrong-key"); err == nil {
		t.Fatal("session encrypted with another key was accepted")
	}
}

// TestTenantSavedSessionValidationRejectsEmptyDatabase ensures an empty
// SQLite database is not treated as a successful saved login.
func TestTenantSavedSessionValidationRejectsEmptyDatabase(t *testing.T) {
	manager := newTenantAccountManager(t.TempDir(), "root-secret")
	path, err := manager.sessionFile("usr-empty")
	if err != nil { t.Fatal(err) }
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil { t.Fatal(err) }
	store, err := storage.NewSQLiteStoreWithPassphrase(strings.TrimSuffix(path, storage.SQLiteSuffix), manager.sessionPassphrase("usr-empty"))
	if err != nil { t.Fatal(err) }
	if err := store.Close(); err != nil { t.Fatal(err) }
	if err := manager.validateSavedSession("usr-empty"); err == nil {
		t.Fatal("empty session database was accepted")
	}
}


func TestTenantRestoreMarksCorruptSessionFailedWithoutLaunching(t *testing.T) {
	manager := newTenantAccountManager(t.TempDir(), "root-secret")
	launched := make(chan struct{}, 1)
	manager.launch = func(context.Context, string, *tenantAccount, string, string) { launched <- struct{}{} }
	path, err := manager.sessionFile("usr-corrupt-restore")
	if err != nil { t.Fatal(err) }
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil { t.Fatal(err) }
	if err := os.WriteFile(path, []byte("not a database"), 0600); err != nil { t.Fatal(err) }

	snapshot, err := manager.Restore("usr-corrupt-restore")
	if err != nil { t.Fatal(err) }
	if snapshot.Status != "failed" || snapshot.Error != "saved_session_invalid" {
		t.Fatalf("restore snapshot = %+v, want failed/saved_session_invalid", snapshot)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("invalid session should be preserved for diagnosis or explicit logout: %v", err)
	}
	select {
	case <-launched:
		t.Fatal("invalid saved session launched ParsRubika")
	default:
	}
}


func TestRetryableRestoreErrorClassification(t *testing.T) {
	tests := []struct {
		name string
		err error
		want bool
	}{
		{name:"network", err:parsrubikaerrors.ErrNetwork, want:true},
		{name:"timeout", err:parsrubikaerrors.ErrTimeout, want:true},
		{name:"temporary API error", err:parsrubikaerrors.ErrServerError, want:true},
		{name:"rate limited API", err:parsrubikaerrors.ErrTooManyRequests, want:true},
		{name:"invalid auth", err:parsrubikaerrors.ErrInvalidAuth, want:false},
		{name:"not registered", err:parsrubikaerrors.ErrNotRegistered, want:false},
		{name:"corrupt session", err:parsrubikaerrors.ErrSessionCorrupt, want:false},
		{name:"unknown", err:errors.New("unknown failure"), want:false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isRetryableRestoreError(tt.err); got != tt.want {
				t.Fatalf("isRetryableRestoreError(%v) = %v, want %v", tt.err, got, tt.want)
			}
		})
	}
}


func TestTenantStopAllPreservesEncryptedSessionForFreshManager(t *testing.T) {
	root := t.TempDir()
	const rootSecret = "stable-test-root-secret"
	const userID = "usr-restart"
	first := newTenantAccountManager(root, rootSecret)

	path, err := first.sessionFile(userID)
	if err != nil { t.Fatal(err) }
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil { t.Fatal(err) }
	store, err := storage.NewSQLiteStoreWithPassphrase(strings.TrimSuffix(path, storage.SQLiteSuffix), first.sessionPassphrase(userID))
	if err != nil { t.Fatal(err) }
	want := storage.Record{Phone:"09120000000", Auth:"saved-auth", GUID:"saved-guid", UserAgent:"RubiDesk restart test", PrivateKey:"saved-key"}
	if err := store.Save(want); err != nil { t.Fatal(err) }
	if err := store.Close(); err != nil { t.Fatal(err) }

	tenant, err := first.tenant(userID)
	if err != nil { t.Fatal(err) }
	tenant.mu.Lock()
	tenant.auth = authSnapshot{Status:"authenticated", AttemptID:"before-shutdown"}
	tenant.mu.Unlock()

	first.StopAll()
	if !first.hasSavedSession(userID) { t.Fatal("StopAll deleted the encrypted session") }

	second := newTenantAccountManager(root, rootSecret)
	if err := second.validateSavedSession(userID); err != nil {
		t.Fatalf("fresh manager could not validate the persisted session: %v", err)
	}
	reopened, err := storage.NewSQLiteStoreWithPassphrase(strings.TrimSuffix(path, storage.SQLiteSuffix), second.sessionPassphrase(userID))
	if err != nil { t.Fatal(err) }
	defer reopened.Close()
	got, err := reopened.Load()
	if err != nil { t.Fatal(err) }
	if got == nil || *got != want { t.Fatalf("reopened session = %+v, want %+v", got, want) }
}


func TestTenantSessionBackupRecoversMissingPrimary(t *testing.T) {
	root := t.TempDir()
	manager := newTenantAccountManager(root, "backup-root-secret")
	const userID = "usr-backup"
	path, err := manager.sessionFile(userID)
	if err != nil { t.Fatal(err) }
	dir, err := ensurePrivateTenantDir(root, userID)
	if err != nil { t.Fatal(err) }
	store, err := storage.NewSQLiteStoreWithPassphrase(strings.TrimSuffix(path, storage.SQLiteSuffix), manager.sessionPassphrase(userID))
	if err != nil { t.Fatal(err) }
	want := storage.Record{Phone:"09120000000", Auth:"backup-auth", GUID:"backup-guid", UserAgent:"backup test", PrivateKey:"backup-key"}
	if err := store.Save(want); err != nil { t.Fatal(err) }
	if err := store.Close(); err != nil { t.Fatal(err) }
	if err := manager.backupSession(userID); err != nil { t.Fatalf("backup: %v", err) }
	backupInfo, err := os.Stat(filepath.Join(dir, "rubidesk-session.session.backup"))
	if err != nil { t.Fatal(err) }
	if backupInfo.Mode().Perm() != 0600 { t.Fatalf("backup permissions = %04o, want 0600", backupInfo.Mode().Perm()) }
	if err := os.Remove(path); err != nil { t.Fatal(err) }
	if err := manager.recoverSessionBackup(userID); err != nil { t.Fatalf("recover: %v", err) }
	if err := manager.validateSavedSession(userID); err != nil { t.Fatalf("recovered session invalid: %v", err) }
}

func TestTenantRestoreFallsBackToValidBackupWhenPrimaryIsCorrupt(t *testing.T) {
	root := t.TempDir()
	manager := newTenantAccountManager(root, "backup-root-secret")
	const userID = "usr-corrupt-primary"
	path, err := manager.sessionFile(userID)
	if err != nil { t.Fatal(err) }
	if _, err := ensurePrivateTenantDir(root, userID); err != nil { t.Fatal(err) }
	store, err := storage.NewSQLiteStoreWithPassphrase(strings.TrimSuffix(path, storage.SQLiteSuffix), manager.sessionPassphrase(userID))
	if err != nil { t.Fatal(err) }
	if err := store.Save(storage.Record{Phone:"09120000000", Auth:"good-auth", GUID:"good-guid", UserAgent:"backup test", PrivateKey:"good-key"}); err != nil { t.Fatal(err) }
	if err := store.Close(); err != nil { t.Fatal(err) }
	if err := manager.backupSession(userID); err != nil { t.Fatal(err) }
	if err := os.WriteFile(path, []byte("corrupt database"), 0600); err != nil { t.Fatal(err) }
	manager.launch = func(context.Context, string, *tenantAccount, string, string) {}
	snapshot, err := manager.Restore(userID)
	if err != nil { t.Fatalf("restore: %v", err) }
	if snapshot.Status != "restoring" { t.Fatalf("status = %q, want restoring", snapshot.Status) }
	if err := manager.validateSavedSession(userID); err != nil { t.Fatalf("backup was not restored: %v", err) }
	manager.StopAll()
}

func TestEnsurePrivateTenantDirRestrictsExistingPermissions(t *testing.T) {
	root := t.TempDir()
	dir, err := userStorageDir(root, "usr-private-mode")
	if err != nil { t.Fatal(err) }
	if err := os.MkdirAll(dir, 0755); err != nil { t.Fatal(err) }
	if err := os.Chmod(filepath.Dir(dir), 0755); err != nil { t.Fatal(err) }
	if err := os.Chmod(dir, 0755); err != nil { t.Fatal(err) }

	got, err := ensurePrivateTenantDir(root, "usr-private-mode")
	if err != nil { t.Fatalf("ensure private tenant dir: %v", err) }
	if got != dir { t.Fatalf("directory = %q, want %q", got, dir) }
	for _, candidate := range []string{filepath.Dir(dir), dir} {
		info, err := os.Stat(candidate)
		if err != nil { t.Fatal(err) }
		if info.Mode().Perm() != 0700 {
			t.Fatalf("permissions for %q = %04o, want 0700", candidate, info.Mode().Perm())
		}
	}
}

func TestEnsurePrivateTenantDirRejectsSymlinkedUsersDirectory(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(root, "users")); err != nil {
		t.Skipf("symlink unavailable on this platform: %v", err)
	}
	if _, err := ensurePrivateTenantDir(root, "usr-symlink"); err == nil {
		t.Fatal("symlinked users directory was accepted")
	}
	outsideLeaf, err := userStorageDir(outside, "usr-symlink")
	if err != nil { t.Fatal(err) }
	if _, err := os.Lstat(outsideLeaf); !os.IsNotExist(err) {
		t.Fatalf("refusing symlink must happen before creating an external tenant directory; lstat err=%v", err)
	}
}
