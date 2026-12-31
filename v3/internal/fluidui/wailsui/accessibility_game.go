//go:build (windows && !server) || darwin || (linux && (cgo || purego || fluidui) && !gtk3 && !android && !server) || (android && cgo)

package wailsui

import (
	"context"
	"runtime/trace"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

type semanticBridge interface {
	DrainActions(fluidui.AccessibilityProvider) int
	// Publish must copy any nodes it keeps after returning.
	Publish([]fluidui.AccessibilityNode) error
}

type accessibleGame struct {
	gpu.Game
	bridge            semanticBridge
	scrollInterval    time.Duration
	lastScroll        time.Time
	lastFocus         string
	snapshot          []fluidui.AccessibilityNode
	provider          fluidui.AccessibilityProvider
	publishedProvider fluidui.AccessibilityProvider
	dispatch          func(func())
	published         bool
	sourceID          uint64
	version           uint64
	announced         uint64
	invocations       fluidui.AccessibilityInvocationPublication
}

func (g *accessibleGame) Update() error {
	if err := g.beginInvocations(); err != nil {
		return err
	}
	if g.bridge.DrainActions(g.provider) > 0 {
		g.Invalidate()
	}
	if err := g.Game.Update(); err != nil {
		return err
	}
	return g.publishAccessibility()
}

func (g *accessibleGame) publishAccessibility() error {
	if trace.IsEnabled() {
		defer trace.StartRegion(context.Background(), "fluidui.semantics").End()
	}
	version, reusable := accessibilitySnapshotVersion(g.Game, g.provider)
	sourceID := accessibilityEventSourceID(g.provider)
	publish := !g.published || !reusable || version != g.version || sourceID != g.sourceID
	if settling, ok := g.provider.(interface{ AccessibilitySettling() bool }); ok && g.published && sourceID == g.sourceID && settling.AccessibilitySettling() {
		publish = false
	}
	scrollTime, focus, deferScroll := g.scrollSnapshot(sourceID, reusable)
	publish = publish && !deferScroll
	var nodes []fluidui.AccessibilityNode
	if publish {
		if ui, ok := g.provider.(*fluidui.UI); ok {
			storage := g.snapshot
			g.snapshot = nil
			nodes = ui.HostAccessibilityTree(uihost.Key{}, storage)
			defer func() {
				// Do not hold references to widgets or a large former tree at rest.
				if cap(nodes) <= max(64, len(nodes)*2) && cap(nodes) <= 2048 {
					clear(nodes)
					g.snapshot = nodes[:0]
				}
			}()
		} else {
			nodes = g.provider.AccessibilityTree()
		}
	}
	previousAnnouncements, announcements := g.announcementBatches(sourceID)
	publishInvocations := g.captureInvocations()
	var err error
	// Keep native geometry current even when the UI's tree is unchanged.
	g.dispatch(func() {
		if publishInvocations != nil {
			if err = publishInvocations(); err != nil {
				return
			}
		}
		if err = g.deliverAnnouncements(previousAnnouncements); err != nil {
			return
		}
		if publish {
			region := trace.StartRegion(context.Background(), "fluidui.publish")
			err = g.bridge.Publish(nodes)
			region.End()
			if err != nil {
				return
			}
			if sourceID != g.sourceID {
				g.announced = 0
			}
			g.published, g.version, g.sourceID = true, version, sourceID
			g.publishedProvider = g.provider
			g.lastScroll, g.lastFocus = scrollTime, focus
		} else if geometry, ok := g.bridge.(interface{ RefreshGeometry() error }); ok {
			if err = geometry.RefreshGeometry(); err != nil {
				return
			}
		}
		if sink, ok := g.bridge.(interface {
			PublishAnnouncements([]fluidui.AccessibilityAnnouncement) error
		}); ok && len(announcements) > 0 {
			if err = sink.PublishAnnouncements(announcements); err == nil {
				g.announced = announcements[len(announcements)-1].Sequence
			}
		}
	})
	return err
}

// Windows UIA and Linux AT-SPI include offscreen controls. During continuous
// scrolling publish at a bounded rate, keeping the version dirty until the
// first stationary update. Focus changes, native actions (Invalidate above)
// and provider changes still publish immediately.
func (g *accessibleGame) scrollSnapshot(sourceID uint64, reusable bool) (time.Time, string, bool) {
	ui, ok := g.provider.(*fluidui.UI)
	if !ok || g.scrollInterval <= 0 || !reusable {
		return time.Time{}, "", false
	}
	if !ui.HostScrolled(uihost.Key{}) {
		g.lastScroll = time.Time{}
		return time.Time{}, ui.Focused(), false
	}
	now, focus := time.Now(), ui.Focused()
	deferScroll := g.published && g.sourceID == sourceID && g.lastFocus == focus && now.Sub(g.lastScroll) < g.scrollInterval
	return now, focus, deferScroll
}

// Preserve Ebitengine's optional interfaces; dropping FinalScreenDrawer would
// silently replace the GPU renderer's Retina presentation path.
func (g *accessibleGame) DrawFinalScreen(screen gpu.FinalScreen, offscreen *gpu.Image, m gpu.GeoM) {
	if painter, ok := g.Game.(gpu.FinalScreenDrawer); ok {
		painter.DrawFinalScreen(screen, offscreen, m)
		return
	}
	gpu.DefaultDrawFinalScreen(screen, offscreen, m)
}
func (g *accessibleGame) LayoutF(w, h float64) (float64, float64) {
	if layout, ok := g.Game.(gpu.LayoutFer); ok {
		return layout.LayoutF(w, h)
	}
	width, height := g.Game.Layout(int(w), int(h))
	return float64(width), float64(height)
}

// PaintDue preserves what the renderer knows of its next frame.
func (g *accessibleGame) PaintDue() bool { return gpu.PaintDue(g.Game) }

// DrawDirectlyToScreen preserves the renderer's physical-pixel presentation path.
func (g *accessibleGame) DrawDirectlyToScreen() bool {
	if direct, ok := g.Game.(interface{ DrawDirectlyToScreen() bool }); ok {
		return direct.DrawDirectlyToScreen()
	}
	return false
}

// closeAccessibility drops a failed update's producer references without
// publishing commands during teardown. The native close remains platform-owned.
func (g *accessibleGame) closeAccessibility(close func() error) error {
	g.invocations = fluidui.AccessibilityInvocationPublication{}
	g.publishedProvider = nil
	return close()
}
