package uihost

import "os"

// ChooseFileEnv, when set, is the file a running application's file chooser answers
// with, for every question, without showing anything: a test or a tool driving the
// application headless sets it, as wails3 shot sets ShotEnv. A shipped application
// does not answer it.
const ChooseFileEnv = "WAILS_CHOOSE_FILE"

// ChosenFile is the file ChooseFileEnv names, if it is set and this build answers it.
func ChosenFile() (string, bool) {
	path := os.Getenv(ChooseFileEnv)
	if path == "" || !shotsEnabled {
		return "", false
	}
	return path, true
}
