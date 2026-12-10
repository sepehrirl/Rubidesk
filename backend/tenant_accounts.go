package main

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/AbolfazlZarei-dev/ParsRubika-bot-go/v4/account"
	parsrubikaerrors "github.com/AbolfazlZarei-dev/ParsRubika-bot-go/v4/core/errors"
	"github.com/AbolfazlZarei-dev/ParsRubika-bot-go/v4/storage"
)

var (
	errTenantAuthInProgress = errors.New("tenant authentication already in progress")
	errTenantAlreadyConnected = errors.New("tenant already connected")
	errTenantAttemptMismatch = errors.New("tenant authentication attempt mismatch")
	errTenantChallengeMismatch = errors.New("tenant verification challenge mismatch")
	errTenantCapacityReached = errors.New("tenant account capacity reached")
)

// tenantAccount owns every mutable Rubika state item for exactly one verified
// RubiDesk user. It is never keyed by phone number or by client-supplied IDs.
type tenantAccount struct {
	mu sync.RWMutex
	auth authSnapshot
	challenge *pendingChallenge
	account *account.Account
	cancel context.CancelFunc
}

type tenantAccountManager struct {
	mu sync.Mutex
	users map[string]*tenantAccount
	dataDir string
	rootPassphrase string
	maxUsers int
	// launch is an internal seam for deterministic lifecycle tests. Production
	// managers leave it nil and execute the real ParsRubika account runner.
	launch func(context.Context, string, *tenantAccount, string, string)
	listenRunner func(context.Context, *account.Account) error
}

func newTenantAccountManager(dataDir, rootPassphrase string) *tenantAccountManager {
	return &tenantAccountManager{
		users: make(map[string]*tenantAccount),
		dataDir: dataDir,
		rootPassphrase: rootPassphrase,
		maxUsers: 10000,
	}
}

