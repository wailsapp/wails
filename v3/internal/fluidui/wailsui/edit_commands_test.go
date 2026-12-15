//go:build (windows && !server) || (darwin && !ios) || (linux && (cgo || purego || fluidui) && !gtk3 && !android && !server && !gpuview)

package wailsui

import (
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

type editingGame struct {
	gpu.Game
	takes  bool
	queued []fluidui.EditCommand
}

func (g *editingGame) EditCommandAvailable(fluidui.EditCommand) bool { return g.takes }
func (g *editingGame) QueueEditCommand(command fluidui.EditCommand) bool {
	if g.takes {
		g.queued = append(g.queued, command)
	}
	return g.takes
}

func TestAMenuEditQueuesForFocusAndWakes(t *testing.T) {
	game := &editingGame{takes: true}
	woken := 0
	if !menuEdit(game, application.EditPaste, func() { woken++ }) {
		t.Fatal("paste was refused")
	}
	if len(game.queued) != 1 || game.queued[0] != fluidui.EditPaste || woken != 1 {
		t.Fatalf("queued %v, woken %d", game.queued, woken)
	}
}

func TestAMenuEditWithNothingToTakeItWakesNothing(t *testing.T) {
	game := &editingGame{}
	woken := 0
	if menuEdit(game, application.EditCut, func() { woken++ }) || woken != 0 {
		t.Fatalf("taken with nothing focused, woken %d", woken)
	}
	if menuEdit(&editingGame{takes: true}, application.EditDelete, func() { woken++ }) || woken != 0 {
		t.Fatal("delete has no command to queue")
	}
}
