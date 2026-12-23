package gpu

import (
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/ui"
	"time"
)

// WakeFrame lets the frame loop skip, or end early, the wait that paces an immediately
// presented frame (an interactive resize) to the refresh rate, because something it is waiting
// for (a layout made on another goroutine) is ready. It may be called from any goroutine. This is
// fluidui's local extension, not an upstream Ebitengine API.
func WakeFrame() { ui.WakeFrame() }

// SetFrameEventWait lets a desktop host wait for native input or ScheduleFrame
// for at most delay before its next update, without changing vsync. Call after
// drawing a settled frame; zero resumes continuous updates, negative waits until
// input or ScheduleFrame. The deadline uses
// monotonic time and includes presentation time. Other backends may ignore it.
func SetFrameEventWait(delay time.Duration) { ui.SetFrameEventWait(delay) }

// FrameEventWaiting reports an intentional native event wait.
func FrameEventWaiting() bool { return ui.FrameEventWaiting() }
