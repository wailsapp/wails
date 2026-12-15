package stage

import (
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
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
