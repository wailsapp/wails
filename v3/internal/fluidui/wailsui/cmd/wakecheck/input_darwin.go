//go:build darwin && !ios

package main

import (
	"github.com/ebitengine/purego/objc"
	"github.com/wailsapp/wails/v3/pkg/application"
)

func injectText(window *application.WebviewWindow, text string) {
	sel := objc.RegisterName
	native := objc.ID(uintptr(window.NativeWindow()))
	view := objc.Send[objc.ID](native, sel("contentView"))
	value := objc.Send[objc.ID](objc.ID(objc.GetClass("NSString")), sel("stringWithUTF8String:"), text)
	type span struct{ Location, Length uintptr }
	objc.Send[struct{}](view, sel("insertText:replacementRange:"), value, span{^uintptr(0), 0})
}
