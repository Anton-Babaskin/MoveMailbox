package main

import (
	"context"
	"encoding/json"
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
	const health = `{"product":%q,"status":"ok","engine":%q,"execution":%q}`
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

	demo := exec.Command(binary, "--demo", "--addr="+address, "--database=off", "--open=false")
	demo.Env = environment
	if err := demo.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = demo.Process.Kill(); _ = demo.Wait() }()
	deadline := time.Now().Add(20 * time.Second)
	for {
		if instance, found := findInstance("http://" + address); found {
			encoded, _ := json.Marshal(instance)
			if instance.Engine != "demo" {
				t.Fatalf("demo reports %s", encoded)
			}
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("demo did not start")
		}
		time.Sleep(20 * time.Millisecond)
	}
	if output := run(missing); !strings.Contains(output, "в другом режиме (демо") || strings.Contains(output, "запущен:") {
		t.Fatalf("real start beside demo: %s", output)
	}
}
