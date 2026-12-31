package main

import (
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"math"
)

// inspectPreview creates repeatable native captures, including the exact state
// left behind when reverse playback reaches zero before later tracks start.
func (a *app) inspectPreview(preset string, seconds, rate float64) error {
	if math.IsNaN(seconds) || math.IsInf(seconds, 0) || math.IsNaN(rate) || math.IsInf(rate, 0) {
		return fmt.Errorf("timeline inspection values must be finite")
	}
	if seconds >= 0 {
		a.timeline.timeline.SetRate(rate)
		if rate < 0 {
			a.timeline.seek(a.timeline.timeline.Duration())
			a.timeline.timeline.Play()
			for a.timeline.timeline.Now() > seconds {
				delta := math.Min(1.0/60, (a.timeline.timeline.Now()-seconds)/math.Abs(rate))
				a.timeline.timeline.Advance(delta)
			}
		} else {
			a.timeline.seek(seconds)
		}
		a.timeline.pause()
	}
	if preset != "" {
		if _, ok := fluidui.AnimationPreset(preset); !ok {
			return fmt.Errorf("unknown Animate.css preset %q", preset)
		}
		a.playCSS(preset)
	}
	return nil
}
