//go:build darwin && !ios

package stage

import (
	"github.com/ebitengine/purego/objc"
)

func readReducedMotion() (bool, error) {
	// Ebitengine loads AppKit. This uses its existing pure-Go Objective-C
	// runtime; no C source, cgo wrapper, or platform material renderer is added.
	class := objc.GetClass("NSWorkspace")
	if class == 0 {
		return false, ErrMotionPreferenceUnavailable
	}
	workspace := objc.ID(class).Send(objc.RegisterName("sharedWorkspace"))
	selector := objc.RegisterName("accessibilityDisplayShouldReduceMotion")
	if workspace == 0 || !objc.Send[bool](workspace, objc.RegisterName("respondsToSelector:"), selector) {
		return false, ErrMotionPreferenceUnavailable
	}
	return objc.Send[bool](workspace, selector), nil
}
