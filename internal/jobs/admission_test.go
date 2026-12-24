package jobs

import (
	"context"
	"errors"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/Anton-Babaskin/MoveMailbox/internal/migrator"
)

// gatedWorker stops inside Prepare until the test releases it, so every
// interleaving below is forced by channels rather than guessed with sleeps.
type gatedWorker struct {
	*fakeMigrationWorker
	entered      chan string
	release      chan error
	ignoreCancel bool

	callsMu sync.Mutex
	calls   []string
}

func newGatedWorker() *gatedWorker {
	return &gatedWorker{
		fakeMigrationWorker: newFakeMigrationWorker(),
		entered:             make(chan string, 8),
		release:             make(chan error, 8),
	}
}

func (worker *gatedWorker) record(call string) {
	worker.callsMu.Lock()
	defer worker.callsMu.Unlock()
	worker.calls = append(worker.calls, call)
}

func (worker *gatedWorker) recorded() []string {
	worker.callsMu.Lock()
	defer worker.callsMu.Unlock()
	return slices.Clone(worker.calls)
}

// Prepare stages the request first: a returned error then means a lost
// response, the case in which the worker may still hold the credentials.
func (worker *gatedWorker) Prepare(ctx context.Context, id string, request migrator.Request) error {
	_ = worker.fakeMigrationWorker.Prepare(ctx, id, request)
	worker.entered <- id
	done := ctx.Done()
	if worker.ignoreCancel {
		done = nil
	}
	select {
	case err := <-worker.release:
		return err
	case <-done:
		return ctx.Err()
	}
}

func (worker *gatedWorker) Run(ctx context.Context, id string, emit func(migrator.Event)) (migrator.Result, error) {
	worker.record("run " + id)
	return worker.fakeMigrationWorker.Run(ctx, id, emit)
}

func (worker *gatedWorker) Delete(ctx context.Context, id string) error {
	worker.record("delete " + id)
	return worker.fakeMigrationWorker.Delete(ctx, id)
}

func (worker *gatedWorker) Close() error {
	worker.record("close")
	return worker.fakeMigrationWorker.Close()
}

type startResult struct {
	view View
	err  error
}

func startInBackground(manager *Manager, owner string) <-chan startResult {
	result := make(chan startResult, 1)
	go func() {
		view, err := manager.StartFor(owner, validRequest())
		result <- startResult{view, err}
	}()
	return result
}

// receive only bounds a failing test; a passing one never waits for the timer.
func receive[T any](t *testing.T, what string, channel <-chan T) T {
	t.Helper()
	select {
	case value := <-channel:
		return value
	case <-time.After(5 * time.Second):
		t.Fatalf("timed out waiting for %s", what)
		panic("unreachable")
	}
}

func newAdmissionManager(t *testing.T, worker MigrationWorker, config Config, store Store) *Manager {
	t.Helper()
	config.CompletedTTL = -1
	manager, err := NewManagerWithWorker(&controlledEngine{available: true}, worker, config, store)
	if err != nil {
		t.Fatal(err)
	}
	return manager
}

func TestOtherOwnersAreNotBlockedWhileWorkerPreparesJob(t *testing.T) {
	worker := newGatedWorker()
	manager := newAdmissionManager(t, worker, Config{MaxConcurrent: 1}, memoryStore{})
	t.Cleanup(func() { shutdownManager(t, manager) })
	worker.release <- nil
	existing, err := manager.StartFor("bob", validRequest())
	if err != nil {
		t.Fatal(err)
	}
	receive(t, "first Prepare", worker.entered)
	waitForStatus(t, manager, existing.ID, StatusCompleted)

	pending := startInBackground(manager, "alice")
	pendingID := receive(t, "second Prepare", worker.entered)
	served := make(chan struct{})
	go func() {
		defer close(served)
		if _, ok := manager.GetFor("bob", existing.ID); !ok {
			t.Error("another owner's job is unavailable")
		}
		if views := manager.ListFor("bob"); len(views) != 1 {
			t.Errorf("another owner sees %d jobs, want 1", len(views))
		}
		if err := manager.CancelFor("bob", existing.ID); !errors.Is(err, ErrJobFinished) {
			t.Errorf("CancelFor() error = %v, want ErrJobFinished", err)
		}
		if !manager.Ready() {
			t.Error("manager is not ready while a job is being prepared")
		}
		// The reservation itself is not a job yet, not even for its owner.
		if _, ok := manager.GetFor("alice", pendingID); ok || len(manager.ListFor("alice")) != 0 {
			t.Error("an unfinished admission is visible")
		}
	}()
	receive(t, "requests of another owner", served)
	worker.release <- nil
	started := receive(t, "admission", pending)
	if started.err != nil || started.view.ID != pendingID {
		t.Fatalf("StartFor() = %q, %v, want job %q", started.view.ID, started.err, pendingID)
	}
	waitForStatus(t, manager, pendingID, StatusCompleted)
}

