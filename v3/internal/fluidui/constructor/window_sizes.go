package constructor

import (
	"fmt"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
)

// WindowSizePreset describes a common logical viewport for the native canvas.
// Phone and tablet sizes are useful for testing compact layouts in a Wails
// window; they do not change the project's desktop target platform.
type WindowSizePreset struct {
	ID, Label string
	Width     int
	Height    int
}

var windowSizePresets = []WindowSizePreset{
	{ID: "compact", Label: "Compact desktop · 800 × 600", Width: 800, Height: 600},
	{ID: "standard", Label: "Standard desktop · 1024 × 768", Width: 1024, Height: 768},
	{ID: "laptop", Label: "Laptop · 1280 × 800", Width: 1280, Height: 800},
	{ID: "wide", Label: "Wide desktop · 1440 × 900", Width: 1440, Height: 900},
	{ID: "phone", Label: "Phone · 390 × 844", Width: 390, Height: 844},
	{ID: "tablet", Label: "Tablet · 820 × 1180", Width: 820, Height: 1180},
}

func windowSizePreset(id string) (WindowSizePreset, bool) {
	for _, preset := range windowSizePresets {
		if preset.ID == id {
			return preset, true
		}
	}
	return WindowSizePreset{}, false
}

func windowSizePresetFor(width, height int) string {
	for _, preset := range windowSizePresets {
		if preset.Width == width && preset.Height == height || preset.Width == height && preset.Height == width {
			return preset.ID
		}
	}
	return ""
}

func (d *Document) ApplyWindowSizePreset(windowID, presetID string) error {
	preset, ok := windowSizePreset(presetID)
	if !ok {
		return fmt.Errorf("unknown window size preset %q", presetID)
	}
	return d.SetWindowSize(windowID, "Resize to "+preset.Label, preset.Width, preset.Height)
}

func (d *Document) RotateWindow(windowID string) error {
	window := d.window(windowID)
	if window == nil {
		return fmt.Errorf("window %q does not exist", windowID)
	}
	return d.SetWindowSize(windowID, "Rotate window", window.Height, window.Width)
}

func (d *Document) window(id string) *viewdoc.Window {
	if d == nil || d.Project == nil {
		return nil
	}
	for _, window := range d.Project.Windows {
		if window != nil && window.ID == id {
			return window
		}
	}
	return nil
}
