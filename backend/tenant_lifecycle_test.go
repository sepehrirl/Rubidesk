package main

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/AbolfazlZarei-dev/ParsRubika-bot-go/v4/account"
)

func TestTenantListenKeepsAuthenticatedStateDuringReconnectWindow(t *testing.T) {
	manager := newTenantAccountManager(t.TempDir(), "root-secret")
	tenant, err := manager.tenant("usr-listener")
	if err != nil { t.Fatal(err) }
	tenant.mu.Lock()
	tenant.auth = authSnapshot{Status:"authenticated", AttemptID:"attempt-1"}
	tenant.account = &account.Account{}
	tenant.mu.Unlock()

	retrying := make(chan struct{})
	manager.listenRunner = func(ctx context.Context, _ *account.Account) error {
		close(retrying)
		<-ctx.Done()
		return ctx.Err()
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	done := make(chan struct{})
	go func() {
		manager.listenAccount(ctx, tenant, "attempt-1", &account.Account{})
		close(done)
	}()
	select {
	case <-retrying:
	case <-time.After(time.Second):
		t.Fatal("listener did not enter its reconnect window")
	}
	tenant.mu.RLock()
	snapshot := tenant.auth
	tenant.mu.RUnlock()
	if snapshot.Status != "authenticated" {
		t.Fatalf("status during automatic reconnect = %q, want authenticated", snapshot.Status)
	}
	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("listener did not stop after cancellation")
	}
}

func TestTenantListenFailureMarksOnlyCurrentAttemptDisconnected(t *testing.T) {
	manager := newTenantAccountManager(t.TempDir(), "root-secret")
	tenant, err := manager.tenant("usr-listener-failure")
	if err != nil { t.Fatal(err) }
	tenant.mu.Lock()
	tenant.auth = authSnapshot{Status:"authenticated", AttemptID:"attempt-current"}
	tenant.account = &account.Account{}
	tenant.mu.Unlock()

	manager.listenRunner = func(context.Context, *account.Account) error {
		return errors.New("terminal websocket failure")
	}
	manager.listenAccount(context.Background(), tenant, "attempt-current", &account.Account{})

	tenant.mu.RLock()
	snapshot := tenant.auth
	tenant.mu.RUnlock()
	if snapshot.Status != "disconnected" || snapshot.Error != "rubika_connection_interrupted" {
		t.Fatalf("terminal listener state = %+v, want disconnected", snapshot)
	}
}

func TestTenantListenDoesNotOverwriteLogoutState(t *testing.T) {
	manager := newTenantAccountManager(t.TempDir(), "root-secret")
	tenant, err := manager.tenant("usr-listener-logout")
	if err != nil { t.Fatal(err) }
	tenant.mu.Lock()
	tenant.auth = authSnapshot{Status:"authenticated", AttemptID:"attempt-logout"}
	tenant.account = &account.Account{}
	tenant.mu.Unlock()

	started := make(chan struct{})
	manager.listenRunner = func(ctx context.Context, _ *account.Account) error {
		close(started)
		<-ctx.Done()
		return ctx.Err()
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		manager.listenAccount(ctx, tenant, "attempt-logout", &account.Account{})
		close(done)
	}()
	select {
	case <-started:
	case <-time.After(time.Second): t.Fatal("listener did not start")
	}
	tenant.mu.Lock()
	tenant.auth = authSnapshot{Status:"signed_out"}
	tenant.account = nil
	tenant.mu.Unlock()
	cancel()
	select {
	case <-done:
	case <-time.After(time.Second): t.Fatal("listener did not stop")
	}
	tenant.mu.RLock()
	snapshot := tenant.auth
	tenant.mu.RUnlock()
	if snapshot.Status != "signed_out" {
		t.Fatalf("listener overwrote logout state: %+v", snapshot)
	}
}
