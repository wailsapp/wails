package main

import (
	"fmt"

	"github.com/ebitengine/purego/objc"
	"github.com/wailsapp/wails/v3/pkg/application"
)

// describeWindow reads back from AppKit what a window turned into.
func describeWindow(win *application.WebviewWindow) string {
	result := ""
	application.InvokeSync(func() {
		send := objc.RegisterName
		window := objc.ID(uintptr(win.NativeWindow()))
		content := objc.Send[objc.ID](window, send("contentView"))
		layer := objc.Send[objc.ID](content, send("layer"))
		appearance := objc.Send[objc.ID](window, send("effectiveAppearance"))
		result = fmt.Sprintf("appearance=%s class=%s mask=%d opaque=%v layerOpaque=%v shadow=%v level=%d titlebarClear=%v titleVisibility=%d siblings=%d radius=%v",
			objc.Send[string](objc.Send[objc.ID](appearance, send("name")), send("UTF8String")),
			objc.Send[string](objc.Send[objc.ID](objc.Send[objc.ID](window, send("className")), send("description")), send("UTF8String")),
			objc.Send[uintptr](window, send("styleMask")),
			objc.Send[bool](window, send("isOpaque")),
			objc.Send[bool](layer, send("isOpaque")),
			objc.Send[bool](window, send("hasShadow")),
			objc.Send[int](window, send("level")),
			objc.Send[bool](window, send("titlebarAppearsTransparent")),
			objc.Send[int](window, send("titleVisibility")),
			objc.Send[uintptr](objc.Send[objc.ID](objc.Send[objc.ID](content, send("superview")), send("subviews")), send("count")),
			objc.Send[float64](layer, send("cornerRadius")))
	})
	return result
}
