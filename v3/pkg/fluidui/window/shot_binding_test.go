package window

import (
	"runtime"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/stage"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// A real window takes the picture, off the screen, and it has to be the picture that
// was asked for.
func TestAShotWindowDrawsWhatWasAskedFor(t *testing.T) {
	light, dark := fluidui.NeutralLight(), fluidui.NeutralDark()
	for _, tt := range []struct {
		name  string
		shot  uihost.Shot
		size  [2]int
		theme fluidui.Theme
	}{
		{name: "as made", size: [2]int{420, 220}, theme: light},
		{name: "dark", shot: uihost.Shot{Dark: true}, size: [2]int{420, 220}, theme: dark},
		{name: "taller than a screen", shot: uihost.Shot{Width: 640, Height: 3000}, size: [2]int{640, 3000}, theme: light},
	} {
		t.Run(tt.name, func(t *testing.T) {
			preferences := &stage.PreferenceBinding{Light: light, Dark: dark, Fields: fluidui.PreferenceColorScheme}
			options := WindowOptions{
				Window: application.WebviewWindowOptions{Width: 420, Height: 220, MaxHeight: 300},
				NewView: func() (*View, error) {
					view := &View{UI: fluidui.NewUI()}
					view.host.Preferences = preferences
					return view, nil
				},
			}
			shotWindow(&options, tt.shot)
			height := tt.size[1]
			if runtime.GOOS == "windows" {
				height-- // a frameless window there has a row more
			}
			window := options.Window
			if window.Width != tt.size[0] || window.Height != height {
				t.Fatalf("window is %dx%d, want %dx%d", window.Width, window.Height, tt.size[0], height)
			}
			if window.MaxHeight != height || window.MinHeight != height {
				t.Fatalf("limits %d to %d would change the height %d", window.MinHeight, window.MaxHeight, height)
			}
			if !window.Frameless || !window.ShowInactive || window.InitialPosition != application.WindowXY {
				t.Fatalf("the window is not out of the way: %+v", window)
			}
			view, err := options.NewView()
			if err != nil {
				t.Fatal(err)
			}
			defer view.UI.Close()
			if view.Theme != tt.theme || preferences.Light != tt.theme || preferences.Dark != tt.theme {
				t.Fatalf("theme %+v, following %+v and %+v", view.Theme, preferences.Light, preferences.Dark)
			}
		})
	}
}

// A view that chose light or dark is drawn so: --dark and the light default are for one
// that follows the system.
func TestAShotKeepsTheAppearanceAViewChose(t *testing.T) {
	light, dark := fluidui.NeutralLight(), fluidui.NeutralDark()
	chose := func(theme fluidui.Theme) *View {
		view := &View{UI: fluidui.NewUI(), Theme: theme}
		view.host.Preferences = &stage.PreferenceBinding{Light: light, Dark: dark, Fields: fluidui.PreferenceHighContrast}
		return view
	}
	if got := shotTheme(chose(light), true); got != light {
		t.Fatal("--dark turned a view that chose light dark")
	}
	view := chose(dark)
	options := WindowOptions{Window: application.WebviewWindowOptions{Width: 420, Height: 220}, NewView: func() (*View, error) { return view, nil }}
	shotWindow(&options, uihost.Shot{})
	shown, err := options.NewView()
	if err != nil {
		t.Fatal(err)
	}
	defer shown.UI.Close()
	if shown.Theme != dark {
		t.Fatal("a view that chose dark was drawn light")
	}
}

// A tray application's panel starts hidden, and its picture is still taken.
func TestAShotShowsAWindowThatStartsHidden(t *testing.T) {
	options := WindowOptions{Window: application.WebviewWindowOptions{Width: 300, Height: 200, Hidden: true}}
	shotWindow(&options, uihost.Shot{})
	if options.Window.Hidden {
		t.Fatal("a hidden window would never draw the picture on macOS")
	}
	if options.Window.X != offScreen || options.Window.Y != offScreen {
		t.Fatalf("shown at %d,%d, where someone would see it", options.Window.X, options.Window.Y)
	}
}

// A translucent window's picture has its page and sidebar, not black where the
// desktop would show.
func TestAShotOfATranslucentWindowIsSolid(t *testing.T) {
	options := WindowOptions{Window: application.WebviewWindowOptions{BackgroundType: application.BackgroundTypeTranslucent,
		Mac: application.MacWindow{Backdrop: application.MacBackdropTranslucent}}}
	shotWindow(&options, uihost.Shot{})
	if seeThrough(options.Window) {
		t.Fatal("the picture would be see-through")
	}
}

// A window that takes its size from its content is drawn at that size: only what the
// shot asked for, or what the window fixes, is held.
func TestAShotOfAWindowThatSizesToItsContentLeavesThatSideFree(t *testing.T) {
	app := application.New(application.Options{Name: "Shot"})
	var sized application.WebviewWindowOptions
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{Width: 300, SizeToContent: true, Content: capturedOptions{&sized}})
	if free, fixed := sized.SizesToContent(); free || !fixed {
		t.Fatalf("the fixture's sides: width free %v, height free %v", free, fixed)
	}
	for _, tt := range []struct {
		name   string
		shot   uihost.Shot
		height int
	}{
		{name: "its content's height", height: 0},
		{name: "the height asked for", shot: uihost.Shot{Height: 150}, height: 150},
	} {
		t.Run(tt.name, func(t *testing.T) {
			options := WindowOptions{Window: sized}
			shotWindow(&options, tt.shot)
			window := options.Window
			if window.Width != 300 || window.MinWidth != 300 || window.MaxWidth != 300 {
				t.Fatalf("the width the window fixed moved: %d, %d to %d", window.Width, window.MinWidth, window.MaxWidth)
			}
			height := tt.height
			if height > 0 && runtime.GOOS == "windows" {
				height--
			}
			if window.MinHeight != height || window.MaxHeight != height {
				t.Fatalf("height limits %d to %d, want %d", window.MinHeight, window.MaxHeight, height)
			}
		})
	}
}

// A picture shows where motion ends, and what loads before it is taken.
func TestAShotWindowsViewHasNoMotion(t *testing.T) {
	options := WindowOptions{Window: application.WebviewWindowOptions{Width: 300, Height: 200}, NewView: func() (*View, error) {
		return &View{UI: fluidui.NewUI()}, nil
	}}
	shotWindow(&options, uihost.Shot{})
	view, err := options.NewView()
	if err != nil {
		t.Fatal(err)
	}
	defer view.UI.Close()
	if !view.UI.ReducedMotion {
		t.Fatal("the picture would catch an animation part of the way through")
	}
}

// Only the first window takes the picture: a second would write the same file and
// end the process, so the picture could be of either.
func TestOnlyTheFirstWindowTakesTheShot(t *testing.T) {
	shotTaker.Store(false)
	defer shotTaker.Store(false)
	if !claimShot() {
		t.Fatal("the first window did not take the picture")
	}
	if claimShot() {
		t.Fatal("a second window took the picture too")
	}
	options := WindowOptions{Window: application.WebviewWindowOptions{Name: "stats", Width: 260, Height: 120}}
	besideShot(&options)
	if window := options.Window; !window.Hidden || window.X != offScreen || window.Y != offScreen {
		t.Fatalf("a window beside the picture is shown: %+v", window)
	}
}
