//go:build darwin && !ios

package macos

import (
	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

var unignoredAncestor func(objc.ID) objc.ID

func registerParentFunctions(handle uintptr) error {
	symbol, err := purego.Dlsym(handle, "NSAccessibilityUnignoredAncestor")
	if err != nil {
		return err
	}
	purego.RegisterFunc(&unignoredAncestor, symbol)
	return nil
}

func nativeRootParent(view objc.ID, bounds fluidui.Rect) (objc.ID, fluidui.Rect) {
	vb := objc.Send[rect](view, sel("bounds"))
	local := bounds
	local.Y = vb.Size.H - bounds.Y - bounds.H
	parent := unignoredAncestor(view)
	window := objc.Send[objc.ID](view, sel("window"))
	if parent == 0 || parent == view || window == 0 {
		return view, local
	}
	// AX parents must participate in the accessibility hierarchy. Skipping an
	// ignored NSView also changes the coordinate space of FrameInParentSpace.
	x, y := vb.Origin.X+bounds.X, vb.Origin.Y+bounds.Y
	if !objc.Send[bool](view, sel("isFlipped")) {
		y = vb.Origin.Y + vb.Size.H - bounds.Y - bounds.H
	}
	base := objc.Send[rect](view, sel("convertRect:toView:"), rect{point{x, y}, size{bounds.W, bounds.H}}, objc.ID(0))
	screen := objc.Send[rect](window, sel("convertRectToScreen:"), base)
	parentFrame := objc.Send[rect](parent, sel("accessibilityFrame"))
	return parent, fluidui.Rect{X: screen.Origin.X - parentFrame.Origin.X, Y: screen.Origin.Y - parentFrame.Origin.Y, W: screen.Size.W, H: screen.Size.H}
}
