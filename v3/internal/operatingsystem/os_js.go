//go:build js

package operatingsystem

import "syscall/js"

func platformInfo() (*OS, error) {
	info := &OS{ID: "browser", Name: "Browser"}
	if navigator := js.Global().Get("navigator"); navigator.Truthy() {
		if agent := navigator.Get("userAgent"); agent.Type() == js.TypeString {
			info.Branding = agent.String()
		}
	}
	return info, nil
}
