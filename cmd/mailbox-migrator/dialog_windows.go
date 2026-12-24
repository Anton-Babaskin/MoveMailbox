package main

import (
	"os"

	"golang.org/x/sys/windows"

	"github.com/Anton-Babaskin/MoveMailbox/internal/api"
)

// outputVisible reports whether messages printed to stderr can reach anyone. A
// windowed program started from Explorer has no output handles at all.
func outputVisible() bool {
	handle := windows.Handle(os.Stderr.Fd())
	if handle == 0 || handle == windows.InvalidHandle {
		return false
	}
	kind, err := windows.GetFileType(handle)
	return err == nil && kind != windows.FILE_TYPE_UNKNOWN
}

func showMessage(text string) {
	message, err := windows.UTF16PtrFromString(text)
	if err != nil {
		return
	}
	title, err := windows.UTF16PtrFromString(api.ProductName)
	if err != nil {
		return
	}
	_, _ = windows.MessageBox(0, message, title, windows.MB_OK|windows.MB_ICONWARNING|windows.MB_SETFOREGROUND)
}
