//go:build windows && !server

package application

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/w32"
	"golang.org/x/sys/windows"
)

func TestSystemTraySessionRecovery(t *testing.T) {
	tray := &windowsSystemTray{hwnd: 10, uid: 2, currentIcon: 30}
	for _, tt := range []struct {
		name       string
		reason     uintptr
		registered bool
		wantCalls  int
		wantReadd  bool
	}{
		{"lock", windows.WTS_SESSION_LOCK, false, 0, false},
		{"unlock with existing icon", windows.WTS_SESSION_UNLOCK, true, 1, false},
		{"unlock with missing icon", windows.WTS_SESSION_UNLOCK, false, 1, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			calls := 0
			readd := tray.needsReaddOnSessionChange(tt.reason, func(cmd uintptr, nid *w32.NOTIFYICONDATA) bool {
				calls++
				if cmd != w32.NIM_MODIFY || nid.HWnd != tray.hwnd || nid.UID != tray.uid ||
					nid.UFlags != w32.NIF_ICON || nid.HIcon != tray.currentIcon {
					t.Fatal("expected an in-place refresh of the current tray icon")
				}
				return tt.registered
			})
			if calls != tt.wantCalls || readd != tt.wantReadd {
				t.Errorf("got %d refreshes, readd=%t; want %d, %t", calls, readd, tt.wantCalls, tt.wantReadd)
			}
		})
	}
}
