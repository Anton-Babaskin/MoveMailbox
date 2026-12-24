//go:build !windows

package main

import (
	"context"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// A double click gives the program no console: the reason of a failure must
// reach a dialog, and a running program is closed from its page.
func TestStartWithoutConsole(t *testing.T) {
	directory := t.TempDir()
	binary := filepath.Join(directory, "movemailbox-test")
	if output, err := exec.Command("go", "build", "-o", binary, ".").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, output)
	}
	// Stand-ins for the system tools record what the user would see.
	tools := filepath.Join(directory, "tools")
	if err := os.Mkdir(tools, 0o700); err != nil {
		t.Fatal(err)
	}
	shown, opened := filepath.Join(directory, "shown"), filepath.Join(directory, "opened")
	for name, target := range map[string]string{"osascript": shown, "zenity": shown, "open": opened, "xdg-open": opened} {
		script := "#!/bin/sh\nprintf '%s\\n' \"$@\" > '" + target + ".part' && mv '" + target + ".part' '" + target + "'\n"
		if err := os.WriteFile(filepath.Join(tools, name), []byte(script), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	engine := filepath.Join(directory, "imapsync")
	if err := os.WriteFile(engine, []byte("#!/bin/sh\necho 2.314\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	reserve, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := reserve.Addr().String()
	reserve.Close()
	start := func(arguments ...string) *exec.Cmd {
		t.Helper()
		// Output is left unset: the program gets the null device, as from a desktop.
		command := exec.Command(binary, append([]string{"--addr=" + address, "--database=" + filepath.Join(directory, "history.db")}, arguments...)...)
		command.Env = []string{"PATH=" + tools + ":/usr/bin:/bin", "HOME=" + directory}
		if err := command.Start(); err != nil {
			t.Fatal(err)
		}
		return command
	}
	finish := func(command *exec.Cmd) error {
		t.Helper()
		done := make(chan error, 1)
		go func() { done <- command.Wait() }()
		select {
		case err := <-done:
			return err
		case <-time.After(30 * time.Second):
			_ = command.Process.Kill()
			t.Fatal("the program did not exit")
			return nil
		}
	}

	if finish(start("--imapsync="+filepath.Join(directory, "missing"))) == nil {
		t.Fatal("a start without an engine must fail")
	}
	message, err := os.ReadFile(shown)
	if err != nil || !strings.Contains(string(message), "настоящий перенос недоступен") || !strings.Contains(string(message), "movemailbox.log") {
		t.Fatalf("dialog = %q, %v", message, err)
	}

	running := start("--imapsync=" + engine)
	defer func() { _ = running.Process.Kill() }()
	for deadline := time.Now().Add(20 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		if data, err := os.ReadFile(opened); err == nil {
			if string(data) != "http://"+address+"\n" {
				t.Fatalf("opened %q", data)
			}
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the browser was not opened")
		}
	}
	quit := func(origin string) int {
		t.Helper()
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		request, err := http.NewRequestWithContext(ctx, http.MethodPost, "http://"+address+"/api/quit", strings.NewReader("{}"))
		if err != nil {
			t.Fatal(err)
		}
		request.Header.Set("Content-Type", "application/json")
		request.Header.Set("Origin", origin)
		response, err := http.DefaultClient.Do(request)
		if err != nil {
			t.Fatal(err)
		}
		defer response.Body.Close()
		_, _ = io.Copy(io.Discard, response.Body)
		return response.StatusCode
	}
	if status := quit("https://example.test"); status != http.StatusForbidden {
		t.Fatalf("another site closed the program: %d", status)
	}
	if status := quit("http://" + address); status != http.StatusAccepted {
		t.Fatalf("quit = %d", status)
	}
	if err := finish(running); err != nil {
		t.Fatalf("exit after quit: %v", err)
	}
	if _, err := os.Stat(filepath.Join(directory, "history.db.address")); !os.IsNotExist(err) {
		t.Fatalf("address file left behind: %v", err)
	}
}
