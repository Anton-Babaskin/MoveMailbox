package jobs

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/Anton-Babaskin/MoveMailbox/internal/migrator"
)

func TestCancelRetainsLastObservedPartialCopyCounts(t *testing.T) {
	engine := &controlledEngine{available: true, release: make(chan struct{})}
	manager := newTestManager(t, engine, Config{})
	job, err := manager.Start(validRequest())
	if err != nil {
		t.Fatal(err)
	}
	waitForStatus(t, manager, job.ID, StatusRunning)
	manager.publish(job.ID, migrator.Event{Type: "progress", Phase: PhaseCopying,
		Progress: 42, Transferred: 7, Skipped: 2, Bytes: 4096})
	if err := manager.Cancel(job.ID); err != nil {
		t.Fatal(err)
	}
	got, _ := manager.Get(job.ID)
	if got.Status != StatusCancelled || got.Transferred != 7 || got.Skipped != 2 || got.Bytes != 4096 {
		t.Fatalf("cancel erased observed partial counts: %+v", got)
	}
	last := got.RecentEvents[len(got.RecentEvents)-1]
	if last.Type != "finished" || last.Transferred != 7 || last.Skipped != 2 || last.Bytes != 4096 {
		t.Fatalf("terminal event disagrees with observed partial copy: %+v", last)
	}
}

func TestCountersSurviveSnapshotsAndDoNotAliasSubscribers(t *testing.T) {
	path := filepath.Join(t.TempDir(), "jobs.db")
	store, err := OpenSQLiteStore(path)
	if err != nil {
		t.Fatal(err)
	}
	engine := &controlledEngine{available: true, release: make(chan struct{}), started: make(chan migrator.Request, 1)}
	manager, err := NewManagerWithStore(engine, Config{CompletedTTL: -1}, store)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { shutdownManager(t, manager) })
	view, err := manager.StartFor("guest-counters", validRequest())
	if err != nil {
		t.Fatal(err)
	}
	waitForStatus(t, manager, view.ID, StatusRunning)
	<-engine.started
	total, remaining, size, eta := int64(10), int64(0), int64(2048), int64(0)
	event := migrator.Event{Type: "progress", CountersUpdated: true, ProgressCounters: migrator.ProgressCounters{TotalMessages: &total, RemainingMessages: &remaining, TotalBytes: &size, ETASeconds: &eta}}
	manager.publish(view.ID, event)
	total = 999 // The producer no longer owns the accepted observation.
	got, _ := manager.Get(view.ID)
	if got.TotalMessages == nil || *got.TotalMessages != 10 || *got.RemainingMessages != 0 || *got.ETASeconds != 0 {
		t.Fatalf("published counters lost or aliased: %+v", got)
	}
	*got.TotalMessages = 888
	*got.RecentEvents[len(got.RecentEvents)-1].TotalBytes = 777
	stream, _, _ := manager.eventsAfter(view.ID, 0)
	*stream[len(stream)-1].Event.TotalMessages = 666
	got, _ = manager.Get(view.ID)
	if *got.TotalMessages != 10 || *got.RecentEvents[len(got.RecentEvents)-1].TotalBytes != 2048 {
		t.Fatal("reader mutated manager state")
	}
	// Old engines and plain diagnostics do not erase known counters.
	manager.publish(view.ID, migrator.Event{Type: "log"})
	got, _ = manager.Get(view.ID)
	if got.TotalMessages == nil {
		t.Fatal("legacy event cleared counters")
	}
	manager.finish(view.ID, StatusFailed, migrator.Result{}, "synthetic failure")
	shutdownManager(t, manager)
	store, err = OpenSQLiteStore(path)
	if err != nil {
		t.Fatal(err)
	}
	manager, err = NewManagerWithStore(engine, Config{CompletedTTL: -1}, store)
	if err != nil {
		t.Fatal(err)
	}
	got, exists := manager.GetFor("guest-counters", view.ID)
	if !exists || got.TotalMessages == nil || *got.TotalMessages != 10 || *got.TotalBytes != 2048 || *got.RemainingMessages != 0 || got.ETASeconds != nil {
		t.Fatalf("reopened snapshot incorrect: %+v", got)
	}
}

