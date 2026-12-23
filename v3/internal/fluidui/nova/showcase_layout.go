package nova

import (
	"fmt"
	"image/color"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

func trafficLights(id string) fluidui.Element {
	return fluidui.NewCustom(func(r *fluidui.Renderer, b fluidui.Rect) {
		for i, ink := range []color.NRGBA{fluidui.RGB(0xff605c), fluidui.RGB(0xffbd44), fluidui.RGB(0x00ca4e)} {
			r.Fill(fluidui.Rect{X: b.X + float64(i)*20, Y: b.Y, W: 11, H: 11}, 5.5, ink)
		}
	}).ID(id)
}

func demoAvatar(id string, images ShowcaseImages, index int) fluidui.Element {
	props := fluidui.AvatarProps{Fallback: []string{"LA", "SR", "JT"}[index%3]}
	if len(images.Avatars) > 0 {
		props.Image = images.Avatars[index%len(images.Avatars)]
	}
	return NewAvatar(id, props)
}

func sidebar(report func(string) func(), images ShowcaseImages) fluidui.Element {
	logo := fluidui.NewCustom(func(r *fluidui.Renderer, b fluidui.Rect) {
		r.FillVerticalGradient(b, 7, fluidui.RGB(0x7661ff), fluidui.RGB(0x345eff))
		r.Border(b, 7, 1, fluidui.RGB(0x8597ff))
		r.Text(b, "N", 18, 600, fluidui.RGB(0xffffff), true)
	}).ID("nova-brand")
	rail := NewCard("nova-sidebar", &fluidui.FlexStyle{},
		at(logo, 14, 13, 30, 30),
		at(NewText("nova-brand-label", "Nova UI"), 52, 13, 96, 30),
		at(textAt("nova-nav-project", "P R O J E C T", 9, 400, true), 16, 280, 130, 18))
	rail.Widget.Paint = func(r *fluidui.Renderer, b fluidui.Rect) {
		r.FillVerticalGradient(b, 7, r.Theme.Sidebar, fluidui.RGB(0x0c111a))
		r.Border(b, 7, 1, r.Theme.Border)
	}
	navs := []struct {
		text string
		icon lucide.Icon
	}{{"Overview", lucide.House}, {"Components", lucide.LayoutGrid}, {"Patterns", lucide.Layers}, {"Icons", lucide.Component}, {"Design Tokens", lucide.Pipette}, {"Resources", lucide.Blocks}, {"Playground", lucide.FolderCode}, {"Documentation", lucide.NotebookText}, {"Changelog", lucide.LogIn}}
	buttons := make([]fluidui.Element, len(navs))
	for i, item := range navs {
		buttons[i] = NewNavItem(fmt.Sprintf("nova-nav-%d", i), item.text, i == 0, func() {
			for n, button := range buttons {
				button.Widget.Checked = n == i
			}
			report("Navigation: " + item.text)()
		})
		buttons[i].Widget.Icons.Leading = item.icon
		y := 61 + float64(i)*33
		if i >= 6 {
			y = 305 + float64(i-6)*33
		}
		rail = rail.WithChildren(at(buttons[i], 9, y, 146, 32))
	}
	rail = rail.WithChildren(at(demoAvatar("nova-profile-avatar", images, 0), 14, 426, 31, 31),
		at(textAt("nova-profile-name", "Lea Anthony", 11, 400, false), 53, 425, 92, 18),
		at(textAt("nova-profile-plan", "Pro", 10, 400, true), 53, 443, 84, 14),
		at(NewIcon("nova-profile-chevron", lucide.ChevronRight), 143, 434, 15, 15))
	return rail
}

func hero(report func(string) func(), images ShowcaseImages) fluidui.Element {
	e := NewCard("nova-hero", &fluidui.FlexStyle{})
	e.Widget.Paint = func(r *fluidui.Renderer, b fluidui.Rect) {
		r.FillVerticalGradient(b, 8, fluidui.RGB(0x111e3b), fluidui.RGB(0x0e162b))
		if images.Hero != nil {
			if err := r.DrawBitmap(b, images.Hero, fluidui.ImageCover, 8); err != nil {
				panic(err)
			}
		}
		r.Border(b, 8, 1, fluidui.RGB(0x414d68))
	}
	primary := NewPillButton("nova-get-started", "Get Started", fluidui.ButtonProps{OnClick: report("Ready to build with Nova")})
	primary.Widget.Icons.Trailing = lucide.ArrowRight
	return e.WithChildren(at(textAt("nova-hero-title", "Build beautiful apps.", 28, 600, false), 34, 39, 460, 34),
		at(textAt("nova-hero-copy-1", "A modern, production-ready component library", 14, 400, true), 34, 78, 470, 20),
		at(textAt("nova-hero-copy-2", "inspired by macOS, designed for developers", 14, 400, true), 34, 97, 465, 20),
		at(textAt("nova-hero-copy-3", "who care about the details.", 14, 400, true), 34, 116, 410, 20),
		at(primary, 30, 158, 146, 41),
		at(NewPillButton("nova-explore", "Explore Components", fluidui.ButtonProps{Variant: fluidui.Outline, OnClick: report("Explore the widget panels below")}), 192, 158, 177, 41),
		at(textAt("nova-hero-quiet", "L E S S  N O I S E", 8, 400, true), 665, 27, 95, 14),
		at(textAt("nova-hero-flow", "M O R E  F L O W", 8, 400, true), 665, 46, 95, 14))
}

func notifications(report func(string) func(), images ShowcaseImages) fluidui.Element {
	rows := []fluidui.Element{
		NewNotification("nova-notice-build", NotificationProps{Title: "Build completed", Description: "Your app is ready to ship.", Time: "2m ago", Tone: StatusSuccess}),
		NewNotification("nova-notice-tokens", NotificationProps{Title: "New design tokens", Description: "v1.4.0 is now available.", Time: "12m ago", Tone: StatusInfo}),
		NewNotification("nova-notice-comment", NotificationProps{Title: "Sarah commented", Description: "“This looks amazing!”", Time: "1h ago", Tone: StatusInfo}),
		NewNotification("nova-notice-space", NotificationProps{Title: "Disk space running low", Description: "Consider freeing up space.", Time: "3h ago", Tone: StatusWarning}),
	}
	if len(images.Avatars) > 0 {
		rows[2] = NewNotification("nova-notice-comment", NotificationProps{Title: "Sarah commented", Description: "“This looks amazing!”", Time: "1h ago", Avatar: images.Avatars[min(1, len(images.Avatars)-1)]})
	}
	clear := Button("nova-notifications-clear", "Clear all").Variant(fluidui.Ghost).OnClick(func() {
		for _, row := range rows {
			row.Widget.Hidden = true
		}
		report("Notifications cleared")()
	})
	clear.Widget.PaintControl = func(r *fluidui.Renderer, w *fluidui.Widget, s fluidui.ControlState) bool {
		r.Text(w.Bounds, w.Text, 10, 400, r.Theme.AccentForeground, true)
		if s.Focused {
			r.Border(w.Bounds, 4, 1, r.Theme.Ring)
		}
		return true
	}
	e := specimen("nova-notifications", "Notifications", at(clear, 250, 10, 53, 24))
	for i, row := range rows {
		e = e.WithChildren(at(row, 19, 39+float64(i)*51, 278, 44))
	}
	return e
}

func folderTile(id string) fluidui.Element {
	return fluidui.NewCustom(func(r *fluidui.Renderer, b fluidui.Rect) {
		r.FillVerticalGradient(b, 9, fluidui.RGB(0x2c3445), fluidui.RGB(0x242c3a))
		x, y := b.X+b.W/2-15, b.Y+b.H/2-8
		r.Shadow(fluidui.Rect{X: x, Y: y, W: 30, H: 25}, 3, 8, color.NRGBA{R: 26, G: 98, B: 255, A: 100})
		r.Fill(fluidui.Rect{X: x, Y: y - 5, W: 13, H: 8}, 3, fluidui.RGB(0x3d8aff))
		r.FillVerticalGradient(fluidui.Rect{X: x, Y: y - 2, W: 30, H: 25}, 3, fluidui.RGB(0x9bc6ff), fluidui.RGB(0x2d6eeb))
		r.FillVerticalGradient(fluidui.Rect{X: x, Y: y + 4, W: 30, H: 19}, 3, fluidui.RGB(0x58a4ff), fluidui.RGB(0x2469fc))
	}).ID(id)
}

func projectCard(report func(string) func(), images ShowcaseImages) fluidui.Element {
	card := NewCard("nova-project-card", &fluidui.FlexStyle{},
		at(folderTile("nova-folder"), 14, 14, 56, 58),
		at(textAt("nova-project-title", "Project Files", 16, 600, false), 14, 80, 200, 22),
		at(NewCaption("nova-project-updated", "Updated 2 hours ago"), 14, 102, 213, 18),
		at(NewCaption("nova-project-description-1", "A flexible card component"), 14, 128, 215, 20),
		at(NewCaption("nova-project-description-2", "for content, actions, and more."), 14, 146, 220, 20))
	for i := 0; i < 3; i++ {
		card = card.WithChildren(at(demoAvatar(fmt.Sprintf("nova-project-avatar-%d", i), images, i), 14+float64(i)*22, 181, 24, 24))
	}
	card = card.WithChildren(at(NewIconButton("nova-project-add", "Add collaborator", lucide.Plus, fluidui.ButtonProps{Variant: fluidui.Outline, OnClick: report("Add collaborator")}), 88, 181, 24, 24))
	return specimen("nova-cards", "Cards & Panels", at(card, 16, 40, 247, 219))
}

func windowExample(report func(string) func()) fluidui.Element {
	window := NewCard("nova-window", &fluidui.FlexStyle{},
		at(trafficLights("nova-window-lights"), 12, 11, 54, 12))
	navs := []struct {
		label string
		icon  lucide.Icon
	}{{"Home", lucide.House}, {"Projects", lucide.Folder}, {"Analytics", lucide.ChartNoAxesColumn}, {"Settings", lucide.Settings}}
	for i, item := range navs {
		e := NewNavItem(fmt.Sprintf("nova-window-nav-%d", i), item.label, i == 0, report(item.label))
		e.Widget.Icons.Leading = item.icon
		window = window.WithChildren(at(e, 8, 35+float64(i)*28, 126, 29))
	}
	window = window.WithChildren(at(textAt("nova-greeting", "Good afternoon, Lea.", 17, 600, false), 160, 39, 350, 25),
		at(NewCaption("nova-greeting-detail", "Here's what's happening with your projects today."), 160, 64, 418, 20),
		at(NewSearchBar("nova-window-search", fluidui.InputProps{Placeholder: "Search..."}), 418, 11, 173, 26))
	metrics := []struct {
		value, label, change string
		tone                 StatusTone
	}{{"12", "Active Projects", "↑ 2", StatusInfo}, {"3", "In Review", "→ 0", StatusWarning}, {"1", "New Message", "↑ 1", StatusSuccess}, {"0", "Build Errors", "↓ 4", StatusDanger}}
	for i, item := range metrics {
		id := fmt.Sprintf("nova-metric-%d", i)
		change := NewCaption(id+"::change", item.change)
		change.Widget.PaintControl = func(r *fluidui.Renderer, w *fluidui.Widget, _ fluidui.ControlState) bool {
			ink := fluidui.RGB(0x17e57b)
			if item.tone == StatusWarning {
				ink = fluidui.RGB(0xffb72b)
			}
			r.Text(w.Bounds, w.Text, 12, 400, ink, false)
			return true
		}
		metric := NewCard(id, &fluidui.FlexStyle{},
			at(NewStatusIcon(id+"::icon", item.tone, true), 12, 12, 22, 22),
			at(textAt(id+"::value", item.value, 18, 500, false), 12, 40, 64, 23),
			at(textAt(id+"::label", item.label, 10, 400, true), 12, 62, 90, 18),
			at(change, 64, 80, 29, 18))
		window = window.WithChildren(at(metric, 160+float64(i)*110, 89, 100, 102))
	}
	return specimen("nova-window-example", "Window Example", at(window, 15, 31, 602, 204))
}

func layoutExample(report func(string) func(), images ShowcaseImages) fluidui.Element {
	window := NewCard("nova-photo-window", &fluidui.FlexStyle{},
		at(trafficLights("nova-photo-lights"), 13, 12, 54, 12),
		at(textAt("nova-photo-heading", "Breathtaking Australia", 16, 600, false), 172, 25, 270, 23),
		at(textAt("nova-photo-count", "124 items", 10, 400, true), 172, 47, 270, 17))
	navs := []struct {
		label string
		icon  lucide.Icon
	}{{"Photos", lucide.Images}, {"Favourites", lucide.Heart}, {"Albums", lucide.Folder}, {"People", lucide.CircleUserRound}, {"Places", lucide.MapPin}, {"Recently Deleted", lucide.Trash}}
	for i, item := range navs {
		nav := NewNavItem(fmt.Sprintf("nova-photo-nav-%d", i), item.label, i == 0, report("Photos: "+item.label))
		nav.Widget.Icons.Leading = item.icon
		nav.Widget.Size = 11
		window = window.WithChildren(at(nav, 10, 35+float64(i)*26, 136, 28))
	}
	for i, glyph := range []lucide.Icon{lucide.LayoutGrid, lucide.PanelLeft, lucide.Share, lucide.CircleCheck, lucide.SlidersHorizontal} {
		window = window.WithChildren(at(NewIconButton(fmt.Sprintf("nova-photo-toolbar-%d", i), []string{"Grid view", "Sidebar", "Share", "Select", "Options"}[i], glyph, fluidui.ButtonProps{Variant: fluidui.Ghost, OnClick: report("Photo toolbar action")}), 428+float64(i)*36, 7, 29, 24))
	}
	for i := 0; i < 10; i++ {
		var tile fluidui.Element
		id := fmt.Sprintf("nova-photo-%d", i)
		if len(images.Photos) > 0 {
			tile = fluidui.NewImage(fluidui.ImageProps{Image: images.Photos[i%len(images.Photos)], Fit: fluidui.ImageCover, Radius: 7}).ID(id)
		} else {
			tile = NewCard(id, &fluidui.FlexStyle{},
				at(NewIcon(id+"::icon", lucide.Image), 25, 24, 24, 24))
		}
		height := 69.
		if i >= 5 {
			height = 57
		}
		window = window.WithChildren(at(tile, 172+float64(i%5)*82, 68+float64(i/5)*77, 73, height))
	}
	return specimen("nova-layout-example", "App Layout Example", at(window, 15, 32, 596, 204))
}
