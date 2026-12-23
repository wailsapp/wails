package media

import "math"

// RateController is optional; players without it omit playback-speed controls.
// Changing speed must preserve the current position and paused/playing intent.
type RateController interface {
	PlaybackRate() float64
	SetPlaybackRate(float64) error
}

func validRate(rate float64) bool { return !math.IsNaN(rate) && rate >= .25 && rate <= 4 }
