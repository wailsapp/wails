//go:build linux && !gtk3 && !android && !server && !cef

package application

func gtkDispatch(fn func()) {
	go func() {
		defer handlePanic()
		fn()
	}()
}
