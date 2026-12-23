//go:build !production

package window

import (
	"cmp"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/internal/devrun"
	"github.com/wailsapp/wails/v3/internal/devstate"
	"github.com/wailsapp/wails/v3/pkg/application"
)

// placeWatch is how often a window's place is noted. A restart ends the process
// without warning, so it has to be written down as it changes.
const placeWatch = 300 * time.Millisecond

// place is where a window was, for the next run under one wails3 dev.
type place struct {
	X         int  `json:"x"`
	Y         int  `json:"y"`
	Width     int  `json:"width"`
	Height    int  `json:"height"`
	Maximised bool `json:"maximised"`
	Focused   bool `json:"focused"`
	// AskedWidth and AskedHeight are what the application asked for when this was
	// noted, which tell a size the person chose from one the application changed.
	AskedWidth  int `json:"askedWidth"`
	AskedHeight int `json:"askedHeight"`
}

// noted reports a place that says where a window was. A window that closed before its
// place could be read leaves a record that it ran, and nothing else.
func (p place) noted() bool { return p.Width > 0 || p.Maximised }

// placesMu keeps the windows of this process from writing over each other.
var placesMu sync.Mutex

func readPlaces(path string) map[string]place {
	places := map[string]place{}
	if data, err := os.ReadFile(path); err == nil {
		_ = json.Unmarshal(data, &places)
	}
	return places
}

func writePlace(path, key string, current place) {
	placesMu.Lock()
	defer placesMu.Unlock()
	places := readPlaces(path)
	places[key] = current
	data, err := json.Marshal(places)
	if err != nil {
		return
	}
	// Replaced whole, so that being killed mid-write leaves the last one.
	temporary := path + ".new"
	if os.WriteFile(temporary, data, 0o600) == nil {
		_ = os.Rename(temporary, path)
	}
}

// sameRequest reports that a window asks for what it did when last was noted, so the
// size in last is one the person chose.
func sameRequest(last place, options *application.WebviewWindowOptions) bool {
	return last.AskedWidth == options.Width && last.AskedHeight == options.Height
}

// remembersSize reports that keepsPlace will give a window a size from an earlier run,
// which outranks what its content would ask for.
func remembersSize(options *application.WebviewWindowOptions) bool {
	path := os.Getenv(devrun.WindowStateEnv)
	if path == "" {
		return false
	}
	last, restarted := readPlaces(path)[cmp.Or(options.Name, options.Title)]
	return restarted && sameRequest(last, options) && last.Width > 0 && last.Height > 0
}

// keepsPlace is what lets a rebuild go unnoticed. wails3 dev names a file, which
// it starts empty, so the first run opens as any application does; on a restart a
// window goes back where it was, and takes focus only if it had it. Being where the
// person is working must not depend on what was just compiled.
func keepsPlace(options *application.WebviewWindowOptions) func(*Window) {
	path := os.Getenv(devrun.WindowStateEnv)
	if path == "" {
		return func(*Window) {}
	}
	key := cmp.Or(options.Name, options.Title)
	last, ran := readPlaces(path)[key]
	restarted := ran && last.noted()
	askedWidth, askedHeight := options.Width, options.Height
	if restarted {
		options.InitialPosition = application.WindowXY
		options.X, options.Y = last.X, last.Y
		// A size the application changed is meant to be seen. Saved state only keeps
		// what the person moved.
		if sameRequest(last, options) && last.Width > 0 && last.Height > 0 {
			options.Width, options.Height = last.Width, last.Height
		}
		if last.Maximised {
			options.StartState = application.WindowStateMaximised
		}
	}
	if ran {
		options.ShowInactive = !last.Focused
	} else {
		// A first run started from where the person is still working, as Constructor's
		// Run is, opens behind it as its restarts do. Show app brings it forward.
		options.ShowInactive = os.Getenv(devrun.StayBehindEnv) != ""
		// Noted now, because the first place is not read until the window settles. A
		// run shorter than that would otherwise leave the next one looking like the first.
		writePlace(path, key, place{Focused: !options.ShowInactive})
	}
	width, height := cmp.Or(options.Width, defaultWidth), cmp.Or(options.Height, defaultHeight)
	return func(window *Window) { go watchPlace(window, path, key, last, width, height, askedWidth, askedHeight) }
}

