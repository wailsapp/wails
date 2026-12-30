package stage

// HostOptions connects a hosted view to the tools in this module.
type HostOptions struct {
	// Automation optionally lets a tool inspect and drive the view.
	Automation AppAutomation
	// Preferences optionally selects system settings and a light/dark palette.
	// Nil follows accessibility and locale settings with the supplied theme.
	// Use an empty binding to keep every setting application-controlled.
	Preferences *PreferenceBinding
	// FrameObserver reports CPU submission after the retained frame is prepared.
	// It does not measure GPU completion or input-to-photon latency.
	FrameObserver func(FrameMetrics)
	// AroundContentSize wraps measuring for a window that sizes to its content, for a
	// view that holds its root at the size of the window.
	AroundContentSize func(measure func())
}