func (m *tenantAccountManager) tenant(userID string) (*tenantAccount, error) {
	if userID == "" {
		return nil, errInvalidUserIdentity
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if tenant := m.users[userID]; tenant != nil {
		return tenant, nil
	}
	if len(m.users) >= m.maxUsers {
		return nil, errTenantCapacityReached
	}
	tenant := &tenantAccount{auth: authSnapshot{Status:"signed_out"}}
	m.users[userID] = tenant
	return tenant, nil
}

// sessionPassphrase derives a domain-separated key for one internal user.
// The root secret must be high entropy and supplied only by the bridge host.
func (m *tenantAccountManager) sessionPassphrase(userID string) string {
	mac := hmac.New(sha256.New, []byte(m.rootPassphrase))
	_, _ = mac.Write([]byte("rubidesk/parsrubika-session/v1\x00"))
	_, _ = mac.Write([]byte(userID))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

func (m *tenantAccountManager) Start(userID, phone string) (authSnapshot, error) {
	if !validPhone(phone) {
		return authSnapshot{}, errors.New("invalid phone")
	}
	return m.start(userID, phone, false)
}

// start restores from an existing encrypted session when restoring is true.
// An empty phone is intentional: ParsRubika loads the saved auth record from
// SQLite and only needs a phone if it must perform a fresh sign-in.
func (m *tenantAccountManager) start(userID, phone string, restoring bool) (authSnapshot, error) {
	tenant, err := m.tenant(userID)
	if err != nil {
		return authSnapshot{}, err
	}
	tenant.mu.Lock()
	switch tenant.auth.Status {
	case "starting", "restoring", "awaiting_verification", "authenticating":
		tenant.mu.Unlock()
		return authSnapshot{}, errTenantAuthInProgress
	case "authenticated":
		tenant.mu.Unlock()
		return authSnapshot{}, errTenantAlreadyConnected
	}
	attemptID, err := randomID()
	if err != nil {
		tenant.mu.Unlock()
		return authSnapshot{}, err
	}
	ctx, cancel := context.WithCancel(context.Background())
	if tenant.cancel != nil {
		tenant.cancel()
	}
	tenant.cancel = cancel
	tenant.challenge = nil
	status := "starting"
	if restoring {
		status = "restoring"
	}
	tenant.auth = authSnapshot{Status: status, AttemptID: attemptID}
	snapshot := tenant.auth
	tenant.mu.Unlock()

	launch := m.launch
	if launch == nil {
		launch = m.run
	}
	go launch(ctx, userID, tenant, attemptID, phone)
	return snapshot, nil
}

// sessionFile returns the SQLite filename used by WithSQLiteSessionPassphrase,
// which appends the .session suffix to the supplied base path.
func (m *tenantAccountManager) sessionFile(userID string) (string, error) {
	dir, err := userStorageDir(m.dataDir, userID)
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "rubidesk-session.session"), nil
}

func (m *tenantAccountManager) hasSavedSession(userID string) bool {
	path, err := m.sessionFile(userID)
	if err != nil { return false }
	for _, candidate := range []string{path, path + ".backup"} {
		info, err := os.Lstat(candidate)
		if err == nil && info.Mode().IsRegular() && info.Size() > 0 { return true }
	}
	return false
}

// copySessionFile atomically installs a private copy without exposing a
// partially written backup or following a symlink at the source.
func copySessionFile(source, destination string) error {
	info, err := os.Lstat(source)
	if err != nil { return err }
	if !info.Mode().IsRegular() || info.Size() == 0 {
		return errors.New("session source is not a regular non-empty file")
	}
	in, err := os.Open(source)
	if err != nil { return err }
	defer in.Close()
	tmp := destination + ".tmp"
	out, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
	if err != nil { return err }
	_, copyErr := io.Copy(out, in)
	if copyErr == nil { copyErr = out.Sync() }
	closeErr := out.Close()
	if copyErr != nil { _ = os.Remove(tmp); return copyErr }
	if closeErr != nil { _ = os.Remove(tmp); return closeErr }
	if err := os.Chmod(tmp, 0600); err != nil { _ = os.Remove(tmp); return err }
	if err := os.Rename(tmp, destination); err != nil { _ = os.Remove(tmp); return err }
	return nil
}

func (m *tenantAccountManager) backupSession(userID string) error {
	path, err := m.sessionFile(userID)
	if err != nil { return err }
	dir, err := ensurePrivateTenantDir(m.dataDir, userID)
	if err != nil { return err }
	return copySessionFile(path, filepath.Join(dir, "rubidesk-session.session.backup"))
}

func (m *tenantAccountManager) recoverSessionBackup(userID string) error {
	path, err := m.sessionFile(userID)
	if err != nil { return err }
	if info, err := os.Lstat(path); err == nil && info.Mode().IsRegular() && info.Size() > 0 {
		return nil
	} else if err != nil && !os.IsNotExist(err) {
		return err
	}
	dir, err := ensurePrivateTenantDir(m.dataDir, userID)
	if err != nil { return err }
	backup := filepath.Join(dir, "rubidesk-session.session.backup")
	return copySessionFile(backup, path)
}

// validateSavedSession checks the encrypted SQLite database before the
// network-dependent ParsRubika Start flow. A corrupt file, wrong derived key,
// or incomplete record must never fall through into a fresh sign-in attempt.
func (m *tenantAccountManager) validateSavedSession(userID string) error {
	dir, err := ensurePrivateTenantDir(m.dataDir, userID)
	if err != nil {
		return err
	}
	path := filepath.Join(dir, "rubidesk-session.session")
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || info.Size() == 0 {
		return errors.New("saved session is not a regular non-empty file")
	}
	basePath := strings.TrimSuffix(path, storage.SQLiteSuffix)
	store, err := storage.NewSQLiteStoreWithPassphrase(basePath, m.sessionPassphrase(userID))
	if err != nil {
		return err
	}
	defer store.Close()
	record, err := store.Load()
	if err != nil {
		return err
	}
	if record == nil || record.Auth == "" || record.PrivateKey == "" || record.GUID == "" {
		return errors.New("saved session record is incomplete")
	}
	return nil
}

// Restore never starts a fresh phone sign-in: only an existing session
// database can trigger this path.
func (m *tenantAccountManager) Restore(userID string) (authSnapshot, error) {
	if !m.hasSavedSession(userID) {
		return authSnapshot{Status: "signed_out"}, nil
	}
	// If the primary is absent, recover an atomic encrypted backup first.
	if err := m.recoverSessionBackup(userID); err != nil && !os.IsNotExist(err) {
		return authSnapshot{Status:"failed", Error:"saved_session_recovery_failed"}, nil
	}
	if err := m.validateSavedSession(userID); err != nil {
		// A present but invalid primary may be replaced only by a separately
		// validated backup; never fall through to a fresh phone sign-in.
		path, pathErr := m.sessionFile(userID)
		if pathErr == nil {
			dir, dirErr := ensurePrivateTenantDir(m.dataDir, userID)
			if dirErr == nil {
				backup := filepath.Join(dir, "rubidesk-session.session.backup")
				if backupErr := copySessionFile(backup, path); backupErr == nil {
					if retryErr := m.validateSavedSession(userID); retryErr == nil {
						goto sessionValidated
					}
				}
			}
		}
		tenant, tenantErr := m.tenant(userID)
		if tenantErr != nil {
			return authSnapshot{}, tenantErr
		}
		tenant.mu.Lock()
		tenant.challenge = nil
		tenant.auth = authSnapshot{Status: "failed", Error: "saved_session_invalid"}
		snapshot := tenant.auth
		tenant.mu.Unlock()
		return snapshot, nil
	}
sessionValidated:
	snapshot, err := m.start(userID, "", true)
	if errors.Is(err, errTenantAuthInProgress) {
		tenant, tenantErr := m.tenant(userID)
		if tenantErr != nil {
			return authSnapshot{}, tenantErr
		}
		tenant.mu.RLock()
		snapshot = tenant.auth
		tenant.mu.RUnlock()
		return snapshot, nil
	}
	return snapshot, err
}
func (m *tenantAccountManager) run(ctx context.Context, userID string, tenant *tenantAccount, attemptID, phone string) {
	dir, err := ensurePrivateTenantDir(m.dataDir, userID)
	if err != nil { m.fail(tenant, attemptID, "account_storage_unavailable"); return }
	sessionPath := filepath.Join(dir, "rubidesk-session")
	acc, err := account.New(
		account.WithPhoneNumber(phone),
		account.WithPlatform("Android"),
		account.WithCodeProvider(func(providerCtx context.Context, hint string) (string, error) {
			return m.waitForVerification(providerCtx, tenant, attemptID, hint)
		}),
		account.WithSQLiteSessionPassphrase(sessionPath, m.sessionPassphrase(userID)),
	)
	if err != nil { m.fail(tenant, attemptID, "account_initialization_failed"); return }
	if err := acc.Start(ctx, phone); err != nil {
		_ = acc.Close()
		if ctx.Err() == nil {
			if phone == "" && isRetryableRestoreError(err) {
				m.fail(tenant, attemptID, "restore_temporarily_unavailable")
			} else if phone == "" {
				m.fail(tenant, attemptID, "saved_session_rejected")
			} else {
				m.fail(tenant, attemptID, "rubika_sign_in_failed")
			}
		}
		return
	}

	tenant.mu.Lock()
	if tenant.auth.AttemptID != attemptID || ctx.Err() != nil {
		tenant.mu.Unlock()
		_ = acc.Close()
		return
	}
	tenant.account = acc
	tenant.challenge = nil
	tenant.auth = authSnapshot{Status:"authenticated", AttemptID:attemptID}
	tenant.mu.Unlock()

	m.listenAccount(ctx, tenant, attemptID, acc)
}


func (m *tenantAccountManager) listenAccount(ctx context.Context, tenant *tenantAccount, attemptID string, acc *account.Account) {
	listen := acc.Listen
	if m.listenRunner != nil {
		listen = func(ctx context.Context) error { return m.listenRunner(ctx, acc) }
	}
	err := listen(ctx)

	// ParsRubika's Listen owns the WebSocket reconnect loop. A context
	// cancellation is an intentional stop/logout, not a connection failure.
	// Only a terminal return while this attempt is still current may mark the
	// tenant disconnected; an older runner must never overwrite a newer state.
	tenant.mu.Lock()
	if tenant.auth.AttemptID == attemptID && ctx.Err() == nil {
		tenant.auth = authSnapshot{Status:"disconnected", AttemptID:attemptID, Error:"rubika_connection_interrupted"}
		tenant.account = nil
	}
	tenant.mu.Unlock()
	_ = acc.Close()
	_ = err // Listen errors are represented by the safe state above, never exposed.
}

func (m *tenantAccountManager) waitForVerification(ctx context.Context, tenant *tenantAccount, attemptID, hint string) (string, error) {
	challengeID, err := randomID()
	if err != nil { return "", err }
	pending := &pendingChallenge{id:challengeID, answer:make(chan string, 1)}
	tenant.mu.Lock()
	if tenant.auth.AttemptID != attemptID {
		tenant.mu.Unlock()
		return "", errTenantAttemptMismatch
	}
	tenant.challenge = pending
	tenant.auth = authSnapshot{Status:"awaiting_verification", AttemptID:attemptID, ChallengeID:challengeID, Hint:hint}
	tenant.mu.Unlock()

	timer := time.NewTimer(5*time.Minute)
	defer timer.Stop()
	select {
	case answer := <-pending.answer:
		tenant.mu.Lock()
		if tenant.auth.AttemptID == attemptID && tenant.auth.ChallengeID == challengeID {
			tenant.challenge = nil
			tenant.auth = authSnapshot{Status:"authenticating", AttemptID:attemptID}
		}
		tenant.mu.Unlock()
		return answer, nil
	case <-ctx.Done():
		return "", ctx.Err()
	case <-timer.C:
		return "", errors.New("verification challenge expired")
	}
}

func (m *tenantAccountManager) Status(userID string) (authSnapshot, error) {
	tenant, err := m.tenant(userID)
	if err != nil {
		return authSnapshot{}, err
	}
	tenant.mu.RLock()
	snapshot := tenant.auth
	tenant.mu.RUnlock()
	if snapshot.Status == "signed_out" && m.hasSavedSession(userID) {
		return m.Restore(userID)
	}
	return snapshot, nil
}

func (m *tenantAccountManager) Verify(userID, attemptID, challengeID, code string) error {
	tenant, err := m.tenant(userID)
	if err != nil { return err }
	tenant.mu.RLock()
	defer tenant.mu.RUnlock()
	if tenant.auth.AttemptID != attemptID || tenant.auth.ChallengeID != challengeID ||
		tenant.challenge == nil || tenant.challenge.id != challengeID {
		return errTenantChallengeMismatch
	}
	select {
	case tenant.challenge.answer <- code:
		return nil
	default:
		return errors.New("verification already submitted")
	}
}

func (m *tenantAccountManager) Account(userID string) (*account.Account, bool) {
	tenant, err := m.tenant(userID)
	if err != nil { return nil, false }
	tenant.mu.RLock()
	defer tenant.mu.RUnlock()
	return tenant.account, tenant.account != nil && tenant.auth.Status == "authenticated"
}

func (m *tenantAccountManager) Stop(userID string) {
	m.mu.Lock()
	tenant := m.users[userID]
	m.mu.Unlock()
	if tenant != nil {
		tenant.mu.Lock()
		cancel, acc := tenant.cancel, tenant.account
		tenant.cancel, tenant.account, tenant.challenge = nil, nil, nil
		tenant.auth = authSnapshot{Status:"signed_out"}
		tenant.mu.Unlock()
		if cancel != nil {
			cancel()
		}
		if acc != nil {
			_ = acc.Close()
		}
	}
	// Explicit logout deletes only this user's persisted session, even when
	// this process has not loaded that tenant yet. StopAll preserves sessions.
	if path, err := m.sessionFile(userID); err == nil {
		_ = os.Remove(path)
	}
}

func (m *tenantAccountManager) StopAll() {
	m.mu.Lock()
	tenants := make(map[string]*tenantAccount, len(m.users))
	for userID, tenant := range m.users { tenants[userID] = tenant }
	m.mu.Unlock()
	for userID, tenant := range tenants {
		tenant.mu.Lock()
		cancel, acc := tenant.cancel, tenant.account
		tenant.cancel, tenant.account, tenant.challenge = nil, nil, nil
		tenant.auth = authSnapshot{Status:"signed_out"}
		tenant.mu.Unlock()
		if cancel != nil { cancel() }
		if acc != nil { _ = acc.Close() }
		// Graceful shutdown is the safe point to snapshot a closed session DB.
		// Explicit logout uses Stop and deliberately never creates a backup.
		if m.hasSavedSession(userID) { _ = m.backupSession(userID) }
	}
}

func (m *tenantAccountManager) fail(tenant *tenantAccount, attemptID, code string) {
	tenant.mu.Lock()
	defer tenant.mu.Unlock()
	if tenant.auth.AttemptID == attemptID {
		tenant.challenge = nil
		tenant.auth = authSnapshot{Status:"failed", AttemptID:attemptID, Error:code}
	}
}

// isRetryableRestoreError distinguishes temporary transport/API availability
// failures from authentication/session rejection without parsing error text.
func isRetryableRestoreError(err error) bool {
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		return true
	}
	return parsrubikaerrors.IsKind(err, parsrubikaerrors.KindNetwork) ||
		parsrubikaerrors.IsKind(err, parsrubikaerrors.KindTimeout) ||
		parsrubikaerrors.IsKind(err, parsrubikaerrors.KindAPI)
}

