package fluidui

import (
	"image/color"

	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

func severityInk(t Theme, s Tone) (string, color.NRGBA) {
	switch s {
	case ToneSuccess:
		if t.Dark {
			return "SUCCESS", RGB(0x5fdc8a)
		}
		return "SUCCESS", RGB(0x258849)
	case ToneWarning:
		if t.Dark {
			return "WARNING", RGB(0xffc15a)
		}
		return "WARNING", RGB(0xb77a15)
	case ToneDestructive:
		if t.Dark {
			return "ERROR", RGB(0xff7e89)
		}
		return "ERROR", t.Destructive
	default:
		return "INFO", t.Primary
	}
}

// NotificationProps is what a notification says. Severity is ToneInfo (the zero
// value reads as information too), ToneSuccess, ToneWarning or ToneDestructive for an
// error; it shows as a colour and a symbol of its own, so it does not rest on colour
// alone.
type NotificationProps struct {
	Title, Description string
	Severity           Tone
	OnDismiss          func()
}

// NewNotification is an inline notice of how something went, with a symbol for its
// severity and a button that dismisses it. Unlike an Alert, which stays, it can be
// dismissed. Dismiss hides it from layout and
// hit testing, and invokes OnDismiss once through normal button activation.
func NewNotification(props NotificationProps) Element {
	return idNewNotification(placeholderID(), props)
}

// idNewNotification is NewNotification with the ID it is given.
func idNewNotification(id string, props NotificationProps) Element {
	var root *Widget
	label, _ := severityInk(Theme{}, props.Severity)
	badge := idNewCustom(id+"::status", func(r *Renderer, b Rect) {
		_, ink := severityInk(r.Theme, props.Severity)
		r.Fill(b, b.W/2, ink)
		r.Border(b, b.W/2, 1, mixInk(ink, RGB(0xffffff), .25))
		if props.Severity == ToneSuccess {
			_ = r.DrawIcon(b.Inset(4), lucide.Check, IconOptions{Color: r.Theme.Background, StrokeWidth: 3})
		} else if props.Severity == ToneDestructive {
			_ = r.DrawIcon(b.Inset(5), lucide.X, IconOptions{Color: r.Theme.Background, StrokeWidth: 3})
		} else {
			mark := "i"
			if props.Severity == ToneWarning {
				mark = "!"
			}
			r.Text(b, mark, 14, 700, r.Theme.Background, true)
		}
	}).WithFlex(FlexStyle{Width: Px(22), Height: Px(22), NoShrink: true}).WithTooltip(label)
	close := idButton(id+"::dismiss", "×").Variant(Ghost).OnClick(func() {
		root.Hidden = true
		if props.OnDismiss != nil {
			props.OnDismiss()
		}
	}).WithFlex(FlexStyle{Width: Px(28), Height: Px(28), NoShrink: true}).WithTooltip("Dismiss notification").AccessibleName("Dismiss notification")
	e := idNewFlex(id, FlexStyle{Padding: AllEdges(12), Gap: 10, AlignItems: AlignCenter}, badge,
		idNewFlex(id+"::message", FlexStyle{Direction: Column, Gap: 2, Grow: 1, MinWidth: Px(0)}, idNewText(id+"::title", props.Title, TextProps{Weight: 500, Truncate: true}), caption(id+"::description", props.Description)), close)
	root = e.Widget
	root.PaintsPanel = true
	root.Paint = func(r *Renderer, b Rect) {
		_, ink := severityInk(r.Theme, props.Severity)
		tint := .07
		if r.Theme.Dark {
			tint = .12
		}
		r.Fill(b, 10, mixInk(r.Theme.Card, ink, tint))
		r.Border(b, 10, 1, mixInk(r.Theme.Border, ink, .42))
	}
	return e
}
