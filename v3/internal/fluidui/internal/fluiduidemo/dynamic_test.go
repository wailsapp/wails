package fluiduidemo

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"strings"
	"testing"
	"time"
)

func TestDynamicStudyNavigationAndNativeClock(t *testing.T) {
	d, err := NewStudy(false, "controls")
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	if err := d.UI.Layout(fluidui.Rect{W: 1440, H: 1000}); err != nil {
		t.Fatal(err)
	}
	studyActivate(t, d, "study-nav-dynamic")
	if studyWidget(t, d, "study-dynamic-scroll").Hidden || !studyWidget(t, d, "study-controls-scroll").Hidden {
		t.Fatal("navigation did not show the dynamic study")
	}
	d.UI.Update(0)
	studyActivate(t, d, "dynamic-operation-action")
	d.UI.Update(2 * time.Second)
	if !strings.HasPrefix(studyWidget(t, d, "dynamic-operation-action").Text, "Preparing sample") {
		t.Fatal("the normal UI clock did not advance the operation")
	}
	d.UI.Update(4 * time.Second)
	d.UI.Update(5 * time.Second)
	if studyWidget(t, d, "dynamic-operation-action").Text != "Show result" {
		t.Fatal("the normal UI clock did not complete the operation")
	}
	if d.UI.Focused() != "dynamic-operation-action" {
		t.Fatal("morphing lost the original native control focus")
	}
	studyActivate(t, d, "dynamic-motion")
	studyActivate(t, d, "dynamic-light")
	if !d.UI.ReducedMotion || d.dynamicLights {
		t.Fatal("effect controls did not update the examples")
	}
	studyActivate(t, d, "study-nav-controls")
	studyActivate(t, d, "study-nav-dynamic")
	if studyWidget(t, d, "dynamic-operation-action").Text != "Show result" {
		t.Fatal("navigation recreated the examples and lost state")
	}
}

func TestDynamicControlsAvailableInApplicationAndGallery(t *testing.T) {
	for _, build := range []struct {
		name string
		fn   func(bool) (*Demo, error)
	}{{"application", NewApplication}} {
		t.Run(build.name, func(t *testing.T) {
			d, err := build.fn(false)
			if err != nil {
				t.Fatal(err)
			}
			defer d.Close()
			studyWidget(t, d, "dynamic-controls")
			if build.name == "application" {
				if err := d.UI.SetTabsValue("studio-navigation", "dynamic"); err != nil {
					t.Fatal(err)
				}
			} else {
				studyWidget(t, d, "nav-dynamic-controls")
			}
			if err := d.UI.Layout(fluidui.Rect{W: 1280, H: 820}); err != nil {
				t.Fatal(err)
			}
		})
	}
}
