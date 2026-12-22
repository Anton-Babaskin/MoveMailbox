package jobs

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Anton-Babaskin/MoveMailbox/internal/migrator"
)

func TestSQLiteStoreRoundTripAndDelete(t *testing.T) {
	path := filepath.Join(t.TempDir(), "history", "movemailbox.db")
	store, err := OpenSQLiteStore(path)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC().Truncate(time.Millisecond)
	snapshot := Snapshot{
		OwnerID: "guest-round-trip",
		View: View{
			ID: "job-round-trip", Status: StatusCompleted, Engine: "demo",
			Source: "source@example.test @ source.example", Destination: "destination@example.test @ destination.example",
			Phase: PhaseCompleted, Progress: 100, Transferred: 42, CreatedAt: now, FinishedAt: &now, Sequence: 1,
			RecentEvents: []migrator.Event{{Type: "finished", Phase: PhaseCompleted, Progress: 100, Timestamp: now}},
		},
		History: []StreamEvent{{Sequence: 1, Event: migrator.Event{Type: "finished", Phase: PhaseCompleted, Progress: 100, Timestamp: now}}},
	}
	if err := store.Save(context.Background(), snapshot); err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}

	store, err = OpenSQLiteStore(path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	loaded, err := store.Load(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded) != 1 || loaded[0].OwnerID != snapshot.OwnerID || loaded[0].View.ID != snapshot.View.ID || loaded[0].View.Transferred != 42 {
		t.Fatalf("loaded snapshots = %+v", loaded)
	}
	if len(loaded[0].History) != 1 || loaded[0].History[0].Event.Type != "finished" {
		t.Fatalf("loaded history = %+v", loaded[0].History)
	}
	if err := store.Delete(context.Background(), snapshot.View.ID); err != nil {
		t.Fatal(err)
	}
	loaded, err = store.Load(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded) != 0 {
		t.Fatalf("deleted snapshot remained: %+v", loaded)
	}
}

func TestManagerRestoresHistoryAndNeverPersistsPasswords(t *testing.T) {
	directory := t.TempDir()
	path := filepath.Join(directory, "movemailbox.db")
	store, err := OpenSQLiteStore(path)
	if err != nil {
		t.Fatal(err)
	}
	request := validRequest()
	request.Source.Password = "source-password-must-never-reach-sqlite"
	request.Destination.Password = "destination-password-must-never-reach-sqlite"
	engine := &controlledEngine{
		available:    true,
		events:       1,
		eventMessage: "source-password-must-never-reach-sqlite in engine output",
		migrationErr: errors.New("destination-password-must-never-reach-sqlite rejected"),
	}
	manager, err := NewManagerWithStore(engine, Config{MaxConcurrent: 1, CompletedTTL: -1}, store)
	if err != nil {
		t.Fatal(err)
	}
	view, err := manager.StartFor("guest-persisted", request)
	if err != nil {
		t.Fatal(err)
	}
	failed := waitForStatus(t, manager, view.ID, StatusFailed)
	if !strings.Contains(failed.Error, "[REDACTED]") {
		t.Fatalf("expected a redacted error, got %q", failed.Error)
	}
	shutdownManager(t, manager)

	for _, suffix := range []string{"", "-wal", "-shm"} {
		payload, readErr := os.ReadFile(path + suffix)
		if readErr != nil {
			if errors.Is(readErr, os.ErrNotExist) {
				continue
			}
			t.Fatal(readErr)
		}
		for _, secret := range []string{request.Source.Password, request.Destination.Password} {
			if bytes.Contains(payload, []byte(secret)) {
				t.Fatalf("credential %q was found in SQLite file %s", secret, filepath.Base(path+suffix))
			}
		}
	}

	reopened, err := OpenSQLiteStore(path)
	if err != nil {
		t.Fatal(err)
	}
	restoredManager, err := NewManagerWithStore(&controlledEngine{available: true}, Config{MaxConcurrent: 1, CompletedTTL: -1}, reopened)
	if err != nil {
		t.Fatal(err)
	}
	restored, ok := restoredManager.GetFor("guest-persisted", view.ID)
	if !ok || restored.Status != StatusFailed || restored.Sequence != failed.Sequence {
		t.Fatalf("restored view = %+v, exists=%v", restored, ok)
	}
	if _, ok := restoredManager.GetFor("different-guest", view.ID); ok {
		t.Fatal("restored job was visible to a different owner")
	}
	shutdownManager(t, restoredManager)
}

func TestManagerMarksInterruptedSnapshotAsFailed(t *testing.T) {
	path := filepath.Join(t.TempDir(), "movemailbox.db")
	store, err := OpenSQLiteStore(path)
	if err != nil {
		t.Fatal(err)
	}
	created := time.Now().Add(-time.Minute).UTC()
	if err := store.Save(context.Background(), Snapshot{View: View{
		ID: "interrupted", Status: StatusRunning, Engine: "imapsync", Source: "old", Destination: "new",
		Phase: PhaseCopying, Progress: 37, CreatedAt: created, Sequence: 4,
	}}); err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}

	store, err = OpenSQLiteStore(path)
	if err != nil {
		t.Fatal(err)
	}
	manager, err := NewManagerWithStore(&controlledEngine{available: true}, Config{MaxConcurrent: 1, CompletedTTL: -1}, store)
	if err != nil {
		t.Fatal(err)
	}
	restored, ok := manager.Get("interrupted")
	if !ok || restored.Status != StatusFailed || restored.Phase != PhaseFailed || restored.FinishedAt == nil {
		t.Fatalf("restored interrupted job = %+v, exists=%v", restored, ok)
	}
	if !strings.Contains(restored.Error, "перезапуском") || restored.Sequence != 5 {
		t.Fatalf("restored interruption details = %+v", restored)
	}
	shutdownManager(t, manager)
}

