package setupui

import (
	"cmp"
	"regexp"
	"slices"
	"strings"
	"sync/atomic"

	"github.com/wailsapp/wails/v3/internal/setupwizard"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// splashPage is SplashPage: the logo, a welcome and Let's Start.
func (a *App) splashPage() fluidui.Element {
	logo := custom("splash-logo", 280, 280*327.0/413, func(r *fluidui.Renderer, b fluidui.Rect) {
		// drop-shadow(0 0 60px rgba(239, 68, 68, 0.4)) around the logo.
		r.Shadow(fluidui.Rect{X: b.X + b.W*0.2, Y: b.Y + b.H*0.15, W: b.W * 0.6, H: b.H * 0.6}, b.W*0.3, 60, alpha(red500, 0.4))
		drawBitmap(r, b, a.assets.logo(r.Theme.Dark))
	})
	return centred("splash",
		logo,
		gap("splash-logo-gap", 40),
		title("splash-title", "Welcome to Wails"),
		gap("splash-title-gap", 12),
		fluidui.Text("Build beautiful cross-platform apps using Go and web technologies").ID("splash-body").
			FontSize(16).Muted().TextAlign(fluidui.TextAlignCenter).MaxWidth(fluidui.Px(448)),
		gap("splash-body-gap", 32),
		sized("start", "Let's Start", stylePrimary, 24, 40).Do(a.do(a.start)),
	)
}

// start checks the system, as handleSplashNext does.
func (a *App) start() {
	a.navigate(stepChecking)
	a.checkDependencies()
}

// checkDependencies checks again and shows whether anything required is missing.
func (a *App) checkDependencies() {
	deps := a.backend.CheckDependencies()
	a.deps.Set(deps)
	if slices.ContainsFunc(deps, func(d setupwizard.DependencyStatus) bool { return d.Required && !d.Installed }) {
		a.replace(stepDepsMissing)
	} else {
		a.replace(stepDepsReady)
	}
}

// checkingPage is CheckingPage.
func (a *App) checkingPage() fluidui.Element {
	return fluidui.FlexColumn(
		gap("checking-top", 133),
		spinner("checking-spinner", 48, 3),
		gap("checking-spinner-gap", 24),
		heading("checking-title", "Checking your system...", 20),
		gap("checking-title-gap", 8),
		subtitle("checking-body", "This will only take a moment"),
	).ID("checking").Align(fluidui.AlignCenter).Fill()
}

// depsReadyPage is DepsReadyPage.
func (a *App) depsReadyPage() fluidui.Element {
	return centred("deps-ready",
		greenCheck("deps-ready-check", 80),
		gap("deps-ready-check-gap", 24),
		title("deps-ready-title", "All dependencies installed"),
		gap("deps-ready-title-gap", 8),
		subtitle("deps-ready-body", "Your system has everything needed to build Wails apps").MaxWidth(fluidui.Px(384)),
		gap("deps-ready-body-gap", 32),
		a.systemDetails("deps-ready-details"),
		gap("deps-ready-details-gap", 24),
		actions("deps-ready-actions", []fluidui.Element{
			a.backButton("deps-ready-back"),
			button("deps-ready-continue", "Continue", stylePrimary).Do(a.do(func() { a.navigate(stepCrossPlatform) })),
		}, none, 0),
	)
}

// systemDetails is SystemDetails: a disclosure of the machine's details.
func (a *App) systemDetails(id string) fluidui.Element {
	system := a.system.Get()
	if system.OS == "" {
		return fluidui.FlexColumn().ID(id)
	}
	open := fluidui.NewProperty(false)
	summary := fluidui.Button("System and environment details").ID(id + "-summary").Fluid().Height(fluidui.Px(20)).OnClick(func() { open.Set(!open.Get()) })
	summary.Widget.PaintControl = func(r *fluidui.Renderer, w *fluidui.Widget, s fluidui.ControlState) bool {
		ink := pick(r, gray800, gray200)
		marker := fluidui.Rect{X: w.Bounds.X, Y: w.Bounds.Y + 5, W: 10, H: 10}
		path := "M7 4l13 8-13 8z"
		if open.Get() {
			path = "M4 6h16l-8 13z"
		}
		drawBitmap(r, marker, a.assets.glyph(path, box24, ink))
		_, th := r.Measure(w.Text, 14, 500)
		r.Text(fluidui.Rect{X: w.Bounds.X + 15, Y: w.Bounds.Y + (w.Bounds.H-th)/2, W: w.Bounds.W - 15, H: th}, w.Text, 14, 500, ink, false)
		if s.Focused {
			r.Border(w.Bounds.Inset(-2), 4, 2, gray500)
		}
		return true
	}
	rows := []fluidui.Element{}
	for _, row := range systemRows(system) {
		key := id + "-" + strings.ToLower(strings.ReplaceAll(row[0], " ", "-"))
		rows = append(rows, fluidui.FlexRow(
			fluidui.Text(row[0]).ID(key+"-label").FontSize(12).Muted().Width(fluidui.Px(labelWidth(systemRows(system)))).NoShrink(),
			fluidui.Text(row[1]).ID(key+"-value").FontSize(12).Grow(1),
		).ID(key).Gap(16))
	}
	list := fluidui.FlexColumn(rows...).ID(id+"-rows").Gap(4).Margin(12, 0, 0, 0).BindVisible(open)
	return fluidui.FlexColumn(summary, list).ID(id).Padding(12).Radius(8).Border(1, fluidui.Solid(fluidui.ColorBorder)).
		Width(fluidui.Px(512)).MaxWidth(fluidui.Percent(100))
}

// systemRows are SystemDetails' rows: the label and the value, for those with one.
func systemRows(system setupwizard.SystemInfo) [][2]string {
	d := system.Details
	var name, version, architecture, cpu, gpu, memory string
	extras := map[string]string{}
	if d != nil {
		name, version, architecture, cpu, gpu, memory = d.Name, d.Version, d.Architecture, d.CPU, d.GPU, d.Memory
		extras = d.Extras
	}
	osName := strings.TrimSpace(strings.Join(nonEmpty(cmp.Or(name, system.OSName, system.OS), cmp.Or(version, system.OSVersion)), " "))
	rows := [][2]string{
		{"OS", osName},
		{"Architecture", cmp.Or(architecture, system.Arch)},
		{"CPU", cpu},
		{"GPU", gpu},
		{"Memory", memory},
		{"Go", system.GoVersion},
		{"Wails", system.WailsVersion},
	}
	var keys []string
	for key := range extras {
		if key != "CPU" && key != "GPU" && key != "Memory" {
			keys = append(keys, key)
		}
	}
	slices.Sort(keys)
	for _, key := range keys {
		rows = append(rows, [2]string{key, extras[key]})
	}
	return slices.DeleteFunc(rows, func(row [2]string) bool { return row[1] == "" })
}

func nonEmpty(values ...string) []string {
	return slices.DeleteFunc(values, func(s string) bool { return s == "" })
}

// labelWidth is the widest label, as the web's max-content column is, at 12px.
func labelWidth(rows [][2]string) float64 {
	widest := 0
	for _, row := range rows {
		widest = max(widest, len(row[0]))
	}
	return float64(widest)*6.2 + 4
}

// depsMissingPage is DepsMissingPage: what is missing, and one command that
// installs the system packages among it.
func (a *App) depsMissingPage() fluidui.Element {
	missing := fluidui.Computed(a.deps, func(deps []setupwizard.DependencyStatus) []setupwizard.DependencyStatus {
		return slices.DeleteFunc(slices.Clone(deps), func(d setupwizard.DependencyStatus) bool { return d.Installed || !d.Required })
	})
	rows := slots("missing", missing, 12, func(id string, dep fluidui.Ref[setupwizard.DependencyStatus], _ fluidui.Ref[bool]) fluidui.Element {
		return fluidui.FlexRow(
			badge(id+"-icon", 20, 12, 0, fixed(alpha(red500, 0.2)), lucide.X, fixed(red500), 3).Margin(2, 0, 0, 0),
			fluidui.FlexColumn(
				text(id+"-name", dep, func(d setupwizard.DependencyStatus) string { return d.Name }).FontSize(14).Weight(500),
				text(id+"-message", dep, func(d setupwizard.DependencyStatus) string { return d.Message }).FontSize(12).Muted().
					BindVisible(fluidui.Computed(dep, func(d setupwizard.DependencyStatus) bool { return d.Message != "" })),
				iconButton(id+"-help", "Install instructions", styleTextBlue, nil, icon(lucide.ExternalLink)).
					BindVisible(fluidui.Computed(dep, func(d setupwizard.DependencyStatus) bool { return d.HelpURL != "" })).
					Do(a.do(func() { a.open(dep.Get().HelpURL) })),
			).ID(id+"-text").Gap(2).Grow(1),
		).ID(id).Gap(12).Padding(8, 0)
	})
	command := fluidui.Computed(missing, combinedInstallCommand)
	copied := fluidui.NewProperty(false)
	commandBox := fluidui.FlexColumn(
		fluidui.Text("Run this command to install everything:").ID("install-command-label").FontSize(14).Muted(),
		fluidui.FlexRow(
			fluidui.Text("").ID("install-command-text").BindText(command).FontSize(12).WithFontFamily(fluidui.MonospaceFont).
				Padding(8, 12).Radius(4).Background(fluidui.Solid(fluidui.ColorMuted)).Grow(1),
			a.copyButton("install-command-copy", command, copied),
		).ID("install-command-row").Gap(8).Align(fluidui.AlignCenter),
	).ID("install-command").Gap(8).Padding(16).Radius(8).Background(fluidui.Solid(fluidui.ColorMuted)).
		BindVisible(fluidui.Computed(command, func(c string) bool { return c != "" }))

	body := fluidui.FlexColumn(
		a.systemDetails("deps-missing-details").Fluid(),
		gap("deps-missing-details-gap", 24),
		fluidui.FlexColumn(rows...).ID("missing-list").Padding(16).Radius(8).Background(fluidui.Solid(fluidui.ColorMuted)),
		gap("missing-list-gap", 16),
		commandBox,
	).ID("deps-missing-content")
	return a.pageTemplate("deps-missing", "Almost there!",
		subtitle("deps-missing-sub", "A few things need to be installed first"),
		body,
		actions("deps-missing-actions", []fluidui.Element{
			a.backButton("deps-missing-back"),
			button("deps-missing-retry", "Check Again", stylePrimary).Do(a.do(func() {
				a.replace(stepChecking)
				a.checkDependencies()
			})),
		}, button("deps-missing-continue", "Continue anyway", styleLink).Do(a.do(func() { a.navigate(stepCrossPlatform) })), 6),
	)
}

// copyButton copies a command, and shows a tick for two seconds after.
func (a *App) copyButton(id string, command fluidui.Ref[string], copied *fluidui.Property[bool]) fluidui.Element {
	var copies atomic.Uint64
	b := fluidui.Button("Copy command").ID(id).Size(36, 36).Padding(0).WithTooltip("Copy command").Do(a.do(func() {
		_ = a.copy(command.Get()) // the web's Copy shows Copied either way
		copied.Set(true)
		// Only the latest copy clears the tick, two seconds after it.
		n := copies.Add(1)
		go func() {
			sleep(2)
			if copies.Load() == n {
				copied.Set(false)
			}
		}()
	}))
	b.Widget.PaintControl = func(r *fluidui.Renderer, w *fluidui.Widget, s fluidui.ControlState) bool {
		ib := fluidui.Rect{X: w.Bounds.X + 8, Y: w.Bounds.Y + 8, W: 20, H: 20}
		if copied.Get() {
			_ = r.DrawIcon(ib, lucide.Check, fluidui.IconOptions{Color: green500, StrokeWidth: 2})
		} else {
			ink := gray500
			if s.Hovered {
				ink = pick(r, gray700, gray300)
			}
			_ = r.DrawIcon(ib, lucide.Copy, fluidui.IconOptions{Color: ink, StrokeWidth: 2})
		}
		return true
	}
	return b
}

// packageList finds the packages a package manager's install command names.
var packageList = []struct {
	marker, prefix string
	pattern        *regexp.Regexp
}{
	{"pacman -S", "sudo pacman -S ", regexp.MustCompile(`pacman -S\s+(.+)`)},
	{"apt install", "sudo apt install ", regexp.MustCompile(`apt install\s+(.+)`)},
	{"dnf install", "sudo dnf install ", regexp.MustCompile(`dnf install\s+(.+)`)},
	{"rpm-ostree install", "sudo rpm-ostree install ", regexp.MustCompile(`rpm-ostree install\s+(.+)`)},
}

// combinedInstallCommand merges the missing dependencies' sudo install commands
// into one, as DepsMissingPage does: pacman first, then apt, dnf and rpm-ostree.
func combinedInstallCommand(missing []setupwizard.DependencyStatus) string {
	packages := make([][]string, len(packageList))
	for _, d := range missing {
		if !strings.HasPrefix(d.InstallCommand, "sudo ") {
			continue
		}
		for i, manager := range packageList {
			if strings.Contains(d.InstallCommand, manager.marker) {
				if m := manager.pattern.FindStringSubmatch(d.InstallCommand); m != nil {
					packages[i] = append(packages[i], strings.Fields(m[1])...)
				}
				break
			}
		}
	}
	for i, manager := range packageList {
		if len(packages[i]) > 0 {
			return manager.prefix + strings.Join(packages[i], " ")
		}
	}
	return ""
}
