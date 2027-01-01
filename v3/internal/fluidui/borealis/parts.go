package borealis

import (
	"image/color"
	"math"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

func paintCalendarNav(r *fluidui.Renderer, part *fluidui.PartPaint) {
	b, t := part.Bounds, r.Theme
	if part.State.Hovered && !part.State.Disabled {
		r.Fill(b, itemRadius, Mix(t.Secondary, t.Ring, .07))
	}
	if part.State.Focused && !part.State.Disabled {
		r.Border(b.Inset(1), itemRadius, 1, t.Ring)
	}
	icon := lucide.ChevronLeft
	if (part.NavDelta > 0) != (part.Direction == fluidui.RightToLeft) {
		icon = lucide.ChevronRight
	}
	// Calendar navigation is dimmed by the engine, including custom skins.
	_ = r.DrawIcon(fluidui.Rect{X: b.X + (b.W-16)/2, Y: b.Y + (b.H-16)/2, W: 16, H: 16}, icon, fluidui.IconOptions{Color: t.Foreground})
}

func paintCalendarDay(r *fluidui.Renderer, part *fluidui.PartPaint) {
	b, t, day := part.Bounds, r.Theme, part.Day
	part.ContentOpacity = part.State.DisabledOpacity(.45)
	r.WithOpacity(part.ContentOpacity, func() {
		ink := t.Foreground
		if part.Outside {
			ink = t.MutedForeground
		}
		if part.RangeComplete && (day.RangeStart || day.RangeEnd || day.RangeMiddle) {
			paintCalendarRange(r, part)
		}
		if day.Selected && !day.RangeMiddle {
			r.Fill(b.Inset(1), itemRadius, SelectionRange(t))
			ink = t.PrimaryForeground
		} else if day.RangeMiddle {
			ink = t.AccentForeground
		} else if part.State.Hovered && !part.State.Disabled {
			r.Fill(b.Inset(1), itemRadius, t.Secondary)
		}
		if part.Today {
			mark := t.Primary
			if day.Selected && !day.RangeMiddle {
				mark = t.PrimaryForeground
			}
			size := min(2., b.W, b.H)
			r.Fill(fluidui.Rect{X: b.X + (b.W-size)/2, Y: b.Y + max(0, b.H-5), W: size, H: size}, size/2, mark)
		}
		if part.State.Focused && !part.State.Disabled {
			r.Border(b.Inset(1), itemRadius, 1, t.Ring)
		}
		if !part.CustomContent {
			r.Text(b, part.Label, 13, 400, ink, true)
		}
	})
}

func paintCalendarRange(r *fluidui.Renderer, part *fluidui.PartPaint) {
	b := part.Bounds
	b.Y, b.H = b.Y+1, max(0, b.H-2)
	before := !part.Day.RangeStart && part.Column > 0
	after := !part.Day.RangeEnd && part.Column < 6
	if part.Direction == fluidui.RightToLeft {
		before, after = after, before
	}
	r.Fill(b, itemRadius, r.Theme.Accent)
	if before {
		r.Fill(fluidui.Rect{X: b.X, Y: b.Y, W: b.W / 2, H: b.H}, 0, r.Theme.Accent)
	}
	if after {
		r.Fill(fluidui.Rect{X: b.X + b.W/2, Y: b.Y, W: b.W / 2, H: b.H}, 0, r.Theme.Accent)
	}
}

// ControlHeight and Gap define the desktop spacing scale. Controls fit compact
// toolbars and property rows without reducing their text or icon sizes.
const (
	ControlHeight = 32
	Gap           = 8
)

// metrics is the single source of FluidUI's standard-control sizes: constructors apply them as
// text-scaled styles and Skin reports them so plain ui.* widgets size the same way.
var Metrics = fluidui.Metrics{
	ControlHeight: ControlHeight, ButtonHeight: ControlHeight, ToggleHeight: ControlHeight,
	TextareaHeight: 88, SliderHeight: 22, ProgressHeight: 6,
	CheckboxSize: 16, RadioSize: 16, SwitchWidth: 34, SwitchHeight: 20,
	EditorFontSize: 13, MenuFontSize: 13, ControlRadius: 6, Gap: Gap, TextSize: 13, DisabledOpacity: .45,
	TabHeight: ControlHeight - 6, TabListHeight: ControlHeight, TabListGap: 2,
}

// paintTabList paints the segmented-control track behind a managed tab list.
// Its darker well separates persistent selection from an ordinary action.
func paintTabList(r *fluidui.Renderer, b fluidui.Rect) {
	t := r.Theme
	radius := t.Corner(fluidui.RadiusMD)
	fill := Mix(t.Muted, t.Background, .35)
	edge := Mix(t.Border, t.Background, .45)
	r.Fill(b, radius, fill)
	r.Border(b, radius, 1, edge)
}

// Icon identifies FluidUI's small built-in outline set. Geometry is drawn by the
// renderer, without font glyph substitutes or raster assets.
type Icon uint8

const (
	Plus Icon = iota
	Close
	Folder
	Layers
	Search
	Export
	Check
	Chevron
	Crop
	Move
	Maximize
	Restore
	Inspect
	Console
	Eye
	EyeOff
	Refresh
	ArrowLeft
	ArrowRight
	ChevronUp
	ChevronRight
	Filter
	Copy
	Trash
	Expand
	Collapse
	Grid
	Layers3
	Device
	Rotate
	Sun
	Moon
	Undo
	Redo
	Bolt
	Accessibility
	Pencil
	Pointer
	Flex
	Alert
)

var iconPaths = map[Icon][][][2]float64{
	Maximize:      {{{4, 4}, {20, 4}, {20, 20}, {4, 20}, {4, 4}}},
	Restore:       {{{4, 8}, {16, 8}, {16, 20}, {4, 20}, {4, 8}}, {{8, 5}, {8, 3}, {21, 3}, {21, 16}, {19, 16}}},
	Plus:          {{{12, 4}, {12, 20}}, {{4, 12}, {20, 12}}},
	Close:         {{{5, 5}, {19, 19}}, {{19, 5}, {5, 19}}},
	Folder:        {{{3, 19}, {3, 5}, {9, 5}, {12, 8}, {21, 8}, {21, 19}, {3, 19}}},
	Layers:        {{{3, 8}, {12, 3}, {21, 8}, {12, 13}, {3, 8}}, {{3, 12}, {12, 17}, {21, 12}}, {{3, 16}, {12, 21}, {21, 16}}},
	Search:        {{{16, 16}, {21, 21}}, {{17, 10}, {16, 6}, {12, 3}, {7, 3}, {3, 7}, {3, 12}, {6, 16}, {11, 17}, {15, 15}, {17, 10}}},
	Export:        {{{4, 14}, {4, 21}, {20, 21}, {20, 14}}, {{12, 16}, {12, 3}}, {{7, 8}, {12, 3}, {17, 8}}},
	Check:         {{{4, 12}, {9, 17}, {20, 6}}},
	Chevron:       {{{6, 9}, {12, 15}, {18, 9}}},
	Crop:          {{{6, 2}, {6, 18}, {22, 18}}, {{2, 6}, {18, 6}, {18, 22}}},
	Move:          {{{12, 2}, {12, 22}}, {{2, 12}, {22, 12}}, {{8, 6}, {12, 2}, {16, 6}}, {{8, 18}, {12, 22}, {16, 18}}, {{6, 8}, {2, 12}, {6, 16}}, {{18, 8}, {22, 12}, {18, 16}}},
	Inspect:       {{{10, 3}, {3, 3}, {3, 10}}, {{3, 14}, {3, 21}, {10, 21}}, {{14, 3}, {21, 3}, {21, 10}}, {{10, 10}, {21, 15}, {16, 16}, {20, 21}, {18, 22}, {14, 17}, {10, 20}, {10, 10}}},
	Console:       {{{4, 6}, {10, 12}, {4, 18}}, {{12, 18}, {20, 18}}},
	Eye:           {{{2, 12}, {6, 7}, {12, 5}, {18, 7}, {22, 12}, {18, 17}, {12, 19}, {6, 17}, {2, 12}}, {{12, 9}, {15, 12}, {12, 15}, {9, 12}, {12, 9}}},
	EyeOff:        {{{2, 12}, {6, 7}, {12, 5}, {18, 7}, {22, 12}, {18, 17}, {12, 19}, {6, 17}, {2, 12}}, {{4, 3}, {20, 21}}},
	Refresh:       {{{20, 11}, {18, 7}, {14, 4}, {9, 4}, {5, 7}, {3, 12}, {5, 17}, {9, 20}, {14, 20}, {18, 17}}, {{20, 5}, {20, 11}, {14, 11}}},
	ArrowLeft:     {{{20, 12}, {4, 12}}, {{10, 6}, {4, 12}, {10, 18}}},
	ArrowRight:    {{{4, 12}, {20, 12}}, {{14, 6}, {20, 12}, {14, 18}}},
	ChevronUp:     {{{6, 15}, {12, 9}, {18, 15}}},
	ChevronRight:  {{{9, 6}, {15, 12}, {9, 18}}},
	Filter:        {{{3, 5}, {21, 5}, {14, 13}, {14, 20}, {10, 18}, {10, 13}, {3, 5}}},
	Copy:          {{{8, 8}, {20, 8}, {20, 20}, {8, 20}, {8, 8}}, {{4, 16}, {4, 4}, {16, 4}}},
	Trash:         {{{4, 7}, {20, 7}}, {{6, 7}, {7, 20}, {17, 20}, {18, 7}}, {{9, 7}, {9, 4}, {15, 4}, {15, 7}}},
	Expand:        {{{12, 3}, {12, 21}}, {{8, 7}, {12, 3}, {16, 7}}, {{8, 17}, {12, 21}, {16, 17}}, {{4, 12}, {20, 12}}},
	Collapse:      {{{12, 3}, {12, 9}}, {{8, 6}, {12, 10}, {16, 6}}, {{12, 15}, {12, 21}}, {{8, 18}, {12, 14}, {16, 18}}, {{4, 12}, {20, 12}}},
	Grid:          {{{3, 3}, {21, 3}, {21, 21}, {3, 21}, {3, 3}}, {{12, 3}, {12, 21}}, {{3, 12}, {21, 12}}},
	Layers3:       {{{3, 6}, {21, 6}}, {{3, 12}, {21, 12}}, {{3, 18}, {21, 18}}},
	Device:        {{{7, 2}, {17, 2}, {17, 22}, {7, 22}, {7, 2}}, {{11, 19}, {13, 19}}},
	Rotate:        {{{9, 10}, {19, 10}, {19, 22}, {9, 22}, {9, 10}}, {{4, 12}, {4, 7}, {8, 3}, {14, 3}}, {{11, 1}, {14, 3}, {11, 5}}},
	Sun:           {{{12, 8}, {14.8, 9.2}, {16, 12}, {14.8, 14.8}, {12, 16}, {9.2, 14.8}, {8, 12}, {9.2, 9.2}, {12, 8}}, {{12, 2}, {12, 5}}, {{12, 19}, {12, 22}}, {{2, 12}, {5, 12}}, {{19, 12}, {22, 12}}, {{5, 5}, {7, 7}}, {{17, 17}, {19, 19}}, {{19, 5}, {17, 7}}, {{7, 17}, {5, 19}}},
	Moon:          {{{20, 14}, {17, 18}, {12, 20}, {7, 18}, {4, 13}, {5, 8}, {8, 4}, {12, 3}, {9, 7}, {8, 12}, {10, 16}, {14, 17}, {18, 16}, {20, 14}}},
	Undo:          {{{9, 14}, {4, 9}, {9, 4}}, {{4, 9}, {15, 9}, {20, 13}, {20, 18}, {16, 21}, {11, 21}}},
	Redo:          {{{15, 14}, {20, 9}, {15, 4}}, {{20, 9}, {9, 9}, {4, 13}, {4, 18}, {8, 21}, {13, 21}}},
	Bolt:          {{{13, 2}, {4, 14}, {11, 14}, {10, 22}, {20, 9}, {13, 9}, {13, 2}}},
	Accessibility: {{{12, 3}, {14, 5}, {12, 7}, {10, 5}, {12, 3}}, {{4, 9}, {12, 11}, {20, 9}}, {{12, 11}, {12, 15}}, {{8, 21}, {12, 15}, {16, 21}}},
	Pencil:        {{{4, 20}, {5, 15}, {16, 4}, {20, 8}, {9, 19}, {4, 20}}, {{14, 6}, {18, 10}}},
	Pointer:       {{{5, 3}, {5, 19}, {9, 15}, {12, 21}, {15, 19}, {12, 14}, {17, 14}, {5, 3}}},
	Flex:          {{{3, 4}, {21, 4}, {21, 20}, {3, 20}, {3, 4}}, {{9, 4}, {9, 20}}, {{15, 4}, {15, 20}}},
	Alert:         {{{12, 3}, {22, 20}, {2, 20}, {12, 3}}, {{12, 10}, {12, 14}}, {{12, 17}, {12, 17}}},
}

func DrawIcon(r *fluidui.Renderer, b fluidui.Rect, icon Icon, ink color.Color) {
	scale := min(b.W, b.H) / 24
	ox, oy := b.X+(b.W-24*scale)/2, b.Y+(b.H-24*scale)/2
	for _, path := range iconPaths[icon] {
		for i := 1; i < len(path); i++ {
			a, z := path[i-1], path[i]
			dx, dy := z[0]-a[0], z[1]-a[1]
			length := math.Hypot(dx, dy)
			if length == 0 {
				continue
			}
			nx, ny := -dy/length*.75, dx/length*.75
			r.Polygon([][2]float64{{ox + (a[0]+nx)*scale, oy + (a[1]+ny)*scale}, {ox + (z[0]+nx)*scale, oy + (z[1]+ny)*scale}, {ox + (z[0]-nx)*scale, oy + (z[1]-ny)*scale}, {ox + (a[0]-nx)*scale, oy + (a[1]-ny)*scale}}, ink)
		}
	}
}

const (
	itemRadius  = 4.
	popupRadius = 8.
)

func paintFloatingSurface(r *fluidui.Renderer, b fluidui.Rect) {
	if g, lit := rigOf(r.Theme); lit {
		// Floating: higher off the plane than a card, so its shadow is longer.
		g.shadow(r, b, popupRadius, 1.4, 1)
		r.Fill(b, popupRadius, r.Theme.Popover)
		r.Border(b, popupRadius, 1, r.Theme.Border)
		g.over(r, b, popupRadius, r.Theme.Border, .6)
		return
	}
	strength := .16
	if r.Theme.Dark {
		strength = .28
	}
	r.Shadow(fluidui.Rect{X: b.X, Y: b.Y + 3, W: b.W, H: b.H}, popupRadius, 10, ShadowInk(r.Theme, strength))
	r.Fill(b, popupRadius, r.Theme.Popover)
	r.Border(b, popupRadius, 1, r.Theme.Border)
}

func (skin) PaintMenuSurface(r *fluidui.Renderer, b fluidui.Rect, _ bool) bool {
	paintFloatingSurface(r, b)
	return true
}

func (skin) PaintMenuItem(r *fluidui.Renderer, item fluidui.MenuItemPaint) bool {
	b, option := item.Bounds, item.Option
	if option.Kind == fluidui.MenuSeparator {
		r.Fill(fluidui.Rect{X: b.X + 4, Y: b.Y + b.H/2, W: max(0, b.W-8), H: 1}, 0, r.Theme.Border)
		return true
	}
	r.WithOpacity(item.State.DisabledOpacity(.45), func() {
		r.Clip(b, itemRadius, func() { paintMenuContent(r, item) })
	})
	return true
}

func paintMenuContent(r *fluidui.Renderer, item fluidui.MenuItemPaint) {
	b, option, t := item.Bounds, item.Option, r.Theme
	ink := t.PopoverForeground
	active := item.State.Focused && !item.State.Disabled && option.Kind != fluidui.MenuLabel
	if active {
		r.Fill(b, itemRadius, t.Accent)
		ink = t.AccentForeground
	}
	if option.Variant == fluidui.Destructive {
		ink = t.Destructive
		if active {
			r.Fill(b, itemRadius, Mix(t.Popover, t.Destructive, .12))
		}
	}
	left, right := b.X+8, b.X+b.W-8
	// A check or radio item with its own icon keeps the icon in line with its
	// neighbours' and shows its mark at the end of the row.
	checkable := option.Kind == fluidui.MenuCheckbox || option.Kind == fluidui.MenuRadio
	mark := fluidui.Rect{X: b.X + 8, Y: b.Y + (b.H-16)/2, W: 16, H: 16}
	if checkable && option.Icons.Leading.Valid() {
		mark.X = right - 16
		right -= 24
	} else if option.Inset || checkable {
		left += 24
	}
	if len(option.Children) > 0 {
		DrawIcon(r, fluidui.Rect{X: right - 16, Y: b.Y + (b.H-16)/2, W: 16, H: 16}, ChevronRight, t.MutedForeground)
		right -= 24
	}
	if item.Owner == fluidui.SelectKind {
		right -= 24
		if item.State.Checked {
			DrawIcon(r, fluidui.Rect{X: b.X + b.W - 24, Y: b.Y + (b.H-16)/2, W: 16, H: 16}, Check, ink)
		}
	}
	fontSize := item.FontSize
	if fontSize == 0 {
		fontSize = Metrics.MenuFontSize
	}
	if option.Shortcut != "" {
		size := max(10, fontSize-1)
		width, _ := r.Measure(option.Shortcut, size, 400)
		width = min(width, max(0, (right-left)/2))
		r.DrawIconLabel(fluidui.Rect{X: right - width, Y: b.Y, W: width, H: b.H}, option.Shortcut, fluidui.IconSlots{}, fluidui.TextProps{Size: size, Weight: 400}, t.MutedForeground)
		right -= width + 16
	}
	weight := 400
	if option.Kind == fluidui.MenuLabel {
		weight, ink = 500, t.MutedForeground
	}
	r.DrawIconLabel(fluidui.Rect{X: left, Y: b.Y, W: max(0, right-left), H: b.H}, option.Label, option.Icons, fluidui.TextProps{Size: fontSize, Weight: weight}, ink)
	if option.Checked {
		switch option.Kind {
		case fluidui.MenuCheckbox:
			DrawIcon(r, mark, Check, ink)
		case fluidui.MenuRadio:
			r.Fill(mark.Inset(5), 3, ink)
		}
	}
}

func (skin) PaintSurface(r *fluidui.Renderer, s *fluidui.SurfacePaint) bool {
	b, t := s.Bounds, r.Theme
	switch s.Kind {
	case fluidui.SurfaceTabsList:
		paintTabList(r, b)
	case fluidui.SurfaceCard:
		g, lit := rigOf(t)
		if lit {
			g.shadow(r, b, popupRadius, .4, 1)
		}
		r.Fill(b, popupRadius, t.Card)
		r.Border(b, popupRadius, 1, t.Border)
		if lit {
			g.over(r, b, popupRadius, t.Border, .6)
		}
	case fluidui.SurfacePopover, fluidui.SurfaceDialog:
		paintFloatingSurface(r, b)
		paintSurfaceHeading(r, s)
	case fluidui.SurfaceHoverCard:
		paintFloatingSurface(r, b)
	case fluidui.SurfaceModalPanel:
		if s.Owner == fluidui.SheetKind {
			return false
		}
		paintFloatingSurface(r, b)
	case fluidui.SurfaceScrim:
		r.Fill(b, 0, color.NRGBA{R: 15, G: 18, B: 23, A: 110})
	default:
		return false
	}
	return true
}

func paintSurfaceHeading(r *fluidui.Renderer, s *fluidui.SurfacePaint) {
	b := s.Bounds
	pad, titleY, descriptionY, size := 17., 17., 41., 13.
	if s.Kind == fluidui.SurfaceDialog {
		pad, titleY, descriptionY, size = 26, 26, 52, 15
	}
	if s.Title != "" {
		r.DrawIconLabel(fluidui.Rect{X: b.X + pad, Y: b.Y + titleY, W: max(0, b.W-pad*2), H: 20}, s.Title, fluidui.IconSlots{}, fluidui.TextProps{Size: size, Weight: 600}, r.Theme.Foreground)
	}
	if s.Description != "" {
		r.DrawIconLabel(fluidui.Rect{X: b.X + pad, Y: b.Y + descriptionY, W: max(0, b.W-pad*2), H: 20}, s.Description, fluidui.IconSlots{}, fluidui.TextProps{Size: 13, Weight: 400}, r.Theme.MutedForeground)
	}
}

func (skin) PaintPart(r *fluidui.Renderer, p *fluidui.PartPaint) bool {
	switch p.Kind {
	case fluidui.PartControlBody:
		Surface(r, p.Bounds, p.Fill, p.Edge, p.Radius, p.Raised)
	case fluidui.PartCalendarNav:
		paintCalendarNav(r, p)
	case fluidui.PartCalendarDay:
		paintCalendarDay(r, p)
	case fluidui.PartTagChip:
		paintTagChip(r, p)
	case fluidui.PartCommandItem:
		p.Ink = r.Theme.PopoverForeground
		if p.Selected && !p.State.Disabled {
			r.Fill(p.Bounds, itemRadius, r.Theme.Accent)
			p.Ink = r.Theme.AccentForeground
		}
	case fluidui.PartTreeRow, fluidui.PartTableRow:
		if p.Selected {
			r.Fill(p.Bounds, itemRadius, r.Theme.Selected())
			p.Ink = r.Theme.Foreground
		} else if p.State.Hovered && !p.State.Disabled {
			r.Fill(p.Bounds, itemRadius, r.Theme.Secondary)
		}
		if p.State.Focused && !p.State.Disabled {
			r.Border(p.Bounds.Inset(1), itemRadius, 1, r.Theme.Ring)
		}
	default:
		return false
	}
	return true
}

func paintTagChip(r *fluidui.Renderer, part *fluidui.PartPaint) {
	t, b := r.Theme, part.Bounds
	p := Presentation(fluidui.ControlState{State: part.State, Pressed: part.Pressed})
	bg := Mix(t.Secondary, t.Accent, p.Checked)
	ink := Mix(t.SecondaryForeground, t.AccentForeground, p.Checked)
	edge := Mix(t.Border, Mix(t.Border, t.Primary, .35), p.Checked)
	bg = Mix(bg, Mix(bg, t.Ring, .07), p.Hover)
	pressed := Mix(bg, MatDeepInk, .10)
	if t.Dark {
		pressed = Mix(bg, t.Background, .24)
	}
	bg = Mix(bg, pressed, p.Pressed)
	opacity := part.State.DisabledOpacity(.45)
	ink.A = uint8(float64(ink.A)*opacity + .5)
	part.Ink = ink
	r.WithOpacity(opacity, func() {
		r.Fill(b, itemRadius, bg)
		r.Border(b, itemRadius, 1, edge)
		if part.State.Focused && !part.State.Disabled {
			r.Border(b.Inset(1), itemRadius-1, 1, t.Ring)
		}
	})
}

func WorkspaceChrome() *fluidui.DockChrome {
	return &fluidui.DockChrome{
		Frame: paintWorkspaceFrame, TabBar: paintWorkspaceBar, Tab: PaintWorkspaceTab, Control: paintWorkspaceControl, ContentPadding: 1,
		WindowTitle: paintWorkspaceWindowTitle,
		Title:       PaintWorkspaceTitle,
		// Tabs are pills that stand apart in the strip's middle, as a browser's are,
		// each with its icon, its name, and a close button of its own.
		TabBarHeight:  38,
		TabHeight:     26,
		TabInset:      6,
		TabGap:        4,
		TabWidth:      func(label string) float64 { return min(240, max(60, tabLabelWidth(label)+50)) },
		TabOverflow:   true,
		TabCloseSize:  18,
		TabCloseInset: 5,
		TabAddWidth:   26,
	}
}

// tabLabelWidth is about how wide a tab's label is in its 12px medium face: capitals and
// wide letters take more than the narrow ones, so a name in capitals is not cut short.
func tabLabelWidth(label string) float64 {
	width := 0.
	for _, r := range label {
		switch {
		case strings.ContainsRune("mwMW", r):
			width += 10
		case r >= 'A' && r <= 'Z':
			width += 8.2
		case strings.ContainsRune("iljI.,:;'|!", r):
			width += 3.6
		case strings.ContainsRune("frt -()[]", r):
			width += 4.8
		default:
			width += 6.8
		}
	}
	return width
}