func TestUnfinishedAdmissionHoldsTotalAndOwnerQuota(t *testing.T) {
	for _, test := range []struct {
		name   string
		config Config
		owner  string
		want   error
	}{
		{"last free slot", Config{MaxJobs: 1}, "bob", ErrJobLimitReached},
		{"same owner", Config{MaxActivePerOwner: 1}, "alice", ErrOwnerJobLimitReached},
	} {
		t.Run(test.name, func(t *testing.T) {
			worker := newGatedWorker()
			manager := newAdmissionManager(t, worker, test.config, memoryStore{})
			t.Cleanup(func() { shutdownManager(t, manager) })
			first := startInBackground(manager, "alice")
			id := receive(t, "first Prepare", worker.entered)
			second := receive(t, "second admission", startInBackground(manager, test.owner))
			if !errors.Is(second.err, test.want) {
				t.Fatalf("second StartFor() error = %v, want %v", second.err, test.want)
			}
			worker.release <- nil
			if started := receive(t, "first admission", first); started.err != nil {
				t.Fatal(started.err)
			}
			waitForStatus(t, manager, id, StatusCompleted)
			if len(worker.entered) != 0 {
				t.Fatal("rejected admission reached the worker")
			}
		})
	}
}

func TestCompletedJobIsEvictedToMakeRoomBesideReservation(t *testing.T) {
	worker := newGatedWorker()
	manager := newAdmissionManager(t, worker, Config{MaxJobs: 2}, memoryStore{})
	t.Cleanup(func() { shutdownManager(t, manager) })
	worker.release <- nil
	completed, err := manager.StartFor("alice", validRequest())
	if err != nil {
		t.Fatal(err)
	}
	receive(t, "first Prepare", worker.entered)
	waitForStatus(t, manager, completed.ID, StatusCompleted)

	second := startInBackground(manager, "bob")
	receive(t, "second Prepare", worker.entered)
	third := startInBackground(manager, "carol")
	receive(t, "third Prepare", worker.entered)
	if _, ok := manager.GetFor("alice", completed.ID); ok {
		t.Fatal("completed job was not evicted to make room")
	}
	worker.release <- nil
	worker.release <- nil
	for _, result := range []<-chan startResult{second, third} {
		if started := receive(t, "admission", result); started.err != nil {
			t.Fatal(started.err)
		}
	}
}

func TestFailedAdmissionReleasesSlotAndRemovesCredentials(t *testing.T) {
	for _, test := range []struct {
		name       string
		prepareErr error
		saveErr    error
	}{
		{"lost worker response", errors.New("connection reset"), nil},
		{"snapshot not saved", nil, errors.New("disk full")},
	} {
		t.Run(test.name, func(t *testing.T) {
			worker := newGatedWorker()
			store := &switchableStore{}
			manager := newAdmissionManager(t, worker, Config{MaxJobs: 1, MaxActivePerOwner: 1}, store)
			t.Cleanup(func() { shutdownManager(t, manager) })
			store.fail(test.saveErr)
			worker.release <- test.prepareErr
			if _, err := manager.StartFor("alice", validRequest()); !errors.Is(err, ErrPersistenceUnavailable) {
				t.Fatalf("StartFor() error = %v, want ErrPersistenceUnavailable", err)
			}
			failedID := receive(t, "failed Prepare", worker.entered)
			if calls := worker.recorded(); !slices.Equal(calls, []string{"delete " + failedID}) {
				t.Fatalf("worker calls = %v, want one delete and no run", calls)
			}
			if len(manager.List()) != 0 {
				t.Fatal("failed admission left a job behind")
			}

			store.fail(nil)
			worker.release <- nil
			started, err := manager.StartFor("alice", validRequest())
			if err != nil {
				t.Fatalf("slot was not released: %v", err)
			}
			waitForStatus(t, manager, started.ID, StatusCompleted)
		})
	}
}

func TestShutdownWaitsForAdmissionAndNeverStartsIt(t *testing.T) {
	for _, test := range []struct {
		name         string
		ignoreCancel bool
	}{
		{"worker honours cancellation", false},
		{"worker accepts the job after shutdown began", true},
	} {
		t.Run(test.name, func(t *testing.T) {
			worker := newGatedWorker()
			worker.survives = true
			worker.ignoreCancel = test.ignoreCancel
			store := &snapshotTestStore{}
			manager := newAdmissionManager(t, worker, Config{}, store)
			pending := startInBackground(manager, "alice")
			id := receive(t, "Prepare", worker.entered)

			stopped := make(chan error, 1)
			go func() { stopped <- manager.Shutdown(context.Background()) }()
			if test.ignoreCancel {
				receive(t, "shutdown to begin", manager.ctx.Done())
				worker.release <- nil
			}
			if started := receive(t, "admission", pending); !errors.Is(started.err, ErrManagerShuttingDown) {
				t.Fatalf("StartFor() error = %v, want ErrManagerShuttingDown", started.err)
			}
			if err := receive(t, "shutdown", stopped); err != nil {
				t.Fatal(err)
			}
			if calls := worker.recorded(); !slices.Equal(calls, []string{"delete " + id, "close"}) {
				t.Fatalf("worker calls = %v, want delete before close and no run", calls)
			}
			if len(store.snapshots) != 0 {
				t.Fatalf("rejected job was persisted: %+v", store.snapshots)
			}
		})
	}
}

type switchableStore struct {
	memoryStore
	mu  sync.Mutex
	err error
}

func (store *switchableStore) fail(err error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	store.err = err
}

func (store *switchableStore) Save(context.Context, Snapshot) error {
	store.mu.Lock()
	defer store.mu.Unlock()
	return store.err
}
