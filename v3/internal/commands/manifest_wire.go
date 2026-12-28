package commands

import (
	"context"
	"io"
	"os"

	"github.com/wailsapp/wails/v3/internal/wake/events"
)

// wireRequested says a tool is using this wails3 as its build engine: the build's
// events go to stdout, as events.WireEnv describes.
func wireRequested() bool { return os.Getenv(events.WireEnv) != "" }

// cancelOnStdinEnd ends a build when the tool that started it closes stdin, or goes
// away. It is how such a tool stops one: no signal has to reach the right process,
// on a system that may not have them, and a build outlives nobody.
func cancelOnStdinEnd(ctx context.Context) (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithCancel(ctx)
	if wireRequested() {
		go func() {
			_, _ = io.Copy(io.Discard, os.Stdin)
			cancel()
		}()
	}
	return ctx, cancel
}
