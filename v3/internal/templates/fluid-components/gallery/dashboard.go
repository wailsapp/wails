package gallery

import (
	"fmt"
	"image/color"
	"math"
	"time"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// The gallery opens the way the reference dashboard does: a wide welcome card
// with live numbers, a profile card with real quick settings, an activity
// preview with a chart and a donut, a compact connected-services list, a real
// schedule calendar and a project-tasks table.
//
// Every surface here is drawn from the active theme tokens, so the same
// composition works for the graphite dark palette and the porcelain light one.
// Cards are flat with a fine border and a soft shadow; colour lives in the data,
// not in decorative glass gradients.
const (
	dashboardRowHeight      = 268
	dashboardTertiaryHeight = 464
	cardRadius              = 8.0
	heroRadius              = 8.0
)

type dashboardStat struct {
	label, value, note string
	glyph, accent      int
	spark              [6]float64
}

type dashboardService struct {
	id, name, detail, status string
	glyph, accent            int
}

// dashboardTop is the reference's opening band: a wide welcome card and the
// profile/quick-settings card that sits beside it.
func (d *Demo) dashboardTop() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Width: fluidui.Percent(100), Wrap: fluidui.Wrap, Gap: galleryGap, AlignItems: fluidui.AlignStart},
		d.welcomeCard(), d.profileCard()).ID("dash-top")
}

// dashboardSecondary is the reference's second band: a colourful activity panel
// and the compact integration list.
func (d *Demo) dashboardSecondary() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Width: fluidui.Percent(100), Wrap: fluidui.Wrap, Gap: galleryGap, AlignItems: fluidui.AlignStart},
		d.insightsCard(), d.servicesCard()).ID("dash-secondary")
}

func (d *Demo) welcomeCard() fluidui.Element {
	label := "FluidUI dashboard: greeting, date and studio statistics"
	description := "Good morning, FluidUI. Thursday 19 October 2026. 1,284 sessions, 128 components, 12 themes and 99.8% GPU health."
	e := fluidui.NewCustom(d.paintWelcome).ID("gallery-hero").
		WithFlex(fluidui.FlexStyle{Basis: fluidui.Px(760), Grow: 2, MinWidth: fluidui.Px(420), Height: fluidui.Px(galleryHeroHeight)})
	e.Widget.Accessibility = &fluidui.AccessibilityOptions{Role: fluidui.AccessibilityGroup, Label: &label, Description: description}
	return e
}

// paintGlassCard keeps catalogue groups on one plane. Floating overlays own
// elevation; content and spacing establish the hierarchy within each group.
func paintGlassCard(r *fluidui.Renderer, b fluidui.Rect, radius float64, accent color.NRGBA) {
	t := r.Theme
	r.Fill(b, radius, t.Card)
	r.Border(b, radius, 1, mixTone(t.Border, t.Background, .28))
}

func (d *Demo) paintWelcome(r *fluidui.Renderer, b fluidui.Rect) {
	t := r.Theme
	paintGlassCard(r, b, heroRadius, t.Primary)

	pad := 22.0
	if b.W < 560 {
		pad = 16
	}
	innerW := b.W - 2*pad

	paintFluidUITile(r, fluidui.Rect{X: b.X + pad, Y: b.Y + 18, W: 17, H: 17})
	r.Text(fluidui.Rect{X: b.X + pad + 25, Y: b.Y + 17, W: max(0, innerW*.6), H: 20},
		"FLUIDUI  /  STUDIO", 9.5, 700, mixTone(t.MutedForeground, t.Primary, .45), false)
	date := "THU · 19 OCT 2026"
	dw, _ := r.Measure(date, 9.5, 700)
	r.Text(fluidui.Rect{X: b.X + b.W - pad - dw, Y: b.Y + 17, W: dw, H: 20}, date, 9.5, 700, t.MutedForeground, false)

	greetSize := 34.0
	if b.W < 700 {
		greetSize = 27
	}
	if b.W < 460 {
		greetSize = 23
	}
	greetY := b.Y + 46
	r.Text(fluidui.Rect{X: b.X + pad, Y: greetY, W: innerW, H: greetSize + 8}, "Good morning, FluidUI", greetSize, 700, t.Foreground, false)
	line := "Your native components, themes and GPU runs in one calm workspace."
	if b.W < 620 {
		line = "Your native UI kit, at a glance."
	}
	r.Text(fluidui.Rect{X: b.X + pad, Y: greetY + greetSize + 9, W: innerW, H: 18}, line, 12, 400, t.MutedForeground, false)

	stats := []dashboardStat{
		{label: "Sessions", value: "1,284", note: "+12%", glyph: 0, accent: 0, spark: [6]float64{.28, .42, .36, .55, .48, .9}},
		{label: "Components", value: "128", note: "+4", glyph: 1, accent: 1, spark: [6]float64{.5, .44, .6, .52, .7, .62}},
		{label: "Themes", value: "12", note: "2 new", glyph: 2, accent: 3, spark: [6]float64{.3, .5, .4, .6, .55, .75}},
		{label: "GPU health", value: "99.8%", note: "Sample", glyph: 3, accent: 4, spark: [6]float64{.62, .7, .66, .8, .74, .92}},
	}
	const gap = 12.0
	cols := 4
	if innerW < 660 {
		cols = 2
	}
	rows := (len(stats) + cols - 1) / cols
	statsTop := b.Y + 122
	if b.W < 700 {
		statsTop = b.Y + 112
	}
	tileH := (b.H - (statsTop - b.Y) - pad - float64(rows-1)*gap) / float64(rows)
	tileW := (innerW - float64(cols-1)*gap) / float64(cols)
	for i, stat := range stats {
		row, col := i/cols, i%cols
		rect := fluidui.Rect{X: b.X + pad + float64(col)*(tileW+gap), Y: statsTop + float64(row)*(tileH+gap), W: tileW, H: tileH}
		paintStatTile(r, rect, stat, tileH < 110)
	}
}

