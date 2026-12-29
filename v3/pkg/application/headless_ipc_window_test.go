//go:build !ios && !android

package application

import (
	"testing"
	"time"
)

// The frontend's wire contract for every window method: which platform calls
// each one makes, what it answers and how bad arguments are rejected.
func TestHeadlessIPCWindowMethods(t *testing.T) {
	c, w := newIPC(t)
	if err := c.h.app.Screen.LayoutScreens([]*Screen{mockScreen()}); err != nil {
		t.Fatal(err)
	}
	c.h.mock(w).Update(func(s *MockWindowState) { s.X, s.Y, s.Zoom = 10, 20, 1.5 })
	c.h.rec.Take()

	// Every method with no arguments, in ID order, so that renumbering or
	// adding a method shows up.
	cases := []ipcCase{}
	for method := WindowPosition; method <= WindowSetScreen; method++ {
		if method == WindowFilesDropped {
			continue
		}
		cases = append(cases, ipcCase{Name: windowMethodNames[method], Method: method, Args: `{}`})
	}
	cases = append(cases, ipcCase{Name: "unknown", Method: 999, Args: `{}`})
	c.h.snapshot("ipc/window_methods_without_args", c.table(windowRequest, cases))

	cases = []ipcCase{
		{Name: "SetPosition", Method: WindowSetPosition, Args: `{"x":1,"y":2}`},
		{Name: "SetPosition missing y", Method: WindowSetPosition, Args: `{"x":1}`},
		{Name: "Position", Method: WindowPosition},
		{Name: "SetRelativePosition", Method: WindowSetRelativePosition, Args: `{"x":3,"y":4}`},
		{Name: "SetRelativePosition missing y", Method: WindowSetRelativePosition, Args: `{"x":3}`},
		{Name: "SetAlwaysOnTop", Method: WindowSetAlwaysOnTop, Args: `{"alwaysOnTop":true}`},
		{Name: "SetBackgroundColour", Method: WindowSetBackgroundColour, Args: `{"r":1,"g":2,"b":3,"a":4}`},
		{Name: "SetBackgroundColour missing g", Method: WindowSetBackgroundColour, Args: `{"r":1}`},
		{Name: "SetBackgroundColour missing b", Method: WindowSetBackgroundColour, Args: `{"r":1,"g":2}`},
		{Name: "SetBackgroundColour missing a", Method: WindowSetBackgroundColour, Args: `{"r":1,"g":2,"b":3}`},
		{Name: "SetFrameless", Method: WindowSetFrameless, Args: `{"frameless":true}`},
		{Name: "SetFullscreenButtonEnabled off", Method: WindowSetFullscreenButtonEnabled, Args: `{"enabled":false}`},
		{Name: "SetMaxSize", Method: WindowSetMaxSize, Args: `{"width":1000,"height":900}`},
		{Name: "SetMaxSize missing height", Method: WindowSetMaxSize, Args: `{"width":1}`},
		{Name: "SetMinSize", Method: WindowSetMinSize, Args: `{"width":100,"height":90}`},
		{Name: "SetMinSize missing height", Method: WindowSetMinSize, Args: `{"width":1}`},
		{Name: "SetResizable", Method: WindowSetResizable, Args: `{"resizable":false}`},
		{Name: "Resizable", Method: WindowResizable},
		{Name: "SetSize", Method: WindowSetSize, Args: `{"width":640,"height":480}`},
		{Name: "SetSize missing height", Method: WindowSetSize, Args: `{"width":1}`},
		{Name: "Size", Method: WindowSize},
		{Name: "SetTitle", Method: WindowSetTitle, Args: `{"title":"hello"}`},
		{Name: "SetZoom", Method: WindowSetZoom, Args: `{"zoom":2}`},
		{Name: "GetZoom", Method: WindowGetZoom},
		{Name: "SetScreen", Method: WindowSetScreen, Args: `{"screenID":"mock-screen"}`},
		{Name: "SetScreen unknown", Method: WindowSetScreen, Args: `{"screenID":"nope"}`},
		{Name: "FilesDropped bad payload", Method: WindowFilesDropped, Args: `{"x":"left"}`},
	}
	c.h.snapshot("ipc/window_methods_with_args", c.table(windowRequest, cases))

	c.h.mock(w).PrintErr = errorString("no printer")
	c.h.mock(w).ScreenErr = errorString("no screen")
	c.h.snapshot("ipc/window_methods_failing", c.table(windowRequest, []ipcCase{
		{Name: "Print", Method: WindowPrint},
		{Name: "GetScreen", Method: WindowGetScreen},
	}))

	c.h.snapshot("ipc/window_files_dropped", c.table(windowRequest, []ipcCase{{
		Name:   "FilesDropped",
		Method: WindowFilesDropped,
		Args:   `{"filenames":["a.txt"],"x":5,"y":6,"elementDetails":{"id":"zone","classList":["c"],"attributes":{"k":"v"}}}`,
	}}))
	select {
	case message := <-windowDragAndDropBuffer:
		c.h.snapshot("ipc/window_files_dropped_message", map[string]any{
			"filenames": message.filenames, "target": message.DropTarget, "forThisWindow": message.windowId == w.ID(),
		})
	case <-time.After(time.Second):
		// In server builds other tests leave App.Run readers on this channel.
		if !System.IsServer() {
			t.Fatal("dropped files were not forwarded")
		}
	}
}

type errorString string

func (e errorString) Error() string { return string(e) }
