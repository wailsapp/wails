package stage

// retainedCheckFrame reports whether TestRetainedFramesAreTheWholeFrames checks a frame against
// a whole drawing of it. At 1x every frame is checked. At 2x the frames drawn in part
// are, and the last: device-pixel regions are what 2x adds, a frame drawn whole is the whole
// frame already, and a frame that drew nothing leaves its picture to the next check, which
// compares all of it, so a missed repaint is still found, a frame or two later.
func retainedCheckFrame(scale float64, drewInPart, last bool) bool {
	return scale == 1 || drewInPart || last
}
