package nova

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

type StatusTone uint8

const (
	StatusInfo StatusTone = iota
	StatusSuccess
	StatusWarning
	StatusDanger
	StatusWaiting
)

func statusIcon(tone StatusTone) (lucide.Icon, fluidui.Variant) {
	switch tone {
	case StatusSuccess:
		return lucide.Check, Success
	case StatusWarning:
		return lucide.TriangleAlert, Warning
	case StatusDanger:
		return lucide.X, fluidui.Destructive
	case StatusWaiting:
		return lucide.X, fluidui.Secondary
	default:
		return lucide.Info, fluidui.Default
	}
}

func NewStatusIcon(id string, tone StatusTone, square bool) fluidui.Element {
	size := 20.
	if square {
		size = 34
	}
	e := fluidui.NewCustom(func(r *fluidui.Renderer, b fluidui.Rect) {
		glyph, variant := statusIcon(tone)
		fill, edge, ink := badgeColors(r.Theme, variant)
		if tone == StatusSuccess {
			fill, edge, ink = fluidui.RGB(0x10bd6b), fluidui.RGB(0x20d384), fluidui.RGB(0xffffff)
		}
		if tone == StatusDanger {
			fill, edge, ink = fluidui.RGB(0xff4b5b), fluidui.RGB(0xff6570), fluidui.RGB(0xffffff)
		}
		radius := b.H / 2
		if square {
			radius = 7
		}
		r.FillVerticalGradient(b, radius, blend(fill, fluidui.RGB(0xffffff), .1), blend(fill, fluidui.RGB(0), .10))
		r.Border(b, radius, 1, edge)
		inset := min(b.W, b.H) * .2
		if square {
			inset = min(b.W, b.H) * .24
		}
		drawIcon(r, b.Inset(inset), glyph, ink)
	}).ID(id).WithFlex(fluidui.FlexStyle{Width: fluidui.Px(size), Height: fluidui.Px(size), NoShrink: true})
	return e
}

func NewStatus(id, label, detail string, tone StatusTone) fluidui.Element {
	text := NewCaption(id+"::label", label)
	children := []fluidui.Element{text}
	if detail != "" {
		children = append(children, NewCaption(id+"::detail", detail))
	}
	copy := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 2, Grow: 1, MinWidth: fluidui.Px(0)}, children...).ID(id + "::copy")
	return fluidui.NewFlex(fluidui.FlexStyle{Gap: 12, AlignItems: fluidui.AlignCenter}, NewStatusIcon(id+"::icon", tone, false), copy).ID(id)
}

type NotificationProps struct {
	Title, Description, Time string
	Tone                     StatusTone
	Avatar                   *fluidui.Bitmap
}

func NewNotification(id string, p NotificationProps) fluidui.Element {
	icon := NewStatusIcon(id+"::icon", p.Tone, true)
	if p.Avatar != nil {
		icon = NewAvatar(id+"::avatar", fluidui.AvatarProps{Image: p.Avatar}).WithFlex(fluidui.FlexStyle{Width: fluidui.Px(34), Height: fluidui.Px(34), NoShrink: true})
	}
	copy := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 3, Grow: 1, MinWidth: fluidui.Px(0)},
		textAt(id+"::title", p.Title, 12, 500, false), textAt(id+"::description", p.Description, 11, 400, true)).ID(id + "::copy")
	time := textAt(id+"::time", p.Time, 10, 400, true).WithFlex(fluidui.FlexStyle{Width: fluidui.Px(40), NoShrink: true})
	return fluidui.NewFlex(fluidui.FlexStyle{Gap: 14, AlignItems: fluidui.AlignCenter, Height: fluidui.Px(44), NoShrink: true}, icon, copy, time).ID(id)
}