func paintStatTile(r *fluidui.Renderer, b fluidui.Rect, stat dashboardStat, compact bool) {
	t := r.Theme
	accent := t.Chart[stat.accent%len(t.Chart)]
	radius := 12.0
	if compact {
		radius = 10
	}
	// The tile is a quiet inset inside the welcome card: a flat tint, one
	// hairline, no shadow or gradient. The icon square is the only colour block.
	r.Fill(b, radius, mixTone(t.Card, t.Background, chooseAmount(t.Dark, .22, .02)))
	r.Border(b, radius, 1, mixTone(t.Border, t.Background, .30))

	icon := 32.0
	if compact {
		icon = 28
	}
	iconRect := fluidui.Rect{X: b.X + 12, Y: b.Y + 12, W: icon, H: icon}
	iconFill := mixTone(accent, t.Card, chooseAmount(t.Dark, .55, .80))
	iconInk := mixTone(accent, t.Foreground, chooseAmount(t.Dark, .50, .05))
	r.Fill(iconRect, icon*.30, iconFill)
	r.Border(iconRect, icon*.30, 1, mixTone(iconFill, t.Border, .30))
	paintStatGlyph(r, iconRect, stat.glyph, iconInk, iconFill)

	numX, numY, numSize := b.X+12, b.Y+icon+22, 30.0
	if compact {
		numX, numY, numSize = b.X+12+icon+12, b.Y+14, 21
	}
	numW := max(0, b.X+b.W-12-numX)
	r.Text(fluidui.Rect{X: numX, Y: numY, W: numW, H: numSize + 6}, stat.value, numSize, 700, t.Foreground, false)
	labelSize, labelDrop := 11.0, 4.0
	if compact {
		labelSize, labelDrop = 9.5, 2
	}
	r.Text(fluidui.Rect{X: numX, Y: numY + numSize + labelDrop, W: numW, H: 14}, stat.label, labelSize, 500, t.MutedForeground, false)

	if compact {
		nw, _ := r.Measure(stat.note, 8.5, 700)
		r.Text(fluidui.Rect{X: b.X + b.W - 12 - nw, Y: b.Y + b.H - 22, W: nw, H: 14}, stat.note, 8.5, 700, mixTone(accent, t.Foreground, chooseAmount(t.Dark, .42, .60)), false)
		return
	}
	nw, _ := r.Measure(stat.note, 8.5, 700)
	pill := fluidui.Rect{X: b.X + b.W - 12 - nw - 14, Y: b.Y + 12, W: nw + 14, H: 18}
	r.Fill(pill, 9, withAlpha(accent, choose(t.Dark, 42, 28)))
	r.Text(pill, stat.note, 8.5, 700, mixTone(accent, t.Foreground, chooseAmount(t.Dark, .45, .62)), true)

	// A tiny six-bar sparkline anchors the number without another control.
	area := fluidui.Rect{X: b.X + 12, Y: b.Y + b.H - 32, W: b.W - 24, H: 20}
	slot := area.W / float64(len(stat.spark))
	for i, v := range stat.spark {
		h := max(3, area.H*v)
		r.Fill(fluidui.Rect{X: area.X + float64(i)*slot + slot*.14, Y: area.Y + area.H - h, W: max(2, slot*.7), H: h}, 2, withAlpha(accent, uint8(80+float64(i)*22)))
	}
}

func paintStatGlyph(r *fluidui.Renderer, b fluidui.Rect, glyph int, ink, backdrop color.NRGBA) {
	cx, cy := b.X+b.W/2, b.Y+b.H/2
	u := b.W / 34
	switch glyph {
	case 0: // three bars
		for i := 0; i < 3; i++ {
			h := (8.0 + float64(i)*5) * u
			r.Fill(fluidui.Rect{X: cx - 8*u + float64(i)*6*u, Y: cy + 7*u - h, W: 3 * u, H: h}, 1.5*u, ink)
		}
	case 1: // component grid
		for i := 0; i < 2; i++ {
			for j := 0; j < 2; j++ {
				r.Fill(fluidui.Rect{X: cx - 8*u + float64(i)*9*u, Y: cy - 8*u + float64(j)*9*u, W: 7 * u, H: 7 * u}, 2*u, ink)
			}
		}
	case 2: // overlapping theme discs
		r.Fill(fluidui.Rect{X: cx - 9*u, Y: cy - 9*u, W: 18 * u, H: 18 * u}, 9*u, ink)
		r.Fill(fluidui.Rect{X: cx - 3*u, Y: cy - 3*u, W: 12 * u, H: 12 * u}, 6*u, backdrop)
	default: // GPU ring
		r.Fill(fluidui.Rect{X: cx - 9*u, Y: cy - 9*u, W: 18 * u, H: 18 * u}, 9*u, ink)
		r.Fill(fluidui.Rect{X: cx - 4*u, Y: cy - 4*u, W: 8 * u, H: 8 * u}, 4*u, backdrop)
	}
}

func (d *Demo) profileCard() fluidui.Element {
	identity := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 0, Grow: 1, MinWidth: fluidui.Px(0)},
		fluidui.NewText("Avery Quinn", fluidui.TextProps{Size: 16, Weight: 600}).ID("profile-name").WithFlex(fluidui.FlexStyle{Height: fluidui.Px(21), NoShrink: true}),
		fluidui.Text("Product designer · FluidUI").ID("profile-role").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}),
		fluidui.Text("avery@example.com").ID("profile-address").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true})).ID("profile-identity")
	head := fluidui.NewFlex(fluidui.FlexStyle{Gap: 12, AlignItems: fluidui.AlignCenter},
		avatarElement("profile-avatar", "AQ", "Avery Quinn, signed in", 56), identity).ID("profile-head")

	notify := fluidui.Switch().ID("profile-email").Checked().OnChange(func(on bool) {
		if on {
			d.status("Email notifications on")
		} else {
			d.status("Email notifications muted")
		}
	})
	dark := fluidui.Switch().ID("profile-dark").Checked(d.Dark).OnChange(d.setDark)
	d.profileTheme = dark.Widget
	language := fluidui.Select().ID("profile-language").Value("en").Options([]fluidui.SelectOption{
		{Value: "en", Label: "English"}, {Value: "de", Label: "Deutsch"}, {Value: "ja", Label: "日本語"},
	}).OnChange(func(v string) { d.status("Language: " + v) }).
		WithFlex(fluidui.FlexStyle{Width: fluidui.Px(132), Height: fluidui.Px(30), NoShrink: true})

	card := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8, Padding: fluidui.AllEdges(20), Height: fluidui.Px(galleryHeroHeight), Basis: fluidui.Px(400), Grow: 1, MinWidth: fluidui.Px(300)},
		head,
		dividerLine("profile-divider"),
		sectionKicker("profile-kicker", "QUICK SETTINGS"),
		settingRow("profile-notifications", "Email notifications", notify),
		settingRow("profile-theme-row", "Dark mode", dark),
		fluidui.NewFlex(fluidui.FlexStyle{Height: fluidui.Px(32), NoShrink: true, Gap: 10, AlignItems: fluidui.AlignCenter},
			fluidui.NewText("Language", fluidui.TextProps{Size: 12.5, Weight: 500}).ID("profile-language-label").WithFlex(fluidui.FlexStyle{Grow: 1, Height: fluidui.Px(18), NoShrink: true}),
			language).ID("profile-language-row"),
		fluidui.NewFlex(fluidui.FlexStyle{Grow: 1, MinHeight: fluidui.Px(0)}).ID("profile-spacer"),
		fluidui.Button("Manage account").ID("profile-manage").Variant(fluidui.Outline).Trigger("settings").
			WithFlex(fluidui.FlexStyle{Width: fluidui.Percent(100), Height: fluidui.Px(32), NoShrink: true})).ID("profile-card")
	card.Widget.Paint = func(r *fluidui.Renderer, b fluidui.Rect) { paintGlassCard(r, b, heroRadius, r.Theme.Chart[4]) }
	return card
}

