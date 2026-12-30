//go:build !production

package window

import (
	"log"
	"os"

	"github.com/wailsapp/wails/v3/internal/fluidui/automation"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewtrace"
)

// automated is the run's MCP endpoint, which all its windows share.
var automated automation.Windows

// startAutomation lets a tool inspect and drive this window, if the environment
// gives an address and the view has not set up automation of its own. Views and
// windows built in Go all come here. Anything on this computer could reach the
// address, which is why it is off unless asked for, and loopback only. stop belongs
// after the render loop has ended.
func (v *View) startAutomation(title string, closeWindow func()) (stop func()) {
	address := os.Getenv(viewtrace.AutomationEnv)
	if _, shot := uihost.RequestedShot(); address == "" || shot || v.host.Automation != nil {
		return func() {}
	}
	window, stop, err := automated.Attach(address, title, closeWindow)
	if err != nil {
		log.Printf("view automation: %v", err)
		return func() {}
	}
	window.Raise = v.raise
	v.host.Automation = window
	return stop
}

// automationServing says that this window passed, so the address is good.
func (v *View) automationServing() {
	if window, ok := v.host.Automation.(*automation.Window); ok {
		window.Serving()
	}
}
