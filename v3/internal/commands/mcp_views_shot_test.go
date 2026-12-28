package commands

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestViewShotFailureIsJustTheReason(t *testing.T) {
	exit := errors.New("exit status 1")
	const refusal = `hardware GPU required, but OpenGL initialized software device "llvmpipe"; automatic software fallback is refused, so set WAILS_FLUIDUI_SOFTWARE=1 to allow it`
	output := "2026/11/04 12:00:00 Gtk-Message: Failed to load module\nINFO Build Info:\n  Wails: v3\n\n" + refusal + "\n\n"
	assert.EqualError(t, viewShotFailure(output, exit), refusal)
	assert.EqualError(t, viewShotFailure("  \n", exit), "draw view: exit status 1", "nothing said: fall back to the status")
}
