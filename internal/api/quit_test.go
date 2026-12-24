package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Anton-Babaskin/MoveMailbox/internal/jobs"
	"github.com/Anton-Babaskin/MoveMailbox/internal/migrator"
)

type blockedEngine struct{ migrator.DemoEngine }

func (blockedEngine) Migrate(ctx context.Context, _ migrator.Request, _ func(migrator.Event)) (migrator.Result, error) {
	<-ctx.Done()
	return migrator.Result{}, ctx.Err()
}

func TestQuitAsksBeforeStoppingTransfers(t *testing.T) {
	engine := blockedEngine{}
	manager := jobs.NewManager(engine, 1)
	defer manager.Shutdown(context.Background())
	calls := 0
	handler := New(engine, manager, Config{AllowedHosts: []string{"example.com"}, Quit: func() { calls++ }})
	quit := func(handler http.Handler, body string) *httptest.ResponseRecorder {
		request := httptest.NewRequest(http.MethodPost, "/api/quit", strings.NewReader(body))
		request.Header.Set("Content-Type", "application/json")
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		return response
	}

	endpoint := migrator.Endpoint{Host: "source.example.test", Port: 993, Security: migrator.SecurityTLS, Username: "a@example.test", Password: "synthetic"}
	destination := endpoint
	destination.Host, destination.Username = "destination.example.test", "b@example.test"
	if _, err := manager.Start(migrator.Request{Source: endpoint, Destination: destination}); err != nil {
		t.Fatal(err)
	}
	if response := quit(handler, `{}`); response.Code != http.StatusConflict || !strings.Contains(response.Body.String(), "transfers.running") || calls != 0 {
		t.Fatalf("quit during a transfer: %d %s, calls = %d", response.Code, response.Body, calls)
	}
	if response := quit(handler, `{"stopTransfers":true}`); response.Code != http.StatusAccepted || calls != 1 {
		t.Fatalf("confirmed quit: %d %s, calls = %d", response.Code, response.Body, calls)
	}

	// A server used by other people never offers it, even if misconfigured.
	public, _ := newPublicTestHandler(t, migrator.DemoEngine{}, Config{Quit: func() { calls++ }})
	quit(public, `{"stopTransfers":true}`)
	quit(newTestHandler(migrator.DemoEngine{}), `{"stopTransfers":true}`)
	if calls != 1 {
		t.Fatal("quit reached a program that does not offer it")
	}
}
