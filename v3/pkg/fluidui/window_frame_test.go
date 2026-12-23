package fluidui

import "testing"

func TestAFrameIsOutsideThePageAtEveryScale(t *testing.T) {
	page := Rect{X: 100, Y: 200, W: 560, H: 480}
	for _, scale := range []float64{.5, 1, 2} {
		for _, platform := range []FramePlatform{FrameMacOS, FrameWindows, FrameLinux, FrameIOS, FrameAndroid} {
			f := WindowFrame{Platform: platform}
			outer := f.Around(page, scale)
			if outer.Y >= page.Y {
				t.Fatalf("%s at %v has no bar above the page: %+v", platform, scale, outer)
			}
			if outer.X > page.X || outer.X+outer.W < page.X+page.W || outer.Y+outer.H < page.Y+page.H {
				t.Fatalf("%s at %v cuts into the page: %+v", platform, scale, outer)
			}
		}
	}
	for _, f := range []WindowFrame{{}, {Platform: FrameMacOS, Frameless: true}, {Platform: FrameWindows, Frameless: true}} {
		if got := f.Around(page, 2); got != page {
			t.Fatalf("%+v added %+v to the page", f, got)
		}
	}
}

func TestAFramelessDeviceIsStillADevice(t *testing.T) {
	page := Rect{W: 390, H: 764}
	if got := (WindowFrame{Platform: FrameIOS, Frameless: true}).Around(page, 1); got == page {
		t.Fatal("a phone lost its body")
	}
}

func TestOnlyADeviceHasScreenInsets(t *testing.T) {
	if top, bottom := (WindowFrame{Platform: FrameMacOS}).ScreenInsets(); top != 0 || bottom != 0 {
		t.Fatalf("a window has insets %v, %v", top, bottom)
	}
	for _, platform := range []FramePlatform{FrameIOS, FrameAndroid} {
		if top, bottom := (WindowFrame{Platform: platform}).ScreenInsets(); top <= 0 || bottom <= 0 {
			t.Fatalf("%s has insets %v, %v", platform, top, bottom)
		}
	}
}
