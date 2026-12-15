package window

import (
	"errors"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/features"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/skins"
)

func content() fluidui.Element {
	return fluidui.FlexColumn("root", fluidui.Button("save", "Save")).Padding(16)
}

func TestContentFillsTheWindowUnlessItChoseASize(t *testing.T) {
	filled, err := newContentView(content, collect(nil))
	if err != nil {
		t.Fatal(err)
	}
	if err := filled.UI.Layout(fluidui.Rect{W: 800, H: 500}); err != nil {
		t.Fatal(err)
	}
	root, _ := filled.UI.Lookup("root")
	if root.Bounds.W != 800 || root.Bounds.H != 500 {
		t.Fatal("the root should fill the window", root.Bounds)
	}
	sized, err := newContentView(func() fluidui.Element { return fluidui.Card("root").Size(200, 100) }, collect(nil))
	if err != nil {
		t.Fatal(err)
	}
	if err := sized.UI.Layout(fluidui.Rect{W: 800, H: 500}); err != nil {
		t.Fatal(err)
	}
	root, _ = sized.UI.Lookup("root")
	if root.Bounds.W != 200 || root.Bounds.H != 100 {
		t.Fatal("a size the content chose stands", root.Bounds)
	}
}

func TestThemeChoosesALookOfYourOwn(t *testing.T) {
	brand, err := skins.ParseTheme("brand", []byte(`{"extends": "australis", "tokens": {"primary": "#6d28d9"}, "dark": {"primary": "#a78bfa"}}`))
	if err != nil {
		t.Fatal(err)
	}
	view, err := newContentView(content, collect([]Option{Theme(brand)}))
	if err != nil {
		t.Fatal(err)
	}
	if view.Theme != brand.Light {
		t.Error("the window should start in the look it was given")
	}
	if got := shotTheme(view, true); got != brand.Dark {
		t.Error("dark mode should be the look's own, not the default's")
	}
}

func TestContentReportsItsFailures(t *testing.T) {
	for name, build := range map[string]func() fluidui.Element{
		"nothing":   func() fluidui.Element { return fluidui.Element{} },
		"duplicate": func() fluidui.Element { return fluidui.FlexColumn("root", fluidui.Text("root", "Twice")) },
		"failed":    func() fluidui.Element { return fluidui.NewVirtualGrid("cards", fluidui.VirtualGridOptions{}) },
	} {
		if _, err := newContentView(build, collect(nil)); err == nil {
			t.Error(name, "should fail")
		}
	}
	if _, err := newContentView(content, collect([]Option{Skin("chintz")})); err == nil || !strings.Contains(err.Error(), "chintz") {
		t.Error("an unknown skin should fail:", err)
	}
}

func TestSkinsAndAppearanceReachTheView(t *testing.T) {
	for _, name := range []string{skins.Borealis, skins.Australis} {
		family, _ := skins.Lookup(name)
		view, err := newContentView(content, collect([]Option{Skin(name)}))
		if err != nil {
			t.Fatal(err)
		}
		if view.UI.Skin() != family.Skin || view.Theme != family.Light {
			t.Fatal(name, "did not reach the view")
		}
		if p := view.host.Preferences; p == nil || p.Dark != family.Dark || p.Fields&fluidui.PreferenceColorScheme == 0 {
			t.Fatal(name, "should follow the system's appearance", p)
		}
	}
}

func TestWindowOptionsReachTheHost(t *testing.T) {
	updated := false
	options := application.WebviewWindowOptions{Title: "Notes", Width: 640, Height: 480, MinWidth: 320}
	host := hosted{content: content, settings: collect([]Option{WithView(func(v *View) { v.Update = func() bool { updated = true; return false } })})}.windowOptions(options)
	if host.Window.Title != "Notes" || host.Window.Width != 640 || host.Window.Height != 480 || host.Window.MinWidth != 320 {
		t.Fatal(host.Window)
	}
	if host.Window.UseApplicationMenu {
		t.Fatal("the window's options are the caller's, as they are for a web window")
	}
	// A failure before the first window must end the process, not reach a callback.
	if host.OnError != nil {
		t.Fatal("Content must leave start failures to the host")
	}
	view, err := host.NewView()
	if err != nil {
		t.Fatal(err)
	}
	view.Update()
	if !updated {
		t.Fatal("WithView did not run")
	}
}

