//go:build windows && !server

package application

import (
	"fmt"
	"image"
	"math"

	"github.com/wailsapp/wails/v3/pkg/w32"
)

// Native content reuses the configured Wails HWND, menus and lifecycle. Creating
// the lightweight Chromium configuration object does not load WebView2; Embed
// is deliberately skipped by run for this path.
func (w *windowsWebviewWindow) attachNativeContent() {
	native := w.parent.options.NativeContent
	if native.Attach == nil {
		globalApplication.handleError(fmt.Errorf("native content requires Attach"))
		w.parent.Close()
		return
	}
	// A maximised or fullscreen window already has the size of the screen, frame and all.
	if !w.isMaximised() && !w.isFullscreen() {
		w.parent.fitWorkArea()
	}
	if err := native.Attach(w.parent); err != nil {
		globalApplication.handleError(err)
		w.contentFailed = true
		w.parent.Close()
		return
	}
	w.parent.sizeToContent()
	if !w.parent.options.Hidden {
		w.parent.Show()
	}
	if w.parent.options.StartState == WindowStateMinimised {
		w.minimise()
	}
}

// contentChrome is the title bar, menu and borders, which a Windows size includes.
func (w *windowsWebviewWindow) contentChrome() (int, int) {
	scale := float64(w32.GetDpiForWindow(w.hwnd)) / 96
	outer, client := w.physicalBounds(), w32.GetClientRect(w.hwnd)
	if scale <= 0 || client == nil {
		return 0, 0
	}
	return int(math.Ceil(float64(outer.Width-int(client.Right-client.Left)) / scale)), int(math.Ceil(float64(outer.Height-int(client.Bottom-client.Top)) / scale))
}

// setContentSize sizes the client area, leaving the position alone.
func (w *windowsWebviewWindow) setContentSize(width, height int) {
	scale := float64(w32.GetDpiForWindow(w.hwnd)) / 96
	bounds, client := w.physicalBounds(), w32.GetClientRect(w.hwnd)
	if scale <= 0 || client == nil {
		return
	}
	bounds.Width += int(math.Ceil(float64(width)*scale)) - int(client.Right-client.Left)
	bounds.Height += int(math.Ceil(float64(height)*scale)) - int(client.Bottom-client.Top)
	w.setPhysicalBounds(bounds)
}

// setContentMask cuts the window to the shape of a mask. A swap chain goes around what
// UpdateLayeredWindow draws, so a window of native content takes a region, which is the
// mask's opaque pixels at the window's scale.
func (w *windowsWebviewWindow) setContentMask(imageData []byte) {
	mask, err := pngToImage(imageData)
	if err != nil {
		globalApplication.handleError(fmt.Errorf("Windows.WindowMask: %w", err))
		return
	}
	scale := float64(w32.GetDpiForWindow(w.hwnd)) / 96
	if scale <= 0 {
		scale = 1
	}
	if region := maskRegion(mask, scale); region != 0 {
		w32.SetWindowRgn(w.hwnd, region, true) // the window owns it now
	}
}

// maskRegion is the region of the pixels of mask that are not transparent.
func maskRegion(mask *image.RGBA, scale float64) w32.HRGN {
	region := w32.CreateRectRgn(0, 0, 0, 0)
	bounds := mask.Bounds()
	at := func(position int) int32 { return int32(math.Round(float64(position) * scale)) }
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if mask.RGBAAt(x, y).A == 0 {
				continue
			}
			start := x
			for x < bounds.Max.X && mask.RGBAAt(x, y).A != 0 {
				x++
			}
			run := w32.CreateRectRgn(at(start), at(y), at(x), at(y+1))
			w32.CombineRgn(region, region, run, w32.RGN_OR)
			w32.DeleteObject(w32.HGDIOBJ(run))
		}
	}
	return region
}
