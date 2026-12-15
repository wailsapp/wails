//go:build android && cgo

package wailsui

import (
	"encoding/json"
	"image/color"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestAndroidEditor(t *testing.T) {
	f := useFakeAndroid(t)
	toolkit := fluidui.NewUI()
	field := &fluidui.Widget{ID: "name", Kind: fluidui.InputKind, Bounds: fluidui.Rect{X: 10, Y: 10, W: 200, H: 36}, Text: "a😀b"}
	if err := toolkit.Add(field); err != nil {
		t.Fatal(err)
	}
	s := newAndroidSurface(t, Options{NewSession: func(Metrics) (Session, error) {
		return Session{Game: &pageGame{page: color.NRGBA{A: 255}}, Accessibility: toolkit}, nil
	}})
	surfaceCreated()
	Java_com_wails_app_WailsGPUView_nativeSurfaceChanged(nil, 0, 1080, 2400, 2.625)
	frame := func() { Java_com_wails_app_WailsGPUView_nativeDrawFrame(nil, 0) }
	frame()
	if len(f.editors) != 0 {
		t.Fatalf("a field without focus is shown: %v", f.editors)
	}
	if err := toolkit.Focus("name"); err != nil {
		t.Fatal(err)
	}
	frame()
	shown := func() (e mobileEditor) {
		if last := f.editors[len(f.editors)-1]; last != "" {
			if err := json.Unmarshal([]byte(last), &e); err != nil {
				t.Fatal(err)
			}
		}
		return e
	}
	if len(f.editors) != 1 || shown().Text != "a😀b" || len(shown().Rows) != 1 || len(shown().Rows[0].X) != 5 {
		t.Fatalf("shown=%v", f.editors)
	}
	frame()
	if len(f.editors) != 1 {
		t.Fatal("a field that is as it was is shown again")
	}

	// What is typed waits for a frame, which says the last of it that it has.
	id := shown().ID
	asked := f.requests.Load()
	editReplace(1, id, 1, 3, "xy")
	editReplace(2, id, 3, 3, "z")
	if field.Text != "a😀b" || f.requests.Load() == asked {
		t.Fatalf("text=%q requests=%d", field.Text, f.requests.Load())
	}
	Java_com_wails_app_WailsGPUView_nativeEditSelect(nil, 0, 3, cgoLong(id), 0, 2)
	Java_com_wails_app_WailsGPUView_nativeEditMark(nil, 0, 4, cgoLong(id), 1, 4)
	frame()
	if field.Text != "axyzb" || shown().Applied != 4 || shown().Start != 0 || shown().End != 2 || shown().MarkedEnd != 4 {
		t.Fatalf("text=%q shown=%+v", field.Text, shown())
	}
	Java_com_wails_app_WailsGPUView_nativeEditKey(nil, 0, 5, 66) // Enter
	Java_com_wails_app_WailsGPUView_nativeEditKey(nil, 0, 6, 99999)
	editReplace(7, id, 5, 5, "!")
	frame()
	if field.Text != "axyzb" {
		t.Fatalf("typed before the key it followed: %q", field.Text)
	}
	frame()
	if field.Text != "axyzb!" || shown().Applied != 7 {
		t.Fatalf("text=%q shown=%+v", field.Text, shown())
	}

	// A new activity's view is shown the field again, and one that loses focus is not.
	n := len(f.editors)
	s.editor = ""
	frame()
	if len(f.editors) != n+1 {
		t.Fatal("a new view was not shown the field")
	}
	toolkit.Blur()
	frame()
	if f.editors[len(f.editors)-1] != "" {
		t.Fatalf("the field is still shown: %v", f.editors)
	}
	androidHost.Store(nil)
	editReplace(8, id, 0, 0, "x")
	Java_com_wails_app_WailsGPUView_nativeEditSelect(nil, 0, 9, cgoLong(id), 0, 0)
	Java_com_wails_app_WailsGPUView_nativeEditMark(nil, 0, 10, cgoLong(id), 0, 0)
	Java_com_wails_app_WailsGPUView_nativeEditKey(nil, 0, 11, 66)
}
