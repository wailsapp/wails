package commands

import (
	"context"
	"os"
	"strconv"

	"github.com/wailsapp/wails/v3/internal/dev"
	"github.com/wailsapp/wails/v3/internal/devstate"
)

// keepStateAcrossRebuilds starts the broker that hands an app's state from the build
// that is running to the one replacing it, and has each start of the app join it. It
// returns nil, and changes nothing, when the broker cannot listen.
func keepStateAcrossRebuilds(operations *dev.Operations, options *DevOptions, output *dev.Output) *devstate.Broker {
	broker, err := devstate.NewBroker(func(line string) { output.Status(0, "backend", "state", line) })
	if err != nil {
		return nil
	}
	if options.Fresh {
		broker.Fresh(true)
	}
	if err := os.Setenv(devstate.Env, broker.Env()); err != nil {
		broker.Close()
		return nil
	}
	// Each start is numbered, so the broker can tell the build that starts from the
	// one it replaces. The app's environment is this process's when it starts.
	launch := func() { _ = os.Setenv(devstate.LaunchEnv, strconv.Itoa(broker.Launch())) }
	if start := operations.StartApp; start != nil {
		operations.StartApp = func(root, binary, frontendURL string, port int, args []string) (dev.Process, error) {
			launch()
			return start(root, binary, frontendURL, port, args)
		}
	}
	if restore := operations.RestoreApp; restore != nil {
		operations.RestoreApp = func(ctx context.Context, root string, previous dev.Process, frontendURL string, port int) (dev.Process, error) {
			launch()
			return restore(ctx, root, previous, frontendURL, port)
		}
	}
	operations.PrepareReplacement = broker.Prepare
	operations.RetireApp = broker.Retire
	return broker
}
