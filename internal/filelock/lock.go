// Package filelock keeps two processes from opening the same database. The
// operating system releases the lock when its owner exits, even after a crash.
package filelock

import (
	"errors"
	"os"
)

// ErrLocked means that another running process owns the file.
var ErrLocked = errors.New("file is locked by another process")

// Acquire creates path if needed and locks it without waiting. Closing the
// returned file releases the lock.
func Acquire(path string) (*os.File, error) {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	if err := lock(file); err != nil {
		_ = file.Close()
		return nil, err
	}
	return file, nil
}
