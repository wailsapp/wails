package nova

import (
	"fmt"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// MenuAction is an inline menu action. Empty Label creates a separator;
// Children opens a native submenu with the same action callback.
type MenuAction struct {
	Label, Shortcut       string
	Icon                  lucide.Icon
	Destructive, Disabled bool
	Children              []fluidui.SelectOption
	OnAction              func(string)
}

func NewMenuPanel(id string, actions []MenuAction) fluidui.Element {
	children := make([]fluidui.Element, 0, len(actions))
	for i, item := range actions {
		key := fmt.Sprintf("%s::%d", id, i)
		if item.Label == "" {
			children = append(children, fluidui.NewCustom(func(r *fluidui.Renderer, b fluidui.Rect) {
				r.Fill(fluidui.Rect{X: b.X + 4, Y: b.Y + b.H/2, W: max(0, b.W-8), H: 1}, 0, r.Theme.Border)
			}).ID(key).WithFlex(fluidui.FlexStyle{Height: fluidui.Px(9), NoShrink: true}))
			continue
		}
		row := Button(key, item.Label).Variant(fluidui.Ghost).Disabled(item.Disabled).OnClick(func() {
			if item.OnAction != nil {
				item.OnAction(item.Label)
			}
		})
		if len(item.Children) > 0 {
			row = NewDropdownMenu(key, item.Label, fluidui.DropdownMenuProps{Variant: fluidui.Ghost, Disabled: item.Disabled, Options: item.Children, OnAction: item.OnAction})
		}
		row.Widget.Icons.Leading = item.Icon
		row.Widget.PaintControl = func(r *fluidui.Renderer, w *fluidui.Widget, s fluidui.ControlState) bool {
			b := w.Bounds
			ink := r.Theme.Foreground
			if item.Destructive {
				ink = r.Theme.Destructive
			}
			if s.Disabled {
				ink = r.Theme.MutedForeground
			}
			if s.Hovered || s.Focused {
				r.Fill(b, 5, r.Theme.Accent)
			}
			label := fluidui.Rect{X: b.X + 9, Y: b.Y, W: max(0, b.W-64), H: b.H}
			paintLabel(r, label, w.Text, w.Icons, 12, ink, false)
			if len(item.Children) > 0 {
				drawIcon(r, fluidui.Rect{X: b.X + b.W - 19, Y: b.Y + (b.H-14)/2, W: 14, H: 14}, lucide.ChevronRight, r.Theme.MutedForeground)
			} else {
				r.Text(fluidui.Rect{X: b.X + b.W - 37, Y: b.Y, W: 32, H: b.H}, item.Shortcut, 11, 400, r.Theme.MutedForeground, false)
			}
			return true
		}
		children = append(children, row.WithFlex(fluidui.FlexStyle{Height: fluidui.Px(25), NoShrink: true}))
	}
	e := NewCard(id, &fluidui.FlexStyle{Direction: fluidui.Column, Padding: fluidui.AllEdges(6)}, children...)
	return e
}

// NewOptionList is the retained, keyboard-operable option-list specimen.
func NewOptionList(id string, props fluidui.RadioGroupProps) fluidui.Element {
	e := fluidui.NewRadioGroup(props).ID(id)
	e.Widget.Flex.Gap = 0
	e.Widget.Flex.Padding = fluidui.AllEdges(1)
	e.Widget.Paint = paintPanel
	for i, row := range e.Children {
		radio := row.Children[0]
		radio.Widget.Text = props.Options[i].Text
		radio.Widget.PaintControl = func(r *fluidui.Renderer, w *fluidui.Widget, s fluidui.ControlState) bool {
			b := w.Bounds
			if s.Checked {
				r.FillVerticalGradient(b, 5, fluidui.RGB(0x244b97), fluidui.RGB(0x1b3570))
			} else if s.Hovered || s.Focused {
				r.Fill(b, 5, r.Theme.Muted)
			}
			ink := r.Theme.Foreground
			if s.Disabled {
				ink = r.Theme.MutedForeground
			}
			r.Text(fluidui.Rect{X: b.X + 15, Y: b.Y, W: max(0, b.W-38), H: b.H}, w.Text, 12, 400, ink, false)
			if s.Checked {
				drawIcon(r, fluidui.Rect{X: b.X + b.W - 24, Y: b.Y + 5, W: 15, H: 15}, lucide.Check, r.Theme.AccentForeground)
			}
			if s.Focused {
				r.Border(b, 5, 1, r.Theme.Ring)
			}
			return true
		}
		radio = radio.WithFlex(fluidui.FlexStyle{Width: fluidui.Percent(100), Height: fluidui.Px(26), NoShrink: true})
		e.Children[i] = radio
	}
	return e
}
