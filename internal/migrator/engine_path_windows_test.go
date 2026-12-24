package migrator

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEngineOutsideCodePageRunsFromPrivatePlainCopy(t *testing.T) {
	data, err := os.ReadFile(os.Args[0])
	if err != nil {
		t.Fatal(err)
	}
	folder := filepath.Join(t.TempDir(), "Почта 日本")
	if err := os.Mkdir(folder, 0o700); err != nil {
		t.Fatal(err)
	}
	program := filepath.Join(folder, "imapsync.exe")
	if err := os.WriteFile(program, data, 0o700); err != nil {
		t.Fatal(err)
	}
	copied, environment, err := startableEngine(program)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(filepath.Dir(copied)) })
	if copied == program || !plainPath(copied) || len(environment) != 2 || !strings.HasPrefix(environment[0], "TEMP=") {
		t.Fatalf("startableEngine() = %q, %q", copied, environment)
	}
	if again, _, err := startableEngine(program); err != nil || again != copied {
		t.Fatalf("second call = %q, %v, want the same copy", again, err)
	}
	t.Setenv("MOVEMAILBOX_FAKE_IMAPSYNC", "2.314")
	if version, err := (ImapsyncEngine{Binary: program}).CheckVersion(context.Background()); err != nil || version != "2.314" {
		t.Fatalf("CheckVersion() = %q, %v", version, err)
	}
}
