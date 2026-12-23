package stage

import (
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/inpututil"
)

// FramePending reports whether a demand-driven host must keep advancing the UI.
// Application Tick/Paint callbacks retain their separate scheduling contract;
// this method only describes the toolkit, input and diagnostic work it owns.
// Call after Draw, on the game's update goroutine.
func (g *Stage) FramePending() bool {
	if g.UI == nil || g.morph != nil || g.needsRasterize() || g.UI.HasPendingTimers() || g.UI.HasPendingSurfaceUpdates() ||
		g.FrameLimit > 0 || g.ScriptedInput != nil || g.Automation != nil || g.Reactive != nil {
		return true
	}
	// A demand-driven game paints only what was invalidated, whoever paints it.
	if !g.OnDemand && !g.PaintOnDemand && (g.Paint != nil || g.PaintPrepared != nil) {
		return true
	}
	if len(inpututil.AppendPressedKeys(nil)) > 0 {
		return true
	}
	for _, button := range []gpu.MouseButton{gpu.MouseButtonLeft, gpu.MouseButtonRight, gpu.MouseButtonMiddle} {
		if gpu.IsMouseButtonPressed(button) {
			return true
		}
	}
	return false
}
