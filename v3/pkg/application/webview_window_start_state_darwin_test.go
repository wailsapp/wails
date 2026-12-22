//go:build darwin && !ios && !server

package application

import (
	"sync"
	"testing"
	"time"
)

// newDarwinTestWindow constructs a real macOS WebviewWindow backed by AppKit
// using the TestMain run loop and cleans it up when the test finishes.
func newDarwinTestWindow(t *testing.T, opts WebviewWindowOptions) (*WebviewWindow, *Screen) {
	t.Helper()
	if !appKitReady {
		t.Skip("AppKit is not available")
	}

	screens := allScreens()
	if len(screens) == 0 {
		t.Skip("no screens attached")
	}

	prev := globalApplication
	globalApplication = nil
	app := New(Options{Name: "StartStateTest"})
	app.impl = &macosApp{parent: app}
	globalApplication = app

	stopEvents := make(chan struct{})
	eventsDone := make(chan struct{})
	var handlersWG sync.WaitGroup
	go func() {
		defer close(eventsDone)
		for {
			select {
			case ev := <-windowEvents:
				if w, ok := app.Window.GetByID(ev.WindowID); ok && w != nil {
					if ww, ok := w.(*WebviewWindow); ok {
						// Mirror App.Run's event pump so a slow handler (e.g.
						// enqueueEventJS waiting on the UI thread) cannot block
						// windowEvents and deadlock the main thread.
						handlersWG.Add(1)
						go func(eventID uint) {
							defer handlersWG.Done()
							ww.HandleWindowEvent(eventID)
						}(ev.EventID)
					}
				}
			case <-stopEvents:
				return
			}
		}
	}()

	win := app.Window.NewWithOptions(opts)
	t.Cleanup(func() {
		// win.destroy() marks the window destroyed and closes/broadcasts its
		// event queue so any handler blocked in enqueueEventJS unblocks while
		// the main run loop is still running. Join all handler goroutines
		// before app.cleanup() and restoring globalApplication.
		win.destroy()
		close(stopEvents)
		<-eventsDone
		handlersWG.Wait()
		app.cleanup()
		globalApplication = prev
	})

	targetScreen := opts.Screen
	if targetScreen == nil {
		for _, s := range screens {
			if s.IsPrimary {
				targetScreen = s
				break
			}
		}
		if targetScreen == nil {
			targetScreen = screens[0]
		}
	}
	return win, targetScreen
}

// waitForDarwinFrameSettle polls until cond holds or the deadline expires,
// allowing any AppKit zoom animation or main-thread dispatch to finish.
func waitForDarwinFrameSettle(timeout time.Duration, cond func() bool) bool {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if cond() {
			return true
		}
		time.Sleep(25 * time.Millisecond)
	}
	return cond()
}

func matchesWorkAreaBounds(got, workArea Rect) bool {
	const tolerance = 2
	abs := func(n int) int {
		if n < 0 {
			return -n
		}
		return n
	}
	return abs(got.X-workArea.X) <= tolerance &&
		abs(got.Y-workArea.Y) <= tolerance &&
		abs(got.Width-workArea.Width) <= tolerance &&
		abs(got.Height-workArea.Height) <= tolerance
}

// windowOrderedOnScreen reports AppKit's -[NSWindow isVisible] (whether the
// window has been ordered into the screen list via Show()). Unlike
// WebviewWindow.IsVisible(), which checks NSWindowOcclusionStateVisible and
// returns false whenever the test process is occluded or headless, this
// deterministically distinguishes hidden windows from shown ones.
func windowOrderedOnScreen(win *WebviewWindow) bool {
	if win == nil || win.impl == nil {
		return false
	}
	return win.impl.(*macosWebviewWindow).isOrderedOnScreen()
}

