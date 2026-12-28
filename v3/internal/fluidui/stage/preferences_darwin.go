package stage

import (
	"fmt"

	"github.com/ebitengine/purego/objc"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/systemprefs"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func readHostPreferences() (p fluidui.SystemPreferences, err error) {
	called := false
	gpu.RunOnMainThread(func() { called = true; p, err = readSystemPreferences() })
	if !called {
		err = fmt.Errorf("native main-thread dispatcher is not active")
	}
	return
}

// readHereFirst reads the settings now, for the first frame. On the main thread that is
// all of them. Elsewhere the worker would wait for the main thread, which is busy
// opening the window, so light or dark, which may be read from any thread, is read here
// and the rest follows from the worker.
func readHereFirst() (fluidui.SystemPreferences, error, bool) {
	if objc.Send[bool](objc.ID(objc.GetClass("NSThread")), objc.RegisterName("isMainThread")) {
		p, err := readSystemPreferences()
		return p, err, true
	}
	p, ok := systemprefs.ReadAppearance()
	return p, nil, ok
}
