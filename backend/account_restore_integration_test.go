package main

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/AbolfazlZarei-dev/ParsRubika-bot-go/v4/account"
	"github.com/AbolfazlZarei-dev/ParsRubika-bot-go/v4/storage"
	"github.com/AbolfazlZarei-dev/ParsRubika-bot-go/v4/transport"
)

type restoreRoundTripper func(*http.Request) (*http.Response, error)

func (fn restoreRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	return fn(req)
}

func restoreHTTPResponse(req *http.Request, status int, body string) *http.Response {
	return &http.Response{
		StatusCode: status,
		Status: http.StatusText(status),
		Header: make(http.Header),
		Body: io.NopCloser(strings.NewReader(body)),
		Request: req,
	}
}

func newParsRubikaRestoreTestAccount(t *testing.T, apiStatus int, apiBody string, codeProviderCalls *atomic.Int32) *account.Account {
	t.Helper()

	oldDiscoveryURLs := transport.DCDiscoveryURLs
	transport.DCDiscoveryURLs = []string{"https://discovery.example.test/"}
	t.Cleanup(func() { transport.DCDiscoveryURLs = oldDiscoveryURLs })

	root := t.TempDir()
	basePath := root + "/rubidesk-session"
	const passphrase = "integration-test-session-passphrase"
	store, err := storage.NewSQLiteStoreWithPassphrase(basePath, passphrase)
	if err != nil {
		t.Fatalf("create encrypted session store: %v", err)
	}
	want := storage.Record{
		Phone: "09120000000",
		Auth: strings.Repeat("a", 32),
		GUID: "test-guid",
		UserAgent: "RubiDesk integration test",
	}
	if err := store.Save(want); err != nil {
		t.Fatalf("seed encrypted session: %v", err)
	}
	if err := store.Close(); err != nil {
		t.Fatalf("close seed store: %v", err)
	}

	rt := restoreRoundTripper(func(req *http.Request) (*http.Response, error) {
		switch {
		case req.Method == http.MethodGet && req.URL.Host == "discovery.example.test":
			body := `{"data":{"API":{"1":"https://api.example.test/"},"socket":{"1":"wss://socket.example.test/"},"default_api":"1","default_socket":"1"}}`
			return restoreHTTPResponse(req, http.StatusOK, body), nil
		case req.Method == http.MethodPost && req.URL.Host == "api.example.test":
			return restoreHTTPResponse(req, apiStatus, apiBody), nil
		default:
			return nil, io.ErrUnexpectedEOF
		}
	})

	acc, err := account.New(
		account.WithPhoneNumber(""),
		account.WithPlatform("Android"),
		account.WithCodeProvider(func(context.Context, string) (string, error) {
			codeProviderCalls.Add(1)
			return "00000", nil
		}),
		account.WithSQLiteSessionPassphrase(basePath, passphrase),
		account.WithHTTPClient(&http.Client{Transport: rt, Timeout: 3 * time.Second}),
	)
	if err != nil {
		t.Fatalf("construct ParsRubika account: %v", err)
	}
	t.Cleanup(func() { _ = acc.Close() })
	return acc
}

func TestParsRubikaStartRestoringSessionDoesNotFreshLoginOnNetworkFailure(t *testing.T) {
	var codeProviderCalls atomic.Int32
	acc := newParsRubikaRestoreTestAccount(t, http.StatusServiceUnavailable, "temporary outage", &codeProviderCalls)

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	err := acc.Start(ctx, "")
	if err == nil {
		t.Fatal("Start unexpectedly succeeded while session verification endpoint was unavailable")
	}
	if codeProviderCalls.Load() != 0 {
		t.Fatalf("code provider called %d times during a network failure; restore must not start a fresh login", codeProviderCalls.Load())
	}
	if acc.Auth() != strings.Repeat("a", 32) {
		t.Fatal("network failure replaced the persisted auth value")
	}
}

func TestParsRubikaStartRestoringInvalidSessionDoesNotRequestVerification(t *testing.T) {
	var codeProviderCalls atomic.Int32
	body := `{"status":"ERROR","status_det":"NotRegistered"}`
	acc := newParsRubikaRestoreTestAccount(t, http.StatusOK, body, &codeProviderCalls)

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	err := acc.Start(ctx, "")
	if err == nil {
		t.Fatal("Start unexpectedly accepted a session rejected by the server")
	}
	if codeProviderCalls.Load() != 0 {
		t.Fatalf("code provider called %d times for an invalid saved session; restore has no phone and must not request a new code", codeProviderCalls.Load())
	}
	if !bytes.Contains([]byte(err.Error()), []byte("no phone number provided")) {
		t.Fatalf("unexpected invalid-session error: %v", err)
	}
}
