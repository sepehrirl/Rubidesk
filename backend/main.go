package main

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode/utf8"

	"github.com/AbolfazlZarei-dev/ParsRubika-bot-go/v4/account"
	"github.com/AbolfazlZarei-dev/ParsRubika-bot-go/v4/events"
	_ "modernc.org/sqlite"
)

type authSnapshot struct {
	Status      string `json:"status"`
	AttemptID   string `json:"attempt_id,omitempty"`
	ChallengeID string `json:"challenge_id,omitempty"`
	Hint        string `json:"hint,omitempty"`
	Error       string `json:"error,omitempty"`
}

type pendingChallenge struct {
	id     string
	answer chan string
}

type service struct {
	mu              sync.RWMutex
	apiToken        string
	sessionPassword string
	dataDir         string
	account         *account.Account
	auth            authSnapshot
	challenge       *pendingChallenge
	cancel          context.CancelFunc
	identity        *identityStore
	limiter         *rateLimiter
	tenantLimiter   *rateLimiter
	tenantAccounts  *tenantAccountManager
}

type startRequest struct {
	Phone string `json:"phone"`
}

type verifyRequest struct {
	AttemptID   string `json:"attempt_id"`
	ChallengeID string `json:"challenge_id"`
	Code        string `json:"code"`
}

type sendMessageRequest struct {
	ObjectGUID string `json:"object_guid"`
	Text       string `json:"text"`
}

func main() {
	apiToken := strings.TrimSpace(os.Getenv("RUBIDESK_API_TOKEN"))
	sessionPassword := os.Getenv("SESSION_PASSPHRASE")
	databaseURL := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if err := validateRuntimeConfig(apiToken, sessionPassword, databaseURL); err != nil {
		log.Fatal("RUBIDESK_API_TOKEN and SESSION_PASSPHRASE must each be at least 32 bytes, and DATABASE_URL must be configured")
	}

	db, err := openIdentityDB(context.Background(), databaseURL)
	if err != nil {
		log.Fatalf("identity database: %v", err)
	}
	migration, err := os.ReadFile(filepath.Join("migrations", "0001_identity.sql"))
	if err != nil {
		_ = db.Close()
		log.Fatalf("read identity migration: %v", err)
	}
	if _, err := db.Exec(string(migration)); err != nil {
		_ = db.Close()
		log.Fatalf("apply identity migration: %v", err)
	}
	identityDB, identity := db, newIdentityStore(db)

	dataDir := os.Getenv("DATA_DIR")
	if dataDir == "" {
		dataDir = "/data"
	}
	if err := os.MkdirAll(dataDir, 0700); err != nil {
		log.Fatalf("prepare data directory: %v", err)
	}

	s := &service{
		apiToken:        apiToken,
		identity:        identity,
		limiter:         newRateLimiter(5, 15*time.Minute),
		tenantLimiter:   newRateLimiter(120, time.Minute),
		sessionPassword: sessionPassword,
		dataDir:         dataDir,
		tenantAccounts:  newTenantAccountManager(dataDir, sessionPassword),
		auth:            authSnapshot{Status: "signed_out"},
	}

	server := &http.Server{
		Addr:              envOr("ADDR", ":8080"),
		Handler:           s.routes(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if identityDB != nil {
		defer identityDB.Close()
	}

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = server.Shutdown(shutdownCtx)
		s.stopAccount()
		if s.tenantAccounts != nil {
			s.tenantAccounts.StopAll()
		}
	}()

	log.Printf("RubiDesk ParsRubika bridge listening on %s", server.Addr)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("HTTP server: %v", err)
	}
}

