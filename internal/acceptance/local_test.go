// Package acceptance drives a built MoveMailbox through its HTTP API with a real
// imapsync and disposable in-memory mailboxes. Everything stays on loopback.
package acceptance

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
	"github.com/emersion/go-imap/v2/imapserver"
	"github.com/emersion/go-imap/v2/imapserver/imapmemserver"
)

const (
	sourceSecret   = "synthetic-source-secret"
	receiverSecret = "synthetic-destination-secret"
)

type mail struct {
	folder, subject, body string
	flags                 []imap.Flag
	date                  time.Time
}

type mailbox struct {
	port    int
	user    string
	secret  string
	appends atomic.Int64
	slow    atomic.Bool
}

type countingSession struct {
	*imapmemserver.UserSession
	box *mailbox
}

func (session countingSession) Append(name string, r imap.LiteralReader, options *imap.AppendOptions) (*imap.AppendData, error) {
	if session.box.slow.Load() {
		time.Sleep(150 * time.Millisecond)
	}
	data, err := session.UserSession.Append(name, r, options)
	if err == nil {
		session.box.appends.Add(1)
	}
	return data, err
}

func startMailbox(t *testing.T, user, secret string) *mailbox {
	t.Helper()
	account := imapmemserver.NewUser(user, secret)
	if err := account.Create("INBOX", nil); err != nil {
		t.Fatal(err)
	}
	box := &mailbox{user: user, secret: secret}
	server := imapserver.New(&imapserver.Options{
		NewSession: func(*imapserver.Conn) (imapserver.Session, *imapserver.GreetingData, error) {
			return countingSession{imapmemserver.NewUserSession(account), box}, nil, nil
		},
		Caps:         imap.CapSet{imap.CapIMAP4rev1: {}, imap.CapUIDPlus: {}},
		InsecureAuth: true,
		Logger:       log.New(io.Discard, "", 0),
	})
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go func() { _ = server.Serve(listener) }()
	t.Cleanup(func() { _ = server.Close() })
	box.port = listener.Addr().(*net.TCPAddr).Port
	return box
}

func (box *mailbox) client(t *testing.T) *imapclient.Client {
	t.Helper()
	client, err := imapclient.DialInsecure(fmt.Sprintf("127.0.0.1:%d", box.port), nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := client.Login(box.user, box.secret).Wait(); err != nil {
		t.Fatal(err)
	}
	return client
}

func (box *mailbox) fill(t *testing.T, mails []mail) {
	t.Helper()
	client := box.client(t)
	defer client.Close()
	created := map[string]bool{"INBOX": true}
	for index, item := range mails {
		if !created[item.folder] {
			if err := client.Create(item.folder, nil).Wait(); err != nil {
				t.Fatal(err)
			}
			created[item.folder] = true
		}
		raw := fmt.Sprintf("From: a@example.test\r\nTo: b@example.test\r\nSubject: %s\r\nDate: %s\r\nMessage-ID: <%d@example.test>\r\nContent-Type: text/plain; charset=utf-8\r\n\r\n%s\r\n",
			item.subject, item.date.Format(time.RFC1123Z), index, item.body)
		command := client.Append(item.folder, int64(len(raw)), &imap.AppendOptions{Flags: item.flags, Time: item.date})
		if _, err := io.WriteString(command, raw); err != nil {
			t.Fatal(err)
		}
		if err := command.Close(); err != nil {
			t.Fatal(err)
		}
		if _, err := command.Wait(); err != nil {
			t.Fatal(err)
		}
	}
}

// contents describes every message by folder, bytes, flags and internal date.
func (box *mailbox) contents(t *testing.T) []string {
	t.Helper()
	client := box.client(t)
	defer client.Close()
	folders, err := client.List("", "*", nil).Collect()
	if err != nil {
		t.Fatal(err)
	}
	result := []string{}
	for _, folder := range folders {
		selected, err := client.Select(folder.Mailbox, &imap.SelectOptions{ReadOnly: true}).Wait()
		if err != nil {
			t.Fatal(err)
		}
		if selected.NumMessages == 0 {
			continue
		}
		section := &imap.FetchItemBodySection{Peek: true}
		var all imap.SeqSet
		all.AddRange(1, selected.NumMessages)
		messages, err := client.Fetch(all, &imap.FetchOptions{Flags: true, InternalDate: true, BodySection: []*imap.FetchItemBodySection{section}}).Collect()
		if err != nil {
			t.Fatal(err)
		}
		for _, message := range messages {
			flags := []string{}
			for _, flag := range message.Flags {
				if !strings.EqualFold(string(flag), `\Recent`) {
					flags = append(flags, strings.ToLower(string(flag)))
				}
			}
			slices.Sort(flags)
			result = append(result, fmt.Sprintf("%s|%s|%v|%x", folder.Mailbox, message.InternalDate.UTC().Format(time.RFC3339), flags, message.FindBodySection(section)))
		}
	}
	slices.Sort(result)
	return result
}

// settled waits until no more messages arrive and returns their total.
func (box *mailbox) settled(app *application) int64 {
	app.t.Helper()
	last := int64(-1)
	app.wait("imapsync to stop", time.Minute, func() bool {
		previous := last
		last = box.appends.Load()
		time.Sleep(time.Second)
		return previous == last
	})
	return last
}

type application struct {
	t         *testing.T
	arguments []string
	base      string
	command   *exec.Cmd
	output    *bytes.Buffer
}

func (app *application) start() {
	app.t.Helper()
	reserve, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		app.t.Fatal(err)
	}
	address := reserve.Addr().String()
	reserve.Close()
	app.base = "http://" + address
	app.command = exec.Command(app.arguments[0], append(app.arguments[1:], "--addr="+address)...)
	// Only the bundled engine may be used, whatever is installed on the machine.
	for _, item := range os.Environ() {
		name, _, _ := strings.Cut(item, "=")
		if !strings.EqualFold(name, "PATH") && !strings.HasPrefix(name, "MOVEMAILBOX_") && !strings.HasPrefix(name, "PERL") {
			app.command.Env = append(app.command.Env, item)
		}
	}
	app.command.Env = append(app.command.Env, "PATH="+minimalPath())
	app.command.Stdout, app.command.Stderr = app.output, app.output
	if err := app.command.Start(); err != nil {
		app.t.Fatal(err)
	}
	app.wait("start", time.Minute, func() bool {
		var health struct {
			Engine    string `json:"engine"`
			Available bool   `json:"available"`
		}
		return app.call(http.MethodGet, "/api/health", nil, &health) == nil && health.Engine == "imapsync" && health.Available
	})
}

