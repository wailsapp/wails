//go:build darwin && !ios

package main

import (
	"github.com/ebitengine/purego/objc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

func nativeCaret(win *window.Window) fluidui.Rect {
	if win == nil {
		return fluidui.Rect{}
	}
	type point struct{ X, Y float64 }
	type size struct{ W, H float64 }
	type rectangle struct {
		Origin point
		Size   size
	}
	type span struct{ Location, Length uintptr }
	native := objc.ID(uintptr(win.Native.NativeWindow()))
	view := objc.Send[objc.ID](native, objc.RegisterName("contentView"))
	selection := objc.Send[span](view, objc.RegisterName("selectedRange"))
	caret := objc.Send[rectangle](view, objc.RegisterName("firstRectForCharacterRange:actualRange:"), selection, uintptr(0))
	return fluidui.Rect{X: caret.Origin.X, Y: caret.Origin.Y, W: caret.Size.W, H: caret.Size.H}
}

func nativeInputSource(win *window.Window) string {
	if win == nil {
		return ""
	}
	native := objc.ID(uintptr(win.Native.NativeWindow()))
	view := objc.Send[objc.ID](native, objc.RegisterName("contentView"))
	context := objc.Send[objc.ID](view, objc.RegisterName("inputContext"))
	if context == 0 {
		return "no-input-context"
	}
	source := objc.Send[objc.ID](context, objc.RegisterName("selectedKeyboardInputSource"))
	if source == 0 {
		return "no-selected-source"
	}
	return objc.Send[string](source, objc.RegisterName("UTF8String"))
}
