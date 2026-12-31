//go:build windows

package ownedcmd

import (
	"os"
	"os/exec"
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Windows has no parent-death signal; a Job Object does the same. Every
// owned child goes into one job, made the first time and never closed, with
// JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE: when this process ends, by any means
// (a crash, os.Exit, Task Manager), Windows closes its handles, the job's
// last handle goes, and Windows kills everything in the job, the children
// and what they started since, which inherit the job. A child is
// added just after it starts, so something it starts in that moment escapes;
// the go command and the desktop helpers start nothing that soon.

func own(*exec.Cmd) {}

var job = sync.OnceValues(func() (windows.Handle, error) {
	handle, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		return 0, err
	}
	var limits windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION
	limits.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
	if _, err := windows.SetInformationJobObject(handle, windows.JobObjectExtendedLimitInformation, uintptr(unsafe.Pointer(&limits)), uint32(unsafe.Sizeof(limits))); err != nil {
		windows.CloseHandle(handle)
		return 0, err
	}
	return handle, nil
})

func adopt(p *os.Process) error {
	if p == nil {
		return nil
	}
	handle, err := job()
	if err != nil {
		return err
	}
	process, err := windows.OpenProcess(windows.PROCESS_SET_QUOTA|windows.PROCESS_TERMINATE, false, uint32(p.Pid))
	if err != nil {
		return err
	}
	defer windows.CloseHandle(process)
	return windows.AssignProcessToJobObject(handle, process)
}
