package main

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

type identityContextKey struct{}

type rateEntry struct {
	count int
	reset time.Time
}

type rateLimiter struct {
	mu sync.Mutex
	entries map[string]rateEntry
	limit int
	window time.Duration
	maxKeys int
	now func() time.Time
}

func newRateLimiter(limit int, window time.Duration) *rateLimiter {
	return &rateLimiter{entries: make(map[string]rateEntry), limit: limit, window: window, maxKeys: 10000, now: time.Now}
}

func (l *rateLimiter) allow(key string) bool {
	now := l.now()
	l.mu.Lock()
	defer l.mu.Unlock()
	entry, exists := l.entries[key]
	if !exists || !now.Before(entry.reset) {
		if len(l.entries) >= l.maxKeys {
			for k, v := range l.entries {
				if !now.Before(v.reset) { delete(l.entries, k) }
			}
			if len(l.entries) >= l.maxKeys { return false }
		}
		l.entries[key] = rateEntry{count: 1, reset: now.Add(l.window)}
		return true
	}
	if entry.count >= l.limit { return false }
	entry.count++
	l.entries[key] = entry
	return true
}

func clientIP(r *http.Request) string {
	// Cloudflare overwrites CF-Connecting-IP at its edge. Restrict direct
	// access to the bridge origin so clients cannot supply this header themselves.
	if forwarded := strings.TrimSpace(r.Header.Get("CF-Connecting-IP")); net.ParseIP(forwarded) != nil {
		return forwarded
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil { return host }
	return r.RemoteAddr
}

func (s *service) identityRoutes(mux *http.ServeMux) {
	mux.Handle("POST /v1/app/register", s.protectWorker(http.HandlerFunc(s.registerAppUser)))
	mux.Handle("POST /v1/app/login", s.protectWorker(http.HandlerFunc(s.loginAppUser)))
	mux.Handle("GET /v1/app/session", s.protectWorker(s.requireIdentity(http.HandlerFunc(s.currentAppSession))))
	mux.Handle("POST /v1/app/logout", s.protectWorker(s.requireIdentity(http.HandlerFunc(s.logoutAppUser))))
}

type identityRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type identityResponse struct {
	UserID string `json:"user_id"`
	Token string `json:"access_token"`
	TokenType string `json:"token_type"`
	ExpiresIn int64 `json:"expires_in"`
}

func (s *service) identityReady(w http.ResponseWriter) bool {
	if s.identity == nil {
		writeError(w, http.StatusServiceUnavailable, "identity_service_unavailable")
		return false
	}
	return true
}

func (s *service) allowIdentityRequest(w http.ResponseWriter, r *http.Request, action string) bool {
	if s.limiter == nil || !s.limiter.allow(action+":"+clientIP(r)) {
		w.Header().Set("Retry-After", "900")
		writeError(w, http.StatusTooManyRequests, "rate_limit_exceeded")
		return false
	}
	return true
}

func (s *service) registerAppUser(w http.ResponseWriter, r *http.Request) {
	if !s.identityReady(w) || !s.allowIdentityRequest(w, r, "register") { return }
	var req identityRequest
	if !decodeJSON(w, r, &req) { return }
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	userID, token, err := s.identity.register(ctx, req.Username, req.Password)
	if err != nil {
		if errors.Is(err, errInvalidUsername) || errors.Is(err, errInvalidPassword) {
			writeError(w, http.StatusBadRequest, "invalid_registration")
			return
		}
		if strings.Contains(strings.ToLower(err.Error()), "unique") || strings.Contains(strings.ToLower(err.Error()), "duplicate") {
			writeError(w, http.StatusConflict, "username_unavailable")
			return
		}
		writeError(w, http.StatusInternalServerError, "registration_failed")
		return
	}
	writeJSON(w, http.StatusCreated, identityResponse{UserID:userID, Token:token, TokenType:"Bearer", ExpiresIn:int64(accessSessionLifetime.Seconds())})
}

func (s *service) loginAppUser(w http.ResponseWriter, r *http.Request) {
	if !s.identityReady(w) || !s.allowIdentityRequest(w, r, "login") { return }
	var req identityRequest
	if !decodeJSON(w, r, &req) { return }
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	userID, token, err := s.identity.login(ctx, req.Username, req.Password)
	if err != nil {
		if errors.Is(err, errInvalidCredentials) {
			writeError(w, http.StatusUnauthorized, "invalid_credentials")
			return
		}
		writeError(w, http.StatusInternalServerError, "login_failed")
		return
	}
	writeJSON(w, http.StatusOK, identityResponse{UserID:userID, Token:token, TokenType:"Bearer", ExpiresIn:int64(accessSessionLifetime.Seconds())})
}


func (s *service) protectWorker(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		provided := strings.TrimSpace(r.Header.Get("X-RubiDesk-Worker-Token"))
		if provided == "" || len(provided) != len(s.apiToken) ||
			subtle.ConstantTimeCompare([]byte(provided), []byte(s.apiToken)) != 1 {
			writeError(w, http.StatusUnauthorized, "unauthorized")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *service) requireIdentity(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !s.identityReady(w) { return }
		const prefix = "Bearer "
		header := r.Header.Get("Authorization")
		if !strings.HasPrefix(header, prefix) {
			writeError(w, http.StatusUnauthorized, "unauthorized")
			return
		}
		token := strings.TrimSpace(strings.TrimPrefix(header, prefix))
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		userID, err := s.identity.authenticate(ctx, token)
		if err != nil {
			writeError(w, http.StatusUnauthorized, "unauthorized")
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), identityContextKey{}, userID)))
	})
}


func (s *service) currentAppSession(w http.ResponseWriter, r *http.Request) {
	userID, ok := identityUserID(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"user_id": userID, "status": "authenticated"})
}

func (s *service) logoutAppUser(w http.ResponseWriter, r *http.Request) {
	const prefix = "Bearer "
	token := strings.TrimSpace(strings.TrimPrefix(r.Header.Get("Authorization"), prefix))
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	if err := s.identity.revoke(ctx, token); err != nil {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	if userID, ok := identityUserID(r.Context()); ok && s.tenantAccounts != nil {
		s.tenantAccounts.Stop(userID)
	}
	writeJSON(w, http.StatusOK, map[string]string{"status":"signed_out"})
}

func identityUserID(ctx context.Context) (string, bool) {
	userID, ok := ctx.Value(identityContextKey{}).(string)
	return userID, ok && userID != ""
}

var _ = json.Valid
