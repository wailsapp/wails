//go:build linux && !android && !server && !cef

package application

func (a *linuxApp) setupCommonEvents() { setupLinuxCommonEvents(a.parent) }
