package fileexplorer

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"
)

func OpenFileManager(path string, selectFile bool) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	path = os.ExpandEnv(path)
	path = filepath.Clean(path)
	absPath, err := filepath.Abs(path)
	if err != nil {
		return fmt.Errorf("failed to resolve the absolute path: %w", err)
	}
	path = absPath
	if pathInfo, err := os.Stat(path); err != nil {
		return fmt.Errorf("failed to access the specified path: %w", err)
	} else {
		selectFile = selectFile && !pathInfo.IsDir()
	}

	var (
		ignoreExitCode bool = false
	)

	switch runtime.GOOS {
	case "windows":
		// NOTE: Disabling the exit code check on Windows system. Workaround for explorer.exe
		// exit code handling (https://github.com/microsoft/WSL/issues/6565)
		ignoreExitCode = true
	case "darwin", "linux":
	default:
		return errors.New("unsupported platform: " + runtime.GOOS)
	}

	explorerBin, explorerArgs, err := explorerBinArgs(ctx, path, selectFile)
	if err != nil {
		return fmt.Errorf("failed to determine the file explorer binary: %w", err)
	}

	// Not tied to ctx: a file manager such as Dolphin may be the window itself and keep
	// running, and it must not be killed when the lookup's time is up.
	cmd := exec.Command(explorerBin, explorerArgs...)
	cmd.SysProcAttr = sysProcAttr(path, selectFile)
	cmd.Stdout = nil
	cmd.Stderr = nil

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("failed to open the file explorer: %w", err)
	}
	exited := make(chan error, 1)
	go func() { exited <- cmd.Wait() }()
	select {
	case err := <-exited:
		if err != nil && !ignoreExitCode {
			return fmt.Errorf("failed to open the file explorer: %w", err)
		}
	case <-time.After(launchGrace):
		// Still running: the file manager's own window. It is left open, and the
		// goroutine above reaps it when it closes.
	}
	return nil
}

// launchGrace is how long a launcher has to fail before a still-running file manager is
// taken to be its open window.
const launchGrace = 3 * time.Second
