package application

import (
	"errors"
	"reflect"
	"testing"

	"github.com/wailsapp/wails/v3/internal/updatewindow"
	"github.com/wailsapp/wails/v3/pkg/updater"
)

// updateWindowContent is a Content that answers with what a test gives it.
type updateWindowContent struct {
	window *WebviewWindow
	err    error
	got    *WebviewWindowOptions
	// instead is what it got to call if it cannot draw.
	instead *func() bool
}

func (c updateWindowContent) NewUpdateWindow(_ *App, options WebviewWindowOptions, instead func() bool) (*WebviewWindow, error) {
	*c.got, *c.instead = options, instead
	return c.window, c.err
}

// The updater gets the window that FluidUI left for it, and otherwise nil, for its page.
func TestUpdaterHostOpensANativeWindow(t *testing.T) {
	content, app := updatewindow.Content, globalApplication
	t.Cleanup(func() { updatewindow.Content, globalApplication = content, app })
	globalApplication = &App{}
	window := &WebviewWindow{}
	var (
		got     WebviewWindowOptions
		instead func() bool
	)
	for _, test := range []struct {
		name    string
		content any
		opens   bool
	}{
		{"nothing left", nil, false},
		{"no content", "content", false},
		{"a window", updateWindowContent{window: window, got: &got, instead: &instead}, true},
		{"an error", updateWindowContent{err: errors.New("off"), got: &got, instead: &instead}, false},
		{"neither", updateWindowContent{got: &got, instead: &instead}, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, instead = WebviewWindowOptions{}, nil
			updatewindow.Content = test.content
			pages := 0
			handle := newUpdaterHost(globalApplication).OpenNativeWindow(updater.WindowOptions{Title: "News", Width: 1, Height: 2, Frameless: true, AlwaysOnTop: true, DisableResize: true}, func() { pages++ })
			if !test.opens {
				if handle != nil { // not even one that holds nothing
					t.Fatalf("got %#v", handle)
				}
				return
			}
			if opened, ok := handle.(*updaterWindowHandle); !ok || opened.win != window {
				t.Fatalf("got %#v", handle)
			}
			if want := (WebviewWindowOptions{Title: "News", Width: 1, Height: 2, Frameless: true, AlwaysOnTop: true, DisableResize: true}); !reflect.DeepEqual(got, want) {
				t.Fatalf("the window got %+v, want %+v", got, want)
			}
			// Without WebKitGTK there is no page, and to try would end the application.
			if opened := instead(); opened != canShowPages() || opened != (pages == 1) {
				t.Errorf("it opened something instead: %v, and %d pages; there can be pages: %v", opened, pages, canShowPages())
			}
		})
	}
}
