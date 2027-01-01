//go:build !ios && !android

package application

import "testing"

func mgrScreen(id string, x, y, w, h int, scale float32) *Screen {
	bounds := Rect{X: x, Y: y, Width: w, Height: h}
	work := Rect{X: x, Y: y, Width: w, Height: h - 40}
	return &Screen{
		ID: id, Name: id, ScaleFactor: scale, X: x, Y: y, Size: Size{w, h},
		Bounds: bounds, PhysicalBounds: bounds, WorkArea: work, PhysicalWorkArea: work,
	}
}

func TestHeadlessMgrScreenLayouts(t *testing.T) {
	h := newHarness(t)
	primary := func() *Screen {
		s := mgrScreen("p", 0, 0, 1000, 800, 1)
		s.IsPrimary = true
		return s
	}
	layouts := map[string][]*Screen{
		"left":              {primary(), mgrScreen("s", -800, 100, 800, 600, 2)},
		"top":               {primary(), mgrScreen("s", 100, -600, 800, 600, 1.5)},
		"bottom":            {primary(), mgrScreen("s", -200, 800, 800, 600, 2)},
		"corner-below":      {primary(), mgrScreen("s", 1000, 800, 800, 600, 2)},
		"corner-left":       {primary(), mgrScreen("s", -800, -600, 800, 600, 2)},
		"corner-above":      {primary(), mgrScreen("s", 1000, -600, 800, 600, 2)},
		"end-aligned":       {primary(), mgrScreen("s", 1000, 200, 800, 600, 2)},
		"taller-than-both":  {primary(), mgrScreen("s", 1000, -100, 800, 1200, 2)},
		"starts-before":     {primary(), mgrScreen("s", 1000, -100, 800, 600, 2)},
		"detached":          {primary(), mgrScreen("s", 5000, 5000, 800, 600, 2)},
		"overlap-after-dpi": {mgrScreen("c", 1000, 800, 2000, 1000, 1), mgrScreen("b", 0, 800, 1000, 1000, 2), mgrScreen("a", 1000, 0, 1000, 800, 0.5), primary()},
	}
	results := map[string]any{}
	for name, screens := range layouts {
		if err := h.app.Screen.LayoutScreens(screens); err != nil {
			results[name] = err.Error()
			continue
		}
		results[name] = h.app.Screen.GetAll()
	}
	h.snapshot("manager/screen_layouts", results)
}

func TestHeadlessMgrScreenQueries(t *testing.T) {
	h := newHarness(t)
	left := mgrScreen("p", 0, 0, 1000, 800, 1)
	left.IsPrimary = true
	right := mgrScreen("s", 1000, 0, 2000, 1600, 2)
	if err := h.app.Screen.LayoutScreens([]*Screen{left, right}); err != nil {
		t.Fatal(err)
	}
	if GetScreenByID("s") != right || GetScreenByID("none") != nil || GetScreenByIndex(1) != right ||
		GetScreenByIndex(-1) != nil || GetScreenByIndex(2) != nil || h.app.Screen.GetPrimary() != left {
		t.Error("lookups changed")
	}
	dip, physical := Point{1500, 100}, Point{2000, 200}
	far := Point{-5000, -5000}
	rect := Rect{X: 900, Y: 10, Width: 300, Height: 100}
	h.snapshot("manager/screen_queries", map[string]any{
		"dipToPhysicalPoint":   DipToPhysicalPoint(dip),
		"physicalToDipPoint":   PhysicalToDipPoint(physical),
		"dipToPhysicalRect":    DipToPhysicalRect(rect),
		"physicalToDipRect":    PhysicalToDipRect(rect),
		"nearestDipPoint":      ScreenNearestDipPoint(dip).ID,
		"nearestPhysicalPoint": ScreenNearestPhysicalPoint(physical).ID,
		"farDipPoint":          ScreenNearestDipPoint(far).ID,
		"farPhysicalPoint":     ScreenNearestPhysicalPoint(far).ID,
		"nearestDipRect":       ScreenNearestDipRect(rect).ID,
		"nearestPhysicalRect":  ScreenNearestPhysicalRect(rect).ID,
	})
}

func TestHeadlessMgrScreenEmpty(t *testing.T) {
	h := newHarness(t)
	if h.app.Screen.LayoutScreens(nil) == nil || h.app.Screen.layoutDIPScreens(nil) == nil {
		t.Error("empty layouts accepted")
	}
	// Conversions before any layout dereference a nil primary screen.
	if !mgrPanics(func() { h.app.Screen.DipToPhysicalPoint(Point{}) }) {
		t.Error("conversion without screens no longer panics")
	}
	s := &Screen{ID: "d", IsPrimary: true, Bounds: Rect{Width: 10, Height: 10}}
	if err := h.app.Screen.layoutDIPScreens([]*Screen{nil, s}); err != nil {
		t.Fatal(err)
	}
	if len(h.app.Screen.GetAll()) != 1 || s.ScaleFactor != 1 {
		t.Errorf("screen = %+v", s)
	}
}
