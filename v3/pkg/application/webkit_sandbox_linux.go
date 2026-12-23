//go:build linux && !android && !server

package application

import (
	"fmt"
	"os"

	"github.com/wailsapp/wails/v3/internal/usernssandbox"
)

// warnIfWebKitSandboxBlocked gives actionable guidance when WebKitGTK's bwrap
// sandbox cannot start (typically AppArmor restricting unprivileged user
// namespaces on Ubuntu 24.04), which otherwise ends in an opaque SIGTRAP when
// the first web view is created. It only reports; the sandbox is never disabled.
// See https://github.com/wailsapp/wails/issues/6172.
func warnIfWebKitSandboxBlocked(app *App) {
	res := usernssandbox.Check(usernssandbox.Env{}, false)
	if res.Status == usernssandbox.OK {
		return
	}
	reportWebKitSandbox(app, res.Message()+"\n"+res.Advice())
}

func reportWebKitSandbox(app *App, message string) {
	switch {
	case app.options.WarningHandler != nil:
		// The handler may open a dialog, which needs the main loop: the caller
		// is the goroutine that is about to run it.
		go app.warning("%s", message)
	case app.options.Logger == nil && !app.isDebugMode:
		// A production build has no logger by default. The app may be about to
		// crash for this reason, so say it where a terminal or journal shows it.
		fmt.Fprintln(os.Stderr, message)
	default:
		app.warning("%s", message)
	}
}
