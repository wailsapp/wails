package projecthost

import (
	"os"
	"os/exec"
	"path/filepath"
)

// Detach starts wails3 with args and leaves it running once this process exits. It
// shares this process's terminal, because nothing here is left to read its output.
func (c Command) Detach(dir string, args ...string) error {
	cmd := exec.Command(c.Path, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "PATH="+filepath.Dir(c.Path)+string(os.PathListSeparator)+os.Getenv("PATH"))
	cmd.Env = append(cmd.Env, c.Env...)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}
