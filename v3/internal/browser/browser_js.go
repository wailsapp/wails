//go:build js

package browser

import (
	"errors"
	"syscall/js"
)

func open(target string) (err error) {
	defer func() {
		switch e := recover().(type) {
		case nil:
		case js.Error:
			err = e
		default:
			panic(e)
		}
	}()
	// These would run with the rights of the application, or show content in its name.
	switch protocol := js.Global().Get("URL").New(target, js.Global().Get("location").Get("href")).Get("protocol").String(); protocol {
	case "javascript:", "data:", "vbscript:":
		return errors.New("cannot open a " + protocol + " URL")
	}
	open := js.Global().Get("open")
	if open.IsUndefined() {
		return errors.New("there is no page to open a tab from")
	}
	tab := open.Invoke(target, "_blank")
	if !tab.Truthy() {
		return errors.New("the browser blocked the new tab, which it only allows after a click")
	}
	tab.Set("opener", nil)
	return nil
}
