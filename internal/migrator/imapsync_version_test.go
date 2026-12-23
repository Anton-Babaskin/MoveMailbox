package migrator

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// The test binary stands in for imapsync, so the check also runs on Windows.
func TestMain(m *testing.M) {
	if output, ok := os.LookupEnv("MOVEMAILBOX_FAKE_IMAPSYNC"); ok {
		if len(os.Args) != 2 || os.Args[1] != "--version" {
			fmt.Fprintf(os.Stderr, "unexpected arguments: %q\n", os.Args[1:])
			os.Exit(3)
		}
		switch output {
		case "exit":
			os.Exit(1)
		case "hang":
			time.Sleep(time.Minute)
		}
		fmt.Print(output)
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func TestCheckVersion(t *testing.T) {
	for _, test := range []struct {
		output, want, wantError string
	}{
		{output: "2.314\n", want: "2.314"},
		{output: "\r\n2.319\r\n\r\n", want: "2.319"},
		{output: "3.1\n", want: "3.1"},
		{output: "2.313\n", wantError: "слишком старый"},
		{output: "1.977\n", wantError: "слишком старый"},
		{output: "", wantError: "не сообщил версию"},
		{output: "some other tool 2.314\n", wantError: "не сообщил версию"},
		{output: "exit", wantError: "не запускается"},
	} {
		t.Run(test.output, func(t *testing.T) {
			t.Setenv("MOVEMAILBOX_FAKE_IMAPSYNC", test.output)
			got, err := (ImapsyncEngine{Binary: os.Args[0]}).CheckVersion(context.Background())
			if test.wantError == "" {
				if err != nil || got != test.want {
					t.Fatalf("CheckVersion() = %q, %v, want %q", got, err, test.want)
				}
			} else if err == nil || !strings.Contains(err.Error(), test.wantError) {
				t.Fatalf("CheckVersion() error = %v, want %q", err, test.wantError)
			}
		})
	}
}

func TestCheckVersionReportsMissingAndHangingProgram(t *testing.T) {
	missing := ImapsyncEngine{Binary: filepath.Join(t.TempDir(), "missing-imapsync")}
	if _, err := missing.CheckVersion(context.Background()); err == nil || !strings.Contains(err.Error(), "не найден") {
		t.Fatalf("missing program: error = %v", err)
	}
	t.Setenv("MOVEMAILBOX_FAKE_IMAPSYNC", "hang")
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	if _, err := (ImapsyncEngine{Binary: os.Args[0]}).CheckVersion(ctx); err == nil || !strings.Contains(err.Error(), "не ответил") {
		t.Fatalf("hanging program: error = %v", err)
	}
}
