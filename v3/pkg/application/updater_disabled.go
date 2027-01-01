//go:build wails_no_updater

package application

type updaterState struct{}

func handleUpdaterHelperMode() {}

func (a *App) initUpdater() {}