func settingRow(id, label string, control fluidui.Element) fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Height: fluidui.Px(30), NoShrink: true, Gap: 10, AlignItems: fluidui.AlignCenter},
		fluidui.NewText(label, fluidui.TextProps{Size: 12.5, Weight: 500}).ID(id+"::label").
			WithFlex(fluidui.FlexStyle{Grow: 1, Height: fluidui.Px(18), NoShrink: true}),
		control).ID(id)
}

func dividerLine(id string) fluidui.Element {
	e := fluidui.NewCustom(func(r *fluidui.Renderer, b fluidui.Rect) {
		r.Fill(fluidui.Rect{X: b.X, Y: b.Y + b.H/2, W: b.W, H: 1}, 0, mixTone(r.Theme.Border, r.Theme.Background, .25))
	}).ID(id)
	return e.WithFlex(fluidui.FlexStyle{Height: fluidui.Px(1), NoShrink: true})
}

func sectionKicker(id, text string) fluidui.Element {
	e := fluidui.NewCustom(func(r *fluidui.Renderer, b fluidui.Rect) {
		r.Text(b, text, 9, 700, mixTone(r.Theme.MutedForeground, r.Theme.Primary, .42), false)
	}).ID(id)
	return e.WithFlex(fluidui.FlexStyle{Height: fluidui.Px(14), NoShrink: true})
}

// avatarElement is a painted avatar disc with a live presence dot. The label
// keeps the identity in the accessibility tree even though the disc is custom
// paint.
func avatarElement(id, initials, label string, size float64) fluidui.Element {
	e := fluidui.NewCustom(func(r *fluidui.Renderer, b fluidui.Rect) { paintAvatarDisc(r, b, initials) }).ID(id)
	e.Widget.Accessibility = &fluidui.AccessibilityOptions{Role: fluidui.AccessibilityText, Label: &label}
	return e.WithFlex(fluidui.FlexStyle{Width: fluidui.Px(size), Height: fluidui.Px(size), NoShrink: true})
}

func paintAvatarDisc(r *fluidui.Renderer, b fluidui.Rect, initials string) {
	t := r.Theme
	disc := b.Inset(2)
	r.Shadow(b, b.H/2, 6, color.NRGBA{A: choose(t.Dark, 80, 28)})
	r.Fill(b, b.H/2, mixTone(t.Primary, t.Background, chooseAmount(t.Dark, .40, .58)))
	r.FillVerticalGradient(disc, disc.H/2, mixTone(t.Primary, fluidui.RGB(0xffffff), .20), mixTone(t.Chart[4], t.Primary, .55))
	r.Border(disc, disc.H/2, 1, color.NRGBA{R: 255, G: 255, B: 255, A: 110})
	r.Text(disc, initials, max(9, disc.W*.32), 700, fluidui.RGB(0xffffff), true)
	dot := max(7, b.W*.20)
	back := fluidui.Rect{X: b.X + b.W - dot - 1, Y: b.Y + b.H - dot - 1, W: dot, H: dot}
	r.Fill(back, dot/2, t.Background)
	r.Fill(back.Inset(1.5), (dot-3)/2, t.Chart[1])
}

// microText is a small text run whose height is fixed for dense rows; FluidUI's
// caption height would overflow the header chip and sidebar identity stack.
func microText(id, text string, size float64, weight int, muted bool) fluidui.Element {
	e := fluidui.NewText(text, fluidui.TextProps{Size: size, Weight: weight}).ID(id)
	e.Widget.PaintControl = func(r *fluidui.Renderer, w *fluidui.Widget, state fluidui.ControlState) bool {
		ink := r.Theme.Foreground
		if muted {
			ink = r.Theme.MutedForeground
		}
		r.WithOpacity(state.DisabledOpacity(.45), func() {
			r.Text(w.Bounds, w.Text, size, weight, ink, false)
		})
		return true
	}
	e.Widget.Flex = &fluidui.FlexStyle{Height: fluidui.TextPx(size + 6), NoShrink: true}
	return e
}

func (d *Demo) insightsCard() fluidui.Element {
	label := "Studio activity: weekly sessions, GPU budget and theme mix"
	description := "Seven-day session chart; 86% GPU budget donut split across components, themes, sessions, docs and other work."
	e := fluidui.NewCustom(d.paintInsights).ID("insights").
		WithFlex(fluidui.FlexStyle{Basis: fluidui.Px(700), Grow: 2, MinWidth: fluidui.Px(360), Height: fluidui.Px(dashboardRowHeight)})
	e.Widget.Accessibility = &fluidui.AccessibilityOptions{Role: fluidui.AccessibilityGroup, Label: &label, Description: description}
	return e
}

var activityBars = []struct {
	label string
	value float64
	ink   int
}{{"M", 42, 0}, {"T", 64, 1}, {"W", 48, 0}, {"T", 82, 3}, {"F", 58, 0}, {"S", 96, 4}, {"S", 74, 2}}

