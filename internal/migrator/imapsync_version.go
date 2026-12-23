package migrator

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
)

// Oldest imapsync release exercised with the options and exit codes used here.
const (
	minimumImapsyncMajor = 2
	minimumImapsyncMinor = 314
)

var imapsyncVersionPattern = regexp.MustCompile(`^([0-9]{1,4})\.([0-9]{1,6})$`)

// CheckVersion runs the configured imapsync without any server or credentials
// and rejects a missing, broken or untested program.
func (e ImapsyncEngine) CheckVersion(ctx context.Context) (string, error) {
	binary, err := e.resolveBinary()
	if err != nil {
		return "", err
	}
	cmd := exec.CommandContext(ctx, binary, "--version")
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