func (s *service) routes() http.Handler {
	mux := http.NewServeMux()
	s.identityRoutes(mux)
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"service": "rubidesk-parsrubika", "status": "ok"})
	})
	tenantRoute := func(handler http.Handler) http.Handler {
		return s.protectWorker(s.requireIdentity(s.limitTenantRequests(handler)))
	}
	mux.Handle("POST /v1/auth/start", tenantRoute(http.HandlerFunc(s.tenantStartAuth)))
	mux.Handle("POST /v1/auth/restore", tenantRoute(http.HandlerFunc(s.tenantRestoreAuth)))
	mux.Handle("GET /v1/auth/status", tenantRoute(http.HandlerFunc(s.tenantAuthStatus)))
	mux.Handle("POST /v1/auth/verify", tenantRoute(http.HandlerFunc(s.tenantVerifyAuth)))
	mux.Handle("GET /v1/chats", tenantRoute(http.HandlerFunc(s.tenantGetChats)))
	mux.Handle("GET /v1/chats/{guid}/messages", tenantRoute(http.HandlerFunc(s.tenantGetMessages)))
	mux.Handle("POST /v1/messages", tenantRoute(http.HandlerFunc(s.tenantSendMessage)))
	return mux
}

func (s *service) protect(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		const prefix = "Bearer "
		header := r.Header.Get("Authorization")
		if !strings.HasPrefix(header, prefix) {
			writeError(w, http.StatusUnauthorized, "unauthorized")
			return
		}
		provided := strings.TrimSpace(strings.TrimPrefix(header, prefix))
		if len(provided) != len(s.apiToken) || subtle.ConstantTimeCompare([]byte(provided), []byte(s.apiToken)) != 1 {
			writeError(w, http.StatusUnauthorized, "unauthorized")
			return
		}
		next.ServeHTTP(w, r)
	})
}

// tenantIsolationUnavailable deliberately blocks all Rubika account routes
// until account lifecycle, challenge state, and encrypted sessions are scoped
// to the authenticated app user. The shared bridge credential alone must never
// grant access to a shared global Rubika account.
func (s *service) tenantIsolationUnavailable(w http.ResponseWriter, _ *http.Request) {
	writeError(w, http.StatusServiceUnavailable, "multi_user_isolation_not_ready")
}

