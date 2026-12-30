//go:build js

package browser

import (
	"errors"
	"syscall/js"
)

// open shows the address in a new tab, which gets no reference back to this page. The
// browser may block a tab that no click or key press led to, and does not say so.
func open(target string) error {
	window := js.Global().Get("window")
	if !window.Truthy() {
		return errors.New("there is no page to open a link from")
	}
	window.Call("open", target, "_blank", "noopener")
	return nil
}
