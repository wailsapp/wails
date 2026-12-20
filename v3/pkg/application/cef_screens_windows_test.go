//go:build cef && !server && windows

package application

import (
	"testing"
)

// The Wails JavaScript runtime answers screen queries out of the screen
// manager's cache rather than by asking the platform, so a CEF build that never
// fills it reports no screens at all - and, worse, silently converts every
// window size with no screen to scale by. These tests cover the enumeration and
// the wiring that fills the cache from it.

// requireScreens returns the displays attached to this machine, skipping the
// test loudly rather than passing if there are none to enumerate.
func requireScreens(t *testing.T) []*Screen {
	t.Helper()
	screens, err := windowsScreenList()
	if err != nil {
		t.Skipf("no screens could be enumerated, so there is nothing to test: %s", err)
	}
	if len(screens) == 0 {
		t.Skip("this machine reports no displays, so there is nothing to test")
	}
	return screens
}

func TestScreensAreEnumerated(t *testing.T) {
	screens := requireScreens(t)

	primaries := 0
	for _, screen := range screens {
		if screen.IsPrimary {
			primaries++
		}
		if screen.ID == "" {
			t.Errorf("screen %q has no ID, so it cannot be looked up", screen.Name)
		}
		if screen.Size.Width <= 0 || screen.Size.Height <= 0 {
			t.Errorf("screen %q is %dx%d", screen.Name, screen.Size.Width, screen.Size.Height)
		}
		if screen.ScaleFactor <= 0 {
			t.Errorf("screen %q has a scale factor of %v, which would scale every window to nothing",
				screen.Name, screen.ScaleFactor)
		}
		if screen.WorkArea.Width <= 0 || screen.WorkArea.Height <= 0 {
			t.Errorf("screen %q has an empty work area, so nothing can be centred on it", screen.Name)
		}
	}
	if primaries != 1 {
		t.Errorf("%d of %d screens claim to be primary; exactly one should", primaries, len(screens))
	}
}

// The cache is what everything else reads, so filling it is the part that
// actually has to work.
func TestScreensAreCached(t *testing.T) {
	screens := requireScreens(t)

	previous := globalApplication
	t.Cleanup(func() { globalApplication = previous })
	app := &App{}
	app.Screen = newScreenManager(app)
	globalApplication = app
	cef := &cefApp{app: app}

	if err := cef.processAndCacheScreens(); err != nil {
		t.Fatalf("screens could not be cached: %s", err)
	}

	cached, err := cef.getScreens()
	if err != nil {
		t.Fatalf("cached screens could not be read back: %s", err)
	}
	if len(cached) != len(screens) {
		t.Errorf("%d screens were cached, but this machine has %d", len(cached), len(screens))
	}

	primary, err := cef.getPrimaryScreen()
	if err != nil {
		t.Fatalf("the primary screen could not be read back: %s", err)
	}
	if primary == nil {
		t.Fatal("no primary screen was cached, so a window has nothing to be centred on")
	}
	if !primary.IsPrimary {
		t.Errorf("the screen cached as primary, %q, does not claim to be", primary.Name)
	}
}

// A window reports the screen it is on, not simply the primary one. With one
// display the two answers are the same, so this can only be proved where there
// is more than one - and says so rather than passing quietly.
func TestScreenIsResolvedFromPosition(t *testing.T) {
	screens := requireScreens(t)

	previous := globalApplication
	t.Cleanup(func() { globalApplication = previous })
	app := &App{}
	app.Screen = newScreenManager(app)
	globalApplication = app
	cef := &cefApp{app: app}
	if err := cef.processAndCacheScreens(); err != nil {
		t.Fatalf("screens could not be cached: %s", err)
	}

	if len(screens) < 2 {
		t.Skip("only one display is attached, so a window can only ever be on the primary one")
	}

	for _, screen := range screens {
		// A rectangle well inside the screen, so there is no argument about
		// which one is nearest.
		rect := Rect{
			X:      screen.PhysicalBounds.X + screen.PhysicalBounds.Width/4,
			Y:      screen.PhysicalBounds.Y + screen.PhysicalBounds.Height/4,
			Width:  screen.PhysicalBounds.Width / 2,
			Height: screen.PhysicalBounds.Height / 2,
		}
		found := ScreenNearestPhysicalRect(rect)
		if found == nil {
			t.Errorf("a window at %v was matched to no screen at all", rect)
			continue
		}
		if found.ID != screen.ID {
			t.Errorf("a window filling the middle of %q was reported as being on %q",
				screen.Name, found.Name)
		}
	}
}
