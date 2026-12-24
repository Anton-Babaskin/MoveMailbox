package migrator

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

const engineCopyPrefix = "MoveMailbox-engine-"

// The Windows build of imapsync finds itself and its temporary directory through
// the legacy code page. It exits at once when either path has characters outside
// it, for example C:\Users\Иван on an English system.
var engineCopies = struct {
	mu   sync.Mutex
	made map[string]engineCopy
}{made: make(map[string]engineCopy)}

type engineCopy struct {
	directory string
	size      int64
	modified  time.Time
}

func plainPath(path string) bool {
	return !strings.ContainsFunc(path, func(r rune) bool { return r > 126 })
}

// startableEngine returns a path imapsync can start from and the environment it
// needs. Ordinary paths are used as they are; otherwise the program is copied to
// a new directory that only this user can open.
func startableEngine(binary string) (string, []string, error) {
	if plainPath(binary) && plainPath(os.TempDir()) {
		return binary, nil, nil
	}
	info, err := os.Stat(binary)
	if err != nil {
		return "", nil, err
	}
	engineCopies.mu.Lock()
	defer engineCopies.mu.Unlock()
	made, ok := engineCopies.made[binary]
	program := filepath.Join(made.directory, "imapsync.exe")
	if copied, err := os.Stat(program); !ok || err != nil || copied.Size() != info.Size() || made.size != info.Size() || !made.modified.Equal(info.ModTime()) {
		directory, err := newPrivateDirectory()
		if err != nil {
			return "", nil, fmt.Errorf("подготовка папки для imapsync: %w", err)
		}
		program = filepath.Join(directory, "imapsync.exe")
		if err := copyFile(binary, program); err != nil {
			_ = os.RemoveAll(directory)
			return "", nil, fmt.Errorf("копирование imapsync: %w", err)
		}
		made = engineCopy{directory: directory, size: info.Size(), modified: info.ModTime()}
		engineCopies.made[binary] = made
	}
	return program, []string{"TEMP=" + made.directory, "TMP=" + made.directory}, nil
}

func newPrivateDirectory() (string, error) {
	parent, err := windows.KnownFolderPath(windows.FOLDERID_ProgramData, 0)
	if err != nil {
		return "", err
	}
	if !plainPath(parent) {
		return "", errors.New("системная папка ProgramData недоступна движку")
	}
	// Copies left by earlier starts. Files of other users or of a running engine
	// cannot be removed and are skipped.
	if old, err := filepath.Glob(filepath.Join(parent, engineCopyPrefix+"*")); err == nil {
		for _, directory := range old {
			if info, err := os.Stat(directory); err == nil && time.Since(info.ModTime()) > 48*time.Hour {
				_ = os.RemoveAll(directory)
			}
		}
	}
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return "", err
	}
	// Protected list: ProgramData would otherwise let every user add files here.
	descriptor, err := windows.SecurityDescriptorFromString("D:P(A;OICI;FA;;;" + user.User.Sid.String() + ")(A;OICI;FA;;;SY)")
	if err != nil {
		return "", err
	}
	random := make([]byte, 12)
	if _, err := rand.Read(random); err != nil {
		return "", err
	}
	directory := filepath.Join(parent, engineCopyPrefix+hex.EncodeToString(random))
	name, err := windows.UTF16PtrFromString(directory)
	if err != nil {
		return "", err
	}
	attributes := windows.SecurityAttributes{SecurityDescriptor: descriptor}
	attributes.Length = uint32(unsafe.Sizeof(attributes))
	// Fails if the name exists, so a prepared directory can never be adopted.
	if err := windows.CreateDirectory(name, &attributes); err != nil {
		return "", err
	}
	return directory, nil
}

func copyFile(source, target string) error {
	input, err := os.Open(source)
	if err != nil {
		return err
	}
	defer input.Close()
	output, err := os.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o700)
	if err != nil {
		return err
	}
	_, err = io.Copy(output, input)
	return errors.Join(err, output.Close())
}