// watchPlace notes a window's place as it changes. width and height are what the
// window was asked to be: its options size the content, but on macOS and Windows
// reading the size includes the frame, and so what is noted must leave that out or
// every restart would grow the window by its title bar.
func watchPlace(window *Window, path, key string, last place, width, height, askedWidth, askedHeight int) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return
	}
	// A window that has just opened may not be where it is going yet.
	settled := time.After(2 * placeWatch)
	select {
	case <-settled:
	case <-window.Done():
		return
	}
	if last.noted() {
		putBack(window.Native, last)
	}
	if sized := window.sized.Load(); sized != nil {
		width, height = sized[0], sized[1]
	}
	frameWidth, frameHeight := 0, 0
	if actualWidth, actualHeight := window.Native.Size(); width > 0 && height > 0 && actualWidth > 0 {
		frameWidth, frameHeight = actualWidth-width, actualHeight-height
	}
	ticks := time.NewTicker(placeWatch)
	defer ticks.Stop()
	for {
		current, ok := placeOf(window.Native, last, frameWidth, frameHeight)
		current.AskedWidth, current.AskedHeight = askedWidth, askedHeight
		if ok && current != last {
			writePlace(path, key, current)
			last = current
		}
		select {
		case <-ticks.C:
		case <-window.Done():
			return
		}
	}
}

// putBack corrects for a difference between where a window is put and where it says
// it is. An X11 window manager puts the frame where it is told, and reports the
// content, so left alone a window would walk by the size of its frame on each restart.
func putBack(native *application.WebviewWindow, wanted place) {
	if wanted.Maximised {
		return
	}
	x, y := position(native)
	if x == wanted.X && y == wanted.Y {
		return
	}
	x, y = wanted.X-(x-wanted.X), wanted.Y-(y-wanted.Y)
	if runtime.GOOS == "linux" {
		native.SetRelativePosition(x, y)
	} else {
		native.SetPosition(x, y)
	}
}

// position is what WebviewWindowOptions.X and Y mean on each platform.
func position(native *application.WebviewWindow) (int, int) {
	if runtime.GOOS == "linux" {
		return native.RelativePosition()
	}
	return native.Position()
}

// placeOf reads a window, keeping the last plain size and place of a maximised one
// so that it comes back to them when it is restored.
func placeOf(native *application.WebviewWindow, last place, frameWidth, frameHeight int) (place, bool) {
	if native.IsFullscreen() {
		return last, false
	}
	current := place{Maximised: native.IsMaximised(), Focused: native.IsFocused()}
	if current.Maximised {
		current.X, current.Y, current.Width, current.Height = last.X, last.Y, last.Width, last.Height
		return current, true
	}
	current.Width, current.Height = native.Size()
	current.Width, current.Height = current.Width-frameWidth, current.Height-frameHeight
	if current.Width <= 0 || current.Height <= 0 {
		return last, false
	}
	current.X, current.Y = position(native)
	return current, true
}

// keepsWidgets has a window's widgets and named properties kept across a rebuild under
// wails3 dev: where its scroll areas were, the focus, the caret, and what was typed
// into a control bound to nothing. The window is known by its name or title, as its
// place is; one with neither is kept as "window".
func keepsWidgets(options *WindowOptions) {
	newView, key := options.NewView, cmp.Or(options.Window.Name, options.Window.Title)
	if newView == nil || os.Getenv(devstate.Env) == "" {
		return
	}
	options.NewView = func() (*View, error) {
		view, err := newView()
		if err == nil && view != nil && view.UI != nil {
			devstate.KeepWindow(view.UI, key)
		}
		return view, err
	}
}
