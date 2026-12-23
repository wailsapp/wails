package setupui

import (
	"errors"
	"fmt"
	"log"
	"slices"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/wailsapp/wails/v3/internal/setupwizard"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// The wizard's steps, in the web wizard's names (App.tsx's OOBEStep).
const (
	stepSplash         = "splash"
	stepChecking       = "checking"
	stepDepsReady      = "deps-ready"
	stepDepsMissing    = "deps-missing"
	stepCrossPlatform  = "cross-platform"
	stepDockerOptions  = "docker-options"
	stepSDKLicense     = "sdk-license"
	stepDockerSetup    = "docker-setup"
	stepMobileOptions  = "mobile-options"
	stepMobileDeps     = "mobile-deps"
	stepProjects       = "projects"
	stepSigning        = "signing"
	stepLanguageSelect = "language-select"
	stepBindingStyle   = "binding-style"
	stepTemplateSelect = "template-select"
	stepComplete       = "complete"
)

// Steps lists every step, for a host that opens the wizard on one.
var Steps = []string{stepSplash, stepChecking, stepDepsReady, stepDepsMissing, stepCrossPlatform, stepDockerOptions,
	stepSDKLicense, stepDockerSetup, stepMobileOptions, stepMobileDeps, stepProjects, stepSigning, stepLanguageSelect,
	stepBindingStyle, stepTemplateSelect, stepComplete}

// stage is the sidebar's entry for a step, as getWizardStage maps them.
func stage(step string) int {
	switch step {
	case stepDepsReady, stepDepsMissing:
		return 1
	case stepCrossPlatform, stepDockerOptions, stepSDKLicense, stepDockerSetup:
		return 2
	case stepMobileOptions, stepMobileDeps:
		return 3
	case stepProjects, stepSigning:
		return 4
	case stepLanguageSelect, stepBindingStyle, stepTemplateSelect:
		return 5
	case stepComplete:
		return 6
	}
	return 0
}

var stages = []string{"Welcome", "Dependencies", "Platform", "Mobile", "Projects", "Templates", "Complete"}

// App is the wizard: its state, held in properties the pages bind to, and the
// steps' behaviour, which is App.tsx's.
type App struct {
	backend  Backend
	platform Platform
	assets   *assets
	isMac    bool

	step    *fluidui.Property[string]
	histMu  sync.Mutex
	navMu   sync.Mutex // one step change at a time: navigate, replace and back
	history []string
	// shownDark is whether the window was last drawn dark.
	shownDark atomic.Bool

	system        *fluidui.Property[setupwizard.SystemInfo]
	deps          *fluidui.Property[[]setupwizard.DependencyStatus]
	docker        *fluidui.Property[setupwizard.DockerStatus]
	buildingImage *fluidui.Property[bool]
	background    *fluidui.Property[bool] // the image downloads while the wizard goes on
	dockerToast   *fluidui.Property[bool]

	defaults       *fluidui.Property[setupwizard.GlobalDefaults]
	savingDefaults *fluidui.Property[bool]
	defaultsError  *fluidui.Property[string] // why the defaults could not be saved
	preferTS       *fluidui.Property[bool]
	framework      *fluidui.Property[string]
	useInterfaces  *fluidui.Property[bool]

	mobileIOS     *fluidui.Property[[]setupwizard.DependencyStatus]
	mobileAndroid *fluidui.Property[[]setupwizard.DependencyStatus]
	mobileTab     *fluidui.Property[string]
	mobileBusy    *fluidui.Property[string]

	bugOpen *fluidui.Property[bool]
	bugURL  atomic.Value // string: the issue the bug dialog opens

	signing    *signingState
	license    *licenseState
	logs       *fluidui.Property[string]
	showLogs   *fluidui.Property[bool]
	editing    *fluidui.Property[string]
	draft      *fluidui.Property[string]
	completion *completionState

	shown sync.Once
	// focusPending is the settings row whose field takes the focus next layout.
	focusPending atomic.Value
}

// New makes the wizard for backend, in a window whose host does what platform
// says. Content builds its element.
func New(backend Backend, platform Platform) (*App, error) {
	assets, err := loadAssets()
	if err != nil {
		return nil, err
	}
	state := backend.State()
	a := &App{
		backend:  backend,
		platform: platform,
		assets:   assets,
		isMac:    state.System.OS == "darwin",

		step: fluidui.NewProperty(stepSplash),

		system:        fluidui.NewProperty(state.System),
		deps:          fluidui.NewProperty[[]setupwizard.DependencyStatus](nil),
		docker:        fluidui.NewProperty(setupwizard.DockerStatus{}),
		buildingImage: fluidui.NewProperty(false),
		background:    fluidui.NewProperty(false),
		dockerToast:   fluidui.NewProperty(false),

		defaults: fluidui.NewProperty(setupwizard.GlobalDefaults{
			Project: setupwizard.ProjectDefaults{
				ProductIdentifierPrefix: "com.example",
				DefaultTemplate:         "vanilla",
				CopyrightTemplate:       "(c) {year}, {company}",
				DescriptionTemplate:     "A {name} application",
				DefaultVersion:          "0.1.0",
				UseInterfaces:           true,
			},
		}),
		savingDefaults: fluidui.NewProperty(false),
		defaultsError:  fluidui.NewProperty(""),
		preferTS:       fluidui.NewProperty(true),
		framework:      fluidui.NewProperty("vanilla"),
		useInterfaces:  fluidui.NewProperty(true),

		mobileIOS:     fluidui.NewProperty[[]setupwizard.DependencyStatus](nil),
		mobileAndroid: fluidui.NewProperty[[]setupwizard.DependencyStatus](nil),
		mobileTab:     fluidui.NewProperty("ios"),
		mobileBusy:    fluidui.NewProperty(""),

		bugOpen:  fluidui.NewProperty(false),
		logs:     fluidui.NewProperty(""),
		showLogs: fluidui.NewProperty(false),
		editing:  fluidui.NewProperty(""),
		draft:    fluidui.NewProperty(""),
	}
	a.focusPending.Store("")
	a.signing = newSigningState(a)
	a.license = &licenseState{agreed: fluidui.NewProperty(false)}
	a.completion = newCompletionState()
	return a, nil
}

// Step is the step showing.
func (a *App) Step() string { return a.step.Get() }

// Open shows step as if the person had come to it: for a host that opens the
// wizard partway, to draw a page.
func (a *App) Open(step string) error {
	if !slices.Contains(Steps, step) {
		return fmt.Errorf("no step %q; the steps are %v", step, Steps)
	}
	order := slices.Index(Steps, step)
	a.histMu.Lock()
	a.history = nil
	for _, s := range Steps[:order] {
		if s != stepChecking && s != stepDepsMissing {
			a.history = append(a.history, s)
		}
	}
	a.histMu.Unlock()
	if a.isMac {
		a.mobileTab.Set("ios")
	} else {
		a.mobileTab.Set("android")
	}
	// What the steps before this one would have loaded.
	if order > slices.Index(Steps, stepChecking) {
		a.deps.Set(a.backend.CheckDependencies())
	}
	if step == stepDockerSetup {
		a.docker.Set(a.backend.Docker())
	}
	if order > slices.Index(Steps, stepDockerSetup) {
		a.loadDefaults()
	}
	a.arrive(step)
	a.step.Set(step)
	return nil
}

// navigate goes to step, remembering this one for Back (navigateTo).
func (a *App) navigate(step string) {
	a.navMu.Lock()
	defer a.navMu.Unlock()
	a.histMu.Lock()
	a.history = append(a.history, a.step.Get())
	a.histMu.Unlock()
	a.arrive(step)
	a.step.Set(step)
}

// replace shows step in place of this one, as setStep does: Back skips it.
func (a *App) replace(step string) {
	a.navMu.Lock()
	defer a.navMu.Unlock()
	a.arrive(step)
	a.step.Set(step)
}

// back returns to the step before, passing over the check (goBack).
func (a *App) back() {
	// Navigation runs from button actions and Escape on their own goroutines:
	// one transition at a time, and the check and the pop under one lock, so
	// two quick presses cannot both pop the last entry.
	a.navMu.Lock()
	defer a.navMu.Unlock()
	a.histMu.Lock()
	if !a.canGoBackLocked() {
		a.histMu.Unlock()
		return
	}
	previous := a.history[len(a.history)-1]
	a.history = a.history[:len(a.history)-1]
	for previous == stepChecking && len(a.history) > 0 {
		previous = a.history[len(a.history)-1]
		a.history = a.history[:len(a.history)-1]
	}
	a.histMu.Unlock()
	a.arrive(previous)
	a.step.Set(previous)
}

// canGoBack is whether a page shows Back.
func (a *App) canGoBack() bool {
	a.histMu.Lock()
	defer a.histMu.Unlock()
	return a.canGoBackLocked()
}

func (a *App) canGoBackLocked() bool {
	step := a.step.Get()
	return len(a.history) > 0 && step != stepSplash && step != stepChecking && step != stepComplete
}

// arrive does what a step does as it is shown, as App.tsx's effects do.
func (a *App) arrive(step string) {
	switch step {
	case stepMobileDeps:
		go a.refreshMobile()
	case stepSigning:
		a.signing.arrive()
	}
}

// do runs work in the background, as the web wizard's handlers await their
// fetches: a dependency check or a key's generation takes seconds, and an action
// that long would hold the window's action queue and bring up its "Still working"
// notice, which the web wizard does not have.
func (a *App) do(work func()) func() error {
	return func() error {
		go work()
		return nil
	}
}

// Content is the wizard's window: the backdrop, the sidebar and the page.
func (a *App) Content() fluidui.Element {
	pages := fluidui.Pages(a.step).ID("steps").
		Page(stepSplash, a.splashPage()).
		Page(stepChecking, a.checkingPage()).
		Page(stepDepsReady, a.depsReadyPage()).
		Page(stepDepsMissing, a.depsMissingPage()).
		Page(stepCrossPlatform, a.crossPlatformPage()).
		Page(stepDockerOptions, a.dockerOptionsPage()).
		Page(stepSDKLicense, a.sdkLicensePage()).
		Page(stepDockerSetup, a.dockerSetupPage()).
		Page(stepMobileOptions, a.mobileOptionsPage()).
		Page(stepMobileDeps, a.mobileDepsPage()).
		Page(stepProjects, a.projectsPage()).
		Page(stepSigning, a.signingPage()).
		Page(stepLanguageSelect, a.languagePage()).
		Page(stepBindingStyle, a.bindingPage()).
		Page(stepTemplateSelect, a.templatePage()).
		Page(stepComplete, a.completePage())

	content := fluidui.FlexColumn(
		fluidui.FlexColumn(pages).ID("pages").Grow(1).Fill(),
		a.toast(),
	).ID("content").Grow(1).MinWidth(fluidui.Px(576)).Background(fluidui.Solid(fluidui.ColorCard))

	root := fluidui.FlexRow(
		fluidui.NewCustom(a.paintBackdrop).ID("backdrop").Absolute(fluidui.Px(0), fluidui.Px(0), fluidui.Px(0), fluidui.Px(0)),
		a.sidebar(),
		fluidui.FlexColumn().ID("divider").Width(fluidui.Px(1)).NoShrink().Background(fluidui.Solid(fluidui.ColorBorder)),
		content,
		a.bugDialog(),
	).ID("root").Fill()
	return root.WithBeforeLayout(a.beforeLayout)
}

// beforeLayout runs on the UI thread each layout. It answers Escape with Back,
// as the web wizard does outside a text field.
func (a *App) beforeLayout(u *fluidui.UI, _ *fluidui.Widget) {
	if u.OnKey == nil {
		u.OnKey = func(key fluidui.Key, _ fluidui.Modifiers) bool {
			if key != fluidui.KeyEscape || !a.canGoBack() {
				return false
			}
			if w, ok := u.Lookup(u.Focused()); ok && (w.Kind == fluidui.InputKind || w.Kind == fluidui.TextareaKind) {
				return false
			}
			go a.back()
			return true
		}
	}
}

// paintBackdrop draws the Digital Wales mountain behind the window, as the web
// wizard's page shows it behind its card: faded, and blurred where the sidebar
// and the page frost it.
func (a *App) paintBackdrop(r *fluidui.Renderer, b fluidui.Rect) {
	// The first frame drawn is the window shown: a renderer that is refused, such
	// as software rendering without permission, fails before it.
	a.shown.Do(func() {
		// Synchronously: it writes one small file, and the host may exit straight
		// after this first paint. The launcher reads that file to tell a window
		// that failed after showing from one that never showed.
		if a.platform.Shown != nil {
			a.platform.Shown()
		}
	})
	r.Fill(b, 0, pick(r, gray50, rgb(0x0f0f0f)))
	opacity := 0.5
	if r.Theme.Dark {
		opacity = 0.4
	}
	r.WithOpacity(opacity, func() {
		_ = r.DrawBitmap(b, a.assets.backdrop, fluidui.ImageCover, 0)
	})
}

// sidebar is the web wizard's Sidebar: the logo, the stages and the footer.
func (a *App) sidebar() fluidui.Element {
	rows := []fluidui.Element{}
	for i, label := range stages {
		rows = append(rows, a.stageRow(i, label))
		if i == 2 {
			rows = append(rows, a.dockerSubtask())
		}
	}
	logo := custom("sidebar-logo", 144, 96, func(r *fluidui.Renderer, b fluidui.Rect) {
		drawBitmap(r, b, a.assets.logo(r.Theme.Dark))
	})
	footer := fluidui.FlexRow(
		a.footerButton("report-bug", "Report a bug", func(r *fluidui.Renderer, b fluidui.Rect) {
			_ = r.DrawIcon(b, lucide.TriangleAlert, fluidui.IconOptions{Color: pick(r, gray500, gray400), StrokeWidth: 2})
		}, a.do(a.reportBug)),
		a.footerButton("sponsor", "Sponsor Wails on GitHub", func(r *fluidui.Renderer, b fluidui.Rect) {
			drawBitmap(r, b, a.assets.glyph(heartPath, box24, red500))
		}, a.do(func() { a.open("https://github.com/sponsors/leaanthony") })),
		a.themeButton(),
	).ID("sidebar-footer").Gap(12).Justify(fluidui.JustifyCenter).Padding(16)
	return fluidui.FlexColumn(
		fluidui.FlexRow(logo).ID("sidebar-logo-box").Justify(fluidui.JustifyCenter).Padding(24),
		fluidui.FlexColumn(rows...).ID("sidebar-steps").Gap(4).Padding(8, 16).Grow(1),
		footer,
	).ID("sidebar").Width(fluidui.Px(192)).Height(fluidui.Percent(100)).NoShrink().Background(fluidui.Solid(fluidui.ColorSidebar))
}

// stageRow is one stage in the sidebar: a numbered or ticked circle and its name.
func (a *App) stageRow(index int, label string) fluidui.Element {
	return custom("stage-"+strconv.Itoa(index), 160, 44, func(r *fluidui.Renderer, b fluidui.Rect) {
		current := stage(a.step.Get())
		if index == current {
			r.Fill(b, 8, pick(r, white, alpha(gray800, 0.8)))
		}
		circle := fluidui.Rect{X: b.X + 12, Y: b.Y + (b.H-24)/2, W: 24, H: 24}
		labelInk := pick(r, gray600, gray300)
		switch {
		case index < current:
			r.Fill(circle, 12, green500)
			_ = r.DrawIcon(circle.Inset(5), lucide.Check, fluidui.IconOptions{Color: white, StrokeWidth: 3})
			labelInk = pick(r, green700, gray200)
		case index == current:
			r.Fill(circle, 12, red500)
			r.Text(circle, strconv.Itoa(index+1), 12, 500, white, true)
			labelInk = pick(r, gray900, white)
		default:
			r.Fill(circle, 12, pick(r, gray300, gray700))
			r.Text(circle, strconv.Itoa(index+1), 12, 500, pick(r, gray700, gray400), true)
		}
		_, th := r.Measure(label, 14, 500)
		r.Text(fluidui.Rect{X: b.X + 48, Y: b.Y + (b.H-th)/2, W: b.W - 48, H: th}, label, 14, 500, labelInk, false)
	})
}

// dockerSubtask is the image's download progress under Platform, while it goes
// on in the background.
func (a *App) dockerSubtask() fluidui.Element {
	visible := fluidui.Computed2(a.background, a.docker, func(bg bool, d setupwizard.DockerStatus) bool {
		return bg && (a.buildingImage.Get() || d.PullStatus == "pulling")
	})
	return custom("docker-subtask", 160, 30, func(r *fluidui.Renderer, b fluidui.Rect) {
		d := a.docker.Get()
		message := d.PullMessage
		if message == "" {
			message = "Connecting"
		}
		x := b.X + 36
		w := b.W - 36
		ink := pick(r, gray500, gray400)
		r.Text(fluidui.Rect{X: x, Y: b.Y + 4, W: w, H: 12}, message, 10, 400, ink, false)
		percent := strconv.Itoa(d.PullProgress) + "%"
		pw, _ := r.Measure(percent, 10, 400)
		r.Text(fluidui.Rect{X: x + w - pw, Y: b.Y + 4, W: pw + 1, H: 12}, percent, 10, 400, ink, false)
		track := fluidui.Rect{X: x, Y: b.Y + 20, W: w, H: 4}
		r.Fill(track, 2, pick(r, gray200, gray700))
		track.W = w * float64(d.PullProgress) / 100
		r.Fill(track, 2, blue500)
	}).BindVisible(visible)
}

// footerButton is one of the sidebar's icon buttons.
func (a *App) footerButton(id, label string, paintIcon func(*fluidui.Renderer, fluidui.Rect), action func() error) fluidui.Element {
	b := fluidui.Button(label).ID(id).Size(24, 24).Padding(0).WithTooltip(label).Do(action)
	b.Widget.PaintControl = func(r *fluidui.Renderer, w *fluidui.Widget, s fluidui.ControlState) bool {
		paintIconButton(r, w.Bounds, s, paintIcon)
		return true
	}
	return b
}

func paintIconButton(r *fluidui.Renderer, b fluidui.Rect, s fluidui.ControlState, paintIcon func(*fluidui.Renderer, fluidui.Rect)) {
	draw := func() { paintIcon(r, fluidui.Rect{X: b.X + (b.W-16)/2, Y: b.Y + (b.H-16)/2, W: 16, H: 16}) }
	if s.Hovered {
		r.WithOpacity(0.7, draw)
	} else {
		draw()
	}
	if s.Focused {
		r.Border(b, 4, 2, gray500)
	}
}

// themeButton switches light and dark: a sun in dark, a moon in light.
func (a *App) themeButton() fluidui.Element {
	b := fluidui.Button("Switch to light mode").ID("theme").Size(24, 24).Padding(0).OnClick(func() {
		dark := !a.shownDark.Load()
		if a.platform.SetDark != nil {
			a.platform.SetDark(dark)
		}
	})
	b.Widget.PaintControl = func(r *fluidui.Renderer, w *fluidui.Widget, s fluidui.ControlState) bool {
		// The window starts as the desktop is, which only the renderer knows.
		a.shownDark.Store(r.Theme.Dark)
		if r.Theme.Dark {
			w.Text = "Switch to light mode"
		} else {
			w.Text = "Switch to dark mode"
		}
		paintIconButton(r, w.Bounds, s, func(r *fluidui.Renderer, ib fluidui.Rect) {
			if r.Theme.Dark {
				_ = r.DrawIcon(ib, lucide.Sun, fluidui.IconOptions{Color: rgb(0xeab308), StrokeWidth: 2})
			} else {
				_ = r.DrawIcon(ib, lucide.Moon, fluidui.IconOptions{Color: gray500, StrokeWidth: 2})
			}
		})
		return true
	}
	return b
}

// open opens url in the browser.
func (a *App) open(url string) {
	if a.platform.OpenURL != nil {
		_ = a.platform.OpenURL(url)
	}
}

// copy puts text on the clipboard, and reports whether it could.
func (a *App) copy(text string) error {
	if a.platform.CopyText == nil {
		return errors.New("no clipboard")
	}
	return a.platform.CopyText(text)
}

// reportBug copies the issue template and offers to open the issue, as the
// sidebar's warning button does.
func (a *App) reportBug() {
	url, body := a.backend.BugReport(a.step.Get())
	if body == "" || url == "" {
		return
	}
	// As the web wizard: when the clipboard write fails, no "Template Copied!".
	if err := a.copy(body); err != nil {
		log.Printf("setup: reporting a bug: copying the template: %v", err)
		return
	}
	a.bugURL.Store(url)
	a.bugOpen.Set(true)
}

// bugDialog is the web wizard's bug report overlay.
func (a *App) bugDialog() fluidui.Element {
	return fluidui.Dialog(
		fluidui.FlexRow(
			badge("bug-check", 40, 20, 0, modal(rgb(0xdcfce7), rgb(0x14532d)), lucide.Check, modal(green600, rgb(0x4ade80)), 2),
			fluidui.Text("Template Copied!").ID("bug-title").FontSize(18).Weight(600),
		).ID("bug-head").Gap(12).Align(fluidui.AlignCenter),
		fluidui.Text("The issue template has been copied to your clipboard. Click below to open the GitHub issue and paste it into a new comment.").ID("bug-body").FontSize(14).Muted(),
		fluidui.FlexRow(
			button("bug-cancel", "Cancel", styleSoft).Grow(1).OnClick(func() { a.bugOpen.Set(false) }),
			button("bug-open", "Open GitHub", styleSolidRed).Grow(1).Do(a.do(func() {
				if url, _ := a.bugURL.Load().(string); url != "" {
					a.open(url)
				}
				a.bugOpen.Set(false)
			})),
		).ID("bug-actions").Gap(12),
	).ID("bug-dialog").BindOpen(a.bugOpen).Width(fluidui.Px(384)).Gap(16)
}

// toast is the "Docker image ready" notice the page shows when a background
// download finishes.
func (a *App) toast() fluidui.Element {
	return fluidui.FlexRow(
		custom("docker-toast-icon", 16, 16, func(r *fluidui.Renderer, b fluidui.Rect) {
			_ = r.DrawIcon(b, lucide.Check, fluidui.IconOptions{Color: white, StrokeWidth: 2.5})
		}),
		fluidui.Text("Docker image ready").ID("docker-toast-text").FontSize(14).Weight(500).Color(white),
	).ID("docker-toast").Gap(8).Align(fluidui.AlignCenter).Padding(8, 12).Radius(8).Background(fluidui.Solid(green500)).
		Shadow(fluidui.Elevation(3)...).Absolute(fluidui.Px(16), fluidui.Px(16), fluidui.Length{}, fluidui.Length{}).BindVisible(a.dockerToast)
}

// sleep waits seconds, for a tick that comes back after a moment.
func sleep(seconds float64) { time.Sleep(time.Duration(seconds * float64(time.Second))) }