func TestStartStateMaximised_DefaultResizable(t *testing.T) {
	win, screen := newDarwinTestWindow(t, WebviewWindowOptions{
		Title:           "StartStateMaximised",
		Width:           640,
		Height:          480,
		StartState:      WindowStateMaximised,
		InitialPosition: WindowCentered,
		Hidden:          true,
		HTML:            "<html><body>maximised</body></html>",
	})

	win.Run()
	win.Show()

	ok := waitForDarwinFrameSettle(1500*time.Millisecond, func() bool {
		return matchesWorkAreaBounds(win.Bounds(), screen.WorkArea) && win.IsMaximised()
	})
	b := win.Bounds()
	if !ok {
		t.Fatalf("after Run+Show with StartState=WindowStateMaximised: bounds=%+v isMaximised=%v, want workArea=%+v and isMaximised=true",
			b, win.IsMaximised(), screen.WorkArea)
	}

	// UnMaximise should restore back toward the configured normal size.
	win.UnMaximise()
	restored := waitForDarwinFrameSettle(1500*time.Millisecond, func() bool {
		rw, rh := win.Size()
		return !win.IsMaximised() && rw < screen.WorkArea.Width && rh < screen.WorkArea.Height
	})
	rw, rh := win.Size()
	if !restored {
		t.Fatalf("after UnMaximise: size=%dx%d isMaximised=%v, want restored below workArea=%dx%d",
			rw, rh, win.IsMaximised(), screen.WorkArea.Width, screen.WorkArea.Height)
	}
}

func TestStartStateMaximised_AutoShowAfterNavigation(t *testing.T) {
	win, screen := newDarwinTestWindow(t, WebviewWindowOptions{
		Title:           "StartStateMaximisedAutoShow",
		Width:           640,
		Height:          480,
		StartState:      WindowStateMaximised,
		InitialPosition: WindowCentered,
		Hidden:          false,
		HTML:            "<html><body>auto-show</body></html>",
	})

	win.Run()

	ok := waitForDarwinFrameSettle(3000*time.Millisecond, func() bool {
		return windowOrderedOnScreen(win) && matchesWorkAreaBounds(win.Bounds(), screen.WorkArea) && win.IsMaximised()
	})
	b := win.Bounds()
	if !ok {
		t.Fatalf("after Run with Hidden=false and StartState=WindowStateMaximised: orderedOnScreen=%v bounds=%+v isMaximised=%v, want orderedOnScreen=true, workArea=%+v and isMaximised=true",
			windowOrderedOnScreen(win), b, win.IsMaximised(), screen.WorkArea)
	}
}

func TestStartStateMaximised_DisableResize(t *testing.T) {
	win, screen := newDarwinTestWindow(t, WebviewWindowOptions{
		Title:           "StartStateMaximisedFixed",
		Width:           640,
		Height:          480,
		StartState:      WindowStateMaximised,
		DisableResize:   true,
		InitialPosition: WindowCentered,
		Hidden:          true,
		HTML:            "<html><body>fixed</body></html>",
	})

	win.Run()
	win.Show()

	ok := waitForDarwinFrameSettle(1500*time.Millisecond, func() bool {
		return matchesWorkAreaBounds(win.Bounds(), screen.WorkArea) && win.IsMaximised()
	})
	b := win.Bounds()
	if !ok {
		t.Fatalf("after Run+Show with StartState=WindowStateMaximised and DisableResize=true: bounds=%+v isMaximised=%v, want workArea=%+v and isMaximised=true",
			b, win.IsMaximised(), screen.WorkArea)
	}
	if win.Resizable() {
		t.Fatalf("DisableResize=true window unexpectedly reports Resizable()=true")
	}

	// Repeated maximisation must not overwrite the saved normal frame.
	InvokeSync(win.impl.maximise)

	// Restore()/UnMaximise() must return the non-resizable window to its saved
	// normal frame (640x480 content + titlebar) rather than leaving it maximised.
	win.Restore()
	restored := waitForDarwinFrameSettle(1500*time.Millisecond, func() bool {
		rw, rh := win.Size()
		return !win.IsMaximised() &&
			rw >= 630 && rw <= 660 &&
			rh >= 470 && rh <= 540 &&
			rw < screen.WorkArea.Width && rh < screen.WorkArea.Height
	})
	rw, rh := win.Size()
	if !restored {
		t.Fatalf("after Restore() on DisableResize=true window: size=%dx%d isMaximised=%v, want near 640x480 (+titlebar) and isMaximised=false",
			rw, rh, win.IsMaximised())
	}

	// Maximising and UnMaximise() a second time should continue to round-trip.
	restoredBounds := win.Bounds()
	win.Maximise()
	if !waitForDarwinFrameSettle(1500*time.Millisecond, func() bool {
		return matchesWorkAreaBounds(win.Bounds(), screen.WorkArea) && win.IsMaximised()
	}) {
		t.Fatalf("after second Maximise() on DisableResize=true window: bounds=%+v isMaximised=%v, want workArea=%+v",
			win.Bounds(), win.IsMaximised(), screen.WorkArea)
	}
	win.UnMaximise()
	if !waitForDarwinFrameSettle(1500*time.Millisecond, func() bool {
		return !win.IsMaximised() && matchesWorkAreaBounds(win.Bounds(), restoredBounds)
	}) {
		t.Fatalf("after second UnMaximise() on DisableResize=true window: bounds=%+v isMaximised=%v, want bounds=%+v and isMaximised=false",
			win.Bounds(), win.IsMaximised(), restoredBounds)
	}
}

