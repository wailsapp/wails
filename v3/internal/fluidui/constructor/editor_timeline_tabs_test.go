package constructor

import (
	"fmt"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// Whatever record is chosen and whatever the window's size, every tab stays clickable.
func TestTimelineButtonsNeverCoverItsTabs(t *testing.T) {
	e := timelineEditor(t, timelineRun())
	for _, size := range []fluidui.Rect{{W: 1440, H: 900}, {W: 1100, H: 700}, {W: 1024, H: 646}} {
		t.Run(fmt.Sprintf("%.0fx%.0f", size.W, size.H), func(t *testing.T) {
			layoutEditor(t, e, size)
			for _, id := range []string{"open-code", "show-control"} {
				e.widgets["editor:timeline-"+id].Hidden = false
			}
			e.layoutTimeline()
			for _, tab := range []string{timelineRecordTab, timelineStateTab} {
				area := e.widgets["editor:timeline-tab-"+tab].Bounds
				for _, button := range []string{"open-code", "show-control"} {
					if overlaps(area, e.widgets["editor:timeline-"+button].Bounds) {
						t.Errorf("%s covers the %s tab", button, tab)
					}
				}
			}
			detail := e.timeline.detail.Root().Bounds
			if overlaps(detail, e.widgets["editor:timeline-open-code"].Bounds) {
				t.Error("the buttons are on the detail")
			}
		})
	}
}

// A banner is a sentence someone has to read, at any width of the panel.
func TestConsoleBannerHasRoomForItsSentence(t *testing.T) {
	skipSlow(t)
	long := strings.Repeat("The app is still running, and one command runs at a time. ", 2)
	for _, width := range []float64{1440, 1100, 1024, 700} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			e := consoleEditor(t)
			e.UI.MeasureWidget = func(w *fluidui.Widget) (float64, float64) { return float64(len(w.Text)) * 6, 18 }
			layoutEditor(t, e, fluidui.Rect{W: width, H: 800})
			e.console.banner = consoleBanner{kind: offerBanner, text: long, action: "Stop it and build"}
			e.layoutConsole()
			banner, action := e.widgets["editor:console-banner"].Bounds, e.widgets["editor:console-action"].Bounds
			lines := e.bannerLines(long, e.console.bannerTextWidth)
			if needed := float64(lines) * consoleBannerLine; banner.H < needed {
				t.Fatalf("banner %v tall for %d lines", banner.H, lines)
			}
			if e.console.bannerTextWidth < consoleBannerText {
				t.Fatalf("the sentence has %v to wrap in", e.console.bannerTextWidth)
			}
			if action.Y+action.H > banner.Y+banner.H {
				t.Fatalf("the button leaves the banner: %+v %+v", action, banner)
			}
			if text := e.widgets["editor:console-banner"].Text; text != long {
				t.Fatalf("banner says %q", text)
			}
			output := e.console.view.Root().Bounds
			if output.Y < banner.Y+banner.H {
				t.Fatalf("the output is under the banner: %+v %+v", output, banner)
			}
		})
	}
}

func TestShortBannerStaysOneRow(t *testing.T) {
	e := consoleEditor(t)
	layoutEditor(t, e, fluidui.Rect{W: 1440, H: 900})
	e.console.banner = consoleBanner{kind: compileBanner, text: "views/home.go:1: x", action: "Open file"}
	e.layoutConsole()
	if h := e.widgets["editor:console-banner"].Bounds.H; h != consoleRowHeight+4 {
		t.Fatalf("banner %v tall", h)
	}
}

// After saving a fix, the error says it is being looked into, and goes when that is
// known. A check that fails leaves it standing as it was.
func TestCompileErrorSaysItIsBeingRechecked(t *testing.T) {
	e := consoleEditor(t)
	e.SetCode(&fakeCode{t: t, manifest: &ViewManifest{}})
	e.console.banner = consoleBanner{kind: compileBanner, text: "views/home.go:149:14: expected ')'", action: "Open file", file: "views/home.go", line: 149}
	e.console.firstFailure = e.console.banner.text
	e.console.headline = "Could not compile"
	e.console.recheckCompile()
	if !strings.Contains(e.console.bannerText(), "Checking") || e.console.headline == "Could not compile" {
		t.Fatalf("banner %q, headline %q", e.console.bannerText(), e.console.headline)
	}
	e.showCheck(codeCheck{err: fmt.Errorf("%s", e.console.firstFailure)})
	if e.console.banner.kind != compileBanner || e.console.headline != "Could not compile" || strings.Contains(e.console.bannerText(), "Checking") {
		t.Fatalf("failed check: %+v, headline %q", e.console.banner, e.console.headline)
	}
	e.console.recheckCompile()
	e.showCheck(codeCheck{saved: true})
	if e.console.banner.kind != noBanner || e.console.headline == "Could not compile" {
		t.Fatalf("passed check: %+v, headline %q", e.console.banner, e.console.headline)
	}
}
