// Package accessibility is a retained, GPU-rendered accessibility playground.
package accessibility

import (
	"fmt"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

type Demo struct {
	UI        *fluidui.UI
	widgets   map[string]*fluidui.Widget
	Playing   bool
	lastEvent string
	removed   bool
}

func New() (*Demo, error) {
	d := &Demo{UI: fluidui.NewUI(), widgets: make(map[string]*fluidui.Widget), lastEvent: "No action yet. Try Tab, then Space."}
	label := "Play preview"
	widgets := []*fluidui.Widget{
		{ID: "title", Kind: fluidui.TextKind, Text: "Accessibility, in action", Size: 32, Weight: 650},
		{ID: "intro", Kind: fluidui.TextKind, Text: "One interface. Keyboard, pointer and native accessibility actions.", Size: 15},
		{ID: "section", Kind: fluidui.TextKind, Text: "Preview settings", Size: 21, Weight: 600},
		{ID: "scroll-hint", Kind: fluidui.TextKind, Text: "Scroll or Tab to explore", Size: 12},
		{ID: "settings", Kind: fluidui.ScrollAreaKind, Bounds: fluidui.Rect{W: 440, H: 318}, ContentHeight: 528, Variant: fluidui.Outline, Accessibility: &fluidui.AccessibilityOptions{LabelledBy: []string{"section"}, DescribedBy: []string{"scroll-hint"}}},
		{ID: "play", Kind: fluidui.ButtonKind, Icons: fluidui.IconSlots{Leading: lucide.Play}, Accessibility: &fluidui.AccessibilityOptions{Label: &label}},
		{ID: "track", Kind: fluidui.TextKind, Text: "Studio preview", Size: 17, Weight: 550},
		{ID: "play-status", Kind: fluidui.TextKind, Text: "Paused", Size: 13},
		{ID: "duck", Kind: fluidui.SwitchKind, Accessibility: &fluidui.AccessibilityOptions{LabelledBy: []string{"duck-label"}}},
		{ID: "duck-label", Kind: fluidui.TextKind, Text: "Reduce background audio", Size: 15},
		{ID: "remember", Kind: fluidui.CheckboxKind, Accessibility: &fluidui.AccessibilityOptions{LabelledBy: []string{"remember-label"}}},
		{ID: "remember-label", Kind: fluidui.TextKind, Text: "Remember this setting", Size: 15},
		{ID: "volume-label", Kind: fluidui.TextKind, Text: "Output volume", Size: 15, Weight: 550},
		{ID: "volume", Kind: fluidui.SliderKind, Max: 100, Step: 5, Value: 50, Accessibility: &fluidui.AccessibilityOptions{LabelledBy: []string{"volume-label"}, DescribedBy: []string{"volume-help"}, FormatValue: formatVolume}},
		{ID: "volume-help", Kind: fluidui.TextKind, Text: "Use arrow keys to adjust in steps of five.", Size: 13},
		{ID: "reveal", Kind: fluidui.ButtonKind, Text: "Test scroll reveal", Variant: fluidui.Outline},
		{ID: "advanced", Parent: "settings", Kind: fluidui.CollapsibleKind, Bounds: fluidui.Rect{X: 8, Y: 420, W: 400, H: 88}, Flex: &fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Px(400), Height: fluidui.Px(88), Gap: 12}},
		{ID: "advanced-trigger", Parent: "advanced", Kind: fluidui.ButtonKind, Text: "Advanced settings", Trigger: "advanced", Variant: fluidui.Outline, Icons: fluidui.IconSlots{Trailing: lucide.ChevronRight}, Flex: &fluidui.FlexStyle{Height: fluidui.Px(38), NoShrink: true}},
		{ID: "advanced-content", Parent: "advanced", Kind: fluidui.CollapsibleContentKind, Flex: &fluidui.FlexStyle{Direction: fluidui.Row, Gap: 12, AlignItems: fluidui.AlignCenter, Height: fluidui.Px(38), NoShrink: true}},
		{ID: "normalize", Parent: "advanced-content", Kind: fluidui.CheckboxKind, Flex: &fluidui.FlexStyle{Width: fluidui.Px(22), Height: fluidui.Px(22), NoShrink: true}, Accessibility: &fluidui.AccessibilityOptions{LabelledBy: []string{"normalize-label"}}},
		{ID: "normalize-label", Parent: "advanced-content", Kind: fluidui.TextKind, Text: "Normalise preview audio", Size: 15, Flex: &fluidui.FlexStyle{Grow: 1, Height: fluidui.Px(26)}},
		{ID: "disable", Kind: fluidui.ButtonKind, Text: "Disable preview", Variant: fluidui.Outline},
		{ID: "rename", Kind: fluidui.ButtonKind, Text: "Rename label", Variant: fluidui.Outline},
		{ID: "remove", Kind: fluidui.ButtonKind, Text: "Remove preview", Variant: fluidui.Outline},
		{ID: "inspector", Kind: fluidui.CardKind, Accessibility: &fluidui.AccessibilityOptions{Hidden: true}},
		{ID: "inspector-title", Accessibility: &fluidui.AccessibilityOptions{Hidden: true}, Kind: fluidui.TextKind, Text: "Semantic state", Size: 19, Weight: 600},
		{ID: "inspector-note", Accessibility: &fluidui.AccessibilityOptions{Hidden: true}, Kind: fluidui.TextKind, Text: "Developer view • updates after each action", Size: 13},
		{ID: "state-play", Accessibility: &fluidui.AccessibilityOptions{Hidden: true}, Kind: fluidui.TextKind, Size: 14},
		{ID: "state-duck", Accessibility: &fluidui.AccessibilityOptions{Hidden: true}, Kind: fluidui.TextKind, Size: 14},
		{ID: "state-remember", Accessibility: &fluidui.AccessibilityOptions{Hidden: true}, Kind: fluidui.TextKind, Size: 14},
		{ID: "state-volume", Accessibility: &fluidui.AccessibilityOptions{Hidden: true}, Kind: fluidui.TextKind, Size: 14},
		{ID: "event-title", Accessibility: &fluidui.AccessibilityOptions{Hidden: true}, Kind: fluidui.TextKind, Text: "Latest event", Size: 15, Weight: 600},
		{ID: "event", Accessibility: &fluidui.AccessibilityOptions{Hidden: true}, Kind: fluidui.TextKind, Size: 13},
		{ID: "keys", Kind: fluidui.TextKind, Text: "Tab / Shift+Tab: move focus     Space: activate     Arrows: adjust volume", Size: 14},
		{ID: "scope", Kind: fluidui.TextKind, Text: "Native macOS adapter enabled. VoiceOver workflow validation is still in progress.", Size: 13},
	}
	for _, w := range widgets {
		switch w.ID {
		case "play", "track", "play-status", "duck", "duck-label", "remember", "remember-label", "volume-label", "volume", "volume-help", "reveal":
			w.Parent = "settings"
		}
		if err := d.UI.Add(w); err != nil {
			return nil, err
		}
		d.widgets[w.ID] = w
	}
	for _, id := range []string{"settings", "play", "duck", "remember", "volume", "reveal", "advanced", "advanced-trigger", "normalize", "disable", "rename", "remove"} {
		d.widgets[id].OnEvent = d.onEvent
	}
	d.Layout(1000, 700)
	if err := d.UI.Layout(d.UI.Viewport); err != nil {
		return nil, err
	}
	d.Refresh()
	return d, nil
}

