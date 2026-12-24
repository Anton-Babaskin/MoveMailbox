package migrator

import (
	"errors"
	"os"
	"os/exec"
	"sync"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// configureProcess prepares cancellation of cmd. The returned function must be
// called right after a successful Start; it returns a cleanup to run after Wait.
//
// The packaged imapsync starts a second process that does the actual copying.
// Killing only the first one would leave the transfer running after a cancel, so
// both live in a job object. The system also ends the job when MoveMailbox itself
// exits for any reason, because that closes the last handle to it.
func configureProcess(cmd *exec.Cmd) func() (func(), error) {
	var mu sync.Mutex
	var job windows.Handle
	// MoveMailbox itself has no console; without this every start of imapsync
	// would open a black window.
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: windows.CREATE_NO_WINDOW}
	cmd.Cancel = func() error {
		if cmd.Process == nil {
			return os.ErrProcessDone
		}
		mu.Lock()
		defer mu.Unlock()
		if job != 0 {
			return windows.TerminateJobObject(job, 1)
		}
		return processAlreadyDone(cmd.Process.Kill())
	}
	return func() (func(), error) {
		created, err := newKillOnCloseJob()
		if err != nil {
			return nil, err
		}
		process, err := windows.OpenProcess(windows.PROCESS_SET_QUOTA|windows.PROCESS_TERMINATE|windows.SYNCHRONIZE, false, uint32(cmd.Process.Pid))
		if err == nil {
			err = windows.AssignProcessToJobObject(created, process)
			if err != nil {
				// A program that has already ended cannot join and needs no tracking.
				if state, _ := windows.WaitForSingleObject(process, 0); state == windows.WAIT_OBJECT_0 {
					err = nil
				}
			}
			_ = windows.CloseHandle(process)
		}
		if err != nil {
			_ = windows.CloseHandle(created)
			return nil, err
		}
		mu.Lock()
		job = created
		mu.Unlock()
		return func() {
			mu.Lock()
			defer mu.Unlock()
			_ = windows.CloseHandle(job)
			job = 0
		}, nil
	}
}

func newKillOnCloseJob() (windows.Handle, error) {
	job, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		return 0, err
	}
	var limits windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION
	limits.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
	if _, err := windows.SetInformationJobObject(job, windows.JobObjectExtendedLimitInformation, uintptr(unsafe.Pointer(&limits)), uint32(unsafe.Sizeof(limits))); err != nil {
		return 0, errors.Join(err, windows.CloseHandle(job))
	}
	return job, nil
}
