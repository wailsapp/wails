package nanoui

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"image/color"
	"math"
	"runtime"
	"strings"
)

const (
	// KeycapFontSize is NanoUI's 10.5-point keycap label size.
	KeycapFontSize = 10.5
	// KeycapFontWeight is the medium weight used by the reference keycap.
	KeycapFontWeight = 500
	// KeycapPaddingX and KeycapPaddingY are the reference's 5 x 1 logical-pixel
	// label inset.
	KeycapPaddingX = 5
	KeycapPaddingY = 1
	// KeycapRadius is the reference's 4-pixel corner radius.
	KeycapRadius = 4
	// KeycapMinWidth keeps single-character keys square and legible.
	KeycapMinWidth = 18
	// KeycapBackgroundOpacity tints the foreground into the keycap fill.
	KeycapBackgroundOpacity = 0.06
	// KeycapBorderOpacity draws the reference's quiet 1-pixel outline.
	KeycapBorderOpacity = 0.12
	// KeycapBorderWidth is the reference's hairline keycap outline.
	KeycapBorderWidth = 1
	// KeycapDisabledOpacity scales the fill, border and ink when the shortcut
	// is unavailable. The keycap stays static and out of the focus order.
	KeycapDisabledOpacity = 0.45
)

// KeycapProps configures a keycap. Label overrides the accessible name when the
// visible shortcut is a glyph combination, and Description adds context such as
// the command the shortcut runs. An empty Label uses the visible text.
//
// Disabled marks a shortcut whose command is currently unavailable. Like the
// enabled keycap it is a static label, not an input control: it never takes
// keyboard focus and has no hover, pressed or activated state.
type KeycapProps struct {
	Label       string
	Description string
	Disabled    bool
}

// NewKeycap creates NanoUI's keyboard keycap: a compact rounded surface with a
// 6% foreground fill, a 12% foreground border and a 10.5-point muted label.
//
// The keycap is laid out by FluidUI's native flex engine, so it grows with the
// shortcut and never clips; MinWidth keeps a single glyph from collapsing. Both
// themes resolve through semantic tokens on every frame. The visible label is
// exposed as static text; use Label for a readable accessible name when the
// visible shortcut is made of glyphs.
func NewKeycap(id, text string, props KeycapProps) fluidui.Element {
	ink := keycapInk(props)
	label := fluidui.NewText(text, fluidui.TextProps{
		Size:   KeycapFontSize,
		Weight: KeycapFontWeight,
	}).ID(id + "::text")
	label.Widget.FontFamily = fluidui.SansFont
	label.Widget.Flex = &fluidui.FlexStyle{Height: fluidui.Px(KeycapFontSize * 1.4), NoShrink: true}
	label.Widget.PaintControl = func(r *fluidui.Renderer, w *fluidui.Widget, _ fluidui.ControlState) bool {
		if r == nil || w == nil {
			return true
		}
		r.Text(w.Bounds, w.Text, w.Size, w.Weight, ink(r.Theme), false)
		return true
	}
	// The keycap surface carries the accessible name; the visual label must not
	// appear as a second node with the same text.
	label.Widget.Accessibility = &fluidui.AccessibilityOptions{Role: fluidui.AccessibilityPresentation}

	keycap := fluidui.NewFlex(fluidui.FlexStyle{
		Direction:  fluidui.Row,
		Justify:    fluidui.JustifyCenter,
		AlignItems: fluidui.AlignCenter,
		Padding: fluidui.Edges{
			Top:    KeycapPaddingY,
			Right:  KeycapPaddingX,
			Bottom: KeycapPaddingY,
			Left:   KeycapPaddingX,
		},
		MinWidth: fluidui.Px(KeycapMinWidth),
		NoShrink: true,
	}, label).ID(id)
	keycap.Widget.Paint = func(r *fluidui.Renderer, bounds fluidui.Rect) {
		if r == nil || bounds.W <= 0 || bounds.H <= 0 {
			return
		}
		r.Fill(bounds, KeycapRadius, keycapSurface(r.Theme, props.Disabled))
		r.Border(bounds, KeycapRadius, KeycapBorderWidth, keycapBorder(r.Theme, props.Disabled))
	}

	name := props.Label
	if name == "" {
		name = text
	}
	keycap.Widget.Accessibility = &fluidui.AccessibilityOptions{
		Role:        fluidui.AccessibilityText,
		Label:       &name,
		Description: props.Description,
	}
	return keycap
}

// NewShortcutKeycap renders a Mac-style shortcut combination with the glyph set
// the host platform expects. macOS keeps the symbols (⌘⇧M); other platforms
// receive the conventional words (Ctrl+Shift+M).
func NewShortcutKeycap(id, shortcut string, props KeycapProps) fluidui.Element {
	return NewKeycap(id, ShortcutLabel(shortcut), props)
}

// ShortcutLabel converts a shortcut written with Mac symbols into the host
// platform's convention, matching NanoUI's keys.label helper. macOS returns the
// input unchanged; elsewhere ⌘ and ⌃ become Ctrl+, ⌥ becomes Alt+ and ⇧ becomes
// Shift+. Repeated modifiers collapse to one word, so ⌘⌃= reads Ctrl+=.
func ShortcutLabel(shortcut string) string {
	return shortcutLabel(shortcut, runtime.GOOS == "darwin")
}

func shortcutLabel(shortcut string, mac bool) string {
	if mac {
		return shortcut
	}
	replacements := [...]struct{ symbol, word string }{
		{"⌘", "Ctrl+"},
		{"⌃", "Ctrl+"},
		{"⌥", "Alt+"},
		{"⇧", "Shift+"},
	}
	var out strings.Builder
	for i := 0; i < len(shortcut); {
		rest := shortcut[i:]
		matched := false
		for _, replacement := range replacements {
			if !strings.HasPrefix(rest, replacement.symbol) {
				continue
			}
			// ⌘⌃ is one Ctrl on non-Mac platforms.
			if !strings.HasSuffix(out.String(), replacement.word) {
				out.WriteString(replacement.word)
			}
			i += len(replacement.symbol)
			matched = true
			break
		}
		if !matched {
			out.WriteByte(shortcut[i])
			i++
		}
	}
	return out.String()
}

func keycapInk(props KeycapProps) func(fluidui.Theme) color.NRGBA {
	return func(theme fluidui.Theme) color.NRGBA {
		if props.Disabled {
			return keycapAlpha(theme.MutedForeground, KeycapDisabledOpacity)
		}
		return theme.MutedForeground
	}
}

func keycapSurface(theme fluidui.Theme, disabled bool) color.NRGBA {
	return keycapAlpha(theme.Foreground, keycapOpacity(KeycapBackgroundOpacity, disabled))
}

func keycapBorder(theme fluidui.Theme, disabled bool) color.NRGBA {
	return keycapAlpha(theme.Foreground, keycapOpacity(KeycapBorderOpacity, disabled))
}

func keycapOpacity(opacity float64, disabled bool) float64 {
	if disabled {
		return opacity * KeycapDisabledOpacity
	}
	return opacity
}

func keycapAlpha(ink color.NRGBA, opacity float64) color.NRGBA {
	ink.A = uint8(math.Round(float64(ink.A) * opacity))
	return ink
}
