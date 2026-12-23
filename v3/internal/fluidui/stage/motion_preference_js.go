package stage

import "syscall/js"

func readReducedMotion() (bool, error) {
	window := js.Global().Get("window")
	if window.Type() != js.TypeObject || window.Get("matchMedia").Type() != js.TypeFunction {
		return false, ErrMotionPreferenceUnavailable
	}
	return window.Call("matchMedia", "(prefers-reduced-motion: reduce)").Get("matches").Bool(), nil
}
