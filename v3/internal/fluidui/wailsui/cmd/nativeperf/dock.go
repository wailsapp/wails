package main

import (
	"encoding/base64"
	"fmt"
	"strings"
	"sync/atomic"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// dockPoint is one pointer position in a measured gesture, in logical pixels.
type dockPoint struct{ x, y float64 }

// dockSweep visits every point of a polyline in equal steps. Each step is one
// pointer sample, so a phase drives exactly one event per submitted frame.
func dockSweep(points []dockPoint, each int) []dockPoint {
	var path []dockPoint
	for i := 1; i < len(points); i++ {
		for step := 1; step <= each; step++ {
			t := float64(step) / float64(each)
			path = append(path, dockPoint{points[i-1].x + (points[i].x-points[i-1].x)*t, points[i-1].y + (points[i].y-points[i-1].y)*t})
		}
	}
	return path
}

// prepareDock adds extra tab groups so that frame cost can be compared on a
// large layout. Each group splits a neighbour, alternating axes and sides.
func (p *interactionProbe) prepareDock(groups int) error {
	targets := []string{"documents", "inspector", "assets-group", "navigator-group"}
	for i := range groups {
		id := fmt.Sprintf("load-group-%d", i)
		content := fluidui.FlexColumn(fluidui.NewText(fmt.Sprintf("Panel %d", i), fluidui.TextProps{Size: 12}).ID(id + "-title")).ID(id + "-body").Grow(1).Padding(8)
		edge := fluidui.DockRight
		if i%2 == 1 {
			edge = fluidui.DockBottom
		}
		if err := p.workspace.AddPanel(fluidui.DockPanel{ID: id, Title: fmt.Sprintf("Panel %d", i), Content: content}, fluidui.DockTarget{Node: targets[i%len(targets)], Edge: edge, Index: -1}); err != nil {
			return err
		}
	}
	return nil
}

// dockWidget names a workspace control from the group that owns a known tab.
func (p *interactionProbe) dockWidget(node, suffix string) string {
	tab, _ := p.ui.Lookup(p.workspace.PanelTabID("notes"))
	prefix, _, _ := strings.Cut(tab.Group, "::group:")
	return prefix + "::group:" + base64.RawURLEncoding.EncodeToString([]byte(node)) + suffix
}

func (p *interactionProbe) bounds(id string) fluidui.Rect {
	var bounds fluidui.Rect
	p.submit(func() error {
		b, ok := p.ui.Bounds(id)
		if !ok {
			return fmt.Errorf("missing widget %s", id)
		}
		bounds = b
		return nil
	})
	return bounds
}

func (p *interactionProbe) center(id string) dockPoint {
	b := p.bounds(id)
	return dockPoint{b.X + b.W/2, b.Y + b.H/2}
}

// gesture presses, follows the path one frame per sample, then releases. It
// measures only the sampled frames; the press and release are outside it.
func (p *interactionProbe) gesture(name string, updates *atomic.Uint64, from dockPoint, path []dockPoint, cancel bool) phase {
	app := p.ui
	p.submit(func() error {
		app.PointerMove(from.x, from.y)
		app.PointerDown(from.x, from.y)
		return nil
	})
	result := p.phase(name, updates, len(path), func(i int) error {
		app.PointerMove(path[i].x, path[i].y)
		return nil
	})
	p.submit(func() error {
		if cancel {
			app.CancelDrag()
		}
		last := path[len(path)-1]
		app.PointerUp(last.x, last.y)
		return nil
	})
	p.settle()
	return result
}

// settle waits out a commit's animation before the next gesture is measured.
func (p *interactionProbe) settle() {
	for range 30 {
		p.submit(func() error { return nil })
	}
}

// dockRun measures the panel gestures with one pointer sample a frame.
func (p *interactionProbe) dockRun(updates *atomic.Uint64) []phase {
	ws := p.workspace
	p.submit(func() error { return ws.Select("notes") })
	p.settle()
	lower := p.bounds(p.dockWidget("workspace-group", ""))
	right, bottom := lower.X+lower.W, lower.Y+lower.H
	var results []phase
	tab := p.center(ws.PanelTabID("notes"))
	results = append(results, p.gesture("dock_tab_drag", updates, tab, dockSweep([]dockPoint{tab, {tab.x + 30, tab.y + 40}, {right * .2, bottom * .3}, {right * .85, bottom * .25}, {right * .5, bottom * .85}, {right * .15, bottom * .85}, {right * .5, bottom * .4}}, 60), true))

	inspector := p.bounds(p.dockWidget("inspector", ""))
	group := dockPoint{inspector.X + inspector.W - 120, inspector.Y + 18}
	results = append(results, p.gesture("dock_group_drag", updates, group, dockSweep([]dockPoint{group, {group.x - 30, group.y + 40}, {right * .15, bottom * .4}, {right * .5, bottom * .8}, {right * .85, bottom * .2}}, 60), true))

	divider := p.center(p.dockWidget("canvas-inspector", "::split"))
	results = append(results, p.gesture("dock_divider_drag", updates, divider, dockSweep([]dockPoint{divider, {divider.x + 120, divider.y}, {divider.x - 160, divider.y}, {divider.x, divider.y}}, 60), false))

	p.submit(func() error { return ws.Float("notes", fluidui.Rect{X: .3, Y: .2, W: .4, H: .5}) })
	p.settle()
	grip := p.center(ws.PanelTabID("notes"))
	results = append(results, p.gesture("dock_float_move", updates, grip, dockSweep([]dockPoint{grip, {grip.x + 220, grip.y + 120}, {grip.x - 240, grip.y + 80}, {grip.x, grip.y}}, 60), false))
	p.submit(func() error { return ws.Dock("notes", fluidui.DockTarget{Node: "documents", Index: -1}) })
	p.settle()

	results = append(results, p.phase("dock_zoom", updates, 240, func(i int) error {
		if i%40 == 0 {
			return ws.ToggleMaximize("documents")
		}
		return nil
	}))
	return results
}
