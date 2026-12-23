package stage

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"log"
	"sync"
	"sync/atomic"
)

type queuedEditCommand struct {
	target  fluidui.EditCommandTarget
	command fluidui.EditCommand
}

type nativeEditCommands struct {
	snapshot atomic.Pointer[fluidui.EditCommandTarget]
	mu       sync.Mutex
	pending  []queuedEditCommand
}

// EditCommandAvailable reads the last settled UI snapshot without callbacks.
func (g *Stage) EditCommandAvailable(command fluidui.EditCommand) bool {
	target := g.editCommands.snapshot.Load()
	return target != nil && target.Supports(command)
}

// QueueEditCommand is safe for native callbacks. The caller must wake the host
// update loop after a successful enqueue; no widget is touched on this thread.
func (g *Stage) QueueEditCommand(command fluidui.EditCommand) bool {
	target := g.editCommands.snapshot.Load()
	if target == nil || !target.Supports(command) {
		return false
	}
	g.editCommands.mu.Lock()
	defer g.editCommands.mu.Unlock()
	if len(g.editCommands.pending) >= 256 {
		return false
	}
	g.editCommands.pending = append(g.editCommands.pending, queuedEditCommand{*target, command})
	return true
}

func (g *Stage) publishEditCommands() {
	var target fluidui.EditCommandTarget
	if g.UI != nil && g.wasFocused {
		target = g.UI.CurrentEditTarget()
	}
	if previous := g.editCommands.snapshot.Load(); previous == nil || *previous != target {
		g.editCommands.snapshot.Store(&target)
	}
}

func (g *Stage) drainEditCommands(focused bool) bool {
	g.editCommands.mu.Lock()
	pending := g.editCommands.pending
	g.editCommands.pending = nil
	g.editCommands.mu.Unlock()
	changed := false
	for _, request := range pending {
		if !focused || g.UI == nil || !g.UI.CanDispatchEditCommand(request.target, request.command) {
			continue
		}
		g.endTextInput(true)
		handled, err := g.UI.DispatchEditCommand(request.target, request.command)
		if err != nil {
			log.Printf("clipboard: %v", err)
		}
		changed = handled || changed
	}
	if changed {
		g.Invalidate()
	}
	return changed
}
