//go:build !windows

package main

import (
	"os"
	"os/exec"
	"runtime"

	"github.com/Anton-Babaskin/MoveMailbox/internal/api"
)

// outputVisible reports whether messages printed to stderr can reach anyone. A
// program started from a desktop gets the null device or a system log instead.
func outputVisible() bool {
	output, err := os.Stderr.Stat()
	if err != nil || output.Mode()&os.ModeSocket != 0 {
		return false
	}
	null, err := os.Stat(os.DevNull)
	return err != nil || !os.SameFile(output, null)
}

func showMessage(text string) {
	if runtime.GOOS == "darwin" {
		_ = exec.Command("osascript", "-e", "on run argv", "-e", "display alert (item 1 of argv) message (item 2 of argv) as critical",
			"-e", "end run", api.ProductName, text).Run()
		return
	}
	for _, command := range [][]string{
		{"zenity", "--warning", "--no-markup", "--title=" + api.ProductName, "--text=" + text},
		{"kdialog", "--title", api.ProductName, "--sorry", text},
		{"xmessage", "-center", text},
		{"notify-send", api.ProductName, text},
	} {
		if path, err := exec.LookPath(command[0]); err == nil {
			_ = exec.Command(path, command[1:]...).Run()
			return
		}
	}
}
