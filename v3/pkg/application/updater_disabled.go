//go:build wails_no_updater

package application

type updaterField = struct{}

func handleUpdaterHelperMode() {}

func (a *App) initUpdater() {}