func (d *Demo) paintInsights(r *fluidui.Renderer, b fluidui.Rect) {
	t := r.Theme
	paintGlassCard(r, b, cardRadius, t.Chart[0])
	pad := 20.0
	if b.W < 520 {
		pad = 16
	}
	w := b.W - 2*pad
	r.Text(fluidui.Rect{X: b.X + pad, Y: b.Y + 17, W: min(w, 280), H: 21}, "Studio activity", 15.5, 600, t.Foreground, false)
	r.Text(fluidui.Rect{X: b.X + pad, Y: b.Y + 38, W: min(w, 420), H: 16}, "Sessions, GPU frames and theme usage this week", 10, 400, t.MutedForeground, false)
	if w > 470 {
		paintPillTabs(r, b.X+b.W-pad, b.Y+16, []string{"Week", "Month", "Year"}, 0, 24)
	}

	chartTop := b.Y + 62
	chartBottom := b.Y + b.H - pad - 6
	chartH := max(80, chartBottom-chartTop)
	donut := 96.0
	if w < 470 {
		donut = 84
	}
	const gap = 20.0
	barW := max(120, w-donut-gap)
	barRect := fluidui.Rect{X: b.X + pad, Y: chartTop, W: barW, H: chartH}
	donutRect := fluidui.Rect{X: b.X + pad + barW + gap, Y: chartTop, W: donut, H: chartH}
	paintActivityBars(r, barRect, t)
	paintDonutPanel(r, donutRect, t)
}

func paintActivityBars(r *fluidui.Renderer, b fluidui.Rect, t fluidui.Theme) {
	baseline := b.Y + b.H - 16
	plotH := max(24, baseline-b.Y-4)
	for i := 0; i <= 3; i++ {
		y := baseline - plotH*float64(i)/3
		r.Fill(fluidui.Rect{X: b.X, Y: y, W: b.W, H: 1}, 0, mixTone(t.Border, t.Background, .5))
	}
	slot := b.W / float64(len(activityBars))
	barSize := min(30.0, slot*.5)
	for i, bar := range activityBars {
		accent := t.Chart[bar.ink%len(t.Chart)]
		h := plotH * bar.value / 100
		x := b.X + slot*float64(i) + (slot-barSize)/2
		rect := fluidui.Rect{X: x, Y: baseline - h, W: barSize, H: h}
		r.Fill(rect, barSize/2, withAlpha(accent, choose(t.Dark, 230, 245)))
		r.Text(fluidui.Rect{X: b.X + slot*float64(i), Y: baseline + 3, W: slot, H: 12}, bar.label, 8.5, 600, t.MutedForeground, true)
	}
	maxLabel := "96"
	r.Text(fluidui.Rect{X: b.X + slot*5 + (slot-barSize)/2 - 14, Y: baseline - plotH*.96 - 17, W: barSize + 28, H: 13}, maxLabel, 8.5, 700, t.Foreground, true)
}

var donutSegments = []struct {
	label string
	value float64
	ink   int
}{{"Components", .38, 0}, {"Themes", .26, 1}, {"Sessions", .18, 3}, {"Docs", .12, 4}, {"Other", .06, 2}}

func paintDonutPanel(r *fluidui.Renderer, b fluidui.Rect, t fluidui.Theme) {
	cx, cy := b.X+b.W/2, b.Y+52
	outer := min(b.W/2-4, 46.0)
	inner := outer * .62
	start := -math.Pi / 2
	for _, segment := range donutSegments {
		sweep := math.Pi * 2 * segment.value
		ink := t.Chart[segment.ink%len(t.Chart)]
		points := donutPoints(cx, cy, inner, outer, start+.035, max(.05, sweep-.07))
		r.Polygon(points, ink)
		start += sweep
	}
	r.Fill(fluidui.Rect{X: cx - inner + 1, Y: cy - inner + 1, W: 2*inner - 2, H: 2*inner - 2}, inner, mixTone(t.Card, t.Background, chooseAmount(t.Dark, .34, .36)))
	r.Text(fluidui.Rect{X: cx - outer, Y: cy - 15, W: 2 * outer, H: 20}, "86%", 16, 700, t.Foreground, true)
	r.Text(fluidui.Rect{X: cx - outer, Y: cy + 5, W: 2 * outer, H: 12}, "GPU BUDGET", 7.5, 700, t.MutedForeground, true)

	y := b.Y + 106
	rowH := min(14.0, max(11.0, (b.H-104)/5))
	for i, segment := range donutSegments {
		if i == 4 {
			break
		}
		accent := t.Chart[segment.ink%len(t.Chart)]
		r.Fill(fluidui.Rect{X: b.X + 2, Y: y + rowH/2 - 2.5, W: 5, H: 5}, 2.5, accent)
		r.Text(fluidui.Rect{X: b.X + 12, Y: y, W: max(0, b.W-34), H: rowH}, segment.label, 8, 500, t.MutedForeground, false)
		r.Text(fluidui.Rect{X: b.X + b.W - 24, Y: y, W: 24, H: rowH}, pctText(segment.value), 8, 700, t.Foreground, true)
		y += rowH
	}
}

func donutPoints(cx, cy, inner, outer, start, sweep float64) [][2]float64 {
	const steps = 26
	points := make([][2]float64, 0, steps*2+2)
	for i := 0; i <= steps; i++ {
		a := start + sweep*float64(i)/steps
		points = append(points, [2]float64{cx + math.Cos(a)*outer, cy + math.Sin(a)*outer})
	}
	for i := steps; i >= 0; i-- {
		a := start + sweep*float64(i)/steps
		points = append(points, [2]float64{cx + math.Cos(a)*inner, cy + math.Sin(a)*inner})
	}
	return points
}

func pctText(value float64) string {
	return fmt.Sprintf("%.0f%%", value*100)
}

