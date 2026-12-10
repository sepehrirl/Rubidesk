package main

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/AbolfazlZarei-dev/ParsRubika-bot-go/v4/account"
)

func (s *service) limitTenantRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userID, ok := identityUserID(r.Context())
		if !ok {
			writeError(w, http.StatusUnauthorized, "unauthorized")
			return
		}
		if s.tenantLimiter != nil && !s.tenantLimiter.allow("tenant:"+userID) {
			w.Header().Set("Retry-After", "60")
			writeError(w, http.StatusTooManyRequests, "rate_limit_exceeded")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *service) tenantManagerReady(w http.ResponseWriter) bool {
	if s.tenantAccounts == nil {
		writeError(w, http.StatusServiceUnavailable, "tenant_account_service_unavailable")
		return false
	}
	return true
}

func (s *service) tenantStartAuth(w http.ResponseWriter, r *http.Request) {
	if !s.tenantManagerReady(w) { return }
	userID, ok := identityUserID(r.Context())
	if !ok { writeError(w, http.StatusUnauthorized, "unauthorized"); return }
	var req startRequest
	if !decodeJSON(w, r, &req) { return }
	snapshot, err := s.tenantAccounts.Start(userID, strings.TrimSpace(req.Phone))
	switch {
	case errors.Is(err, errTenantAuthInProgress), errors.Is(err, errTenantAlreadyConnected):
		writeError(w, http.StatusConflict, "authentication_in_progress")
	case errors.Is(err, errTenantCapacityReached):
		writeError(w, http.StatusServiceUnavailable, "tenant_capacity_reached")
	case err != nil:
		writeError(w, http.StatusBadRequest, "invalid_phone")
	default:
		writeJSON(w, http.StatusAccepted, snapshot)
	}
}

func (s *service) tenantRestoreAuth(w http.ResponseWriter, r *http.Request) {
	if !s.tenantManagerReady(w) { return }
	userID, ok := identityUserID(r.Context())
	if !ok { writeError(w, http.StatusUnauthorized, "unauthorized"); return }
	snapshot, err := s.tenantAccounts.Restore(userID)
	if errors.Is(err, errTenantCapacityReached) {
		writeError(w, http.StatusServiceUnavailable, "tenant_capacity_reached")
		return
	}
	if err != nil {
		if errors.Is(err, errTenantAuthInProgress) {
			writeError(w, http.StatusConflict, "authentication_in_progress")
			return
		}
		writeError(w, http.StatusInternalServerError, "session_restore_unavailable")
		return
	}
	writeJSON(w, http.StatusAccepted, snapshot)
}

func (s *service) tenantAuthStatus(w http.ResponseWriter, r *http.Request) {
	if !s.tenantManagerReady(w) { return }
	userID, ok := identityUserID(r.Context())
	if !ok { writeError(w, http.StatusUnauthorized, "unauthorized"); return }
	snapshot, err := s.tenantAccounts.Status(userID)
	if errors.Is(err, errTenantCapacityReached) { writeError(w, http.StatusServiceUnavailable, "tenant_capacity_reached"); return }
	if err != nil { writeError(w, http.StatusInternalServerError, "tenant_state_unavailable"); return }
	writeJSON(w, http.StatusOK, snapshot)
}

func (s *service) tenantVerifyAuth(w http.ResponseWriter, r *http.Request) {
	if !s.tenantManagerReady(w) { return }
	userID, ok := identityUserID(r.Context())
	if !ok { writeError(w, http.StatusUnauthorized, "unauthorized"); return }
	var req verifyRequest
	if !decodeJSON(w, r, &req) { return }
	code := strings.TrimSpace(req.Code)
	if req.AttemptID == "" || req.ChallengeID == "" || code == "" || len(code) > 128 || strings.ContainsAny(code, "\r\n") {
		writeError(w, http.StatusBadRequest, "invalid_verification")
		return
	}
	if err := s.tenantAccounts.Verify(userID, req.AttemptID, req.ChallengeID, code); err != nil {
		writeError(w, http.StatusConflict, "challenge_expired")
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]string{"status":"verification_submitted"})
}

func (s *service) tenantCurrentAccount(w http.ResponseWriter, r *http.Request) *account.Account {
	userID, ok := identityUserID(r.Context())
	if !ok { writeError(w, http.StatusUnauthorized, "unauthorized"); return nil }
	acc, connected := s.tenantAccounts.Account(userID)
	if !connected {
		writeError(w, http.StatusPreconditionFailed, "rubika_not_connected")
		return nil
	}
	return acc
}

func (s *service) tenantGetChats(w http.ResponseWriter, r *http.Request) {
	if !s.tenantManagerReady(w) { return }
	acc := s.tenantCurrentAccount(w, r)
	if acc == nil { return }
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	result, err := acc.GetChats(ctx, "")
	if err != nil { writeError(w, http.StatusBadGateway, "rubika_request_failed"); return }
	writeEventJSON(w, result)
}

func (s *service) tenantGetMessages(w http.ResponseWriter, r *http.Request) {
	if !s.tenantManagerReady(w) { return }
	acc := s.tenantCurrentAccount(w, r)
	if acc == nil { return }
	guid := strings.TrimSpace(r.PathValue("guid"))
	if !validObjectGUID(guid) { writeError(w, http.StatusBadRequest, "invalid_chat"); return }
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	result, err := acc.GetLastMessages(ctx, guid, 50)
	if err != nil { writeError(w, http.StatusBadGateway, "rubika_request_failed"); return }
	writeEventJSON(w, result)
}

func (s *service) tenantSendMessage(w http.ResponseWriter, r *http.Request) {
	if !s.tenantManagerReady(w) { return }
	acc := s.tenantCurrentAccount(w, r)
	if acc == nil { return }
	var req sendMessageRequest
	if !decodeJSON(w, r, &req) { return }
	req.ObjectGUID = strings.TrimSpace(req.ObjectGUID)
	req.Text = strings.TrimSpace(req.Text)
	if !validObjectGUID(req.ObjectGUID) || req.Text == "" || !utf8.ValidString(req.Text) || len(req.Text) > 16_000 {
		writeError(w, http.StatusBadRequest, "invalid_message")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	result, err := acc.SendMessage(ctx, req.ObjectGUID, req.Text)
	if err != nil { writeError(w, http.StatusBadGateway, "rubika_send_failed"); return }
	writeEventJSON(w, result)
}
