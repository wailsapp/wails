//go:build linux && !android

package stage

import (
	"context"
	"fmt"
	"os/exec"
	"time"
)

func readReducedMotion() (bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	cmd := exec.CommandContext(ctx, "gdbus", "call", "--session", "--dest", "org.freedesktop.portal.Desktop",
		"--object-path", "/org/freedesktop/portal/desktop", "--method", "org.freedesktop.portal.Settings.ReadOne",
		"org.freedesktop.appearance", "reduced-motion")
	cmd.WaitDelay = 50 * time.Millisecond
	output, err := cmd.Output()
	if err != nil {
		return false, fmt.Errorf("read portal motion preference: %w", err)
	}
	return parsePortalMotion(string(output))
}
