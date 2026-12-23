package fluidui

import (
	"fmt"
	"image/color"
	"strings"
)

// AvatarGroupLayout selects how members are arranged.
type AvatarGroupLayout uint8

const (
	// AvatarGroupStack overlaps members from left to right. This is the default.
	AvatarGroupStack AvatarGroupLayout = iota
	// AvatarGroupRow places members side by side with AvatarGroupProps.Gap.
	AvatarGroupRow
)

// AvatarMember is one person in an AvatarGroup. Name is used for accessible
// semantics and the overflow indicator's tooltip; when empty, Fallback is used.
// Image and Fit are forwarded to NewAvatar.
type AvatarMember struct {
	Name     string
	Fallback string
	Image    *Bitmap
	Fit      ImageFit
}

// AvatarGroupProps configures a horizontal group of avatars. Size defaults to
// 32 logical pixels and is clamped to [16, 96]. Align defaults to AlignCenter.
//
// In AvatarGroupStack mode Overlap is the fraction of a member's diameter that
// is hidden by the next member; zero uses 0.25 (eight pixels at the default
// size) and the result is clamped to [0, 0.9]. AvatarGroupRow uses Gap instead,
// defaulting to four pixels.
//
// Max is the maximum number of circles that are rendered, including the
// overflow indicator. Zero renders every member. For example, eight members
// with Max 4 render three avatars and a "+5" indicator.
//
// Label prefixes the group's accessible name; the member count is appended
// automatically. Ring supplies the separator colour behind overlapping members;
// nil follows the active theme's background.
type AvatarGroupProps struct {
	Label      string
	Size       float64
	Max        int
	Layout     AvatarGroupLayout
	Overlap    float64
	Gap        float64
	Align      FlexAlign
	Ring       *color.NRGBA
	OnOverflow func()
}

// NewAvatarGroup composes retained NewAvatar widgets in a flex row and adds
// a focusable overflow button when members exceed Max. The group exposes a
// labelled group node, each rendered avatar exposes its member name, and the
// overflow button is a keyboard-operable button whose accessible label and
// tooltip list the hidden members and their count.
//
// Generated child IDs are "<id>::avatar:<index>" and "<id>::overflow".
func NewAvatarGroup(props AvatarGroupProps, members ...AvatarMember) Element {
	return idNewAvatarGroup(placeholderID(), props, members...)
}

// idNewAvatarGroup is NewAvatarGroup with the ID it is given.
func idNewAvatarGroup(id string, props AvatarGroupProps, members ...AvatarMember) Element {
	size := props.Size
	if !(size > 0) {
		size = 32
	}
	size = max(16, min(size, 96))

	align := props.Align
	if align == AlignAuto {
		align = AlignCenter
	}
	style := FlexStyle{Direction: Row, AlignItems: align, Height: Px(size), NoShrink: true}
	if props.Layout == AvatarGroupRow {
		gap := props.Gap
		if gap <= 0 || !finiteNumber(gap) {
			gap = 4
		}
		style.Gap = gap
	}

	overlap := props.Overlap
	if !(overlap > 0) {
		overlap = .25
	}
	overlap = min(overlap, .9)
	hiddenWidth := size * overlap
	ring := props.Ring

	visible := len(members)
	if props.Max > 0 && len(members) > props.Max {
		visible = max(0, props.Max-1)
	}
	children := make([]Element, 0, visible+1)
	for i := 0; i < visible; i++ {
		member := members[i]
		avatar := idNewAvatar(fmt.Sprintf("%s::avatar:%d", id, i), AvatarProps{
			Fallback: member.Fallback,
			Image:    member.Image,
			Fit:      member.Fit,
		})
		avatar = avatar.WithFlex(FlexStyle{Width: Px(size), Height: Px(size), NoShrink: true})
		if i > 0 && props.Layout == AvatarGroupStack {
			avatar.Widget.Flex.Margin.Left = -hiddenWidth
		}
		avatar.Widget.PaintControl = paintAvatar(ring, props.Layout == AvatarGroupStack)
		if name := avatarMemberName(member); name != "" {
			avatar.Widget.Accessibility = &AccessibilityOptions{Role: AccessibilityText, Label: &name}
		}
		children = append(children, avatar)
	}

	if hidden := len(members) - visible; hidden > 0 {
		label, tooltip := avatarOverflowText(hidden, members[visible:])
		indicator := idButton(id+"::overflow", fmt.Sprintf("+%d", hidden)).OnClick(props.OnOverflow)
		indicator = indicator.WithFlex(FlexStyle{Width: Px(size), Height: Px(size), NoShrink: true})
		if props.Layout == AvatarGroupStack && visible > 0 {
			indicator.Widget.Flex.Margin.Left = -hiddenWidth
		}
		indicator.Widget.PaintControl = paintAvatarOverflow(ring, props.Layout == AvatarGroupStack)
		indicator.Widget.Accessibility = &AccessibilityOptions{Label: &label}
		indicator.Widget.Tooltip = tooltip
		children = append(children, indicator)
	}

	group := idNewFlex(id, style, children...)
	label := avatarGroupLabel(props.Label, len(members))
	group.Widget.Accessibility = &AccessibilityOptions{Role: AccessibilityGroup, Label: &label}
	return group
}

