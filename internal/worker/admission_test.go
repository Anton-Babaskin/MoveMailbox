package worker

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Anton-Babaskin/MoveMailbox/internal/jobs"
)

// The real worker stages the job, but its answer never reaches the API.
func TestLostStagingResponseLeavesNoCredentialsAndNoMigration(t *testing.T) {
	public, private, token := remoteTestSecrets(t)
	engine := &remoteTestEngine{}
	service := newRemoteTestService(t, filepath.Join(t.TempDir(), "worker.db"), private, token, engine)
	handler := service.Handler()
	var loseResponse atomic.Bool
	loseResponse.Store(true)
	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodPut || !loseResponse.Swap(false) {
			handler.ServeHTTP(response, request)
			return
		}
		staged := httptest.NewRecorder()
		handler.ServeHTTP(staged, request)
		if staged.Code != http.StatusAccepted {
			t.Errorf("staging status = %d, want %d", staged.Code, http.StatusAccepted)
		}
		panic(http.ErrAbortHandler)
	}))
	defer server.Close()
	count := func(query string) (total int) {
		t.Helper()
		if err := service.jobs.db.QueryRow(query).Scan(&total); err != nil {
			t.Fatal(err)
		}
		return total
	}

	runner := newRemoteTestRunner(t, server.URL, public, token)
	manager, err := jobs.NewManagerWithWorker(runner, runner, jobs.Config{MaxJobs: 1}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := manager.Shutdown(ctx); err != nil {
			t.Error(err)
		}
	}()
	if _, err := manager.StartFor("guest", workerTestRequest()); !errors.Is(err, jobs.ErrPersistenceUnavailable) {
		t.Fatalf("StartFor() error = %v, want ErrPersistenceUnavailable", err)
	}
	if staged := count("SELECT count(*) FROM worker_jobs"); staged != 1 {
		t.Fatalf("worker jobs = %d, want the staged one", staged)
	}
	if left := count("SELECT count(*) FROM credential_envelopes"); left != 0 {
		t.Fatalf("%d credential envelopes left on the worker", left)
	}
	if active := count("SELECT count(*) FROM worker_jobs WHERE status <> 'cancelled'"); active != 0 {
		t.Fatalf("%d staged jobs can still be activated", active)
	}

	view, err := manager.StartFor("guest", workerTestRequest())
	if err != nil {
		t.Fatalf("slot was not released: %v", err)
	}
	waitRemoteStatus(t, runner, view.ID, remoteStatusCompleted)
	engine.mu.Lock()
	defer engine.mu.Unlock()
	if engine.attempts != 1 {
		t.Fatalf("migrations = %d, want only the accepted one", engine.attempts)
	}
}