func paintPillTabs(r *fluidui.Renderer, right, top float64, labels []string, selected int, h float64) {
	t := r.Theme
	widths := make([]float64, len(labels))
	total := float64(len(labels)-1) * 2
	for i, label := range labels {
		w, _ := r.Measure(label, 9.5, 600)
		widths[i] = w + 20
		total += widths[i]
	}
	x := right - total
	r.Fill(fluidui.Rect{X: x, Y: top, W: total, H: h}, h/2, mixTone(t.Background, t.Card, .55))
	r.Border(fluidui.Rect{X: x, Y: top, W: total, H: h}, h/2, 1, mixTone(t.Border, t.Background, .22))
	for i, label := range labels {
		pill := fluidui.Rect{X: x + 2, Y: top + 2, W: widths[i], H: h - 4}
		if i == selected {
			r.Fill(pill, pill.H/2, t.Card)
			r.Border(pill, pill.H/2, 1, mixTone(t.Border, t.Background, .22))
			r.Text(pill, label, 9.5, 600, t.Foreground, true)
		} else {
			r.Text(pill, label, 9.5, 500, t.MutedForeground, true)
		}
		x += widths[i] + 2
	}
}

func (d *Demo) servicesCard() fluidui.Element {
	services := []dashboardService{
		{"drive", "Drive", "4 shared boards", "Synced", 0, 1},
		{"git", "GitHub", "12 pushes today", "Pulled", 1, 2},
		{"slack", "Slack", "3 unread threads", "Live", 2, 3},
	}
	children := []fluidui.Element{fluidui.NewFlex(fluidui.FlexStyle{Height: fluidui.Px(32), NoShrink: true, Gap: 8, AlignItems: fluidui.AlignCenter},
		fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 0, Grow: 1, MinWidth: fluidui.Px(0)},
			fluidui.NewText("Connected services", fluidui.TextProps{Size: 15, Weight: 600}).ID("services::title").WithFlex(fluidui.FlexStyle{Height: fluidui.Px(20), NoShrink: true}),
			microText("services::subtitle", "Drive · Git · Slack", 9.5, 400, true)).ID("services::titles"),
		fluidui.Text("3 online").ID("services::count").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true})).ID("services::header")}
	for _, svc := range services {
		svc := svc
		button := fluidui.Button(svc.name).ID("service-" + svc.id).Variant(fluidui.Ghost).OnClick(func() {
			d.status("Service: " + svc.name + " · " + svc.status)
		})
		button.Widget.PaintControl = func(r *fluidui.Renderer, w *fluidui.Widget, s fluidui.ControlState) bool {
			paintServiceRow(r, w, s, svc)
			return true
		}
		children = append(children, button.WithFlex(fluidui.FlexStyle{Width: fluidui.Percent(100), Height: fluidui.Px(50), NoShrink: true}))
	}
	children = append(children, fluidui.Text("Last sync just now · native callbacks, no web view").ID("services::footer").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}))
	card := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8, Padding: fluidui.AllEdges(16), Height: fluidui.Px(dashboardRowHeight), Basis: fluidui.Px(430), Grow: 1, MinWidth: fluidui.Px(300)}, children...).ID("services")
	card.Widget.Paint = func(r *fluidui.Renderer, b fluidui.Rect) { paintGlassCard(r, b, cardRadius, r.Theme.Chart[1]) }
	return card
}

func paintServiceRow(r *fluidui.Renderer, w *fluidui.Widget, s fluidui.ControlState, svc dashboardService) {
	t := r.Theme
	b := w.Bounds
	accent := t.Chart[svc.accent%len(t.Chart)]
	if s.Hovered || s.Pressed {
		r.Fill(b, 12, mixTone(t.Card, t.Primary, chooseAmount(t.Dark, .10, .05)))
		r.Border(b, 12, 1, mixTone(t.Border, accent, .30))
	}
	if s.Focused {
		r.Border(b.Inset(-1), 13, 2, t.Ring)
	}
	tile := fluidui.Rect{X: b.X + 6, Y: b.Y + (b.H-30)/2, W: 30, H: 30}
	tileFill := mixTone(accent, t.Card, chooseAmount(t.Dark, .55, .80))
	tileInk := mixTone(accent, t.Foreground, chooseAmount(t.Dark, .50, .05))
	r.Fill(tile, 9, tileFill)
	r.Border(tile, 9, 1, mixTone(tileFill, t.Border, .25))
	paintServiceGlyph(r, tile, svc.glyph, tileInk)
	r.Text(fluidui.Rect{X: b.X + 52, Y: b.Y + 7, W: max(0, b.W-52-88), H: 17}, svc.name, 12.5, 600, t.Foreground, false)
	r.Text(fluidui.Rect{X: b.X + 52, Y: b.Y + 25, W: max(0, b.W-52-88), H: 14}, svc.detail, 9.5, 400, t.MutedForeground, false)
	pill := fluidui.Rect{X: b.X + b.W - 68, Y: b.Y + (b.H-20)/2, W: 62, H: 20}
	r.Fill(pill, 10, withAlpha(accent, choose(t.Dark, 42, 26)))
	r.Border(pill, 10, 1, withAlpha(accent, 95))
	r.Text(pill, svc.status, 9, 700, mixTone(accent, t.Foreground, chooseAmount(t.Dark, .2, .45)), true)
}

func paintServiceGlyph(r *fluidui.Renderer, b fluidui.Rect, glyph int, ink color.NRGBA) {
	cx, cy := b.X+b.W/2, b.Y+b.H/2
	switch glyph {
	case 0: // drive: a play/board triangle
		r.Polygon([][2]float64{{cx - 6, cy - 7}, {cx + 7, cy}, {cx - 6, cy + 7}}, ink)
		r.Fill(fluidui.Rect{X: cx - 8, Y: cy + 8, W: 16, H: 2}, 1, withAlpha(ink, 170))
	case 1: // git: three commits
		r.Fill(fluidui.Rect{X: cx - 6.5, Y: cy - 3, W: 2, H: 9}, 1, ink)
		r.Fill(fluidui.Rect{X: cx - 9, Y: cy - 9, W: 5, H: 5}, 2.5, ink)
		r.Fill(fluidui.Rect{X: cx + 4, Y: cy - 9, W: 5, H: 5}, 2.5, ink)
		r.Fill(fluidui.Rect{X: cx - 2, Y: cy + 4, W: 5, H: 5}, 2.5, ink)
	case 2: // slack: four pins
		r.Fill(fluidui.Rect{X: cx - 8, Y: cy - 7, W: 6, H: 3}, 1.5, ink)
		r.Fill(fluidui.Rect{X: cx + 2, Y: cy - 7, W: 6, H: 3}, 1.5, ink)
		r.Fill(fluidui.Rect{X: cx - 8, Y: cy + 4, W: 6, H: 3}, 1.5, ink)
		r.Fill(fluidui.Rect{X: cx + 2, Y: cy + 4, W: 6, H: 3}, 1.5, ink)
	}
}

