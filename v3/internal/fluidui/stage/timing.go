package stage

import (
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// SyncToDisplay enables vsync and one UI update per rendered frame. Call before
// RunGame to support 60/120/144 Hz and other display rates. This changes Ebitengine's
// process-wide scheduling; applications with a fixed simulation can keep SetTPS.
// Component timers and input repeat use elapsed time in either mode.
func SyncToDisplay() {
	gpu.SetVsyncEnabled(true)
	gpu.SetTPS(gpu.SyncWithFPS)
}

type keyRepeatState struct {
	start, previous time.Duration
}

func (g *Stage) repeatKeyAt(key fluidui.Key, heldTicks int) bool {
	if g.keyRepeats == nil {
		g.keyRepeats = make(map[fluidui.Key]keyRepeatState)
	}
	if heldTicks == 0 {
		delete(g.keyRepeats, key)
		return false
	}
	s, held := g.keyRepeats[key]
	if heldTicks == 1 || !held {
		g.keyRepeats[key] = keyRepeatState{start: g.elapsed}
		return false
	}
	elapsed := g.elapsed - s.start
	repeat := repeatKey(key, elapsed, s.previous)
	s.previous = elapsed
	g.keyRepeats[key] = s
	return repeat
}

// Repeat navigation/deletion after 400ms, then at 30Hz. A delayed frame emits
// at most one repeat, and a repeated timestamp emits none. Characters already
// repeat through the native text-input path; shortcuts stay single-shot.
func repeatKey(key fluidui.Key, elapsed, previous time.Duration) bool {
	const delay = 400 * time.Millisecond
	const interval = time.Second / 30
	if elapsed < delay || elapsed <= previous {
		return false
	}
	if repeatableKey(key) {
		return previous < delay || (elapsed-delay)/interval != (previous-delay)/interval
	}
	return false
}

func repeatableKey(key fluidui.Key) bool {
	switch key {
	case fluidui.KeyLeft, fluidui.KeyRight, fluidui.KeyUp, fluidui.KeyDown, fluidui.KeyHome, fluidui.KeyEnd,
		fluidui.KeyPageUp, fluidui.KeyPageDown, fluidui.KeyBackspace, fluidui.KeyDelete:
		return true
	}
	return false
}