func TestStartStateNormal_DisableResize(t *testing.T) {
	win, screen := newDarwinTestWindow(t, WebviewWindowOptions{
		Title:           "StartStateNormalFixed",
		Width:           640,
		Height:          480,
		StartState:      WindowStateNormal,
		DisableResize:   true,
		InitialPosition: WindowCentered,
		Hidden:          true,
		HTML:            "<html><body>normal-fixed</body></html>",
	})

	win.Run()
	win.Show()
	time.Sleep(100 * time.Millisecond)

	if win.IsMaximised() {
		t.Fatalf("DisableResize=true window at normal size unexpectedly reports IsMaximised()=true")
	}
	normalBounds := win.Bounds()

	// Maximise() called at runtime on a non-resizable window should also fill workArea.
	win.Maximise()
	ok := waitForDarwinFrameSettle(1500*time.Millisecond, func() bool {
		return matchesWorkAreaBounds(win.Bounds(), screen.WorkArea) && win.IsMaximised()
	})
	if !ok {
		t.Fatalf("after runtime Maximise() on DisableResize=true window: bounds=%+v isMaximised=%v, want workArea=%+v and isMaximised=true",
			win.Bounds(), win.IsMaximised(), screen.WorkArea)
	}

	// Repeated direct maximisation must not overwrite the saved normal bounds.
	InvokeSync(win.impl.maximise)

	// UnMaximise() should restore the exact pre-maximise bounds.
	win.UnMaximise()
	if !waitForDarwinFrameSettle(1500*time.Millisecond, func() bool {
		return !win.IsMaximised() && matchesWorkAreaBounds(win.Bounds(), normalBounds)
	}) {
		t.Fatalf("after UnMaximise() on DisableResize=true window: bounds=%+v isMaximised=%v, want bounds=%+v and isMaximised=false",
			win.Bounds(), win.IsMaximised(), normalBounds)
	}

	// Simulate visibleFrame changing after maximising (e.g. Dock auto-hide
	// toggled so the current frame differs from visibleFrame by >1pt while the
	// direct-maximise restore frame is still saved). Restore() must still
	// return to normalBounds instead of skipping the backend.
	win.Maximise()
	if !waitForDarwinFrameSettle(1500*time.Millisecond, func() bool {
		return matchesWorkAreaBounds(win.Bounds(), screen.WorkArea) && win.IsMaximised()
	}) {
		t.Fatalf("after second runtime Maximise() on DisableResize=true window: bounds=%+v isMaximised=%v",
			win.Bounds(), win.IsMaximised())
	}
	mw := win.impl.(*macosWebviewWindow)
	InvokeSync(func() {
		mw.setAppKitFrame(macosRect{
			x:      float64(screen.WorkArea.X),
			y:      float64(screen.WorkArea.Y + 60),
			width:  float64(screen.WorkArea.Width),
			height: float64(screen.WorkArea.Height - 60),
		})
	})
	if !win.IsMaximised() {
		t.Fatalf("DisableResize=true window lost maximised state when frame diverged from visibleFrame while restore frame was saved")
	}
	win.Restore()
	if !waitForDarwinFrameSettle(1500*time.Millisecond, func() bool {
		return !win.IsMaximised() && matchesWorkAreaBounds(win.Bounds(), normalBounds)
	}) {
		t.Fatalf("after Restore() following visibleFrame drift: bounds=%+v isMaximised=%v, want bounds=%+v and isMaximised=false",
			win.Bounds(), win.IsMaximised(), normalBounds)
	}
}

