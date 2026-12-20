//go:build cef && !server && windows

package application

import (
	"errors"
	"os"

	"golang.org/x/sys/windows"
)

// lockCefProfile takes an exclusive lock on path. busy reports that another
// process holds it.
func lockCefProfile(path string) (lock *os.File, busy bool, err error) {
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return nil, false, err
	}
	// A share mode of 0 refuses every other open of the file while this handle
	// exists. The handle is not inheritable, so the CEF subprocesses cannot
	// hold it after this process has gone.
	handle, err := windows.CreateFile(name, windows.GENERIC_READ|windows.GENERIC_WRITE, 0, nil,
		windows.OPEN_ALWAYS, windows.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		return nil, errors.Is(err, windows.ERROR_SHARING_VIOLATION), err
	}
	return os.NewFile(uintptr(handle), path), false, nil
}