func TestSQLiteHistoryEvictionDeletesPersistentSnapshot(t *testing.T) {
	path := filepath.Join(t.TempDir(), "movemailbox.db")
	store, err := OpenSQLiteStore(path)
	if err != nil {
		t.Fatal(err)
	}
	manager, err := NewManagerWithStore(&controlledEngine{available: true}, Config{
		MaxConcurrent: 1, CompletedTTL: time.Hour, CleanupInterval: time.Hour,
	}, store)
	if err != nil {
		t.Fatal(err)
	}
	view, err := manager.Start(validRequest())
	if err != nil {
		t.Fatal(err)
	}
	waitForStatus(t, manager, view.ID, StatusCompleted)
	// Advance eviction time only after completion has been observed. A tiny
	// wall-clock TTL can erase the record before the status poll under -race.
	manager.mu.Lock()
	manager.evictLocked(time.Now().Add(2*time.Hour), false)
	manager.mu.Unlock()
	if _, ok := manager.Get(view.ID); ok {
		t.Fatal("expired job remained in manager")
	}
	shutdownManager(t, manager)

	reopened, err := OpenSQLiteStore(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	snapshots, err := reopened.Load(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(snapshots) != 0 {
		t.Fatalf("expired snapshot remained in SQLite: %+v", snapshots)
	}
}

func TestManagerRejectsNewJobWhenDurableSaveFails(t *testing.T) {
	store := &saveFailingStore{}
	manager, err := NewManagerWithStore(&controlledEngine{available: true}, Config{MaxConcurrent: 1}, store)
	if err != nil {
		t.Fatal(err)
	}
	defer shutdownManager(t, manager)
	if _, err := manager.Start(validRequest()); !errors.Is(err, ErrPersistenceUnavailable) {
		t.Fatalf("Start() error = %v, want ErrPersistenceUnavailable", err)
	}
	if kind, healthy := manager.StorageStatus(); kind != "failing-test" || healthy {
		t.Fatalf("StorageStatus() = %q, %v", kind, healthy)
	}
	if manager.Ready() {
		t.Fatal("manager with a failed durable save must not report ready")
	}
}

type saveFailingStore struct{ memoryStore }

func (*saveFailingStore) Kind() string { return "failing-test" }
func (*saveFailingStore) Save(context.Context, Snapshot) error {
	return errors.New("test storage failure")
}

func shutdownManager(t *testing.T, manager *Manager) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := manager.Shutdown(ctx); err != nil {
		t.Fatalf("Shutdown() error = %v", err)
	}
}

type leakingEngine struct{ controlledEngine }

func (*leakingEngine) Migrate(_ context.Context, request migrator.Request, emit func(migrator.Event)) (migrator.Result, error) {
	leak := "source " + request.Source.Password + " destination " + request.Destination.Password
	emit(migrator.Event{Type: "leak", Message: leak, CurrentFolder: leak})
	return migrator.Result{}, errors.New(leak)
}

func TestOverlappingPasswordsNeverReachViewStreamOrSQLite(t *testing.T) {
	const want = "source [REDACTED] destination [REDACTED]"
	for _, pair := range [][2]string{{"overlap-abc", "overlap-abcTAIL"}, {"overlap-abcTAIL", "overlap-abc"}} {
		check := func(channel, text string) {
			t.Helper()
			if !strings.Contains(text, want) {
				t.Errorf("%s: redacted text is missing, so the check proves nothing", channel)
			}
			for _, fragment := range []string{"overlap", "TAIL"} {
				if strings.Contains(text, fragment) {
					t.Errorf("%s: source %q, destination %q: fragment %q leaked", channel, pair[0], pair[1], fragment)
				}
			}
		}
		path := filepath.Join(t.TempDir(), "history.db")
		readFiles := func() string {
			files, err := filepath.Glob(path + "*")
			if err != nil {
				t.Fatal(err)
			}
			var content strings.Builder
			for _, file := range files {
				data, err := os.ReadFile(file)
				if err != nil {
					t.Fatal(err)
				}
				content.Write(data)
			}
			return content.String()
		}
		store, err := OpenSQLiteStore(path)
		if err != nil {
			t.Fatal(err)
		}
		manager, err := NewManagerWithStore(&leakingEngine{controlledEngine{available: true}}, Config{MaxConcurrent: 1}, store)
		if err != nil {
			t.Fatal(err)
		}
		request := validRequest()
		request.Source.Password, request.Destination.Password = pair[0], pair[1]
		view, err := manager.Start(request)
		if err != nil {
			t.Fatal(err)
		}
		failed := waitForStatus(t, manager, view.ID, StatusFailed)
		check("view error", failed.Error)
		check("view folder", failed.CurrentFolder)

		events, unsubscribe, ok := manager.SubscribeFrom(view.ID, 0)
		if !ok {
			t.Fatal("subscription rejected")
		}
		leaks := 0
		for event := range events {
			if event.Event.Type == "leak" {
				leaks++
				check("stream message", event.Event.Message)
				check("stream folder", event.Event.CurrentFolder)
			}
		}
		unsubscribe()
		if leaks != 1 {
			t.Fatalf("stream delivered %d engine events, want 1", leaks)
		}
		// Read once with the live WAL and once after it has been checkpointed.
		check("SQLite files while open", readFiles())
		shutdownManager(t, manager)
		check("SQLite files after shutdown", readFiles())
	}
}
