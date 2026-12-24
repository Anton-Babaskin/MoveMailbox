package filelock

import (
	"errors"
	"path/filepath"
	"testing"
)

func TestAcquireIsExclusiveUntilClosed(t *testing.T) {
	path := filepath.Join(t.TempDir(), "history.db.lock")
	first, err := Acquire(path)
	if err != nil {
		t.Fatal(err)
	}
	if second, err := Acquire(path); !errors.Is(err, ErrLocked) {
		if second != nil {
			second.Close()
		}
		t.Fatalf("second Acquire() error = %v, want ErrLocked", err)
	}
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}
	third, err := Acquire(path)
	if err != nil {
		t.Fatalf("lock was not released: %v", err)
	}
	third.Close()
	if _, err := Acquire(filepath.Join(path, "missing", "lock")); err == nil || errors.Is(err, ErrLocked) {
		t.Fatalf("unusable path: error = %v, want a different error", err)
	}
}