func (d *Demo) onEvent(e fluidui.Event) {
	if e.Type == fluidui.Focus || e.Type == fluidui.Click || e.Type == fluidui.Change || e.Type == fluidui.Commit || e.Type == fluidui.OpenChange {
		d.lastEvent = fmt.Sprintf("%s • %s", e.ID, e.Type)
	}
	if e.Type != fluidui.Click {
		return
	}
	switch e.ID {
	case "play":
		d.Playing = !d.Playing
	case "disable":
		w := d.widgets["play"]
		w.Disabled = !w.Disabled
		d.widgets["disable"].Text = "Disable preview"
		if w.Disabled {
			d.widgets["disable"].Text = "Enable preview"
		}
	case "rename":
		w := d.widgets["volume-label"]
		if w.Text == "Output volume" {
			w.Text = "Playback level"
		} else {
			w.Text = "Output volume"
		}
	case "remove":
		if d.removed {
			if err := d.UI.Add(d.widgets["play"]); err != nil {
				d.lastEvent = err.Error()
				return
			}
		} else {
			if err := d.UI.Remove("play"); err != nil {
				d.lastEvent = err.Error()
				return
			}
		}
		d.removed = !d.removed
		d.widgets["remove"].Text = "Remove preview"
		if d.removed {
			d.widgets["remove"].Text = "Restore preview"
		}
	}
}