// dashboardTertiary is the reference's third band: a real schedule calendar and
// a project-tasks table. Both cards keep the same quiet surface language as the
// opening rows; colour lives in the calendar range and the task status chips.
func (d *Demo) dashboardTertiary() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Width: fluidui.Percent(100), Wrap: fluidui.Wrap, Gap: galleryGap, AlignItems: fluidui.AlignStart},
		d.scheduleCard(), d.tasksCard()).ID("dash-tertiary")
}

// scheduleCard embeds a real fluidui.NewCalendar in range mode with a pink/coral
// selected range and a blue "today" marker. It is the gallery's missing
// schedule/calendar card.
func (d *Demo) scheduleCard() fluidui.Element {
	month := time.Date(2026, time.October, 1, 0, 0, 0, 0, time.UTC)
	today := time.Date(2026, time.October, 3, 0, 0, 0, 0, time.UTC)
	selected := []time.Time{
		time.Date(2026, time.October, 10, 0, 0, 0, 0, time.UTC),
		time.Date(2026, time.October, 12, 0, 0, 0, 0, time.UTC),
	}
	calendar := fluidui.NewCalendar(fluidui.CalendarProps{
		Options: fluidui.CalendarOptions{
			Month: month, Today: today,
			Mode: fluidui.CalendarRange, FixedWeeks: true,
			Selected: selected,
			PaintDay: func(r *fluidui.Renderer, box fluidui.Rect, day fluidui.CalendarDayState) {
				paintScheduleDay(r, box, day, today)
			},
		},
		OnChange: func(value fluidui.CalendarSelection) {
			if len(value.Dates) == 0 {
				d.status("Availability cleared")
				return
			}
			d.status("Availability: " + value.Dates[0].Format("Jan 2") + " – " + value.Dates[len(value.Dates)-1].Format("Jan 2"))
		},
	}).ID("schedule-calendar").WithFlex(fluidui.FlexStyle{Width: fluidui.Px(248), NoShrink: true, AlignSelf: fluidui.AlignCenter})

	header := fluidui.NewFlex(fluidui.FlexStyle{Height: fluidui.Px(44), NoShrink: true, AlignItems: fluidui.AlignCenter},
		fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 0, Grow: 1, MinWidth: fluidui.Px(0)},
			fluidui.NewText("Set Hours", fluidui.TextProps{Size: 15.5, Weight: 600}).ID("schedule-title").WithFlex(fluidui.FlexStyle{Height: fluidui.Px(21), NoShrink: true}),
			microText("schedule-subtitle", "October 2026", 9.5, 400, true)).ID("schedule-titles"),
		fluidui.NewText("20 hours", fluidui.TextProps{Size: 24, Weight: 700}).ID("schedule-hours").WithFlex(fluidui.FlexStyle{Height: fluidui.Px(30), NoShrink: true})).ID("schedule-header")
	button := fluidui.Button("Set Hours & Timeframes").ID("schedule-set").OnClick(func() {
		d.status("Availability saved: 20 hours this week")
	}).WithFlex(fluidui.FlexStyle{Width: fluidui.Percent(100), Height: fluidui.Px(32), NoShrink: true})

	label := "Schedule: availability calendar and weekly hours"
	description := "Set your weekly availability. 20 hours this week. Selected range 10 to 12 October 2026; today is 3 October 2026."
	card := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8, Padding: fluidui.AllEdges(20), Height: fluidui.Px(dashboardTertiaryHeight), Basis: fluidui.Px(360), Grow: 1, MinWidth: fluidui.Px(300)},
		header, calendar, button).ID("schedule")
	card.Widget.Paint = func(r *fluidui.Renderer, b fluidui.Rect) { paintGlassCard(r, b, cardRadius, r.Theme.Primary) }
	card.Widget.Accessibility = &fluidui.AccessibilityOptions{Role: fluidui.AccessibilityGroup, Label: &label, Description: description}
	return card
}

// paintScheduleDay repaints a calendar cell over the engine's blue selection:
// the pink/coral range becomes a connected band with rounded endpoints, and the
// "today" cell is a blue circle with a white numeral.
func paintScheduleDay(r *fluidui.Renderer, b fluidui.Rect, day fluidui.CalendarDayState, today time.Time) {
	t := r.Theme
	rangeInk := t.Primary
	ink := t.Foreground
	if day.Date.Month() != time.October || day.State.Disabled {
		ink = t.MutedForeground
	}
	switch {
	case day.RangeStart || day.RangeEnd:
		r.Fill(b.Inset(1), (b.H-2)/2, rangeInk)
		ink = fluidui.RGB(0xffffff)
	case day.RangeMiddle:
		r.Fill(b.Inset(1), 0, rangeInk)
		ink = fluidui.RGB(0xffffff)
	}
	if day.Date.Equal(today) {
		circle := fluidui.Rect{X: b.X + (b.W-28)/2, Y: b.Y + (b.H-28)/2, W: 28, H: 28}
		r.Fill(circle, circle.H/2, t.Accent)
		r.Border(circle, circle.H/2, 1, mixTone(t.Accent, t.Background, .2))
		r.Text(circle, fmt.Sprintf("%d", day.Date.Day()), 14, 600, t.AccentForeground, true)
		return
	}
	r.Text(b, fmt.Sprintf("%d", day.Date.Day()), 14, 400, ink, true)
}

type taskAssignee struct {
	initials string
	accent   int
}

type dashboardTask struct {
	name, due, status string
	progress          float64
	assignees         [2]taskAssignee
}

var dashboardTasks = []dashboardTask{
	{"Onboarding flow", "Oct 12", "In Progress", .72, [2]taskAssignee{{"AM", 0}, {"SK", 1}}},
	{"Design tokens", "Oct 15", "Review", .55, [2]taskAssignee{{"JM", 2}, {"RB", 4}}},
	{"Data grid polish", "Oct 18", "Blocked", .30, [2]taskAssignee{{"CL", 3}, {"AD", 0}}},
	{"Theme engine", "Oct 21", "In Progress", .88, [2]taskAssignee{{"MK", 4}, {"TP", 2}}},
	{"Docs pass", "Oct 24", "Planned", .12, [2]taskAssignee{{"NW", 1}, {}}},
}

