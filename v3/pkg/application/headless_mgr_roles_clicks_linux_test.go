//go:build linux && !android && !server && (!production || devtools)

// Server builds are excluded: the server tests leave a reader on the global
// window event channel, which would steal the event that Close emits.

package application

import "testing"

func TestHeadlessMgrRoleClicksLinux(t *testing.T) {
	h := newHarness(t)
	w := h.window(WebviewWindowOptions{Name: "main"})
	h.plat.CurrentWindow = w.ID()
	mgrDrainWindowEvents()
	t.Cleanup(func() { mgrDrainWindowEvents() })

	clicks := map[string]any{}
	var visit func(prefix string, item *MenuItem)
	visit = func(prefix string, item *MenuItem) {
		if item.submenu != nil {
			for _, child := range item.submenu.items {
				if !child.IsSeparator() {
					visit(prefix+"/"+child.Label(), child)
				}
			}
			return
		}
		if item.callback == nil {
			clicks[prefix] = "no callback"
			return
		}
		// Every click starts from an ordinary window.
		h.mock(w).Update(func(s *MockWindowState) {
			s.Minimised, s.Maximised, s.Fullscreen, s.Zoom = false, false, false, 1
		})
		h.rec.Take()
		item.callback(newContext())
		calls := h.rec.Take()
		for _, id := range mgrDrainWindowEvents() {
			calls = append(calls, "windowEvent("+mgrEventName(id)+")")
		}
		clicks[prefix] = calls
	}
	// Quit goes last: it destroys the mock application.
	for role := AppMenu; role <= Help; role++ {
		if role == Quit || role == FileMenu {
			continue
		}
		if item := NewRole(role); item != nil {
			visit(mgrRoleNames[role], item)
		}
	}
	visit("Quit", NewRole(Quit))
	assertSnapshot(t, "manager/role_clicks_linux", clicks)
}