func TestNewAttemptClearsCountersAndCompletedDoesNotInventRemaining(t *testing.T) {
	for _, status := range []Status{StatusCompleted, StatusFailed, StatusCancelled} {
		t.Run(string(status), func(t *testing.T) {
			manager := newTestManager(t, &controlledEngine{available: true, release: make(chan struct{})}, Config{})
			view, err := manager.Start(validRequest())
			if err != nil {
				t.Fatal(err)
			}
			waitForStatus(t, manager, view.ID, StatusRunning)
			total, remaining := int64(9), int64(3)
			manager.publish(view.ID, migrator.Event{CountersUpdated: true, ProgressCounters: migrator.ProgressCounters{TotalMessages: &total, RemainingMessages: &remaining, ETASeconds: &remaining}})
			manager.publish(view.ID, migrator.Event{Type: "progress", Phase: "preparing", CountersUpdated: true})
			got, _ := manager.Get(view.ID)
			if got.TotalMessages != nil || got.RemainingMessages != nil || got.ETASeconds != nil {
				t.Fatal("new attempt inherited previous counters")
			}
			manager.publish(view.ID, migrator.Event{CountersUpdated: true, ProgressCounters: migrator.ProgressCounters{TotalMessages: &total, RemainingMessages: &remaining, ETASeconds: &remaining}})
			manager.finish(view.ID, status, migrator.Result{}, "")
			got, _ = manager.Get(view.ID)
			if *got.RemainingMessages != 3 || got.ETASeconds != nil {
				t.Fatal("terminal status fabricated remaining count or retained ETA")
			}
			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
			defer cancel()
			_ = manager.Shutdown(ctx)
		})
	}
}

type partialEngine struct {
	controlledEngine
	copied chan struct{}
	fail   chan struct{}
}

func (engine *partialEngine) Migrate(ctx context.Context, _ migrator.Request, emit func(migrator.Event)) (migrator.Result, error) {
	emit(migrator.Event{Type: "progress", Phase: PhaseCopying, Transferred: 184, Skipped: 5, Bytes: 38_400_000})
	engine.copied <- struct{}{}
	// Neither path reports counters, as with a worker that only returns an error.
	select {
	case <-ctx.Done():
		return migrator.Result{}, ctx.Err()
	case <-engine.fail:
		return migrator.Result{}, errors.New("connection lost")
	}
}

func TestInterruptedJobKeepsObservedCountersInSQLite(t *testing.T) {
	for _, test := range []struct {
		name      string
		interrupt func(*testing.T, *Manager, *partialEngine, string)
		status    Status
	}{
		{"application shutdown", func(t *testing.T, manager *Manager, _ *partialEngine, _ string) { shutdownManager(t, manager) }, StatusCancelled},
		{"cancellation", func(t *testing.T, manager *Manager, _ *partialEngine, id string) {
			if err := manager.Cancel(id); err != nil {
				t.Fatal(err)
			}
			shutdownManager(t, manager)
		}, StatusCancelled},
		{"failure without a result", func(t *testing.T, manager *Manager, engine *partialEngine, id string) {
			close(engine.fail)
			waitForStatus(t, manager, id, StatusFailed)
			shutdownManager(t, manager)
		}, StatusFailed},
	} {
		t.Run(test.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "history.db")
			open := func(engine migrator.Engine) *Manager {
				store, err := OpenSQLiteStore(path)
				if err != nil {
					t.Fatal(err)
				}
				manager, err := NewManagerWithStore(engine, Config{MaxConcurrent: 1, CompletedTTL: -1}, store)
				if err != nil {
					t.Fatal(err)
				}
				return manager
			}
			engine := &partialEngine{controlledEngine: controlledEngine{available: true}, copied: make(chan struct{}, 1), fail: make(chan struct{})}
			manager := open(engine)
			started, err := manager.Start(validRequest())
			if err != nil {
				t.Fatal(err)
			}
			select {
			case <-engine.copied:
			case <-time.After(5 * time.Second):
				t.Fatal("engine did not start")
			}
			test.interrupt(t, manager, engine, started.ID)

			restarted := open(&controlledEngine{available: true})
			defer shutdownManager(t, restarted)
			view, ok := restarted.Get(started.ID)
			if !ok || view.Status != test.status || len(view.RecentEvents) == 0 {
				t.Fatalf("restored job = %+v, exists = %v", view, ok)
			}
			final := view.RecentEvents[len(view.RecentEvents)-1]
			for _, counters := range [][3]int64{{view.Transferred, view.Skipped, view.Bytes}, {final.Transferred, final.Skipped, final.Bytes}} {
				if counters != [3]int64{184, 5, 38_400_000} {
					t.Errorf("counters after restart = %v, want the observed ones", counters)
				}
			}
			if final.Type != "finished" || view.Progress == 100 {
				t.Errorf("partial copy looks complete: event %q, progress %d", final.Type, view.Progress)
			}
		})
	}
}
