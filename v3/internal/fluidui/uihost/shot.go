package uihost

import (
	"os"
	"strconv"
)

// A running application reads a shot request from these. wails3 shot sets them,
// and the window host draws the first window to Path and ends the process.
const (
	ShotEnv       = "WAILS_SHOT"
	ShotDarkEnv   = "WAILS_SHOT_DARK"
	ShotWidthEnv  = "WAILS_SHOT_WIDTH"
	ShotHeightEnv = "WAILS_SHOT_HEIGHT"
)

// Shot asks for a picture of the first window. A zero size uses the window's.
type Shot struct {
	Path          string
	Dark          bool
	Width, Height int
}

// Environment is the request as process environment.
func (s Shot) Environment() []string {
	env := []string{ShotEnv + "=" + s.Path}
	if s.Dark {
		env = append(env, ShotDarkEnv+"=1")
	}
	if s.Width > 0 {
		env = append(env, ShotWidthEnv+"="+strconv.Itoa(s.Width))
	}
	if s.Height > 0 {
		env = append(env, ShotHeightEnv+"="+strconv.Itoa(s.Height))
	}
	return env
}

// RequestedShot reads the request from the environment, if there is one. A shipped
// application does not answer one.
func RequestedShot() (Shot, bool) {
	path := os.Getenv(ShotEnv)
	if path == "" || !shotsEnabled {
		return Shot{}, false
	}
	width, _ := strconv.Atoi(os.Getenv(ShotWidthEnv))
	height, _ := strconv.Atoi(os.Getenv(ShotHeightEnv))
	return Shot{Path: path, Dark: os.Getenv(ShotDarkEnv) != "", Width: width, Height: height}, true
}