// tasksCard is the reference's project-tasks table: segmented filter tabs,
// column headers, blue checkboxes, avatar pairs, thin hue-blended progress
// bars, due dates, status chips and a footer with Accept/Reject.
func (d *Demo) tasksCard() fluidui.Element {
	tabs := fluidui.NewTabs(fluidui.TabsProps{
		Items: []fluidui.TabItem{
			{Value: "all", Text: "All"},
			{Value: "progress", Text: "In Progress"},
			{Value: "completed", Text: "Completed"},
		},
		Value:    "all",
		OnChange: func(v string) { d.status("Tasks filter: " + v) },
	}).ID("tasks-tabs")
	// The managed tab panels are empty for a filter-only segmented control;
	// collapse the inter-panel gaps so the tabs read as a single row.
	tabs.Widget.Flex.Gap = 0

	title := fluidui.NewFlex(fluidui.FlexStyle{Height: fluidui.Px(24), NoShrink: true, AlignItems: fluidui.AlignCenter},
		fluidui.NewText("Project Tasks", fluidui.TextProps{Size: 15.5, Weight: 600}).ID("tasks-title-text").WithFlex(fluidui.FlexStyle{Grow: 1, Height: fluidui.Px(20), NoShrink: true})).ID("tasks-title")
	header := fluidui.NewCustom(paintTasksHeader).ID("tasks-header").WithFlex(fluidui.FlexStyle{Height: fluidui.Px(22), NoShrink: true})
	rows := fluidui.NewCustom(d.paintTasks).ID("tasks-rows").WithFlex(fluidui.FlexStyle{Grow: 1, MinHeight: fluidui.Px(120)})
	// Keep the five columns at the card's natural content width. On narrow
	// screens the shared scroll area moves headers and rows together, while
	// the filter tabs and footer remain visible. Leave room for its thumb.
	table := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8,
		Width: fluidui.Percent(100), MinWidth: fluidui.TextPx(620), Height: fluidui.Percent(100), Padding: fluidui.Edges{Bottom: 10}}, header, rows).ID("tasks-table")
	scroll := fluidui.NewScrollArea(fluidui.ScrollAreaProps{}, table).ID("tasks-table-scroll").
		WithFlex(fluidui.FlexStyle{Grow: 1, MinHeight: fluidui.Px(160)})
	footer := d.tasksFooter()

	label := "Project Tasks: five of twelve sprint tasks"
	description := "Five of twelve tasks with assignees, progress, due dates and status chips."
	card := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8, Padding: fluidui.AllEdges(20), Height: fluidui.Px(dashboardTertiaryHeight), Basis: fluidui.Px(660), Grow: 2, MinWidth: fluidui.Px(360)},
		title, tabs, scroll, footer).ID("tasks")
	card.Widget.Paint = func(r *fluidui.Renderer, b fluidui.Rect) { paintGlassCard(r, b, cardRadius, r.Theme.Chart[0]) }
	card.Widget.Accessibility = &fluidui.AccessibilityOptions{Role: fluidui.AccessibilityGroup, Label: &label, Description: description}
	return card
}

func (d *Demo) tasksFooter() fluidui.Element {
	accept := fluidui.Button("Accept").ID("tasks-accept").Variant(fluidui.Default).OnClick(func() { d.status("Tasks: accepted") }).
		WithFlex(fluidui.FlexStyle{Height: fluidui.Px(30), NoShrink: true})
	reject := fluidui.Button("Reject").ID("tasks-reject").Variant(fluidui.Outline).OnClick(func() { d.status("Tasks: rejected") }).
		WithFlex(fluidui.FlexStyle{Height: fluidui.Px(30), NoShrink: true})
	count := microText("tasks-footer-count", "5 of 12 tasks", 9, 700, true)
	prev := fluidui.NewButton("Previous tasks", fluidui.ButtonProps{Variant: fluidui.Ghost, OnClick: func() { d.status("Tasks: previous page") }, Icons: fluidui.IconSlots{Leading: lucide.ArrowLeft}, IconOnly: true}).ID("tasks-prev")
	next := fluidui.NewButton("Next tasks", fluidui.ButtonProps{Variant: fluidui.Ghost, OnClick: func() { d.status("Tasks: next page") }, Icons: fluidui.IconSlots{Leading: lucide.ArrowRight}, IconOnly: true}).ID("tasks-next")
	return fluidui.NewFlex(fluidui.FlexStyle{MinHeight: fluidui.Px(36), NoShrink: true, Wrap: fluidui.Wrap, Gap: 8, Justify: fluidui.SpaceBetween, AlignItems: fluidui.AlignCenter},
		fluidui.NewFlex(fluidui.FlexStyle{NoShrink: true, Gap: 8, AlignItems: fluidui.AlignCenter}, accept, reject).ID("tasks-footer-actions"),
		fluidui.NewFlex(fluidui.FlexStyle{NoShrink: true, Gap: 8, AlignItems: fluidui.AlignCenter}, count, prev, next).ID("tasks-footer-pages")).ID("tasks-footer")
}

// taskColumns maps the content width to the five table column bands.
func taskColumns(w float64) (nameW, assigneeX, progressX, dueX, statusX float64) {
	return w * .30, w * .33, w * .46, w * .68, w * .78
}

func paintTasksHeader(r *fluidui.Renderer, b fluidui.Rect) {
	t := r.Theme
	nameW, assigneeX, progressX, dueX, statusX := taskColumns(b.W)
	r.Text(fluidui.Rect{X: b.X + 24, Y: b.Y, W: max(0, nameW-24), H: b.H}, "Task", 9, 700, t.MutedForeground, false)
	r.Text(fluidui.Rect{X: b.X + assigneeX, Y: b.Y, W: progressX - assigneeX, H: b.H}, "Assignee", 9, 700, t.MutedForeground, false)
	r.Text(fluidui.Rect{X: b.X + progressX, Y: b.Y, W: dueX - progressX, H: b.H}, "Progress", 9, 700, t.MutedForeground, false)
	r.Text(fluidui.Rect{X: b.X + dueX, Y: b.Y, W: statusX - dueX, H: b.H}, "Due Date", 9, 700, t.MutedForeground, false)
	r.Text(fluidui.Rect{X: b.X + statusX, Y: b.Y, W: b.W - statusX, H: b.H}, "Status", 9, 700, t.MutedForeground, false)
}