func TestALookThatCannotBeUsedSaysSo(t *testing.T) {
	brand, err := skins.ParseTheme("brand", []byte(`{"extends": "australis"}`))
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		options []Option
		says    string
	}{
		{[]Option{Skin("nope")}, `unknown skin "nope"`},
		{[]Option{Skin("nope"), Theme(brand)}, `unknown skin "nope"`},
		{[]Option{Skin(skins.Australis), Theme(brand)}, "both choose the look"},
	} {
		if err := collect(test.options).checkLook(); err == nil || !strings.Contains(err.Error(), test.says) {
			t.Errorf("got %v, want %q", err, test.says)
		}
	}
	for _, options := range [][]Option{nil, {Skin(skins.Australis)}, {Theme(brand)}} {
		if err := collect(options).checkLook(); err != nil {
			t.Error(err)
		}
	}
}

func TestContentRefusesWhatCannotStart(t *testing.T) {
	open := func(app *application.App, options ...Option) error {
		_, err := Content(content, options...).NewWindow(app, application.WebviewWindowOptions{})
		return err
	}
	if open(nil) == nil {
		t.Fatal("no application")
	}
	if _, err := Content(nil).NewWindow(&application.App{}, application.WebviewWindowOptions{}); err == nil {
		t.Fatal("no content")
	}
	if err := open(&application.App{}, Skin("chintz")); err == nil || !strings.Contains(err.Error(), "chintz") {
		t.Fatal("a skin that does not exist:", err)
	}
	t.Setenv(features.FluidUIEnv, "0")
	if err := open(&application.App{}); !errors.Is(err, ErrDisabled) {
		t.Fatal("switched off:", err)
	}
}

func TestShotDrawsTheViewWithoutAWindow(t *testing.T) {
	if probe, err := fluidui.NewRenderer(1, 1, 1, fluidui.NeutralLight()); err != nil {
		t.Skip("no CPU renderer here: ", err)
	} else {
		probe.Close()
	}
	for _, dark := range []bool{false, true} {
		path := filepath.Join(t.TempDir(), "made", "for", "shot.png")
		host := hosted{content: content, settings: collect(nil)}.windowOptions(application.WebviewWindowOptions{Title: "Notes", Width: 300, Height: 200})
		if err := takeShot(uihost.Shot{Path: path, Dark: dark, Height: 150}, host); err != nil {
			t.Fatal(err)
		}
		file, err := os.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		defer file.Close()
		picture, err := png.Decode(file)
		if err != nil {
			t.Fatal(err)
		}
		if size := picture.Bounds().Size(); size.X != 300*shotScale || size.Y != 150*shotScale {
			t.Fatal("size", size)
		}
		family, _ := skins.Lookup("")
		want := family.Light.Background
		if dark {
			want = family.Dark.Background
		}
		r, g, b, _ := picture.At(1, 1).RGBA()
		wr, wg, wb, _ := want.RGBA()
		if r>>8 != wr>>8 || g>>8 != wg>>8 || b>>8 != wb>>8 {
			t.Fatalf("dark %v: the corner is not the theme's background: %v", dark, picture.At(1, 1))
		}
	}
}

