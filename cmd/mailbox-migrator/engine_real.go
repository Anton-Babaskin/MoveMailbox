//go:build !simulation

package main

import (
	"errors"
	"flag"
	"strconv"
	"strings"

	"github.com/Anton-Babaskin/MoveMailbox/internal/migrator"
)

// The program people download can only move real mail. The simulated engine used
// by recovery drills exists only in builds made with "-tags simulation".
func simulationFlag(*flag.FlagSet, bool) *bool { return new(bool) }

func selectEngine(binary string, _ bool) migrator.Engine {
	return migrator.ImapsyncEngine{Binary: binary}
}

// A leftover setting that asked for a simulation must not turn into a real
// transfer without a word.
func checkSimulation(lookup func(string) string) error {
	for _, name := range []string{"MOVEMAILBOX_DEMO", "MM_DEMO"} {
		if on, _ := strconv.ParseBool(strings.TrimSpace(lookup(name))); on {
			return errors.New("invalid " + name + ": this program has no simulation, it only moves real mail; remove the setting")
		}
	}
	return nil
}
