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
}

func (c updateWindowContent) NewWindow(_ *App, options WebviewWindowOptions) (*WebviewWindow, error) {
	*c.got = options
	return c.window, c.err
}

// The updater gets the window that FluidUI left for it, and otherwise nil, for its page.
func TestUpdaterHostOpensANativeWindow(t *testing.T) {
	content, app := updatewindow.Content, globalApplication
	t.Cleanup(func() { updatewindow.Content, globalApplication = content, app })
	globalApplication = &App{}
	window := &WebviewWindow{}
	for _, test := range []struct {
		name    string
		content func(got *WebviewWindowOptions) any
		opens   bool
	}{
		{"nothing left", func(*WebviewWindowOptions) any { return nil }, false},
		{"no content", func(*WebviewWindowOptions) any { return "content" }, false},
		{"a window", func(got *WebviewWindowOptions) any { return updateWindowContent{window: window, got: got} }, true},
		{"an error", func(got *WebviewWindowOptions) any { return updateWindowContent{err: errors.New("off"), got: got} }, false},
		{"neither", func(got *WebviewWindowOptions) any { return updateWindowContent{got: got} }, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			var got WebviewWindowOptions
			updatewindow.Content = test.content(&got)
			handle := newUpdaterHost(globalApplication).OpenNativeWindow(updater.WindowOptions{Title: "News", Width: 1, Height: 2, Frameless: true, AlwaysOnTop: true, DisableResize: true})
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
		})
	}
}
