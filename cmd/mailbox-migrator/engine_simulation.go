//go:build simulation

package main

import (
	"flag"

	"github.com/Anton-Babaskin/MoveMailbox/internal/migrator"
)

// Test build only: recovery drills need transfers without any mail server.
func simulationFlag(flags *flag.FlagSet, fallback bool) *bool {
	return flags.Bool("demo", fallback, "simulate transfers without mail servers (test build)")
}

func selectEngine(binary string, simulated bool) migrator.Engine {
	if simulated {
		return migrator.DemoEngine{}
	}
	return migrator.ImapsyncEngine{Binary: binary}
}

func checkSimulation(func(string) string) error { return nil }