func minimalPath() string {
	if runtime.GOOS == "windows" {
		return filepath.Join(os.Getenv("SystemRoot"), "System32")
	}
	return "/usr/bin:/bin"
}

func (app *application) stop() {
	if app.command == nil || app.command.Process == nil {
		return
	}
	_ = app.command.Process.Kill()
	_ = app.command.Wait()
}

func (app *application) wait(what string, limit time.Duration, done func() bool) {
	app.t.Helper()
	for deadline := time.Now().Add(limit); !done(); time.Sleep(50 * time.Millisecond) {
		if time.Now().After(deadline) {
			app.t.Fatalf("timed out waiting for %s", what)
		}
	}
}

func (app *application) call(method, path string, body, target any) error {
	payload, err := json.Marshal(body)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, method, app.base+path, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	request.Header.Set("Content-Type", "application/json")
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	data, err := io.ReadAll(response.Body)
	if err != nil {
		return err
	}
	if response.StatusCode >= 300 {
		return fmt.Errorf("%s %s: %d %s", method, path, response.StatusCode, data)
	}
	return json.Unmarshal(data, target)
}

type job struct {
	ID, Status, Error, Engine string
	Transferred               int64
	RecentEvents              []struct{ Message string }
}

func endpoint(box *mailbox) map[string]any {
	return map[string]any{"host": "127.0.0.1", "port": box.port, "security": "plain", "username": box.user, "password": box.secret}
}

func (app *application) transfer(source, destination *mailbox) string {
	app.t.Helper()
	var started job
	if err := app.call(http.MethodPost, "/api/jobs", map[string]any{
		"source": endpoint(source), "destination": endpoint(destination),
		"options": map[string]any{"syncFlags": true, "preserveDates": true},
	}, &started); err != nil {
		app.t.Fatal(err)
	}
	return started.ID
}

func (app *application) finish(id, status string) job {
	app.t.Helper()
	var current job
	app.wait("job "+status, 3*time.Minute, func() bool {
		if err := app.call(http.MethodGet, "/api/jobs/"+id, nil, &current); err != nil {
			app.t.Fatal(err)
		}
		return slices.Contains([]string{"completed", "failed", "cancelled"}, current.Status)
	})
	if current.Status != status {
		for _, event := range current.RecentEvents {
			app.t.Log(event.Message)
		}
		app.t.Fatalf("job = %s (%s), want %s", current.Status, current.Error, status)
	}
	return current
}