func TestStartStateMaximised_InitialPositionXY(t *testing.T) {
	win, screen := newDarwinTestWindow(t, WebviewWindowOptions{
		Title:           "StartStateMaximisedXY",
		Width:           640,
		Height:          480,
		X:               120,
		Y:               80,
		StartState:      WindowStateMaximised,
		InitialPosition: WindowXY,
		Hidden:          true,
		HTML:            "<html><body>xy</body></html>",
	})

	win.Run()
	win.Show()

	ok := waitForDarwinFrameSettle(1500*time.Millisecond, func() bool {
		return matchesWorkAreaBounds(win.Bounds(), screen.WorkArea) && win.IsMaximised()
	})
	b := win.Bounds()
	if !ok {
		t.Fatalf("after Run+Show with InitialPosition=WindowXY and StartState=WindowStateMaximised: bounds=%+v isMaximised=%v, want workArea=%+v and isMaximised=true",
			b, win.IsMaximised(), screen.WorkArea)
	}
}

func TestStartStateMaximised_HiddenDefersUntilShow(t *testing.T) {
	win, screen := newDarwinTestWindow(t, WebviewWindowOptions{
		Title:           "StartStateMaximisedHidden",
		Width:           640,
		Height:          480,
		StartState:      WindowStateMaximised,
		Hidden:          true,
		InitialPosition: WindowCentered,
		HTML:            "<html><body>hidden</body></html>",
	})

	win.Run()
	time.Sleep(100 * time.Millisecond)

	if windowOrderedOnScreen(win) {
		t.Fatalf("window with Hidden=true became visible before Show()")
	}

	win.Show()
	ok := waitForDarwinFrameSettle(1500*time.Millisecond, func() bool {
		return windowOrderedOnScreen(win) && matchesWorkAreaBounds(win.Bounds(), screen.WorkArea) && win.IsMaximised()
	})
	b := win.Bounds()
	if !ok {
		t.Fatalf("after delayed Show() on Hidden+WindowStateMaximised window: orderedOnScreen=%v bounds=%+v isMaximised=%v, want orderedOnScreen=true, workArea=%+v and isMaximised=true",
			windowOrderedOnScreen(win), b, win.IsMaximised(), screen.WorkArea)
	}

	// Unmaximising and calling Show() again (e.g. on subsequent navigation)
	// must not re-maximise the window.
	win.UnMaximise()
	if !waitForDarwinFrameSettle(1500*time.Millisecond, func() bool {
		return !win.IsMaximised()
	}) {
		t.Fatalf("UnMaximise did not leave maximised state")
	}
	win.Show()
	time.Sleep(150 * time.Millisecond)
	if win.IsMaximised() {
		t.Fatalf("subsequent Show() unexpectedly re-maximised the window")
	}
}

func TestStartStateMaximised_Frameless(t *testing.T) {
	win, screen := newDarwinTestWindow(t, WebviewWindowOptions{
		Title:           "StartStateMaximisedFrameless",
		Width:           640,
		Height:          480,
		StartState:      WindowStateMaximised,
		Frameless:       true,
		InitialPosition: WindowCentered,
		Hidden:          true,
		HTML:            "<html><body>frameless</body></html>",
	})

	win.Run()
	win.Show()

	ok := waitForDarwinFrameSettle(1500*time.Millisecond, func() bool {
		return matchesWorkAreaBounds(win.Bounds(), screen.WorkArea) && win.IsMaximised()
	})
	b := win.Bounds()
	if !ok {
		t.Fatalf("after Run+Show with Frameless+WindowStateMaximised: bounds=%+v isMaximised=%v, want workArea=%+v and isMaximised=true",
			b, win.IsMaximised(), screen.WorkArea)
	}
}

