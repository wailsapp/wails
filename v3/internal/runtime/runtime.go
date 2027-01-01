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

// CoreMobile returns the runtime core for mobile platforms. It returns only
// the init, flags and environment parts. It omits the desktop invoke and the
// runtimeConfigReady event. Mobile does not get the desktop invoke, because
// the runtime module sets window._wails.invoke again, and the Android
// onPageFinished fallback would overwrite the bridge transport.
func CoreMobile(flags map[string]any) string {
	flagsStr := ""
	if len(flags) > 0 {
		f, err := json.Marshal(flags)
		if err == nil {
			flagsStr += fmt.Sprintf("window._wails.flags=%s;", f)
		}
	}

	return runtimeInit + flagsStr + environment
}
