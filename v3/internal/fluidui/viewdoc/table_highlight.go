package viewdoc

import (
	"encoding/json"
	"fmt"
	"image/color"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// A table's highlight tints the rows a rule holds for, the first that holds giving
// its tone:
//
//	"highlight": [
//	  {"where": "qty = 0", "tone": "danger", "label": "Out of stock"},
//	  {"where": "qty < reorder", "tone": "warning", "label": "Low stock"}
//	]
//
// warning, danger and success tint the row and draw a bar at its leading edge in the
// tone's strong colour, so colour is never the only cue; muted draws only the bar. label
// is read with the row to screen readers, and without one the tone's name is.

// Highlight tones.
const (
	ToneWarning = "warning"
	ToneDanger  = "danger"
	ToneSuccess = "success"
	ToneMuted   = "muted"
)

// Tones lists the tones a rule can take.
var Tones = []string{ToneWarning, ToneDanger, ToneSuccess, ToneMuted}

// HighlightRule is one rule: the rows Where holds for take Tone.
type HighlightRule struct {
	Where, Tone, Label string
}

// Description is what a screen reader hears with a row the rule tints.
func (r HighlightRule) Description() string {
	if label := strings.TrimSpace(r.Label); label != "" {
		return label
	}
	return strings.ToUpper(r.Tone[:1]) + r.Tone[1:]
}

// ParseHighlightRules reads a table's highlight: a list of where, tone and label. A
// rule without a tone is a warning.
func ParseHighlightRules(value any) ([]HighlightRule, error) {
	if value == nil {
		return nil, nil
	}
	if text, ok := value.(string); ok && strings.TrimSpace(text) != "" {
		var parsed []any
		if err := json.Unmarshal([]byte(text), &parsed); err == nil {
			value = parsed
		}
	}
	list, ok := value.([]any)
	if !ok {
		return nil, fmt.Errorf(`highlight is a list of rules such as [{"where": "qty = 0", "tone": "danger"}]`)
	}
	var rules []HighlightRule
	for i, item := range list {
		fields, ok := item.(map[string]any)
		if !ok {
			return nil, fmt.Errorf(`highlight[%d] is not a rule: write {"where": …, "tone": …}`, i)
		}
		rule := HighlightRule{Tone: ToneWarning}
		for _, key := range slices.Sorted(mapKeys(fields)) {
			text, _ := fields[key].(string)
			switch key {
			case "where":
				rule.Where = strings.TrimSpace(text)
			case "tone":
				if tone := strings.ToLower(strings.TrimSpace(text)); tone != "" {
					rule.Tone = tone
				}
				if !slices.Contains(Tones, rule.Tone) {
					return nil, fmt.Errorf("highlight[%d].tone %q is not one of %s", i, text, strings.Join(Tones, ", "))
				}
			case "label":
				rule.Label = strings.TrimSpace(text)
			default:
				return nil, fmt.Errorf("highlight[%d].%s is not a rule field: a rule has where, tone and label", i, key)
			}
		}
		if rule.Where == "" {
			return nil, fmt.Errorf("highlight[%d] has no where: the rows it tints", i)
		}
		rules = append(rules, rule)
	}
	return rules, nil
}

// toneColour is a tone's strong colour.
func toneColour(theme *fluidui.Theme, tone string) color.NRGBA {
	switch tone {
	case ToneDanger:
		return theme.Destructive
	case ToneSuccess:
		return color.NRGBA{R: 0x16, G: 0xa3, B: 0x4a, A: 0xff}
	case ToneMuted:
		return theme.MutedForeground
	}
	return color.NRGBA{R: 0xd9, G: 0x77, B: 0x06, A: 0xff}
}

// highlightParts are the tint behind a highlighted row and the bar at its edge, both
// in the row of a canvas's widget row, or the parts of a running row's element if
// row is "",
// painted from the theme as it is when drawn, so they follow it when it changes. A
// muted row has only its bar.
func highlightParts(row string, rule HighlightRule) []*fluidui.Widget {
	fill := func(id string, flex *fluidui.FlexStyle, alpha uint8) *fluidui.Widget {
		// In a running list's row the parts are the row's children, and their IDs its own.
		part := &fluidui.Widget{ID: id, Kind: fluidui.CustomKind, Flex: flex}
		if row != "" {
			part.ID, part.Parent = row+"::"+id, row
		}
		part.Paint = func(r *fluidui.Renderer, bounds fluidui.Rect) {
			tint := toneColour(&r.Theme, rule.Tone)
			tint.A = alpha
			r.Fill(bounds, 0, tint)
		}
		return part
	}
	edge := &fluidui.FlexStyle{Position: fluidui.Absolute, Left: fluidui.Px(0), Width: fluidui.Px(highlightBarWidth), Top: fluidui.Px(0), Bottom: fluidui.Px(0)}
	bar := fill(HighlightBar, edge, 0xff)
	if rule.Tone == ToneMuted {
		return []*fluidui.Widget{bar}
	}
	whole := &fluidui.FlexStyle{Position: fluidui.Absolute, Left: fluidui.Px(0), Right: fluidui.Px(0), Top: fluidui.Px(0), Bottom: fluidui.Px(0)}
	return []*fluidui.Widget{fill(HighlightTint, whole, 0x24), bar}
}

// The parts of a highlighted row, after its ID and "::".
const (
	HighlightTint = "tint"
	HighlightBar  = "bar"
)

const highlightBarWidth = 3
