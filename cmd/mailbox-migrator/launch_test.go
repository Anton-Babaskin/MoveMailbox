package main

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestAcquireListenerReusesOnlyTheSameMode(t *testing.T) {
	const health = `{"product":%q,"status":"ok","engine":%q,"execution":%q,"available":true}`
	for _, test := range []struct {
		name, body, requested string
		reused                bool
	}{
		{"demo opens demo", fmt.Sprintf(health, "movemailbox", "demo", "in-process"), "demo", true},
		{"real opens real", fmt.Sprintf(health, "movemailbox", "imapsync", "in-process"), "imapsync", true},
		{"real never opens demo", fmt.Sprintf(health, "movemailbox", "demo", "in-process"), "imapsync", false},
		{"demo never opens real", fmt.Sprintf(health, "movemailbox", "imapsync", "in-process"), "demo", false},
		{"legacy product in demo", fmt.Sprintf(health, "mailbox-migrator", "demo", "in-process"), "imapsync", false},
		{"unknown engine", fmt.Sprintf(health, "movemailbox", "other", "in-process"), "imapsync", false},
		{"engine not ready", `{"product":"movemailbox","status":"ok","engine":"imapsync","execution":"in-process","available":false}`, "imapsync", false},
		{"readiness unknown", `{"product":"movemailbox","status":"ok","engine":"imapsync","execution":"in-process"}`, "imapsync", false},
		{"missing mode", `{"product":"movemailbox","status":"ok"}`, "imapsync", false},
		{"hosted instance", fmt.Sprintf(health, "movemailbox", "imapsync", "remote-worker"), "imapsync", false},
		{"public instance requested", fmt.Sprintf(health, "movemailbox", "imapsync", "in-process"), "", false},
	} {
		t.Run(test.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { io.WriteString(w, test.body) }))
			defer server.Close()
			listener, url, reused, err := acquireListener(server.Listener.Addr().String(), true, test.requested)
			if listener != nil {
				listener.Close()
				t.Fatal("a second instance was started beside a running one")
			}
			if reused != test.reused || (err == nil) != test.reused || url != server.URL {
				t.Fatalf("reused = %v, url = %q, error = %v, want reused %v", reused, url, err, test.reused)
			}
		})
	}
}

// Runs the real program: only this proves the order of checks in main.
func TestLaunchRefusesUnsafeStart(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "movemailbox-test.exe")
	if output, err := exec.Command("go", "build", "-o", binary, ".").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, output)
	}
	environment := make([]string, 0)
	for _, item := range os.Environ() {
		if !strings.HasPrefix(item, "MOVEMAILBOX_") && !strings.HasPrefix(item, "MM_") {
			environment = append(environment, item)
		}
	}
	reserve, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := reserve.Addr().String()
	reserve.Close()
	missing := "--imapsync=" + filepath.Join(t.TempDir(), "missing-imapsync")
	run := func(arguments ...string) string {
		t.Helper()
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		command := exec.CommandContext(ctx, binary, append([]string{"--addr=" + address, "--database=off", "--open=true"}, arguments...)...)
		command.Env = environment
		output, err := command.CombinedOutput()
		if ctx.Err() != nil || err == nil {
			t.Fatalf("%v must exit with an error, got %v\n%s", arguments, err, output)
		}
		return string(output)
	}

	if output := run(missing); !strings.Contains(output, "настоящий перенос недоступен") || strings.Contains(output, "запущен:") {
		t.Fatalf("missing imapsync: %s", output)
	}

	// An instance started without a browser keeps running, but must not be
	// reported as ready or opened by a later start.
	serve := func(arguments ...string) (runningInstance, func()) {
		t.Helper()
		server := exec.Command(binary, append([]string{"--addr=" + address, "--database=off", "--open=false"}, arguments...)...)
		server.Env = environment
		if err := server.Start(); err != nil {
			t.Fatal(err)
		}
		stop := func() { _ = server.Process.Kill(); _ = server.Wait() }
		for deadline := time.Now().Add(20 * time.Second); ; time.Sleep(20 * time.Millisecond) {
			if instance, found := findInstance("http://" + address); found {
				return instance, stop
			}
			if time.Now().After(deadline) {
				stop()
				t.Fatal("server did not start")
			}
		}
	}
	// This very program exists and is executable, yet is not imapsync.
	unusable := "--imapsync=" + binary
	instance, stop := serve(unusable)
	if instance.Available {
		t.Error("an unusable program was reported as ready")
	}
	if output := run(unusable); !strings.Contains(output, "imapsync в нём не готов") {
		t.Errorf("start beside an instance without imapsync: %s", output)
	}
	stop()

	// The shipped program cannot simulate, and does not start a real transfer
	// for someone who asked for a simulation.
	if output := run("--demo"); !strings.Contains(output, "not defined: -demo") || strings.Contains(output, "запущен:") {
		t.Errorf("shipped program with --demo: %s", output)
	}
	shipped := binary
	binary = filepath.Join(t.TempDir(), "movemailbox-simulation.exe")
	if output, err := exec.Command("go", "build", "-tags=simulation", "-o", binary, ".").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, output)
	}
	instance, stop = serve("--demo")
	binary = shipped
	defer stop()
	if instance.Engine != "demo" {
		t.Fatalf("demo reports %+v", instance)
	}
	if output := run(missing); !strings.Contains(output, "в другом режиме (демо") || strings.Contains(output, "запущен:") {
		t.Fatalf("real start beside demo: %s", output)
	}
}
