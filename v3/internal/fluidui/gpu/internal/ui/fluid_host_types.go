//go:build windows || darwin || android || (linux && !android)

package ui

import (
	"image/color"
	"sync/atomic"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/hostscroll"
)

// hostTransparent reports a host whose window shows through where nothing is drawn.
func hostTransparent(host Host) bool {
	t, ok := host.(interface{ Transparent() bool })
	return ok && t.Transparent()
}

// Host is the concrete boundary between the native host's window ownership and frame
// execution. The host owns all window operations and delivers immutable input.
type Host interface {
	NativeWindow() uintptr
	Dispatch(func())
	NextFrame() HostFrame
	SetCursorShape(int)
	Command(name string, x, y int)
}

type HostFrame struct {
	Width, Height, Scale                                       float64
	PixelWidth, PixelHeight                                    int
	X, Y                                                       int
	Visible, Focused, Closed, Fullscreen, Minimized, Maximized bool
	Input                                                      []HostInput
	// Redraw asks for a picture even where the game has nothing new to paint, for a window
	// that may have lost the last one, such as one that has just been shown.
	Redraw bool
	Page   color.NRGBA // what a window shows that no frame covers yet
}

// Kind is pointer, button, key, text, composition, scroll, touch or focus-lost. Key numbers use
// the public ebiten.Key values; button numbers use ebiten.MouseButton values. A touch is one
// finger, with its ID in Key: Down while the finger is on the view, and false as it lifts or is
// cancelled. X and Y are in device-independent pixels.
type HostInput struct {
	Kind                         string
	Key                          int
	Down                         bool
	X, Y                         float64
	Text                         string
	SelectionStart, SelectionEnd int // UTF-8 byte offsets within composition text.
	Scroll                       hostscroll.Event
}

var hostedStarted atomic.Bool
