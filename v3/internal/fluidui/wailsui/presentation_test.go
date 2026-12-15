//go:build (windows && !server) || (darwin && !ios) || (linux && (cgo || purego || fluidui) && !gtk3 && !android && !server && !gpuview)

package wailsui

import (
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"testing"
)

type presentationGame struct {
	gpu.Game
	direct bool
}

func (g presentationGame) DrawDirectlyToScreen() bool { return g.direct }

func TestHostWrappersPreserveDirectPresentation(t *testing.T) {
	for _, direct := range []bool{false, true} {
		original := presentationGame{direct: direct}
		accessible := &accessibleGame{Game: original}
		browser := &webviewGame{Game: accessible}
		if accessible.DrawDirectlyToScreen() != direct || browser.DrawDirectlyToScreen() != direct {
			t.Fatalf("nested wrappers lost direct presentation=%v", direct)
		}
	}
	// Ordinary Ebitengine games must retain their logical offscreen path.
	plain := &accessibleGame{Game: &webviewGame{}}
	if plain.DrawDirectlyToScreen() {
		t.Fatal("ordinary game opted into direct rendering")
	}
}
