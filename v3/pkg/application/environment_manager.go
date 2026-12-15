package application

import (
	"runtime"

	"github.com/wailsapp/wails/v3/internal/fileexplorer"
	"github.com/wailsapp/wails/v3/internal/operatingsystem"
)

// EnvironmentManager manages environment-related operations
type EnvironmentManager struct {
	app *App
}

// darkModeBeforeRun reads the desktop's appearance on a platform that can say with no
// application running: what it reads belongs to the system, not to the application.
var darkModeBeforeRun func() bool

// newEnvironmentManager creates a new EnvironmentManager instance
func newEnvironmentManager(app *App) *EnvironmentManager {
	return &EnvironmentManager{
		app: app,
	}
}

// Info returns environment information
func (em *EnvironmentManager) Info() EnvironmentInfo {
	info, _ := operatingsystem.Info()
	result := EnvironmentInfo{
		OS:     runtime.GOOS,
		Arch:   runtime.GOARCH,
		Debug:  em.app.isDebugMode,
		OSInfo: info,
	}
	result.PlatformInfo = em.app.platformEnvironment()
	return result
}

// IsDarkMode returns true if the system is in dark mode. On macOS, Windows and Linux it
// can be asked at any time, before Run as well. On iOS and Android, and on a server, there
// is nothing to ask until the application is running, and it is false until then.
func (em *EnvironmentManager) IsDarkMode() bool {
	if em.app.impl != nil {
		return em.app.impl.isDarkMode()
	}
	return darkModeBeforeRun != nil && darkModeBeforeRun()
}

// GetAccentColor returns the system accent color
func (em *EnvironmentManager) GetAccentColor() string {
	if em.app.impl == nil {
		return "rgb(0,122,255)"
	}
	return em.app.impl.getAccentColor()
}

// OpenFileManager opens the file manager at the specified path, optionally selecting the file
func (em *EnvironmentManager) OpenFileManager(path string, selectFile bool) error {
	return InvokeSyncWithError(func() error {
		return fileexplorer.OpenFileManager(path, selectFile)
	})
}

func (em *EnvironmentManager) HasFocusFollowsMouse() bool {
	if runtime.GOOS != "linux" {
		return false
	}
	info := em.app.platformEnvironment()
	if ffm, ok := info["focusFollowsMouse"].(bool); ok {
		return ffm
	}
	return false
}
