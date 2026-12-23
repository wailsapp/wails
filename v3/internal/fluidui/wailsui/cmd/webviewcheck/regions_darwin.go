//go:build darwin && !ios

package main

import (
	"fmt"
	"github.com/ebitengine/purego/objc"
	"github.com/wailsapp/wails/v3/pkg/application"
	"strings"
)

type point struct{ X, Y float64 }
type rect struct {
	Origin point
	Size   struct{ W, H float64 }
}

func verifyNativeRegions(window *application.WebviewWindow, bounds application.Rect) error {
	return application.InvokeSyncWithError(func() error {
		sel := objc.RegisterName
		root := objc.Send[objc.ID](objc.ID(uintptr(window.NativeWindow())), sel("contentView"))
		box := objc.Send[rect](root, sel("bounds"))
		flipped := objc.Send[bool](root, sel("isFlipped"))
		for _, tc := range []struct {
			x, y    int
			browser bool
		}{{20, 20, true}, {20, 100, false}, {20, 140, true}, {0, 0, false}, {-5, 20, false}} {
			p := point{float64(bounds.X + tc.x), float64(bounds.Y + tc.y)}
			if !flipped {
				p.Y = box.Size.H - p.Y
			}
			parent := objc.Send[objc.ID](root, sel("superview"))
			p = objc.Send[point](root, sel("convertPoint:toView:"), p, parent)
			hit := objc.Send[objc.ID](root, sel("hitTest:"), p)
			browser := false
			for v := hit; v != 0; v = objc.Send[objc.ID](v, sel("superview")) {
				name := objc.Send[string](objc.Send[objc.ID](v, sel("className")), sel("UTF8String"))
				if strings.Contains(name, "WKWebView") {
					browser = true
					break
				}
			}
			if browser != tc.browser {
				return fmt.Errorf("Cocoa hit region %d,%d browser=%v want=%v", tc.x, tc.y, browser, tc.browser)
			}
		}
		return nil
	})
}
