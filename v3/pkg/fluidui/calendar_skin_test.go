package fluidui

import (
	"testing"
	"time"
)

type calendarPartSkin struct {
	DefaultSkin
	claim          bool
	parts          []PartPaint
	contentOpacity float64
}

func (s *calendarPartSkin) PaintPart(_ *Renderer, part *PartPaint) bool {
	s.parts = append(s.parts, *part)
	if s.contentOpacity > 0 {
		part.ContentOpacity = s.contentOpacity
	}
	return s.claim
}

func TestCalendarSkinFormatsOnceAndMarksCustomContent(t *testing.T) {
	date := testDate(2026, time.October, 7)
	for _, claim := range []bool{false, true} {
		formats, custom := 0, 0
		app, w := calendarFixture(t, &CalendarOptions{Month: date, FormatDay: func(time.Time) string { formats++; return "seven" }})
		skin := &calendarPartSkin{claim: claim}
		app.SetSkin(skin)
		gpu := &recordingGPU{opacity: 1}
		r, err := newGPURenderer(300, 300, 1, NeutralLight(), gpu)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(r.Close)
		app.drawCalendarDay(r, w, Rect{W: 32, H: 32}, date, 3)
		if formats != 1 || len(skin.parts) != 1 || skin.parts[0].Label != "seven" {
			t.Fatal("formatter repeated or label lost", formats, skin.parts)
		}
		skin.contentOpacity = .25
		w.Calendar.PaintDay = func(*Renderer, Rect, CalendarDayState) {
			custom++
			wantOpacity := 1.
			if claim {
				wantOpacity = .25
			}
			if gpu.opacity != wantOpacity {
				t.Fatalf("custom content opacity=%g want=%g", gpu.opacity, wantOpacity)
			}
		}
		app.drawCalendarDay(r, w, Rect{W: 32, H: 32}, date, 3)
		if formats != 1 || custom != 1 || !skin.parts[1].CustomContent || skin.parts[1].Label != "" {
			t.Fatal("custom content also formatted/drew a default label", formats, custom, skin.parts[1])
		}
	}
}

func TestCalendarSkinReceivesDirectionAndUnavailableNavigation(t *testing.T) {
	date := testDate(2026, time.October, 1)
	app, w := calendarFixture(t, &CalendarOptions{Month: date, MinDate: date})
	w.Direction = RightToLeft
	skin := &calendarPartSkin{claim: true}
	app.SetSkin(skin)
	r, err := newGPURenderer(300, 300, 1, NeutralLight(), &recordingGPU{opacity: 1})
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	b := w.Calendar.navBounds(w.Bounds, -1, RightToLeft)
	app.PointerMove(b.X+b.W/2, b.Y+b.H/2)
	app.drawCalendarNav(r, w, -1)
	part := skin.parts[0]
	if !part.State.Disabled || part.State.Hovered || part.State.Focused || part.Direction != RightToLeft || part.NavDelta != -1 {
		t.Fatalf("unavailable previous-month button got an active/wrong-direction skin: %+v", part)
	}
	w.Calendar.Mode = CalendarRange
	w.Calendar.Selected = []time.Time{date}
	app.drawCalendarDay(r, w, Rect{W: 32, H: 32}, date, 4)
	if skin.parts[1].RangeComplete || skin.parts[1].Direction != RightToLeft {
		t.Fatal("one endpoint cannot supply a connected range")
	}
	w.Calendar.Selected = append(w.Calendar.Selected, date.AddDate(0, 0, 3))
	app.drawCalendarDay(r, w, Rect{W: 32, H: 32}, date, 4)
	if !skin.parts[2].RangeComplete {
		t.Fatal("completed range not offered to the skin")
	}
}
