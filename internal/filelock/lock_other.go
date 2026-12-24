//go:build !windows && !linux && !darwin && !freebsd && !openbsd && !netbsd && !dragonfly

package filelock

import (
	"errors"
	"os"
)

func lock(*os.File) error { return errors.New("file locking is unsupported on this platform") }
