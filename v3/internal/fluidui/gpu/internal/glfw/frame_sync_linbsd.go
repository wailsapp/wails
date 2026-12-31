//go:build (freebsd || linux || netbsd) && !android

package glfw

// _NET_WM_SYNC_REQUEST precedes the ConfigureNotify it describes. Until that
// event arrives there is no size a completed frame can safely acknowledge.
// https://specifications.freedesktop.org/wm/latest/ar01s06.html#NET_WM_SYNC_REQUEST
func (w *Window) requestFrameSync(value uint64) {
	p := &w.platform
	p.syncMutex.Lock()
	defer p.syncMutex.Unlock()
	p.syncConfigured = false
	p.syncValue.Store(value)
	p.syncRequested.Store(true)
}

func (w *Window) configureFrameSync(width, height int) {
	p := &w.platform
	p.syncMutex.Lock()
	defer p.syncMutex.Unlock()
	p.syncWidth, p.syncHeight = width, height
	p.syncConfigured = p.syncRequested.Load()
}

// PrepareFrameSync is called on the graphics thread with the dimensions of
// the rendered screen. Capture the request before entering the buffer swap;
// a newer request must never be acknowledged by this frame.
func (w *Window) PrepareFrameSync(width, height int) {
	p := &w.platform
	p.syncMutex.Lock()
	defer p.syncMutex.Unlock()
	p.syncFrameValid = p.syncRequested.Load() && p.syncConfigured &&
		width > 0 && height > 0 && width == p.syncWidth && height == p.syncHeight
	p.syncFrameWidth, p.syncFrameHeight = width, height
	p.syncFrameValue = p.syncValue.Load()
}

// Under Xwayland a vsync-paced present is queued until the next frame callback.
// When the window manager resizes the window in between, that queued present
// copies the previous frame into the reallocated window pixmap, leaving the
// newly exposed strip undefined, and the acknowledgement then releases that
// stale pixmap to the compositor before the frame drawn at the new size lands.
// An immediate present executes as the request is processed, so the frame
// whose swap precedes the acknowledgement is in the pixmap first. Stay
// immediate for a few swaps after each acknowledgement: during a drag the
// next request follows within a frame or two.
const resizeImmediateSwaps = 8

// PresentImmediately is called on the graphics thread before each swap. It
// reports whether this swap belongs to an interactive resize and should not
// wait for the display.
func (w *Window) PresentImmediately() bool {
	p := &w.platform
	p.syncMutex.Lock()
	defer p.syncMutex.Unlock()
	if p.syncRequested.Load() {
		tracePresentationSize("present-immediate", resizeImmediateSwaps, 0, 0)
		return true
	}
	if p.syncImmediateSwaps <= 0 {
		return false
	}
	p.syncImmediateSwaps--
	tracePresentationSize("present-immediate", p.syncImmediateSwaps, 0, 0)
	return true
}

func (w *Window) frameSyncMatchesEGL() bool {
	p := &w.platform
	p.syncMutex.Lock()
	valid := p.syncFrameValid
	width, height := p.syncFrameWidth, p.syncFrameHeight
	p.syncMutex.Unlock()
	if !valid {
		return false
	}
	egl := &_glfw.platformContext.egl
	var actualWidth, actualHeight int32
	return egl.QuerySurface != nil &&
		egl.QuerySurface(egl.display, w.context.platform.egl.surface, 0x3057, &actualWidth) &&
		egl.QuerySurface(egl.display, w.context.platform.egl.surface, 0x3056, &actualHeight) &&
		int(actualWidth) == width && int(actualHeight) == height
}