func (s *service) startAuth(w http.ResponseWriter, r *http.Request) {
	var req startRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	phone := strings.TrimSpace(req.Phone)
	if !validPhone(phone) {
		writeError(w, http.StatusBadRequest, "invalid_phone")
		return
	}

	s.mu.Lock()
	if s.auth.Status == "starting" || s.auth.Status == "awaiting_verification" || s.auth.Status == "authenticating" {
		s.mu.Unlock()
		writeError(w, http.StatusConflict, "authentication_in_progress")
		return
	}
	if s.auth.Status == "authenticated" {
		s.mu.Unlock()
		writeError(w, http.StatusConflict, "already_authenticated")
		return
	}
	attemptID, err := randomID()
	if err != nil {
		s.mu.Unlock()
		writeError(w, http.StatusInternalServerError, "internal_error")
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	s.cancel = cancel
	s.auth = authSnapshot{Status: "starting", AttemptID: attemptID}
	s.challenge = nil
	s.mu.Unlock()

	go s.runAccount(ctx, attemptID, phone)
	writeJSON(w, http.StatusAccepted, authSnapshot{Status: "starting", AttemptID: attemptID})
}

func (s *service) runAccount(ctx context.Context, attemptID, phone string) {
	sessionPath := filepath.Join(s.dataDir, "rubidesk-session")
	acc, err := account.New(
		account.WithPhoneNumber(phone),
		account.WithPlatform("Android"),
		account.WithCodeProvider(func(providerCtx context.Context, hint string) (string, error) {
			return s.waitForVerification(providerCtx, attemptID, hint)
		}),
		account.WithSQLiteSessionPassphrase(sessionPath, s.sessionPassword),
	)
	if err != nil {
		s.setAuthFailure(attemptID, "account_initialization_failed")
		return
	}

	if err := acc.Start(ctx, phone); err != nil {
		_ = acc.Close()
		if ctx.Err() == nil {
			s.setAuthFailure(attemptID, "rubika_sign_in_failed")
		}
		return
	}

	s.mu.Lock()
	if s.auth.AttemptID != attemptID || ctx.Err() != nil {
		s.mu.Unlock()
		_ = acc.Close()
		return
	}
	s.account = acc
	s.challenge = nil
	s.auth = authSnapshot{Status: "authenticated", AttemptID: attemptID}
	s.mu.Unlock()

	if err := acc.Listen(ctx); err != nil && ctx.Err() == nil {
		s.mu.Lock()
		if s.auth.AttemptID == attemptID {
			s.auth = authSnapshot{Status: "disconnected", AttemptID: attemptID, Error: "rubika_connection_interrupted"}
			s.account = nil
		}
		s.mu.Unlock()
		_ = acc.Close()
	}
}

func (s *service) waitForVerification(ctx context.Context, attemptID, hint string) (string, error) {
	challengeID, err := randomID()
	if err != nil {
		return "", err
	}
	pending := &pendingChallenge{id: challengeID, answer: make(chan string, 1)}

	s.mu.Lock()
	if s.auth.AttemptID != attemptID {
		s.mu.Unlock()
		return "", errors.New("authentication attempt expired")
	}
	s.challenge = pending
	s.auth = authSnapshot{
		Status:      "awaiting_verification",
		AttemptID:   attemptID,
		ChallengeID: challengeID,
		Hint:        hint,
	}
	s.mu.Unlock()

	timer := time.NewTimer(5 * time.Minute)
	defer timer.Stop()
	select {
	case answer := <-pending.answer:
		s.mu.Lock()
		if s.auth.AttemptID == attemptID && s.auth.ChallengeID == challengeID {
			s.challenge = nil
			s.auth = authSnapshot{Status: "authenticating", AttemptID: attemptID}
		}
		s.mu.Unlock()
		return answer, nil
	case <-ctx.Done():
		return "", ctx.Err()
	case <-timer.C:
		return "", errors.New("verification challenge expired")
	}
}

func (s *service) authStatus(w http.ResponseWriter, _ *http.Request) {
	s.mu.RLock()
	snapshot := s.auth
	s.mu.RUnlock()
	writeJSON(w, http.StatusOK, snapshot)
}

func (s *service) verifyAuth(w http.ResponseWriter, r *http.Request) {
	var req verifyRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	code := strings.TrimSpace(req.Code)
	if req.AttemptID == "" || req.ChallengeID == "" || code == "" || len(code) > 128 || strings.ContainsAny(code, "\r\n") {
		writeError(w, http.StatusBadRequest, "invalid_verification")
		return
	}

	// Keep the read lock until the answer is queued so a concurrent auth
	// restart cannot replace the challenge between validation and submission.
	s.mu.RLock()
	current := s.auth
	pending := s.challenge
	if current.AttemptID != req.AttemptID || current.ChallengeID != req.ChallengeID || pending == nil || pending.id != req.ChallengeID {
		s.mu.RUnlock()
		writeError(w, http.StatusConflict, "challenge_expired")
		return
	}

	select {
	case pending.answer <- code:
		s.mu.RUnlock()
		writeJSON(w, http.StatusAccepted, map[string]string{"status": "verification_submitted"})
	default:
		s.mu.RUnlock()
		writeError(w, http.StatusConflict, "verification_already_submitted")
	}
}

func (s *service) getChats(w http.ResponseWriter, r *http.Request) {
	acc := s.currentAccount(w)
	if acc == nil {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	result, err := acc.GetChats(ctx, "")
	if err != nil {
		writeError(w, http.StatusBadGateway, "rubika_request_failed")
		return
	}
	writeEventJSON(w, result)
}

func (s *service) getMessages(w http.ResponseWriter, r *http.Request) {
	acc := s.currentAccount(w)
	if acc == nil {
		return
	}
	guid := strings.TrimSpace(r.PathValue("guid"))
	if !validObjectGUID(guid) {
		writeError(w, http.StatusBadRequest, "invalid_chat")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	result, err := acc.GetLastMessages(ctx, guid, 50)
	if err != nil {
		writeError(w, http.StatusBadGateway, "rubika_request_failed")
		return
	}
	writeEventJSON(w, result)
}

func (s *service) sendMessage(w http.ResponseWriter, r *http.Request) {
	acc := s.currentAccount(w)
	if acc == nil {
		return
	}
	var req sendMessageRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	req.ObjectGUID = strings.TrimSpace(req.ObjectGUID)
	req.Text = strings.TrimSpace(req.Text)
	if !validObjectGUID(req.ObjectGUID) || req.Text == "" || !utf8.ValidString(req.Text) || len(req.Text) > 16_000 {
		writeError(w, http.StatusBadRequest, "invalid_message")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	result, err := acc.SendMessage(ctx, req.ObjectGUID, req.Text)
	if err != nil {
		writeError(w, http.StatusBadGateway, "rubika_send_failed")
		return
	}
	writeEventJSON(w, result)
}

func (s *service) currentAccount(w http.ResponseWriter) *account.Account {
	s.mu.RLock()
	acc := s.account
	status := s.auth.Status
	s.mu.RUnlock()
	if acc == nil || status != "authenticated" {
		writeError(w, http.StatusPreconditionFailed, "rubika_not_connected")
		return nil
	}
	return acc
}

func (s *service) setAuthFailure(attemptID, code string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.auth.AttemptID == attemptID {
		s.challenge = nil
		s.auth = authSnapshot{Status: "failed", AttemptID: attemptID, Error: code}
	}
}

func (s *service) stopAccount() {
	s.mu.Lock()
	cancel := s.cancel
	acc := s.account
	s.account = nil
	s.challenge = nil
	s.auth = authSnapshot{Status: "signed_out"}
	s.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	if acc != nil {
		_ = acc.Close()
	}
}

func validPhone(phone string) bool {
	phone = normalizeDigits(strings.TrimSpace(phone))
	if len(phone) < 7 || len(phone) > 24 {
		return false
	}
	digits := 0
	for i, r := range phone {
		if r >= '0' && r <= '9' {
			digits++
			continue
		}
		if r == '+' && i == 0 {
			continue
		}
		if r == ' ' || r == '-' || r == '(' || r == ')' {
			continue
		}
		return false
	}
	return digits >= 7 && digits <= 15
}

func normalizeDigits(value string) string {
	var out strings.Builder
	for _, r := range value {
		switch {
		case r >= '۰' && r <= '۹':
			out.WriteRune('0' + (r - '۰'))
		case r >= '٠' && r <= '٩':
			out.WriteRune('0' + (r - '٠'))
		default:
			out.WriteRune(r)
		}
	}
	return out.String()
}

func validObjectGUID(guid string) bool {
	if len(guid) < 4 || len(guid) > 128 {
		return false
	}
	return !strings.ContainsAny(guid, "/\\\r\n")
}

func decodeJSON(w http.ResponseWriter, r *http.Request, target any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 32*1024)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json")
		return false
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		writeError(w, http.StatusBadRequest, "invalid_json")
		return false
	}
	return true
}

func writeEventJSON(w http.ResponseWriter, event *events.Event) {
	if event == nil {
		writeError(w, http.StatusBadGateway, "empty_rubika_response")
		return
	}
	payload := event.JSON("")
	if !json.Valid([]byte(payload)) {
		writeError(w, http.StatusBadGateway, "invalid_rubika_response")
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(payload))
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, code string) {
	writeJSON(w, status, map[string]string{"error": code})
}

func randomID() (string, error) {
	var raw [24]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", fmt.Errorf("generate identifier: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(raw[:]), nil
}

func envOr(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}
