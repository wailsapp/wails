package gpu

import "github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/hostscroll"

// ScrollEvent retains native delta units and macOS gesture/momentum
// phases. Phase fields use NSEventPhase bits. Timestamp is in seconds.
// This is fluidui's local extension, not an upstream Ebitengine API.
type ScrollEvent = hostscroll.Event

// AppendFluidUIScrollEvents drains ordered native events, including zero-delta
// releases, into dst. It is concurrency-safe. Platforms without this extension's
// native hook return no events; callers should use Wheel there. Consumers of
// these events must not also dispatch Wheel deltas for the same update.
func AppendFluidUIScrollEvents(dst []ScrollEvent) []ScrollEvent {
	return hostscroll.AppendTo(dst)
}
