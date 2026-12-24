package migrator

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Oldest imapsync release exercised with the options and exit codes used here.
const (
	minimumImapsyncMajor = 2
	minimumImapsyncMinor = 314
)

var imapsyncVersionPattern = regexp.MustCompile(`^([0-9]{1,4})\.([0-9]{1,6})$`)

const (
	// The Windows build unpacks itself on the first start, which can be slow.
	imapsyncCheckTimeout = time.Minute
	// A failure is retried soon: the user may be installing the program now.
	imapsyncFailureTTL = 3 * time.Second
)

// imapsyncChecks remembers results by program file, so health probes stay cheap
// and a replaced program is examined again.
var imapsyncChecks = &versionChecks{results: make(map[string]versionCheck)}

type versionCheck struct {
	size     int64
	mode     os.FileMode
	modified time.Time
	checked  time.Time
	usable   bool
}

type versionChecks struct {
	mu      sync.Mutex // also keeps concurrent probes from starting the program twice
	results map[string]versionCheck
}

func (checks *versionChecks) usable(binary string, now func() time.Time) bool {
	info, err := os.Stat(binary)
	if err != nil {
		return false
	}
	checks.mu.Lock()
	defer checks.mu.Unlock()
	last, known := checks.results[binary]
	if known && last.size == info.Size() && last.mode == info.Mode() && last.modified.Equal(info.ModTime()) && (last.usable || now().Sub(last.checked) < imapsyncFailureTTL) {
		return last.usable
	}
	ctx, cancel := context.WithTimeout(context.Background(), imapsyncCheckTimeout)
	defer cancel()
	_, err = runVersionCheck(ctx, binary)
	checks.results[binary] = versionCheck{size: info.Size(), mode: info.Mode(), modified: info.ModTime(), checked: now(), usable: err == nil}
	return err == nil
}

// CheckVersion runs the configured imapsync without any server or credentials
// and rejects a missing, broken or untested program.
func (e ImapsyncEngine) CheckVersion(ctx context.Context) (string, error) {
	binary, err := e.resolveBinary()
	if err != nil {
		return "", err
	}
	return runVersionCheck(ctx, binary)
}

func runVersionCheck(ctx context.Context, binary string) (string, error) {
	program, extra, err := startableEngine(binary)
	if err != nil {
		return "", err
	}
	cmd := exec.CommandContext(ctx, program, "--version")
	cmd.Env = append(os.Environ(), extra...)
	configureProcess(cmd)
	cmd.WaitDelay = processWaitDelay
	output, err := cmd.Output()
	if ctx.Err() != nil {
		return "", fmt.Errorf("%s не ответил на запрос версии: %w", binary, ctx.Err())
	}
	if err != nil {
		return "", fmt.Errorf("%s не запускается: %w", binary, err)
	}
	version := strings.TrimSpace(string(output))
	match := imapsyncVersionPattern.FindStringSubmatch(version)
	if match == nil {
		return "", errors.New(binary + " не сообщил версию imapsync")
	}
	major, _ := strconv.Atoi(match[1])
	minor, _ := strconv.Atoi(match[2])
	if major < minimumImapsyncMajor || (major == minimumImapsyncMajor && minor < minimumImapsyncMinor) {
		return "", fmt.Errorf("imapsync %s слишком старый, нужна версия %d.%d или новее", version, minimumImapsyncMajor, minimumImapsyncMinor)
	}
	return version, nil
}
