package main

import (
	"errors"
	"flag"
	"io"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
)

// diagnosticsPath is set when messages are also written to a file.
var diagnosticsPath string

// setupLogging keeps a log file when the program has no window to print to.
// Windows always keeps one next to the program.
func setupLogging() *os.File {
	visible := outputVisible()
	path := ""
	if runtime.GOOS == "windows" {
		if executable, err := os.Executable(); err == nil {
			path = filepath.Join(filepath.Dir(executable), "movemailbox.log")
		}
	} else if !visible {
		if directory, err := os.UserConfigDir(); err == nil {
			directory = filepath.Join(directory, "MoveMailbox")
			if os.MkdirAll(directory, 0o700) == nil {
				path = filepath.Join(directory, "movemailbox.log")
			}
		}
	}
	if path == "" {
		return nil
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return nil
	}
	diagnosticsPath = path
	// A write to a missing console fails and would stop the file one as well.
	if visible {
		log.SetOutput(io.MultiWriter(os.Stderr, file))
	} else {
		log.SetOutput(file)
	}
	return file
}

// refuseStart ends the program. Someone who started it with a double click sees
// no console, so the reason is also shown in a system dialog.
func refuseStart(interactive bool, message string) {
	log.Print(message)
	if interactive && !outputVisible() {
		if diagnosticsPath != "" {
			message += "\n\nПодробности: " + diagnosticsPath
		}
		showMessage(message)
	}
	os.Exit(1)
}

// parseFlags reports a wrong argument the same way as any other start failure.
func parseFlags() {
	flag.CommandLine.Init(os.Args[0], flag.ContinueOnError)
	err := flag.CommandLine.Parse(os.Args[1:])
	if errors.Is(err, flag.ErrHelp) {
		os.Exit(0)
	}
	if err == nil && flag.NArg() != 0 {
		err = errors.New("unexpected argument: " + strings.Join(flag.Args(), " "))
	}
	if err != nil {
		refuseStart(wantsBrowser(), "неверный параметр запуска: "+err.Error())
	}
}

// wantsBrowser is for failures before the flags are known: a start without a
// browser has nobody in front of the screen to answer a dialog.
func wantsBrowser() bool {
	return !slices.Contains(os.Args, "--open=false") && !slices.Contains(os.Args, "-open=false")
}
