//go:build darwin && !ios

package main

import (
	"fmt"
	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	"github.com/wailsapp/wails/v3/internal/fluidui/wailsui"
)

type point struct{ X, Y float64 }

var sel = objc.RegisterName

func mouse(window *wailsui.Window, kind uintptr, method string, p point) {
	w := objc.ID(uintptr(window.Native.NativeWindow()))
	view := objc.Send[objc.ID](w, sel("contentView"))
	p = objc.Send[point](view, sel("convertPoint:toView:"), p, objc.ID(0))
	event := objc.Send[objc.ID](objc.ID(objc.GetClass("NSEvent")), sel("mouseEventWithType:location:modifierFlags:timestamp:windowNumber:context:eventNumber:clickCount:pressure:"), kind, p, uintptr(0), float64(0), objc.Send[int64](w, sel("windowNumber")), objc.ID(0), int64(0), int64(1), float32(1))
	objc.Send[struct{}](view, sel(method), event)
}
func exerciseDrag(source, target *wailsui.Window) {
	mouse(source, 1, "mouseDown:", point{10, 10})
	w := objc.ID(uintptr(target.Native.NativeWindow()))
	view := objc.Send[objc.ID](w, sel("contentView"))
	p := objc.Send[point](view, sel("convertPoint:toView:"), point{30, 30}, objc.ID(0))
	p = objc.Send[point](w, sel("convertPointToScreen:"), p)
	number := objc.Send[int64](objc.ID(objc.GetClass("NSWindow")), sel("windowNumberAtPoint:belowWindowWithWindowNumber:"), p, int64(0))
	fmt.Printf("TARGET screen=%+v target=%d hit=%d\n", p, objc.Send[int64](w, sel("windowNumber")), number)
	sw := objc.ID(uintptr(source.Native.NativeWindow()))
	sv := objc.Send[objc.ID](sw, sel("contentView"))
	p = objc.Send[point](sw, sel("convertPointFromScreen:"), p)
	p = objc.Send[point](sv, sel("convertPoint:fromView:"), p, objc.ID(0))
	mouse(source, 6, "mouseDragged:", p)
	mouse(source, 2, "mouseUp:", p)
}
func exerciseCancel(source *wailsui.Window) {
	mouse(source, 1, "mouseDown:", point{10, 10})
	mouse(source, 6, "mouseDragged:", point{30, 30})
	w := objc.ID(uintptr(source.Native.NativeWindow()))
	view := objc.Send[objc.ID](w, sel("contentView"))
	var create func(uintptr, uint16, bool) uintptr
	var release func(uintptr)
	purego.RegisterLibFunc(&create, purego.RTLD_DEFAULT, "CGEventCreateKeyboardEvent")
	purego.RegisterLibFunc(&release, purego.RTLD_DEFAULT, "CFRelease")
	native := create(0, 53, true)
	defer release(native)
	event := objc.Send[objc.ID](objc.ID(objc.GetClass("NSEvent")), sel("eventWithCGEvent:"), native)
	fmt.Printf("ESCAPE keycode=%d\n", objc.Send[uint16](event, sel("keyCode")))
	objc.Send[struct{}](view, sel("keyDown:"), event)
}
func exerciseDetach(source *wailsui.Window) {
	mouse(source, 1, "mouseDown:", point{10, 10})
	mouse(source, 6, "mouseDragged:", point{-1000, -1000})
	mouse(source, 2, "mouseUp:", point{-1000, -1000})
}

func activateWindows(source, target *wailsui.Window) {
	app := objc.Send[objc.ID](objc.ID(objc.GetClass("NSApplication")), sel("sharedApplication"))
	objc.Send[struct{}](app, sel("activateIgnoringOtherApps:"), true)
	objc.Send[struct{}](objc.ID(uintptr(source.Native.NativeWindow())), sel("orderFrontRegardless"))
	objc.Send[struct{}](objc.ID(uintptr(target.Native.NativeWindow())), sel("orderFrontRegardless"))
}
