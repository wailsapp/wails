//go:build js

package browser

import (
	"errors"
	"syscall/js"
)

func open(target string) error {
	open := js.Global().Get("open")
	if open.IsUndefined() {
		return errors.New("there is no page to open a tab from")
	}
	tab := open.Invoke(target, "_blank")
	if tab.IsNull() {
		return errors.New("the browser blocked the new tab, which it only allows after a click")
	}
	tab.Set("opener", nil)
	return nil
}
