//go:build linux && (purego || fluidui) && !gtk3 && !android && !server && !gpuview

package wailsui

import "github.com/ebitengine/purego"

var (
	webViewsPublishCallback = purego.NewCallback(func(data uintptr) uintptr {
		webViewsPublish(data)
		return 0 // G_SOURCE_REMOVE
	})
	webViewsReleaseCallback = purego.NewCallback(func(data uintptr) { deleteHostHandle(data) })
)

// idleOnce runs what the handle holds in the next idle turn, and lets go of the handle
// whether it ran or was cancelled.
func idleOnce(handle uintptr) (cancel func()) {
	source := g_idle_add_full(gPriorityHighIdle, webViewsPublishCallback, handle, webViewsReleaseCallback)
	return func() { g_source_remove(source) }
}