func TestAShotPaintsGradients(t *testing.T) {
	if probe, err := fluidui.NewRenderer(1, 1, 1, fluidui.NeutralLight()); err != nil {
		t.Skip("no CPU renderer here: ", err)
	} else {
		probe.Close()
	}
	red, blue := color.NRGBA{R: 255, A: 255}, color.NRGBA{B: 255, A: 255}
	root := func() fluidui.Element {
		return fluidui.FlexColumn("root").Background(fluidui.LinearFill(90, red, blue))
	}
	host := hosted{content: root, settings: collect(nil)}.windowOptions(application.WebviewWindowOptions{Width: 300, Height: 100})
	path := filepath.Join(t.TempDir(), "shot.png")
	if err := takeShot(uihost.Shot{Path: path}, host); err != nil {
		t.Fatal(err)
	}
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	picture, err := png.Decode(file)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		x    int
		r, b uint32
	}{{4, 255, 1}, {300, 128, 127}, {596, 1, 254}} {
		r, _, b, _ := picture.At(c.x, 100).RGBA()
		if diff := int(r>>8) - int(c.r); diff > 3 || diff < -3 {
			t.Fatalf("at %d the red is %d, not %d: is the gradient flat?", c.x, r>>8, c.r)
		}
		if diff := int(b>>8) - int(c.b); diff > 3 || diff < -3 {
			t.Fatalf("at %d the blue is %d, not %d: is the gradient flat?", c.x, b>>8, c.b)
		}
	}
}

func TestProjectsCanAskForAShot(t *testing.T) {
	request := uihost.Shot{Path: "/tmp/a.png", Dark: true, Width: 300, Height: 200}
	for _, entry := range request.Environment() {
		name, value, _ := strings.Cut(entry, "=")
		t.Setenv(name, value)
	}
	if got, ok := uihost.RequestedShot(); !ok || got != request {
		t.Fatal(got, ok)
	}
}

// Everything that goes wrong before Run comes back from Run, in the order of the code
// that caused it, so a window nobody checked cannot be silently missing.
func TestWhatCannotOpenComesBackFromRun(t *testing.T) {
	if _, err := newWindow(nil, WindowOptions{}); errors.Is(err, ErrUnsupportedPlatform) {
		t.Skip("a process has one application, and TestAPlatformWithoutTheToolkitSaysSoFromRun has it")
	}
	app := application.New(application.Options{Name: "Run"})
	badSkin := app.Window.NewFluidWindow(application.FluidWindowOptions{Name: "skin", Title: "Skin", Content: Content(content, Skin("chintz"))})
	t.Setenv(features.FluidUIEnv, "0")
	app.Window.NewFluidWindow(application.FluidWindowOptions{Name: "off", Title: "Off", Content: Content(content)})
	if badSkin == nil {
		t.Fatal("the window should be safe to use")
	}
	if len(app.Window.GetAll()) != 0 {
		t.Fatal("a window that cannot open is listed:", app.Window.GetAll())
	}
	err := app.Run()
	if !errors.Is(err, ErrDisabled) || !strings.Contains(err.Error(), "chintz") || !strings.Contains(err.Error(), `"Skin"`) {
		t.Fatal(err)
	}
}

// capturedOptions is a Content that keeps what NewFluidWindow gave it.
type capturedOptions struct {
	options *application.WebviewWindowOptions
}

func (c capturedOptions) NewWindow(_ *application.App, options application.WebviewWindowOptions) (*application.WebviewWindow, error) {
	*c.options = options
	return nil, errors.New("no window here")
}

func TestAShotOfAWindowThatSizesToItsContentIsThatSize(t *testing.T) {
	if probe, err := fluidui.NewRenderer(1, 1, 1, fluidui.NeutralLight()); err != nil {
		t.Skip("no CPU renderer here: ", err)
	} else {
		probe.Close()
	}
	app := application.New(application.Options{Name: "Run"})
	var options application.WebviewWindowOptions
	app.Window.NewFluidWindow(application.FluidWindowOptions{Width: 300, SizeToContent: true, Content: capturedOptions{&options}})
	path := filepath.Join(t.TempDir(), "shot.png")
	if err := takeShot(uihost.Shot{Path: path}, hosted{content: content, settings: collect(nil)}.windowOptions(options)); err != nil {
		t.Fatal(err)
	}
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	picture, err := png.Decode(file)
	if err != nil {
		t.Fatal(err)
	}
	if size := picture.Bounds().Size(); size.X != 300*shotScale || size.Y >= 200*shotScale || size.Y < 40*shotScale {
		t.Fatalf("a button in 16 pixels of padding: %v", size)
	}
}