func TestStartStateMaximised_FramelessSquareBorderless(t *testing.T) {
	win, screen := newDarwinTestWindow(t, WebviewWindowOptions{
		Title:           "StartStateMaximisedBorderless",
		Width:           640,
		Height:          480,
		StartState:      WindowStateMaximised,
		Frameless:       true,
		Mac:             MacWindow{CornerType: MacWindowCornerTypeSquare},
		InitialPosition: WindowCentered,
		Hidden:          true,
		HTML:            "<html><body>borderless</body></html>",
	})

	win.Run()
	win.Show()

	ok := waitForDarwinFrameSettle(1500*time.Millisecond, func() bool {
		return matchesWorkAreaBounds(win.Bounds(), screen.WorkArea)
	})
	b := win.Bounds()
	if !ok {
		t.Fatalf("after Run+Show with borderless Frameless+WindowStateMaximised: bounds=%+v isMaximised=%v, want workArea=%+v",
			b, win.IsMaximised(), screen.WorkArea)
	}
}

func TestStartStateMaximised_WithMaxSizeConstraint(t *testing.T) {
	win, screen := newDarwinTestWindow(t, WebviewWindowOptions{
		Title:           "StartStateMaximisedMaxSize",
		Width:           640,
		Height:          480,
		MaxWidth:        800,
		MaxHeight:       600,
		StartState:      WindowStateMaximised,
		InitialPosition: WindowCentered,
		Hidden:          true,
		HTML:            "<html><body>maxsize</body></html>",
	})

	win.Run()
	win.Show()

	ok := waitForDarwinFrameSettle(1500*time.Millisecond, func() bool {
		return matchesWorkAreaBounds(win.Bounds(), screen.WorkArea) && win.IsMaximised()
	})
	b := win.Bounds()
	if !ok {
		t.Fatalf("after Run+Show with MaxSize+StartState=WindowStateMaximised: bounds=%+v isMaximised=%v, want workArea=%+v and isMaximised=true",
			b, win.IsMaximised(), screen.WorkArea)
	}

	// UnMaximise re-enables the saved MaxWidth/MaxHeight constraints and
	// brings the window back within 800x600.
	win.UnMaximise()
	restored := waitForDarwinFrameSettle(1500*time.Millisecond, func() bool {
		rw, rh := win.Size()
		return rw <= 800 && rh <= 600
	})
	rw, rh := win.Size()
	if !restored {
		t.Fatalf("after UnMaximise on MaxSize window: size=%dx%d, want within 800x600", rw, rh)
	}
}

func TestStartStateMaximised_SecondaryScreen(t *testing.T) {
	if !appKitReady {
		t.Skip("AppKit is not available")
	}
	screens := allScreens()
	var secondary *Screen
	for _, s := range screens {
		if !s.IsPrimary {
			secondary = s
			break
		}
	}
	if secondary == nil {
		t.Skip("no secondary screen attached")
	}

	win, screen := newDarwinTestWindow(t, WebviewWindowOptions{
		Title:           "StartStateMaximisedSecondary",
		Width:           640,
		Height:          480,
		Screen:          secondary,
		StartState:      WindowStateMaximised,
		InitialPosition: WindowCentered,
		Hidden:          true,
		HTML:            "<html><body>secondary</body></html>",
	})

	win.Run()
	win.Show()

	ok := waitForDarwinFrameSettle(1500*time.Millisecond, func() bool {
		return matchesWorkAreaBounds(win.Bounds(), screen.WorkArea) && win.IsMaximised()
	})
	b := win.Bounds()
	if !ok {
		t.Fatalf("after Run+Show on secondary screen %q: bounds=%+v isMaximised=%v, want workArea=%+v and isMaximised=true",
			screen.Name, b, win.IsMaximised(), screen.WorkArea)
	}
}

func TestStartStateNormal_PreservesConfiguredSize(t *testing.T) {
	win, _ := newDarwinTestWindow(t, WebviewWindowOptions{
		Title:           "StartStateNormal",
		Width:           640,
		Height:          480,
		StartState:      WindowStateNormal,
		InitialPosition: WindowCentered,
		Hidden:          true,
		HTML:            "<html><body>normal</body></html>",
	})

	win.Run()
	win.Show()
	time.Sleep(100 * time.Millisecond)

	w, h := win.Size()
	if win.IsMaximised() {
		t.Fatalf("StartState=WindowStateNormal unexpectedly maximised")
	}
	if w > 700 || h > 540 {
		t.Fatalf("StartState=WindowStateNormal size=%dx%d, want near 640x480", w, h)
	}
}
