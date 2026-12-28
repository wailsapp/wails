//go:build !ios && !android

package application

import (
	"runtime"
	"testing"
)

// mgrRoleNames names every Role constant in declaration order.
var mgrRoleNames = []string{
	"NoRole", "AppMenu", "EditMenu", "ViewMenu", "WindowMenu", "ServicesMenu", "HelpMenu",
	"Hide", "HideOthers", "ShowAll", "BringAllToFront", "UnHide", "About", "Undo", "Redo",
	"Cut", "Copy", "Paste", "PasteAndMatchStyle", "SelectAll", "Delete", "SpeechMenu", "Quit",
	"FileMenu", "CloseWindow", "Reload", "ForceReload", "OpenDevTools", "ResetZoom", "ZoomIn",
	"ZoomOut", "ToggleFullscreen", "Minimise", "Zoom", "FullScreen", "NewFile", "Open", "Save",
	"SaveAs", "StartSpeaking", "StopSpeaking", "Revert", "Print", "PageLayout", "Find",
	"FindAndReplace", "FindNext", "FindPrevious", "Front", "Help",
}

func TestHeadlessMgrRoleConstants(t *testing.T) {
	if len(mgrRoleNames) != int(Help)+1 {
		t.Fatalf("%d role names for %d roles", len(mgrRoleNames), int(Help)+1)
	}
	// The numeric values are shared with native code.
	assertSnapshot(t, "manager/role_constants", mgrRoleNames)
}

func TestHeadlessMgrRolesPortable(t *testing.T) {
	h := newHarness(t)
	reports := mgrCaptureReports(h)

	if NewRole(NoRole) != nil {
		t.Error("NoRole built an item")
	}
	if NewRole(Role(9999)) != nil {
		t.Error("unknown role built an item")
	}
	if got := reports.all(); len(got) != 1 || got[0] != "error: no support for role: 9999" {
		t.Errorf("reports = %v", got)
	}
	if (NewRole(AppMenu) != nil) != (runtime.GOOS == "darwin") {
		t.Error("the application menu exists only on macOS")
	}
	// Every other supported role is tagged with the role it was built from.
	for role := EditMenu; role <= Help; role++ {
		item := NewRole(role)
		if item != nil && item.role != role {
			t.Errorf("%s: role = %d", mgrRoleNames[role], item.role)
		}
	}
}

// Roles that act on the current window must do nothing when there is none.
func TestHeadlessMgrRoleClicksWithoutWindow(t *testing.T) {
	h := newHarness(t)
	for role := Hide; role <= Help; role++ {
		if role == Quit || role == About || role == SpeechMenu || role == FileMenu {
			continue
		}
		if item := NewRole(role); item != nil && item.callback != nil {
			item.callback(newContext())
		}
	}
	for _, call := range h.rec.Calls() {
		if call != "app.getCurrentWindowID()" {
			t.Errorf("unexpected call %s", call)
		}
	}

	// Help > Learn More has no such guard and panics without a window.
	learnMore := NewHelpMenu().submenu.items[0]
	if !mgrPanics(func() { learnMore.callback(newContext()) }) {
		t.Error("Learn More no longer panics without a window")
	}

	w := h.window(WebviewWindowOptions{Name: "main"})
	h.plat.CurrentWindow = w.ID()
	learnMore.callback(newContext())
	if got := h.mock(w).Snapshot().URL; got != "https://wails.io" {
		t.Errorf("URL = %q", got)
	}
}
