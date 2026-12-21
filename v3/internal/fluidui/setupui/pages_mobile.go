package setupui

import (
	"sync/atomic"
	"time"

	"github.com/wailsapp/wails/v3/internal/setupwizard"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// mobileOptionsPage is MobileOptionsPage: whether to set up iOS and Android.
func (a *App) mobileOptionsPage() fluidui.Element {
	glyph := func(id, path string) fluidui.Element {
		return custom(id, 48, 48, func(r *fluidui.Renderer, b fluidui.Rect) {
			drawBitmap(r, b, a.assets.glyph(path, box24, pick(r, gray600, gray300)))
		})
	}
	return centred("mobile-options",
		fluidui.FlexRow(glyph("mobile-apple", applePath), glyph("mobile-android", androidPath)).ID("mobile-icons").Gap(32),
		gap("mobile-icons-gap", 32),
		title("mobile-title", "Compile to mobile?"),
		gap("mobile-title-gap", 8),
		subtitle("mobile-body", "Wails can build native iOS and Android apps from the same codebase").MaxWidth(fluidui.Px(448)),
		gap("mobile-body-gap", 8),
		smallCentred("mobile-note", "We'll check the toolchain for each platform — no signing certificates needed for the simulator/emulator"),
		gap("mobile-note-gap", 32),
		actions("mobile-actions", []fluidui.Element{
			a.backButton("mobile-back"),
			button("mobile-yes", "Yes, set this up", stylePrimary).Do(a.do(func() {
				if a.isMac {
					a.mobileTab.Set("ios")
				} else {
					a.mobileTab.Set("android")
				}
				a.navigate(stepMobileDeps)
			})),
		}, button("mobile-skip", "Not right now", styleLink).Do(a.do(func() { a.navigate(stepProjects) })), 8),
	)
}

// refreshMobile checks each platform's toolchain, iOS only on a Mac.
func (a *App) refreshMobile() {
	var ios []setupwizard.DependencyStatus
	if a.isMac {
		ios = a.backend.CheckMobileDependencies(true, false)
	}
	android := a.backend.CheckMobileDependencies(false, true)
	a.mobileIOS.Set(ios)
	a.mobileAndroid.Set(android)
}

// platformReady is whether a platform's required tools are all installed.
func platformReady(list []setupwizard.DependencyStatus) bool {
	required := 0
	for _, d := range list {
		if d.Required {
			required++
			if d.Status != "installed" {
				return false
			}
		}
	}
	return required > 0
}

// mobileDepsPage is MobileConfigPage: the iOS and Android toolchains, in tabs.
func (a *App) mobileDepsPage() fluidui.Element {
	ready := fluidui.Computed2(a.mobileIOS, a.mobileAndroid, func(ios, android []setupwizard.DependencyStatus) bool {
		return (a.isMac && platformReady(ios)) || platformReady(android)
	})
	deps := fluidui.Computed2(a.mobileTab, fluidui.Computed2(a.mobileIOS, a.mobileAndroid, func(ios, android []setupwizard.DependencyStatus) [2][]setupwizard.DependencyStatus {
		return [2][]setupwizard.DependencyStatus{ios, android}
	}), func(tab string, lists [2][]setupwizard.DependencyStatus) []setupwizard.DependencyStatus {
		if tab == "ios" {
			return lists[0]
		}
		return lists[1]
	})
	iosOffMac := fluidui.Computed(a.mobileTab, func(tab string) bool { return tab == "ios" && !a.isMac })
	checking := fluidui.Computed2(iosOffMac, deps, func(off bool, list []setupwizard.DependencyStatus) bool { return !off && len(list) == 0 })
	listVisible := fluidui.Computed2(iosOffMac, deps, func(off bool, list []setupwizard.DependencyStatus) bool { return !off && len(list) > 0 })

	tabs := fluidui.FlexRow(
		a.mobileTabButton("mobile-tab-ios", "iOS", "ios", applePath),
		a.mobileTabButton("mobile-tab-android", "Android", "android", androidPath),
	).ID("mobile-tabs").Gap(8)
	rows := slots("mobile-dep", deps, 10, a.mobileDepRow)
	panel := fluidui.FlexColumn(
		fluidui.Text("iOS apps can only be built on macOS with Xcode. You can still target Android from this machine.").ID("mobile-ios-off-mac").FontSize(14).Muted().BindVisible(iosOffMac),
		fluidui.Text("Checking your toolchain…").ID("mobile-checking").FontSize(14).Muted().BindVisible(checking),
		fluidui.FlexColumn(rows...).ID("mobile-dep-list").BindVisible(listVisible),
	).ID("mobile-panel").Padding(16).Radius(8).Background(fluidui.Solid(fluidui.ColorMuted))

	recheck := a.do(a.refreshMobile)
	proceed := a.do(func() { a.navigate(stepProjects) })
	primary := button("mobile-primary", "Re-check", stylePrimary).BindText(fluidui.Computed(ready, func(r bool) string {
		if r {
			return "Continue"
		}
		return "Re-check"
	})).Do(func() error {
		if ready.Get() {
			return proceed()
		}
		return recheck()
	})
	secondary := button("mobile-secondary", "Skip for now", styleLink).BindText(fluidui.Computed(ready, func(r bool) string {
		if r {
			return "Re-check"
		}
		return "Skip for now"
	})).Do(func() error {
		if ready.Get() {
			return recheck()
		}
		return proceed()
	})
	return a.pageTemplate("mobile-deps", "Mobile toolchain",
		subtitle("mobile-deps-sub", "Configure each platform. Targets the iOS Simulator and Android Emulator — no signing certificates required."),
		fluidui.FlexColumn(tabs, gap("mobile-tabs-gap", 16), panel).ID("mobile-deps-content"),
		actions("mobile-deps-actions", []fluidui.Element{a.backButton("mobile-deps-back"), primary}, secondary, 6),
	)
}

// mobileTabButton is one of the platform tabs.
func (a *App) mobileTabButton(id, label, value, glyph string) fluidui.Element {
	b := fluidui.Button(label).ID(id).Height(fluidui.Px(40)).Grow(1).OnClick(func() { a.mobileTab.Set(value) })
	b.Widget.PaintControl = func(r *fluidui.Renderer, w *fluidui.Widget, s fluidui.ControlState) bool {
		selected := a.mobileTab.Get() == value
		bounds := w.Bounds
		ink := pick(r, gray500, gray400)
		if selected {
			r.Fill(bounds, 8, alpha(red500, 0.1))
			r.Border(bounds, 8, 2, red500)
			ink = pick(r, gray900, white)
		} else {
			fill := pick(r, gray100, alpha(white, 0.05))
			if s.Hovered {
				fill = pick(r, gray200, alpha(white, 0.1))
			}
			r.Fill(bounds, 8, fill)
		}
		tw, th := r.Measure(label, 14, 500)
		x := bounds.X + (bounds.W-tw-24)/2
		drawBitmap(r, fluidui.Rect{X: x, Y: bounds.Y + (bounds.H-16)/2, W: 16, H: 16}, a.assets.glyph(glyph, box24, ink))
		r.Text(fluidui.Rect{X: x + 24, Y: bounds.Y + (bounds.H-th)/2, W: tw + 1, H: th}, label, 14, 500, ink, false)
		return true
	}
	return b
}

// mobileDepRow is MobileDepRow: a tool's status, what to do about it, and
// Install where there is a command for it.
func (a *App) mobileDepRow(id string, dep fluidui.Ref[setupwizard.DependencyStatus], _ fluidui.Ref[bool]) fluidui.Element {
	status := custom(id+"-icon", 20, 20, func(r *fluidui.Renderer, b fluidui.Rect) {
		d := dep.Get()
		switch {
		case d.Status == "installed":
			r.Fill(b, 10, alpha(green500, 0.2))
			_ = r.DrawIcon(b.Inset(4), lucide.Check, fluidui.IconOptions{Color: green500, StrokeWidth: 3})
		case d.Status == "needs_config" || d.Status == "needs_update":
			r.Fill(b, 10, alpha(orange500, 0.2))
			_ = r.DrawIcon(b.Inset(4), lucide.Minus, fluidui.IconOptions{Color: orange500, StrokeWidth: 3})
		default:
			ink := amber500
			if d.Required {
				ink = red500
			}
			r.Fill(b, 10, alpha(ink, 0.2))
			_ = r.DrawIcon(b.Inset(4), lucide.X, fluidui.IconOptions{Color: ink, StrokeWidth: 3})
		}
	}).Margin(2, 0, 0, 0)
	name := fluidui.FlexRow(
		text(id+"-name-text", dep, func(d setupwizard.DependencyStatus) string { return d.Name }).FontSize(14).Weight(500),
		text(id+"-version", dep, func(d setupwizard.DependencyStatus) string { return " · " + d.Version }).FontSize(14).Color(gray400).
			BindVisible(fluidui.Computed(dep, func(d setupwizard.DependencyStatus) bool { return d.Status == "installed" && d.Version != "" })),
		fluidui.Text(" · optional").ID(id+"-optional").FontSize(14).Color(gray400).
			BindVisible(fluidui.Computed(dep, func(d setupwizard.DependencyStatus) bool { return !d.Required })),
	).ID(id + "-name")
	copied := fluidui.NewProperty(false)
	config := fluidui.Computed(dep, func(d setupwizard.DependencyStatus) string { return d.ConfigCommand })
	var copies atomic.Uint64
	copyConfig := sized(id+"-copy", "Copied", styleBack, 10, 28).
		BindText(fluidui.Computed(copied, func(c bool) string {
			if c {
				return "Copied"
			}
			return "Copy"
		})).Do(a.do(func() {
		_ = a.copy(config.Get()) // the web's Copy shows Copied either way
		copied.Set(true)
		n := copies.Add(1) // only the latest copy clears it
		time.AfterFunc(2*time.Second, func() {
			if copies.Load() == n {
				copied.Set(false)
			}
		})
	}))
	configRow := fluidui.FlexRow(
		fluidui.Text("").ID(id+"-config-text").BindText(config).FontSize(11).WithFontFamily(fluidui.MonospaceFont).
			Padding(6, 10).Radius(4).Background(fluidui.Solid(fluidui.ColorMuted)).Grow(1),
		copyConfig,
	).ID(id+"-config").Gap(8).Align(fluidui.AlignCenter).Margin(6, 0, 0, 0).BindVisible(fluidui.Computed(config, func(c string) bool { return c != "" }))
	help := iconButton(id+"-help", "Install instructions", styleTextBlue, nil, icon(lucide.ExternalLink)).
		BindText(fluidui.Computed(dep, func(d setupwizard.DependencyStatus) string {
			if d.HelpLabel != "" {
				return d.HelpLabel
			}
			return "Install instructions"
		})).
		BindVisible(fluidui.Computed(dep, func(d setupwizard.DependencyStatus) bool {
			return d.Status == "not_installed" && d.HelpURL != "" && d.InstallCommand == ""
		})).Do(a.do(func() { a.open(dep.Get().HelpURL) }))
	idle := fluidui.Computed(a.mobileBusy, func(busy string) bool { return busy == "" })
	install := sized(id+"-install", "Installing…", stylePrimary, 12, 28).
		BindText(fluidui.Computed2(a.mobileBusy, dep, func(busy string, d setupwizard.DependencyStatus) string {
			if busy != "" && busy == d.Name {
				return "Installing…"
			}
			return "Install"
		})).
		BindEnabled(idle).
		BindVisible(fluidui.Computed(dep, func(d setupwizard.DependencyStatus) bool { return d.Status != "installed" && d.InstallCommand != "" })).
		Do(a.do(func() {
			d := dep.Get()
			a.mobileBusy.Set(d.Name)
			a.backend.InstallDependency(d.InstallCommand)
			a.refreshMobile()
			a.mobileBusy.Set("")
		}))
	return fluidui.FlexRow(
		status,
		fluidui.FlexColumn(
			name,
			text(id+"-message", dep, func(d setupwizard.DependencyStatus) string { return d.Message }).FontSize(12).Muted().
				BindVisible(fluidui.Computed(dep, func(d setupwizard.DependencyStatus) bool { return d.Message != "" })),
			configRow,
			help,
		).ID(id+"-text").Gap(2).Grow(1).MinWidth(fluidui.Px(0)),
		install,
	).ID(id).Gap(12).Padding(10, 0)
}
