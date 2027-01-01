package fluidui

import (
	"reflect"
	"runtime"
	"testing"
)

func TestSystemWebViewClipsHigherGPUControls(t *testing.T) {
	u := NewUI()
	u.Viewport = Rect{W: 300, H: 200}
	if err := u.AddTree(idNewSystemWebView("web", SystemWebViewProps{HTML: "<p>hello</p>"}).WithBounds(Rect{X: 20, Y: 20, W: 200, H: 150}), idButton("overlay", "GPU").WithBounds(Rect{X: 100, Y: 50, W: 100, H: 40})); err != nil {
		t.Fatal(err)
	}
	frames := u.SystemWebViews()
	if len(frames) != 1 {
		t.Fatalf("frames=%d", len(frames))
	}
	area := 0.0
	for _, r := range frames[0].VisibleRegions {
		area += r.W * r.H
		if cut := intersectAccessibilityBounds(r, Rect{X: 100, Y: 50, W: 100, H: 40}); cut.W > 0 && cut.H > 0 {
			t.Fatalf("browser overlaps GPU button: %v", r)
		}
	}
	if area != 200*150-100*40 {
		t.Fatalf("visible area=%v", area)
	}
	instance := frames[0].Instance
	if err := u.SetSystemWebViewContent("web", "https://example.com", ""); err != nil {
		t.Fatal(err)
	}
	next := u.SystemWebViews()[0]
	if next.Instance != instance || next.Props.URL != "https://example.com" {
		t.Fatal("navigation replaced identity")
	}
	if err := u.SetSystemWebViewContent("web", "https://example.com", "html"); err == nil {
		t.Fatal("accepted ambiguous source")
	}
	if err := u.Remove("web"); err != nil {
		t.Fatal(err)
	}
	if len(u.SystemWebViews()) != 0 {
		t.Fatal("removed native view still published")
	}
}
func TestSystemWebViewDetachedRegionsAndViewport(t *testing.T) {
	u := NewUI()
	u.Viewport = Rect{W: 100, H: 80}
	origins := []string{"https://example.com"}
	if err := u.AddTree(idNewSystemWebView("web", SystemWebViewProps{AllowedOrigins: origins}).WithBounds(Rect{X: -20, Y: 10, W: 150, H: 100})); err != nil {
		t.Fatal(err)
	}
	origins[0] = "https://evil.test"
	frame := u.SystemWebViews()[0]
	if frame.Props.AllowedOrigins[0] != "https://example.com" || len(frame.VisibleRegions) != 1 || frame.VisibleRegions[0] != (Rect{X: 0, Y: 10, W: 100, H: 70}) {
		t.Fatalf("snapshot=%+v", frame)
	}
	frame.Props.AllowedOrigins[0] = "https://changed.test"
	frame.VisibleRegions[0].W = 1
	if next := u.SystemWebViews()[0]; next.Props.AllowedOrigins[0] != "https://example.com" || next.VisibleRegions[0].W != 100 {
		t.Fatal("snapshot aliases state")
	}
}

func TestSystemWebViewHidesUnsupportedPresentations(t *testing.T) {
	rotated := idNewSystemWebView("web", SystemWebViewProps{})
	rotated.Widget.Transform = &Transform{Rotation: .2}
	for _, e := range []Element{idNewSystemWebView("web", SystemWebViewProps{}).WithOpacity(.5), rotated} {
		u := NewUI()
		u.Viewport = Rect{W: 300, H: 200}
		if err := u.AddTree(e.WithBounds(Rect{W: 100, H: 100})); err != nil {
			t.Fatal(err)
		}
		frame := u.SystemWebViews()[0]
		if len(frame.VisibleRegions) != 0 {
			t.Fatalf("unsupported native presentation remains clickable: %+v", frame)
		}
	}
}

// wails3 package looks for this name in a Linux program, to tell that it needs WebKitGTK
// (internal/commands/manifest_linux_webkit.go). A new name has to go there too.
func TestSystemWebViewKeepsItsName(t *testing.T) {
	name := runtime.FuncForPC(reflect.ValueOf(NewSystemWebView).Pointer()).Name()
	if name != "github.com/wailsapp/wails/v3/pkg/fluidui.NewSystemWebView" {
		t.Fatalf("NewSystemWebView is now %s", name)
	}
}