func TestASeeThroughWindowHasNoPage(t *testing.T) {
	view, err := newContentView(content, collect(nil))
	if err != nil {
		t.Fatal(err)
	}
	foreground := view.Theme.Foreground
	view.showBehindPage(0)
	if view.Theme.Background.A != 0 || view.host.Preferences.Light.Background.A != 0 || view.host.Preferences.Dark.Background.A != 0 {
		t.Fatal("the page would paint over the backdrop, in one appearance or the other")
	}
	if view.Theme.Sidebar.A != 0 || view.host.Preferences.Light.Sidebar.A != 0 || view.host.Preferences.Dark.Sidebar.A != 0 {
		t.Fatal("where the system blurs the backdrop, the sidebar is that glass")
	}
	if view.Theme.Foreground != foreground || view.Theme.Card.A != 255 {
		t.Fatal("only the page and sidebar go: what is on them stays")
	}
	tint := view.Theme
	tint.Background.A, tint.Sidebar.A = 120, 60
	if cleared := clearPage(tint, 0); cleared.Background.A != 120 || cleared.Sidebar.A != 60 {
		t.Fatal("a tint someone chose stays")
	}
}

// Where nothing blurs the backdrop, a cleared sidebar would be a hole onto the desktop.
func TestASidebarIsFrostedWhereNothingBlurs(t *testing.T) {
	view, err := newContentView(content, collect(nil))
	if err != nil {
		t.Fatal(err)
	}
	view.showBehindPage(tintedSidebar)
	if a := view.host.Preferences.Dark.Sidebar.A; a != tintedSidebar || view.Theme.Sidebar.A != tintedSidebar {
		t.Fatalf("sidebar opacity %d: want a tint", a)
	}
	transparent := application.WebviewWindowOptions{BackgroundType: application.BackgroundTypeTransparent, Mac: application.MacWindow{Backdrop: application.MacBackdropTransparent}}
	if sidebarOpacity(transparent, true) != tintedSidebar {
		t.Fatal("a transparent backdrop blurs nothing anywhere")
	}
	glass := application.WebviewWindowOptions{BackgroundType: application.BackgroundTypeTranslucent, Mac: application.MacWindow{Backdrop: application.MacBackdropTranslucent}, Windows: application.WindowsWindow{BackdropType: application.Mica}}
	for _, blurs := range []bool{false, true} {
		want := map[string]uint8{"darwin": 0, "windows": 0}[runtime.GOOS]
		if runtime.GOOS != "darwin" && runtime.GOOS != "windows" {
			want = map[bool]uint8{false: tintedSidebar, true: frostedSidebar}[blurs]
		}
		if got := sidebarOpacity(glass, blurs); got != want {
			t.Fatalf("a translucent backdrop on %s, compositor blur %v: sidebar opacity %d, want %d", runtime.GOOS, blurs, got, want)
		}
	}
}

func TestWhichWindowsAreSeeThrough(t *testing.T) {
	solid := application.WebviewWindowOptions{}
	if seeThrough(solid) {
		t.Fatal("the default stays solid")
	}
	see := application.WebviewWindowOptions{BackgroundType: application.BackgroundTypeTranslucent, Mac: application.MacWindow{Backdrop: application.MacBackdropTranslucent}}
	if !seeThrough(see) {
		t.Fatal("a backdrop has to show")
	}
}

func TestAnInvisibleTitleBarNeedsNoTitleBarThere(t *testing.T) {
	strip := application.MacWindow{InvisibleTitleBarHeight: 40}
	if invisibleTitleBar(application.WebviewWindowOptions{Mac: strip}) != 0 {
		t.Fatal("a real title bar is what moves this window")
	}
	if invisibleTitleBar(application.WebviewWindowOptions{Frameless: true, Mac: strip}) != 40 {
		t.Fatal("a frameless window has nothing else to hold")
	}
}