func avatarMemberName(member AvatarMember) string {
	if member.Name != "" {
		return member.Name
	}
	return member.Fallback
}

func avatarGroupLabel(prefix string, count int) string {
	noun := "members"
	if count == 1 {
		noun = "member"
	}
	if prefix == "" {
		return fmt.Sprintf("%d %s", count, noun)
	}
	return fmt.Sprintf("%s, %d %s", prefix, count, noun)
}

func avatarOverflowText(hidden int, members []AvatarMember) (string, string) {
	noun := "members"
	if hidden == 1 {
		noun = "member"
	}
	var names []string
	for _, member := range members {
		if name := avatarMemberName(member); name != "" {
			names = append(names, name)
		}
	}
	label := fmt.Sprintf("%d more %s", hidden, noun)
	if len(names) == 0 {
		return label, label
	}
	details := label + ": " + strings.Join(names, ", ")
	return details, details
}

func paintAvatar(ring *color.NRGBA, overlap bool) func(*Renderer, *Widget, ControlState) bool {
	return func(r *Renderer, w *Widget, s ControlState) bool {
		b := w.Bounds
		if overlap {
			// The separator is the surrounding surface, not translucent content.
			// Keep earlier members from showing through a disabled avatar.
			r.Fill(b.Inset(-2), b.H/2+2, avatarRing(r, ring))
		}
		r.WithOpacity(s.DisabledOpacity(.45), func() {
			if width, _ := w.Image.Size(); width == 0 {
				r.Fill(b, b.H/2, r.Theme.Secondary)
				r.Border(b, b.H/2, 1, r.Theme.Border)
				size := 14.
				if b.W <= 24 {
					size = 12
				}
				r.Text(b, w.Text, size, 400, r.Theme.SecondaryForeground, true)
			} else if err := r.DrawBitmap(b, w.Image, w.ImageFit, min(b.W, b.H)/2); err != nil {
				panic(err)
			}
		})
		return true
	}
}

func paintAvatarOverflow(ring *color.NRGBA, overlap bool) func(*Renderer, *Widget, ControlState) bool {
	return func(r *Renderer, w *Widget, s ControlState) bool {
		p := presentation(s)
		b, t := w.Bounds, r.Theme
		if overlap {
			r.Fill(b.Inset(-2), b.H/2+2, avatarRing(r, ring))
		}
		r.WithOpacity(s.DisabledOpacity(.45), func() {
			fill := mixInk(t.Secondary, t.Accent, p.Hover)
			fill = mixInk(fill, t.Foreground, .10*p.Pressed)
			ink := mixInk(t.SecondaryForeground, t.AccentForeground, p.Hover)
			r.Fill(b, b.H/2, fill)
			r.Border(b, b.H/2, 1, mixInk(t.Border, t.Ring, .35*p.Hover))
			font := 13.
			if b.H <= 24 {
				font = 11
			} else if b.H <= 30 {
				font = 12
			}
			r.Text(b, w.Text, font, 500, ink, true)
			if p.Focus > 0 {
				r.WithOpacity(p.Focus, func() { r.Border(b.Inset(1), max(0, b.H/2-1), 1, t.Ring) })
			}
		})
		return true
	}
}

func avatarRing(r *Renderer, ring *color.NRGBA) color.Color {
	if ring != nil {
		return *ring
	}
	return r.Theme.Background
}
