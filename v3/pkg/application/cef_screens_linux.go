//go:build cef && !server && linux

package application

/*
#cgo pkg-config: gtk4

#include <stdlib.h>
#include "cef_shim_linux.h"
*/
import "C"

import "fmt"

// Screens in a CEF build come from GDK, the same source the default Linux
// build uses. None of that build's screen code is reachable from here - it is
// tagged !cef - so the enumeration is done again against the same API.

// cefCacheScreens fills the screen manager's cache. It is a function rather
// than a method because it has to run from initApplication, which is called
// before the platform app it would hang off has been assigned.
func cefCacheScreens() error {
	count := int(C.wails_cef_screen_count())
	if count == 0 {
		return fmt.Errorf("cef: no displays reported")
	}

	nameBuf := make([]C.char, 128)
	screens := make([]*Screen, 0, count)

	for i := 0; i < count; i++ {
		var x, y, width, height C.int
		var wx, wy, wwidth, wheight C.int
		var scale C.double
		var primary C.int

		ok := C.wails_cef_screen_at(C.int(i), &x, &y, &width, &height,
			&wx, &wy, &wwidth, &wheight, &scale, &primary,
			&nameBuf[0], C.int(len(nameBuf)))
		if ok != 1 {
			continue
		}

		name := C.GoString(&nameBuf[0])
		if name == "" {
			name = fmt.Sprintf("Screen %d", i)
		}

		bounds := Rect{X: int(x), Y: int(y), Width: int(width), Height: int(height)}
		workArea := Rect{X: int(wx), Y: int(wy), Width: int(wwidth), Height: int(wheight)}

		screens = append(screens, &Screen{
			ID:          fmt.Sprintf("%d", i),
			Name:        name,
			ScaleFactor: float32(scale),
			X:           int(x),
			Y:           int(y),
			Size:        Size{Width: int(width), Height: int(height)},
			Bounds:      bounds,
			// GDK reports geometry in device-independent pixels and handles
			// scaling itself, so the physical rectangles are the scaled ones.
			PhysicalBounds:   scaleRect(bounds, float64(scale)),
			WorkArea:         workArea,
			PhysicalWorkArea: scaleRect(workArea, float64(scale)),
			IsPrimary:        primary == 1,
		})
	}

	if len(screens) == 0 {
		return fmt.Errorf("cef: no displays could be read")
	}
	// GDK geometry is in DIP space already, as for the native backend (#6346).
	return globalApplication.Screen.layoutDIPScreens(screens)
}

func scaleRect(r Rect, scale float64) Rect {
	if scale <= 0 {
		scale = 1
	}
	return Rect{
		X:      int(float64(r.X) * scale),
		Y:      int(float64(r.Y) * scale),
		Width:  int(float64(r.Width) * scale),
		Height: int(float64(r.Height) * scale),
	}
}

func (c *cefApp) processAndCacheScreens() error { return cefCacheScreens() }

func (c *cefApp) getScreens() ([]*Screen, error) {
	return c.app.Screen.GetAll(), nil
}

func (c *cefApp) getPrimaryScreen() (*Screen, error) {
	return c.app.Screen.GetPrimary(), nil
}
