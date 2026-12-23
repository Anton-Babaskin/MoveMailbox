package main

import (
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/Anton-Babaskin/MoveMailbox/internal/filelock"
)

// The test binary stands in for a slow imapsync and for the browser launcher.
func TestMain(m *testing.M) {
	if log := os.Getenv("MOVEMAILBOX_FAKE_TOOLS"); log != "" {
		switch strings.TrimSuffix(filepath.Base(os.Args[0]), ".exe") {
		case "open", "xdg-open":
			file, err := os.OpenFile(log, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
			if err == nil {
				_, err = fmt.Fprintln(file, os.Args[1])
			}
			if err != nil {
				os.Exit(1)
			}
		default:
			time.Sleep(1500 * time.Millisecond) // longer than one health probe
			fmt.Println("2.319")
		}
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func TestSecondStartWaitsForFirstAndOpensTheSameInstance(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the browser launcher cannot be replaced through PATH")
	}
	directory := t.TempDir()
	binary := filepath.Join(directory, "movemailbox")
	if output, err := exec.Command("go", "build", "-o", binary, ".").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, output)
	}
	self, err := filepath.Abs(os.Args[0])
	if err != nil {
		t.Fatal(err)
	}
	tools := filepath.Join(directory, "tools")
	if err := os.Mkdir(tools, 0o700); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"open", "xdg-open", "imapsync"} {
		if err := os.Symlink(self, filepath.Join(tools, name)); err != nil {
			t.Fatal(err)
		}
	}
	opened := filepath.Join(directory, "opened")
	// The requested port belongs to another program, so the owner uses a free one.
	foreign := httptest.NewServer(http.NotFoundHandler())
	defer foreign.Close()
	start := func() (*exec.Cmd, *strings.Builder) {
		t.Helper()
		output := &strings.Builder{}
		command := exec.Command(binary, "--open=true", "--addr="+foreign.Listener.Addr().String(), "--database="+filepath.Join(directory, "history.db"))
		command.Env = []string{"PATH=" + tools, "HOME=" + directory, "MOVEMAILBOX_FAKE_TOOLS=" + opened}
		command.Stdout, command.Stderr = output, output
		if err := command.Start(); err != nil {
			t.Fatal(err)
		}
		return command, output
	}
	// Either process may win the claim; exactly one must stay, the other must
	// open its address and exit successfully.
	type exit struct {
		index int
		err   error
	}
	exits := make(chan exit, 2)
	var commands [2]*exec.Cmd
	var outputs [2]*strings.Builder
	for index := range commands {
		commands[index], outputs[index] = start()
		go func() { exits <- exit{index, commands[index].Wait()} }()
		time.Sleep(230 * time.Millisecond)
	}
	defer func() {
		for _, command := range commands {
			_ = command.Process.Kill()
		}
	}()
	select {
	case done := <-exits:
		if done.err != nil {
			t.Fatalf("redundant start failed: %v\n%s", done.err, outputs[done.index])
		}
	case <-time.After(30 * time.Second):
		t.Fatal("two copies stayed alive")
	}
	var urls []string
	for deadline := time.Now().Add(5 * time.Second); len(urls) < 2 && time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		data, _ := os.ReadFile(opened)
		urls = strings.Fields(string(data))
	}
	if len(urls) != 2 || urls[0] != urls[1] {
		t.Fatalf("opened %q, want one address twice", urls)
	}
	if _, found := findInstance(urls[0]); !found {
		t.Fatal("the remaining copy does not answer")
	}
	if strings.HasSuffix(urls[0], foreign.Listener.Addr().String()) {
		t.Fatal("the foreign program was opened")
	}
}

func TestHistoryClaim(t *testing.T) {
	database := filepath.Join(t.TempDir(), "new directory", "history.db")
	if err := os.MkdirAll(filepath.Dir(database), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ownerAddressFile(database), []byte("http://127.0.0.1:1"), 0o600); err != nil {
		t.Fatal(err)
	}
	claim, err := claimHistory(database)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(ownerAddressFile(database)); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("an address left by a crashed owner was kept")
	}
	if _, err := claimHistory(database); !errors.Is(err, filelock.ErrLocked) {
		t.Fatalf("second claim error = %v, want ErrLocked", err)
	}

	// An owner that never answers, or answers from elsewhere, is not replaced.
	silent, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer silent.Close()
	for _, address := range []string{"http://" + silent.Addr().String(), "http://203.0.113.1:80", "file:///etc/hosts", "%"} {
		claim.announce(address)
		if _, err := waitForOwner(database, "imapsync", 0); err == nil || !strings.Contains(err.Error(), "не отвечает") {
			t.Errorf("address %q: error = %v", address, err)
		}
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		io.WriteString(w, `{"product":"movemailbox","status":"ok","engine":"imapsync","execution":"in-process","available":true}`)
	}))
	defer server.Close()
	claim.announce(server.URL)
	if url, err := waitForOwner(database, "imapsync", 0); err != nil || url != server.URL {
		t.Fatalf("waitForOwner() = %q, %v", url, err)
	}
	if _, err := waitForOwner(database, "demo", 0); err == nil {
		t.Fatal("an owner in another mode was opened")
	}
	claim.release()
	again, err := claimHistory(database)
	if err != nil {
		t.Fatalf("claim was not released: %v", err)
	}
	again.release()
}
