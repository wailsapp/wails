//go:build linux && cgo && !purego && !fluidui && !gtk3 && !android && !server && !gpuview

package wailsui

/*
#include <glib.h>
#include <stdint.h>
extern void fluiduiWebViewsPublish(uintptr_t handle);
extern void fluiduiWebViewsRelease(uintptr_t handle);
static gboolean webviews_publish(gpointer data){fluiduiWebViewsPublish((uintptr_t)data);return G_SOURCE_REMOVE;}
static void webviews_release(gpointer data){fluiduiWebViewsRelease((uintptr_t)data);}
static guint webviews_defer(uintptr_t handle){return g_idle_add_full(G_PRIORITY_HIGH_IDLE,webviews_publish,(gpointer)handle,webviews_release);}
*/
import "C"

// idleOnce runs what the handle holds in the next idle turn, and lets go of the handle
// whether it ran or was cancelled.
func idleOnce(handle uintptr) (cancel func()) {
	source := C.webviews_defer(C.uintptr_t(handle))
	return func() { C.g_source_remove(source) }
}

//export fluiduiWebViewsPublish
func fluiduiWebViewsPublish(handle C.uintptr_t) { webViewsPublish(uintptr(handle)) }

//export fluiduiWebViewsRelease
func fluiduiWebViewsRelease(handle C.uintptr_t) { deleteHostHandle(uintptr(handle)) }