func TestLocalTransferWithRealImapsync(t *testing.T) {
	binary := os.Getenv("MOVEMAILBOX_ACCEPTANCE_BINARY")
	if binary == "" {
		t.Skip("set MOVEMAILBOX_ACCEPTANCE_BINARY to an unpacked application with its engine directory")
	}
	if !filepath.IsAbs(binary) {
		t.Fatal("MOVEMAILBOX_ACCEPTANCE_BINARY must be an absolute path")
	}
	directory := t.TempDir()
	app := &application{t: t, output: &bytes.Buffer{}, arguments: []string{binary, "--open=false", "--database=" + filepath.Join(directory, "history.db")}}
	defer func() {
		app.stop()
		if t.Failed() {
			t.Logf("application log:\n%s", app.output)
		}
	}()
	app.start()

	date := time.Date(2024, 2, 29, 10, 30, 0, 0, time.UTC)
	mails := []mail{
		{"INBOX", "plain", "hello", []imap.Flag{imap.FlagSeen}, date},
		{"INBOX", "unread", "второе письмо", nil, date.Add(time.Hour)},
		{"INBOX", "large", strings.Repeat("0123456789abcdef\r\n", 40_000), []imap.Flag{imap.FlagFlagged}, date.Add(2 * time.Hour)},
		{"Archive", "answered", "old", []imap.Flag{imap.FlagSeen, imap.FlagAnswered}, date.AddDate(-3, 0, 0)},
		{"Archive/Проекты", "nested", "cyrillic folder", []imap.Flag{imap.FlagSeen}, date.AddDate(-1, 0, 0)},
	}
	source, destination := startMailbox(t, "source@example.test", sourceSecret), startMailbox(t, "destination@example.test", receiverSecret)
	source.fill(t, mails)
	original := source.contents(t)

	for _, side := range []*mailbox{source, destination} {
		var answer map[string]any
		if err := app.call(http.MethodPost, "/api/connections/test", endpoint(side), &answer); err != nil {
			t.Fatal(err)
		}
	}
	first := app.finish(app.transfer(source, destination), "completed")
	if first.Transferred != int64(len(mails)) || first.Engine != "imapsync" {
		t.Errorf("first transfer = %d messages by %q, want %d by imapsync", first.Transferred, first.Engine, len(mails))
	}
	if copied := destination.contents(t); !slices.Equal(copied, original) {
		t.Fatalf("destination differs from source: %d and %d messages", len(copied), len(original))
	}
	if repeat := app.finish(app.transfer(source, destination), "completed"); repeat.Transferred != 0 || destination.appends.Load() != int64(len(mails)) {
		t.Fatalf("repeat copied %d messages, destination received %d in total", repeat.Transferred, destination.appends.Load())
	}

	// Cancel in the middle, then finish the same transfer without duplicates.
	many := make([]mail, 60)
	for index := range many {
		many[index] = mail{"INBOX", fmt.Sprintf("message %d", index), fmt.Sprintf("body %d", index), []imap.Flag{imap.FlagSeen}, date.Add(time.Duration(index) * time.Minute)}
	}
	bulk, receiver := startMailbox(t, "source@example.test", sourceSecret), startMailbox(t, "destination@example.test", receiverSecret)
	bulk.fill(t, many)
	receiver.slow.Store(true)
	cancelled := app.transfer(bulk, receiver)
	app.wait("first copied messages", time.Minute, func() bool { return receiver.appends.Load() >= 3 })
	var accepted map[string]any
	if err := app.call(http.MethodPost, "/api/jobs/"+cancelled+"/cancel", map[string]any{}, &accepted); err != nil {
		t.Fatal(err)
	}
	app.finish(cancelled, "cancelled")
	stopped := receiver.settled(app)
	if stopped >= int64(len(many)) {
		t.Fatal("cancellation did not interrupt the transfer")
	}

	// Kill the application during a transfer: history survives, the interrupted
	// job is reported as failed and a new run completes the copy.
	interrupted := app.transfer(bulk, receiver)
	app.wait("more copied messages", time.Minute, func() bool { return receiver.appends.Load() >= stopped+3 })
	app.stop()
	if copied := receiver.settled(app); copied >= int64(len(many)) {
		t.Fatal("imapsync went on copying after the application was killed")
	}
	app.start()
	app.finish(first.ID, "completed")
	app.finish(cancelled, "cancelled")
	app.finish(interrupted, "failed")
	receiver.slow.Store(false)
	app.finish(app.transfer(bulk, receiver), "completed")
	if got, want := receiver.contents(t), bulk.contents(t); !slices.Equal(got, want) {
		t.Fatalf("after interruptions destination has %d messages, want the %d source ones exactly once", len(got), len(want))
	}
	if after := source.contents(t); !slices.Equal(after, original) {
		t.Fatal("source mailbox changed")
	}

	app.stop()
	files, err := os.ReadDir(directory)
	if err != nil {
		t.Fatal(err)
	}
	exposed := app.output.String()
	for _, file := range files {
		data, err := os.ReadFile(filepath.Join(directory, file.Name()))
		if err != nil {
			t.Fatal(err)
		}
		exposed += string(data)
	}
	for _, secret := range []string{sourceSecret, receiverSecret} {
		if strings.Contains(exposed, secret) {
			t.Fatal("a mailbox password was written to history or logs")
		}
	}
}
