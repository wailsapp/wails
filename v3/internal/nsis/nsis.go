// Package nsis finds the NSIS compiler where its Windows installer leaves it.
package nsis

import (
	"os"
	"os/exec"
	"path/filepath"
)

// Folder is where makensis is when it is installed but not on PATH, or "" otherwise.
// winget install NSIS.NSIS leaves it like that, and it can then be found but not run.
func Folder() string {
	if _, err := exec.LookPath("makensis"); err == nil {
		return ""
	}
	for _, name := range []string{"ProgramFiles(x86)", "ProgramFiles"} {
		base := os.Getenv(name)
		if base == "" {
			continue
		}
		folder := filepath.Join(base, "NSIS")
		if _, err := os.Stat(filepath.Join(folder, "makensis.exe")); err == nil {
			return folder
		}
	}
	return ""
}
