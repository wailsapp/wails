//go:build !production && !wails_no_nethttp

package application

import (
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/wailsapp/wails/v3/internal/assetserver"
	"github.com/wailsapp/wails/v3/internal/devruntime"
	"github.com/wailsapp/wails/v3/pkg/events"
)

var devMode = false

// awaitsWebview reports whether any window will load a page and report in. One with native
// content draws itself, and never does.
func awaitsWebview(windows []Window) bool {
	for _, window := range windows {
		if w, ok := window.(*WebviewWindow); !ok || w.options.NativeContent == nil {
			return true
		}
	}
	return false
}

func (a *App) preRun() error {
	if os.Getenv(devruntime.TokenEnv) != "" {
		a.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(*ApplicationEvent) {
			// Only a webview shakes hands. An application with none, whether tray-only or
			// all GPU windows, is as ready as it will get.
			if !awaitsWebview(a.Window.GetAll()) {
				devruntime.Notify()
			}
		})
	}
	// Check for frontend server url
	frontendURL := assetserver.GetDevServerURL()
	if frontendURL != "" {
		devMode = true
		// We want to check if the frontend server is running by trying to http get the url
		// and if it is not, we wait 500ms and try again for a maximum of 10 times. If it is
		// still not available, we return an error.
		// This is to allow the frontend server to start up before the backend server.
		client := http.Client{}
		experimentalDev := os.Getenv(devruntime.TokenEnv) != ""
		if experimentalDev {
			client.Timeout = 3 * time.Second
		}
		a.Logger.Info("Waiting for frontend dev server to start...", "url", frontendURL)
		for i := 0; i < 10; i++ {
			response, err := client.Get(frontendURL)
			if response != nil {
				response.Body.Close()
			}
			if err != nil && experimentalDev {
				fmt.Fprintf(os.Stderr, "Wails frontend readiness: %v\n", err)
			}
			if err == nil {
				a.Logger.Info("Connected to frontend dev server!")
				return nil
			}
			// Wait 500ms
			time.Sleep(500 * time.Millisecond)
			if i%2 == 0 {
				a.Logger.Info("Retrying...")
			}
		}
		a.fatal("unable to connect to frontend server. Please check it is running - FRONTEND_DEVSERVER_URL='%s'", frontendURL)
	}
	return nil
}

func (a *App) postQuit() {
	if devMode {
		a.Logger.Info("The application has terminated, but the watcher is still running.")
		a.Logger.Info("To terminate the watcher, press CTRL+C")
	}
}

func (a *App) enableDevTools() {

}
