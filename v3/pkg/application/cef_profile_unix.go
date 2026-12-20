//go:build cef && !server && (darwin || linux)

package application

import (
	"errors"
	"os"
	"syscall"
)

// lockCefProfile takes an exclusive lock on path. busy reports that another
// process holds it.
func lockCefProfile(path string) (lock *os.File, busy bool, err error) {
	// os.OpenFile sets close-on-exec, so the CEF subprocesses do not inherit
	// the lock and cannot hold it after this process has gone.
	file, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return nil, false, err
	}
	for {
		err = syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
		if !errors.Is(err, syscall.EINTR) {
			break
		}
	}
	if err != nil {
		_ = file.Close()
		return nil, errors.Is(err, syscall.EWOULDBLOCK), err
	}
	return file, false, nil
}
