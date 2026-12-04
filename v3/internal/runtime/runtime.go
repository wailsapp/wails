package runtime

import (
	"fmt"

	"encoding/json"
)

var runtimeInit = `window._wails=window._wails||{};window._wails.flags=window._wails.flags||{};window.wails=window.wails||{};`
var runtimeConfigReady = `Promise.resolve().then(function(){window.dispatchEvent(new Event("wails:runtime-config-ready"));});`

func Core(flags map[string]any) string {
	flagsStr := ""
	if len(flags) > 0 {
		f, err := json.Marshal(flags)
		if err == nil {
			flagsStr += fmt.Sprintf("window._wails.flags=%s;", f)
		}
	}

	return runtimeInit + flagsStr + invoke + environment + runtimeConfigReady
}

// Environment is the snippet that publishes window._wails.environment, which
// the JavaScript runtime's IsWindows, IsMac and IsLinux read.
//
// Core already includes it, and the system webview builds inject Core. A CEF
// build serves the runtime over wails:// instead and injects only the pieces
// the page cannot work out for itself, so it needs this on its own.
// ConfigReady is the snippet that announces the runtime configuration has been
// published. A CEF build injects its configuration once the document has
// loaded, by which time the runtime's own modules have already been evaluated
// and found no configuration - appregion.ts, for one, gives up and waits for
// this event before trying again. The system webview builds emit it as part of
// Core; a CEF build has to emit it after injecting.
func ConfigReady() string {
	return runtimeConfigReady
}

func Environment() string {
	return environment
}