func (d *Demo) paintTasks(r *fluidui.Renderer, b fluidui.Rect) {
	t := r.Theme
	rowH := b.H / float64(len(dashboardTasks))
	nameW, assigneeX, progressX, dueX, statusX := taskColumns(b.W)
	for i, task := range dashboardTasks {
		rowY := b.Y + float64(i)*rowH
		if i > 0 {
			r.Fill(fluidui.Rect{X: b.X, Y: rowY, W: b.W, H: 1}, 0, mixTone(t.Border, t.Background, .45))
		}
		check := fluidui.Rect{X: b.X, Y: rowY + (rowH-16)/2, W: 16, H: 16}
		r.Fill(check, 4, t.Primary)
		paintCheckGlyph(r, check, t.PrimaryForeground)
		r.Text(fluidui.Rect{X: b.X + 24, Y: rowY, W: max(0, nameW-24), H: rowH}, task.name, 12.5, 500, t.Foreground, false)
		const avatarSize = 22.0
		for k, assignee := range task.assignees {
			if assignee.initials == "" {
				continue
			}
			disc := fluidui.Rect{X: b.X + assigneeX + float64(k)*12, Y: rowY + (rowH-avatarSize)/2, W: avatarSize, H: avatarSize}
			paintMiniAvatar(r, disc, assignee.initials, t.Chart[assignee.accent%len(t.Chart)])
		}
		paintTaskProgress(r, fluidui.Rect{X: b.X + progressX, Y: rowY + rowH/2 - 3, W: dueX - progressX, H: 6}, task.progress)
		r.Text(fluidui.Rect{X: b.X + dueX, Y: rowY, W: statusX - dueX, H: rowH}, task.due, 10.5, 500, t.MutedForeground, false)
		paintTaskStatus(r, fluidui.Rect{X: b.X + statusX, Y: rowY, W: b.W - statusX, H: rowH}, task.status)
	}
}

// paintTaskProgress draws the one allowed hue blend: a thin green→blue→violet
// bar over a quiet track.
func paintTaskProgress(r *fluidui.Renderer, b fluidui.Rect, fraction float64) {
	t := r.Theme
	r.Fill(b, 3, mixTone(t.Muted, t.Background, chooseAmount(t.Dark, .10, .05)))
	fraction = max(0, min(1, fraction))
	if fraction <= 0 {
		return
	}
	fill := fluidui.Rect{X: b.X, Y: b.Y, W: b.W * fraction, H: b.H}
	green, blue, violet := t.Chart[1], t.Primary, t.Chart[4]
	const steps = 24
	for i := 0; i < steps; i++ {
		f := float64(i) / float64(steps)
		ink := blend3(green, blue, violet, f)
		r.Fill(fluidui.Rect{X: fill.X + fill.W*f, Y: fill.Y, W: fill.W/float64(steps) + 1, H: fill.H}, 0, ink)
	}
}

func blend3(a, b, c color.NRGBA, f float64) color.NRGBA {
	if f < .5 {
		return mixTone(a, b, f*2)
	}
	return mixTone(b, c, (f-.5)*2)
}

func paintTaskStatus(r *fluidui.Renderer, box fluidui.Rect, status string) {
	t := r.Theme
	chip := t.MutedForeground
	switch status {
	case "In Progress":
		chip = t.Primary
	case "Review":
		chip = t.Chart[4]
	case "Blocked":
		chip = t.Destructive
	case "Completed":
		chip = t.Chart[1]
	}
	lw, _ := r.Measure(status, 9, 700)
	pill := fluidui.Rect{X: box.X, Y: box.Y + box.H/2 - 10, W: min(lw+24, box.W), H: 20}
	r.Fill(pill, 10, withAlpha(chip, choose(t.Dark, 42, 26)))
	r.Border(pill, 10, 1, withAlpha(chip, 95))
	ink := mixTone(chip, t.Foreground, chooseAmount(t.Dark, .60, .45))
	r.Fill(fluidui.Rect{X: pill.X + 8, Y: pill.Y + pill.H/2 - 2.5, W: 5, H: 5}, 2.5, ink)
	r.Text(fluidui.Rect{X: pill.X + 17, Y: pill.Y, W: max(0, pill.W-20), H: pill.H}, status, 9, 700, ink, false)
}

func paintMiniAvatar(r *fluidui.Renderer, b fluidui.Rect, initials string, accent color.NRGBA) {
	t := r.Theme
	disc := b.Inset(1)
	fill := mixTone(accent, t.Card, chooseAmount(t.Dark, .50, .78))
	ink := mixTone(accent, t.Foreground, chooseAmount(t.Dark, .45, .05))
	r.Fill(disc, disc.H/2, fill)
	r.Border(disc, disc.H/2, 1, mixTone(fill, t.Border, .25))
	r.Text(disc, initials, max(7, disc.W*.34), 600, ink, true)
}

// paintCheckGlyph draws the compact blue checkbox's white check mark.
func paintCheckGlyph(r *fluidui.Renderer, box fluidui.Rect, ink color.NRGBA) {
	s := min(box.W, box.H) / 24
	ox, oy := box.X+(box.W-24*s)/2, box.Y+(box.H-24*s)/2
	points := [][2]float64{{4, 12}, {9, 17}, {20, 6}}
	for i := 1; i < len(points); i++ {
		a, z := points[i-1], points[i]
		dx, dy := z[0]-a[0], z[1]-a[1]
		length := math.Hypot(dx, dy)
		if length == 0 {
			continue
		}
		nx, ny := -dy/length*.75, dx/length*.75
		r.Polygon([][2]float64{
			{ox + (a[0]+nx)*s, oy + (a[1]+ny)*s},
			{ox + (z[0]+nx)*s, oy + (z[1]+ny)*s},
			{ox + (z[0]-nx)*s, oy + (z[1]-ny)*s},
			{ox + (a[0]-nx)*s, oy + (a[1]-ny)*s},
		}, ink)
	}
}
