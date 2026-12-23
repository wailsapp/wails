//go:build darwin && !ios && !server && cgo

package window

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/wailsui"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestFactoryFailuresReleaseViewResources(t *testing.T) {
	failure := errors.New("factory failed")
	for _, test := range []struct {
		name string
		view *View
		err  error
	}{
		{"factory error", &View{}, failure},
		{"missing UI", &View{}, nil},
		{"invalid theme", &View{UI: fluidui.NewUI(), Theme: fluidui.Theme{Radius: -1}}, nil},
	} {
		t.Run(test.name, func(t *testing.T) {
			closed := 0
			test.view.Close = func() { closed++ }
			_, _, err := newSession(wailsui.Metrics{}, func() (*View, error) { return test.view, test.err }, application.WebviewWindowOptions{}, nil, nil, nil)
			if err == nil || closed != 1 {
				t.Fatalf("err=%v closed=%d", err, closed)
			}
		})
	}
}

// TestLiveResizeFrameArrivesWithItsSize opens a real window. While an edge is dragged a
// size has to be drawn before AppKit commits it: the layer stretches the frame it has to
// fit the new bounds, so content that should stay still is pulled along, and snaps back.
//
//	WAILS_WINDOW_MCP_LIVE=1 go test ./pkg/fluidui/window -run TestLiveResizeFrameArrivesWithItsSize -v
func TestLiveResizeFrameArrivesWithItsSize(t *testing.T) {
	if os.Getenv("WAILS_WINDOW_MCP_LIVE") == "" {
		t.Skip("set WAILS_WINDOW_MCP_LIVE=1 on a computer with a desktop")
	}
	binary := filepath.Join(t.TempDir(), "pacecheck")
	if output, err := exec.Command("go", "build", "-o", binary, "../../../internal/fluidui/wailsui/cmd/pacecheck").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, output)
	}
	output, err := exec.Command(binary, "-liveresize", "-animate=1s").CombinedOutput()
	t.Logf("%s", output)
	if err != nil || !strings.Contains(string(output), " 0 sizes without a frame") {
		t.Fatalf("a size went to the screen without its frame: %v", err)
	}
}
func TestNewWindowRejectsMissingFactoryBeforeAttaching(t *testing.T) {
	if _, err := NewWindow(nil, WindowOptions{}); err == nil {
		t.Fatal("invalid options accepted")
	}
}
