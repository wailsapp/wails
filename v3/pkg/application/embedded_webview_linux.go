//go:build linux && cgo && !purego && !fluidui && !gtk3 && !android && !server && !gpuview

package application

/*
void fluidui_web_prepare(void *window);
*/
import "C"

// Install the overlay before Attach can realise a GPU surface. Reparenting an
// existing GtkGLArea destroys its GL context and the renderer's shared textures.
func prepareEmbeddedWebViews(parent *WebviewWindow) { C.fluidui_web_prepare(parent.NativeWindow()) }
