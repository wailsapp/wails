//go:build darwin && !ios && !server

package application

import (
	"fmt"
	"github.com/ebitengine/purego/objc"
	"math"
	"time"
)

type nativeContentPoint struct{ X, Y float64 }
type nativeContentSize struct{ W, H float64 }
type nativeContentRect struct {
	Origin nativeContentPoint
	Size   nativeContentSize
}

// contentChrome is the frame AppKit puts around a content rectangle.
func (w *macosWebviewWindow) contentChrome() (int, int) {
	window := objc.ID(uintptr(w.parent.NativeWindow()))
	frame := objc.Send[nativeContentRect](window, objc.RegisterName("frameRectForContentRect:"), nativeContentRect{})
	return int(math.Ceil(frame.Size.W)), int(math.Ceil(frame.Size.H))
}

// setContentSize does what setSize does not: it sets the content, and does not animate.
func (w *macosWebviewWindow) setContentSize(width, height int) {
	window := objc.ID(uintptr(w.parent.NativeWindow()))
	objc.Send[struct{}](window, objc.RegisterName("setContentSize:"), nativeContentSize{float64(width), float64(height)})
}

// activationWait bounds how long an opening window can remain transparent.
const activationWait = 500 * time.Millisecond

// A regular application launched from a shell may only become active once
// it has a window. Order the first window in immediately, hiding the change
// of title bar and shadow as it takes focus. Called on the AppKit thread.
func (w *macosWebviewWindow) showWhenActive() {
	if w.parent.isDestroyed() || w.parent.options.Hidden {
		return
	}
	if w.parent.options.ShowInactive || globalApplication.options.Mac.ActivationPolicy != ActivationPolicyRegular || applicationActive() {
		w.parent.Show()
		return
	}

	window := objc.ID(uintptr(w.parent.NativeWindow()))
	alpha := objc.Send[float64](window, objc.RegisterName("alphaValue"))
	setAlpha := objc.RegisterName("setAlphaValue:")
	objc.Send[struct{}](window, setAlpha, 0.0)
	w.parent.Show()

	// Never show the window a second time. It may have been hidden or
	// closed by the application while AppKit was activating it.
	go func() {
		deadline := time.Now().Add(activationWait)
		for {
			if InvokeSyncWithResult(func() bool {
				if w.parent.isDestroyed() || w.parent.impl != w {
					return true
				}
				if !applicationActive() && time.Now().Before(deadline) {
					return false
				}
				objc.Send[struct{}](window, setAlpha, alpha)
				return true
			}) {
				return
			}
			time.Sleep(5 * time.Millisecond)
		}
	}()
}

func applicationActive() bool {
	return objc.Send[bool](objc.ID(objc.GetClass("NSApplication")).Send(objc.RegisterName("sharedApplication")), objc.RegisterName("isActive"))
}

// attachNativeContent reports whether the native path handled window startup.
func (w *macosWebviewWindow) attachNativeContent() bool {
	options := w.parent.options
	native := options.NativeContent
	if native == nil {
		return false
	}
	if native.Attach == nil {
		globalApplication.handleFatalError(fmt.Errorf("native content requires Attach"))
		return true
	}
	w.parent.fitWorkArea()
	if err := native.Attach(w.parent); err != nil {
		globalApplication.handleError(err)
		w.parent.Close()
		return true
	}
	w.parent.sizeToContent()
	w.setHasShadow(!options.Mac.DisableShadow)
	if native.BeforeShow != nil {
		native.BeforeShow()
	}
	if !options.Hidden {
		w.showWhenActive()
	}
	return true
}
