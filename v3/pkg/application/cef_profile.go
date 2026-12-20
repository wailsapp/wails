//go:build cef && (darwin || windows || linux)

package application

import (
	"fmt"
	"os"
	"path/filepath"
)

// cefProfileLimit is how many copies of an application can each have a profile
// directory of their own. It only stops the search from running forever.
const cefProfileLimit = 100

// cefProfileLock keeps the profile lock open. The operating system drops the
// lock when the process ends, however it ends, so nothing has to release it.
var cefProfileLock *os.File

// claimCefProfile returns a profile directory that no other running copy of the
// application uses.
//
// Chromium allows one process for each profile directory. When a second one is
// started on it, Chromium passes the launch to the first process and the second
// fails to initialise. The system webviews have no such limit, so a CEF build
// must not have one either. The first copy gets base. While it runs, the next
// copy gets base-2, and so on. Directories are used again, so storage does not
// grow with each launch, but copies that run at the same time do not share
// cookies or local storage.
func claimCefProfile(base string) (string, *os.File, error) {
	for n := 1; n <= cefProfileLimit; n++ {
		dir := base
		if n > 1 {
			dir = fmt.Sprintf("%s-%d", base, n)
		}
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return "", nil, err
		}
		lock, busy, err := lockCefProfile(filepath.Join(dir, "wails.lock"))
		if busy {
			continue
		}
		if err != nil {
			// Some network file systems have no locks. One copy still works
			// there, so the application starts without the protection.
			return dir, nil, nil
		}
		return dir, lock, nil
	}
	return "", nil, fmt.Errorf("cef: %d copies of this application are already running", cefProfileLimit)
}
