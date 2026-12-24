package migrator

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

type ImapsyncEngine struct {
	Binary string

	// TLSConfig is primarily useful for deployments with a private CA. A clone
	// is made for every connection, so callers may safely reuse the engine.
	TLSConfig *tls.Config
}

func (e ImapsyncEngine) Name() string { return "imapsync" }

func (e ImapsyncEngine) binary() string {
	if strings.TrimSpace(e.Binary) == "" {
		return "imapsync"
	}
	return e.Binary
}

// Available reports whether imapsync can really be used: it starts and is a
// supported version. A file that merely exists does not make a transfer possible.
func (e ImapsyncEngine) Available() bool {
	binary, err := e.resolveBinary()
	return err == nil && imapsyncChecks.usable(binary, time.Now)
}

// resolveBinary prefers the engine shipped with the application. Another copy in
// PATH may be older or broken; an explicit path always wins over both.
func (e ImapsyncEngine) resolveBinary() (string, error) {
	name := e.binary()
	if filepath.Base(name) != name {
		if resolved, err := exec.LookPath(name); err == nil {
			return resolved, nil
		}
		return "", fmt.Errorf("исполняемый файл %q не найден", name)
	}
	executable, executableErr := os.Executable()
	if executableErr == nil {
		// The second place is inside MoveMailbox.app on macOS.
		for _, place := range []string{"engine", "../Resources/engine"} {
			if bundled := runnableProgram(filepath.Join(filepath.Dir(executable), place), name); bundled != "" {
				return bundled, nil
			}
		}
	}
	if resolved, err := exec.LookPath(name); err == nil {
		return resolved, nil
	}
	if executableErr == nil {
		if adjacent := runnableProgram(filepath.Dir(executable), name); adjacent != "" {
			return adjacent, nil
		}
	}
	return "", fmt.Errorf("исполняемый файл %q не найден", name)
}

// runnableProgram returns the path only if the file exists and may be executed.
func runnableProgram(directory, name string) string {
	candidates := []string{name}
	if runtime.GOOS == "windows" && filepath.Ext(name) == "" {
		candidates = []string{name + ".exe"}
	}
	for _, candidate := range candidates {
		if path, err := exec.LookPath(filepath.Join(directory, candidate)); err == nil {
			return path
		}
	}
	return ""
}

func (e ImapsyncEngine) TestConnection(ctx context.Context, endpoint Endpoint, emit func(Event)) error {
	if err := endpoint.Validate(); err != nil {
		return err
	}
	if err := testIMAPConnection(ctx, endpoint, e.TLSConfig); err != nil {
		return err
	}
	if emit != nil {
		emit(Event{
			Type:      "log",
			Message:   fmt.Sprintf("Соединение с %s:%d установлено, авторизация успешна", endpoint.Host, endpoint.Port),
			Timestamp: time.Now(),
		})
	}
	return nil
}

func (e ImapsyncEngine) ListFolders(ctx context.Context, endpoint Endpoint) ([]Folder, error) {
	if err := endpoint.Validate(); err != nil {
		return nil, err
	}
	return listIMAPFolders(ctx, endpoint, e.TLSConfig)
}

func (e ImapsyncEngine) Migrate(ctx context.Context, request Request, emit func(Event)) (Result, error) {
	if err := request.Validate(); err != nil {
		return Result{}, err
	}
	binary, err := e.resolveBinary()
	if err != nil {
		return Result{}, errors.New("imapsync не найден; установите его или запустите приложение в Docker")
	}

	program, extra, err := startableEngine(binary)
	if err != nil {
		return Result{}, err
	}
	cmd := exec.CommandContext(ctx, program, buildExecutionArgs(ctx, request)...)
	cmd.Env = imapsyncEnvironment(append(os.Environ(), extra...), request.Source.Password, request.Destination.Password)
	return runImapsyncProcess(ctx, cmd, request, emit)
}

func buildExecutionArgs(ctx context.Context, request Request) []string {
	args := buildArgs(request)
	if budget := transferBudget(ctx); budget > 0 {
		// imapsync checks >= after completing a message. Preserve inclusive
		// admission at the boundary, but stop further copies once it is exceeded.
		threshold := budget
		if threshold < math.MaxInt64 {
			threshold++
		}
		args = append(args, "--exitwhenover", strconv.FormatInt(threshold, 10))
	}
	return args
}

func buildArgs(request Request) []string {
	args := []string{
		"--host1", request.Source.Host,
		"--port1", strconv.Itoa(request.Source.Port),
		"--user1", request.Source.Username,
		"--host2", request.Destination.Host,
		"--port2", strconv.Itoa(request.Destination.Port),
		"--user2", request.Destination.Username,
		"--noreleasecheck",
		"--nolog",
	}
	args = append(args, securityArgs("1", request.Source)...)
	args = append(args, securityArgs("2", request.Destination)...)
	if request.Options.DryRun || request.Options.JustVerbose {
		args = append(args, "--dry")
	}
	if request.Options.JustLogin {
		args = append(args, "--justlogin")
	}
	if request.Options.JustFolderSizes {
		args = append(args, "--justfoldersizes")
	}
	if request.Options.JustFolders {
		args = append(args, "--justfolders")
	}
	if request.Options.PreserveDates {
		args = append(args, "--syncinternaldates")
	}
	if !request.Options.SyncFlags {
		args = append(args, "--noresyncflags")
	}
	for _, folder := range request.Options.Folders {
		args = append(args, "--folder", folder)
	}
	if subfolder := strings.TrimSpace(request.Options.DestinationSubfolder); subfolder != "" {
		args = append(args, "--subfolder2", subfolder)
	}
	if request.Options.StrictMirror {
		args = append(args, "--delete2")
	}
	return args
}

func securityArgs(side string, endpoint Endpoint) []string {
	// imapsync defaults to SSL_VERIFY_NONE. Require both chain and peer-name
	// verification explicitly, including STARTTLS where PeerHost can be lost.
	verified := []string{
		"--sslargs" + side, "SSL_verify_mode=1",
		"--sslargs" + side, "SSL_verifycn_scheme=imap",
		"--sslargs" + side, "SSL_verifycn_name=" + endpoint.Host,
	}
	switch endpoint.Security {
	case SecurityTLS:
		return append([]string{"--ssl" + side, "--notls" + side}, verified...)
	case SecurityStartTLS:
		return append([]string{"--nossl" + side, "--tls" + side}, verified...)
	case SecurityPlain:
		return []string{"--nossl" + side, "--notls" + side}
	default:
		return nil
	}
}

func exitMessage(code int) string {
	switch code {
	case 10, 101, 102:
		return "не удалось подключиться к IMAP-серверу"
	case 12:
		return "ошибка TLS"
	case 16, 161, 162:
		return "ошибка авторизации"
	case 113:
		return "на сервере назначения закончилась квота"
	case 114:
		return "сервер назначения отклонил добавление письма"
	case 115:
		return "не удалось прочитать письмо с источника"
	default:
		return "подробности доступны в журнале задания"
	}
}
