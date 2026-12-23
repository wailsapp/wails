//go:build js

package ui

import (
	"math"
	"syscall/js"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/hosttouch"
)

func TestBrowserCanvasCoordinates(t *testing.T) {
	if !document.Truthy() {
		t.Skip("requires a real browser document")
	}
	old := canvas
	canvas = document.Call("createElement", "canvas")
	style := canvas.Get("style")
	style.Set("position", "fixed")
	style.Set("left", "17px")
	style.Set("top", "-15px")
	document.Get("body").Call("appendChild", canvas)
	defer func() { canvas.Call("remove"); canvas = old }()
	u := &UserInterface{}
	u.context = &context{screenWidth: 300, screenHeight: 300, offscreenWidth: 100, offscreenHeight: 100, virtualKeyboardOffsetY: -30}
	for _, scale := range []float64{1, 2, 3} {
		x, y := u.browserClientPositionToLogical(32, 0, scale)
		wantX, wantY := 15*scale/3, (15*scale+30)/3
		if x != wantX || y != wantY {
			t.Fatalf("scale%v logical=(%v,%v), want(%v,%v)", scale, x, y, wantX, wantY)
		}
		cx, cy := u.browserLogicalPositionToClient(x, y, scale)
		if cx != 32 || cy != 0 {
			t.Fatalf("fullscreen inverse=(%v,%v)", cx, cy)
		}
	}
	u.savedCursorX, u.savedCursorY = math.NaN(), math.NaN()
	u.cursorXInClient, u.cursorYInClient = 32, 0
	u.touchesInClient = []touchInClient{{id: 1, x: 32, y: 0}}
	if err := u.updateInputStateForFrame(3); err != nil {
		t.Fatal(err)
	}
	if u.inputState.CursorX != 15 || u.inputState.CursorY != 25 || len(u.inputState.Touches) != 1 || u.inputState.Touches[0].X != 15 || u.inputState.Touches[0].Y != 25 {
		t.Fatalf("polled mouse/touch disagree: %+v", u.inputState)
	}
	// Exercise the separate ordered-edge path with a browser TouchList shape.
	touch := js.ValueOf(map[string]any{"identifier": 1, "clientX": 32, "clientY": 0})
	item := js.FuncOf(func(js.Value, []js.Value) any { return touch })
	defer item.Release()
	changed := js.ValueOf(map[string]any{"length": 1, "item": item})
	e := js.ValueOf(map[string]any{"type": "touchstart", "targetTouches": []any{touch}, "changedTouches": changed})
	hosttouch.AppendTo(nil)
	u.enqueueFluidUITouches(e)
	got := hosttouch.AppendTo(nil)
	scale := theMonitor.DeviceScaleFactor()
	if len(got) != 1 || got[0].X != 15*scale/3 || got[0].Y != (15*scale+30)/3 {
		t.Fatalf("ordered touch: %+v", got)
	}
	style.Set("left", "0px")
	style.Set("top", "0px")
	x, y := u.browserClientPositionToLogical(32, 0, 3)
	if x != 32 || y != 10 {
		t.Fatalf("unchanged origin mapping=(%v,%v)", x, y)
	}
}