func (d *Demo) Layout(width, height int) {
	d.UI.Viewport = fluidui.Rect{W: float64(width), H: float64(height)}
	right := float64(width)/2 + 20
	d.place("title", 40, 28, float64(width)-80, 44)
	d.place("intro", 40, 79, float64(width)-80, 28)
	d.place("section", 40, 143, 400, 32)
	d.place("scroll-hint", 280, 150, 210, 22)
	d.place("settings", 32, 188, right-64, 318)
	d.place("play", 40, 200, 44, 44)
	d.place("track", 100, 199, 340, 26)
	d.place("play-status", 100, 227, 340, 22)
	d.place("duck", 40, 284, 44, 24)
	d.place("duck-label", 100, 279, 340, 34)
	d.place("remember", 51, 335, 22, 22)
	d.place("remember-label", 100, 329, 340, 32)
	d.place("volume-label", 40, 390, 400, 24)
	d.place("volume", 40, 426, right-104, 32)
	d.place("volume-help", 40, 469, 400, 24)
	d.place("reveal", 40, 548, 220, 38)
	d.place("advanced", 40, 608, right-104, 88)
	d.widgets["advanced"].Flex.Width = fluidui.Px(right - 104)
	d.place("disable", 40, 522, 164, 38)
	d.place("rename", 218, 522, 164, 38)
	d.place("remove", 40, 573, 164, 38)
	d.place("inspector", right, 145, float64(width)-right-40, 465)
	d.place("inspector-title", right+24, 167, 340, 28)
	d.place("inspector-note", right+24, 203, 350, 24)
	d.place("state-play", right+24, 260, 360, 20)
	d.place("state-duck", right+24, 320, 360, 20)
	d.place("state-remember", right+24, 380, 360, 20)
	d.place("state-volume", right+24, 440, 360, 20)
	d.place("event-title", right+24, 494, 330, 26)
	d.place("event", right+24, 536, 350, 38)
	d.place("keys", 40, float64(height)-67, float64(width)-80, 26)
	d.place("scope", 40, float64(height)-35, float64(width)-80, 22)
	// Child bounds are content-local; scrolling only changes the shared offset.
	group := d.widgets["settings"].Bounds
	for _, w := range d.widgets {
		if w.Parent == "settings" {
			w.Bounds.X -= group.X
			w.Bounds.Y -= group.Y
		}
	}
}
func (d *Demo) place(id string, x, y, w, h float64) {
	d.widgets[id].Bounds = fluidui.Rect{X: x, Y: y, W: w, H: h}
}

func (d *Demo) Refresh() bool {
	chevron := lucide.ChevronRight
	if d.widgets["advanced"].Open {
		chevron = lucide.ChevronDown
	}
	disclosureChanged := d.widgets["advanced-trigger"].Icons.Trailing != chevron
	d.widgets["advanced-trigger"].Icons.Trailing = chevron
	status := "Paused"
	if d.Playing {
		status = "Playing (interaction preview; no audio)"
	}
	statusChanged := d.widgets["play-status"].Text != status
	d.widgets["play-status"].Text = status
	changed := statusChanged || disclosureChanged
	states := map[string]string{"play": "Play preview\nremoved"}
	for _, n := range d.UI.AccessibilityTree() {
		if n.WidgetID != "play" && n.WidgetID != "duck" && n.WidgetID != "remember" && n.WidgetID != "volume" {
			continue
		}
		state := "ready"
		if n.Disabled {
			state = "disabled"
		}
		if n.Focused {
			state += " • focused"
		}
		if n.Checked != "" {
			state += " • checked " + string(n.Checked)
		}
		if n.Range != nil {
			state = fmt.Sprintf("%s • %s", n.ValueText, state)
		}
		states[n.WidgetID] = n.Name + "\n" + string(n.Role) + " • " + state
	}
	for id, text := range states {
		w := d.widgets["state-"+id]
		changed = changed || w.Text != text
		w.Text = text
	}
	changed = changed || d.widgets["event"].Text != d.lastEvent
	d.widgets["event"].Text = d.lastEvent
	return changed
}

func formatVolume(value float64) string {
	if value == 0 {
		return "Muted"
	}
	return fmt.Sprintf("%.0f percent", value)
}
