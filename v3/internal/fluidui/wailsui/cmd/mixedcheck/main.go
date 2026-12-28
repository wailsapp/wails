// Command mixedcheck is a Wails application with web and GPU windows side by side, as
// any application may be. TestLiveWebAndGPUWindows in pkg/fluidui/window drives it over
// WAILS_FLUIDUI_MCP. MIXEDCHECK names a way for it to fail instead.
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"testing/fstest"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/stage"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

const page = `<!doctype html><title>Web</title><p id="said">web window</p>
<script type="module">
import { Events } from "/wails/runtime.js";
Events.On("gpu:ping", () => Events.Emit("web:pong", "pong from web"));
Events.Emit("web:ready", "web is up");
</script>`

// aView has a button that opens the other view, by name.
const aView = `{
  "version": 1, "requires": ["wails.native-views/1"], "name": "TITLE",
  "theme": {"family": "borealis", "mode": "light"},
  "windows": [{"id": "main", "name": "TITLE", "title": "TITLE", "width": 320, "height": 240,
    "root": {"id": "page", "type": "page", "children": [
      {"id": "open", "type": "button", "props": {"label": "Open"}, "events": {"click": "open:OTHER"}}
    ]}}]}`

func viewFile(title, other string) *fstest.MapFile {
	return &fstest.MapFile{Data: []byte(strings.NewReplacer("TITLE", title, "OTHER", other).Replace(aView))}
}

// service proves that services start as they do for a web application.
type service struct{}

func (*service) ServiceStartup(context.Context, application.ServiceOptions) error {
	fmt.Println("service started")
	return nil
}

func (*service) Greet() string { return "hello" }

func main() {
	app := application.New(application.Options{
		Name: "Mixed",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
		Assets: application.AssetOptions{Handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "text/html")
			fmt.Fprint(w, page)
		})},
		Services:   []application.Service{application.NewService(&service{})},
		OnShutdown: func() { fmt.Println("application OnShutdown") },
	})
	app.OnShutdown(func() { fmt.Println("later OnShutdown") })
	mode := os.Getenv("MIXEDCHECK")
	if strings.HasPrefix(mode, "style:") {
		style(app, strings.TrimPrefix(mode, "style:"))
		run(app)
		return
	}
	if mode == "plain" || mode == "sized" || mode == "web" {
		// One window, for a screen recording of how it arrives.
		time.AfterFunc(5*time.Second, app.Quit)
		switch mode {
		case "plain":
			app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{Title: "Plain", Width: 500, Height: 300, Content: window.Content(form)})
		case "sized":
			app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{Title: "Sized", SizeToContent: true, Content: window.Content(form)})
		case "web":
			app.Window.NewWithOptions(application.WebviewWindowOptions{Title: "Web", Width: 500, Height: 300, URL: "/"})
		}
		run(app)
		return
	}
	switch mode {
	case "fit":
		fit(app)
		run(app)
		return
	case "views":
		files := fstest.MapFS{"home.view.json": viewFile("Home", "settings"), "settings.view.json": viewFile("Settings", "home")}
		page, err := view.LoadView(files, "home.view.json", view.NewBindings())
		if err != nil {
			log.Fatal(err)
		}
		app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{Content: view.Content(page, view.OnError(func(err error) { log.Print(err) }))})
		run(app)
		return
	case "bad skin":
		app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{Title: "Bad", Content: window.Content(content, window.Skin("chintz"))})
		run(app)
		return
	case "no element":
		app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{Title: "Empty", Content: window.Content(func() fluidui.Element { return fluidui.Element{} })})
		run(app)
		return
	case "dies":
		dies := app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{Title: "Dies", Width: 300, Height: 200, Content: window.Content(content, window.WithView(func(v *window.View) {
			v.Layout = func(width, _ int) error {
				if width > 300 {
					return errors.New("the window died")
				}
				return nil
			}
		}))})
		time.AfterFunc(time.Second, func() { dies.SetSize(500, 400) })
		run(app)
		return
	case "no content":
		app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{Title: "None"})
		run(app)
		return
	}

	message, state := fluidui.NewProperty("waiting"), fluidui.NewProperty("idle")
	web := app.Window.NewWithOptions(application.WebviewWindowOptions{Name: "web", Title: "Web", Width: 320, Height: 200, URL: "/"})
	draft := fluidui.NewProperty("")
	fluidui.Keep(draft, func(value string) error {
		time.Sleep(800 * time.Millisecond)
		fmt.Println("kept", value)
		return nil
	})

	menu := app.Menu.New()
	menu.AddRole(application.AppMenu)
	menu.AddSubmenu("File").Add("Say").OnClick(func(*application.Context) { state.Set("menu clicked") })
	app.Menu.Set(menu)

	tray := app.SystemTray.New()
	tray.SetLabel("Mixed")
	var main *application.WebviewWindow
	main = app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Name: "main", Title: "Main", Width: 420, Height: 420, MinWidth: 300, MinHeight: 300, UseApplicationMenu: true,
		KeyBindings: map[string]func(application.Window){"F2": func(application.Window) { state.Set("key binding") }},
		Content: window.Content(func() fluidui.Element {
			return fluidui.FlexColumn(
				fluidui.Text("").ID("message").BindText(message),
				fluidui.Text("").ID("state").BindText(state),
				fluidui.Button("Ping").ID("ping").OnClick(func() { app.Event.Emit("gpu:ping") }),
				fluidui.Button("Probe").ID("probe").Do(func() error {
					state.Set(probe(app, main, web, tray))
					return nil
				}),
				fluidui.Button("Second window").ID("second").Do(func() error {
					second := app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{Name: "second", Title: "Second", Width: 300, Height: 200, Content: window.Content(content)})
					second.OnWindowEvent(events.Common.WindowClosing, func(*application.WindowEvent) { fmt.Println("event: second closing") })
					return nil
				}),
				fluidui.Button("A window that cannot open").ID("missing").Do(func() error {
					state.Set("opening a bad window")
					app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{Title: "Late", Content: window.Content(content, window.Skin("chintz"))})
					return nil
				}),
				fluidui.Button("A window with no content").ID("failing").Do(func() error {
					app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{Title: "Failing", Content: window.Content(func() fluidui.Element { return fluidui.Element{} })})
					return nil
				}),
				fluidui.Button("A dialog").ID("dialog").Do(func() error {
					go app.Dialog.Info().SetTitle("Over a GPU window").SetMessage("Attached").AttachToWindow(main).Show()
					return nil
				}),
				fluidui.Button("Quit").ID("quit").Do(func() error {
					draft.Set("the last thing typed")
					app.Quit()
					return nil
				}),
			).ID("root").Padding(16).Gap(6)
		}),
	})
	main.OnWindowEvent(events.Common.WindowFocus, func(*application.WindowEvent) { fmt.Println("event: main focused") })
	app.Event.On("web:ready", func(event *application.CustomEvent) { message.Set(fmt.Sprint(event.Data)) })
	app.Event.On("web:pong", func(event *application.CustomEvent) { message.Set(fmt.Sprint(event.Data)) })

	tray.AttachWindow(app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{Name: "tray", Title: "Tray", Width: 200, Height: 120, Hidden: true, HideOnEscape: true, Content: window.Content(content)}))
	run(app)
}

func content() fluidui.Element { return fluidui.Text("Hello").ID("hello") }

// styles is each look a GPU window can ask for, one at a time.
var styles = map[string]application.FluidUIWindowOptions{
	"solid":       {},
	"transparent": {BackgroundType: application.BackgroundTypeTransparent, Mac: application.MacWindow{Backdrop: application.MacBackdropTransparent}},
	"translucent": {BackgroundType: application.BackgroundTypeTranslucent, Mac: application.MacWindow{Backdrop: application.MacBackdropTranslucent}},
	"liquidglass": {Mac: application.MacWindow{Backdrop: application.MacBackdropLiquidGlass}},
	"frameless":   {Frameless: true},
	"rounded":     {Frameless: true, Mac: application.MacWindow{CornerRadius: 24}},
	"hiddeninset": {Mac: application.MacWindow{TitleBar: application.MacTitleBarHiddenInset}},
	"hidden":      {Mac: application.MacWindow{TitleBar: application.MacTitleBarHidden, InvisibleTitleBarHeight: 40}},
	"dark":        {Mac: application.MacWindow{Appearance: application.NSAppearanceNameDarkAqua}},
	"panel":       {Mac: application.MacWindow{WindowClass: application.MacWindowClassPanel, PanelPreferences: application.MacPanelPreferences{FloatingPanel: true}}},
	"floating":    {Mac: application.MacWindow{WindowLevel: application.MacWindowLevelFloating}},
	"noshadow":    {Mac: application.MacWindow{DisableShadow: true}},
}

// style opens one look, with a handle, some text and a control, and says what the
// window became, so that a test can hold the option to it.
func style(app *application.App, name string) {
	options, ok := styles[name]
	if !ok {
		log.Fatal("no style ", name)
	}
	status := fluidui.NewProperty("waiting")
	options.Name, options.Title, options.Width, options.Height = "main", "Style "+name, 500, 300
	options.EnableFileDrop = true
	options.Content = window.Content(func() fluidui.Element {
		return fluidui.FlexColumn(
			fluidui.FlexRow(fluidui.Text("Drag here").ID("grip"), fluidui.Button("Inside the handle").ID("inside").Variant(fluidui.Outline)).ID("handle").Height(fluidui.Px(48)).Gap(12).WindowDrag(),
			fluidui.Text("The quick brown fox").ID("title").FontSize(24).Weight(600),
			fluidui.Text("").ID("status").BindText(status),
			fluidui.FlexRow(fluidui.Text("Drop files here").ID("droptext")).ID("drop").Padding(16).OnFileDrop(func(paths []string) error {
				status.Set("element got " + strings.Join(paths, ","))
				return nil
			}),
		).ID("root").Padding(24).Gap(12)
	})
	win := app.Window.NewFluidUIWindow(options)
	win.OnWindowEvent(events.Common.WindowFilesDropped, func(event *application.WindowEvent) {
		fmt.Println("dropped", event.Context().DroppedFiles(), "on", event.Context().DropTargetDetails().ElementID)
	})
	time.AfterFunc(1500*time.Millisecond, func() { fmt.Println("described", describeWindow(win)) })
	if seconds := os.Getenv("MIXEDCHECK_SECONDS"); seconds != "" {
		duration, err := strconv.Atoi(seconds)
		if err != nil {
			log.Fatal(err)
		}
		time.AfterFunc(time.Duration(duration)*time.Second, app.Quit)
	}
}

const prose = "The quick brown fox jumps over the lazy dog, and then the dog gets up and does it back, three times over, until the fox has had enough of it."

// tall is more than any screen has room for.
func tall() fluidui.Element {
	rows := make([]fluidui.Element, 60)
	for i := range rows {
		rows[i] = fluidui.Button("Row").ID(fmt.Sprint("row-", i))
	}
	return fluidui.FlexColumn(rows...).ID("root").Padding(16).Gap(12)
}

func form() fluidui.Element {
	return fluidui.FlexColumn(
		fluidui.Text("Sized to fit").ID("title").FontSize(24).Weight(600),
		fluidui.Input().ID("name").Placeholder("Your name").Fluid(),
		fluidui.Button("Save").ID("save"),
	).ID("root").Padding(24).Gap(12)
}

func wrapped() fluidui.Element {
	return fluidui.FlexColumn(
		fluidui.NewTypography(prose, fluidui.TypographyProps{Style: fluidui.Paragraph}).ID("text"),
		fluidui.Button("Save").ID("save"),
	).ID("root").Padding(24).Gap(12)
}

// fit opens each kind of window that sizes to its content, and logs each frame's size
// and each resize, so the test can see what a person would.
func fit(app *application.App) {
	logged := func(name string) window.Option {
		frames := 0
		return window.WithView(func(v *window.View) {
			v.Host(uihost.Key{}).FrameObserver = func(frame stage.FrameMetrics) {
				if frames++; frames <= 3 {
					fmt.Printf("frame %s %d %dx%d\n", name, frames, frame.Width, frame.Height)
				}
			}
		})
	}
	watch := func(name string, win *application.WebviewWindow) *application.WebviewWindow {
		win.OnWindowEvent(events.Common.WindowDidResize, func(*application.WindowEvent) {
			fmt.Printf("resized %s visible=%v\n", name, win.IsVisible())
		})
		return win
	}
	capture := os.Getenv("MIXEDCHECK_CAPTURE")
	if capture != "" {
		frames, err := strconv.Atoi(os.Getenv("MIXEDCHECK_FRAMES"))
		if err != nil {
			log.Fatal(err)
		}
		app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{Name: "first", Title: "First", SizeToContent: true, Content: window.Content(form, window.Capture(uihost.Key{}, frames, capture))})
		return
	}
	watch("Form", app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{Name: "form", Title: "Form", SizeToContent: true, Content: window.Content(form, logged("Form"))}))
	watch("Wrapped", app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{Name: "wrapped", Title: "Wrapped", Width: 420, SizeToContent: true, Content: window.Content(wrapped, logged("Wrapped"))}))
	watch("Clamped", app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{Name: "clamped", Title: "Clamped", MinWidth: 500, MaxHeight: 150, SizeToContent: true, Content: window.Content(form, logged("Clamped"))}))
	watch("Empty", app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{Name: "empty", Title: "Empty", SizeToContent: true, Content: window.Content(func() fluidui.Element {
		return fluidui.FlexColumn(fluidui.FlexRow().ID("spare").Grow(1)).ID("root").Grow(1)
	}, logged("Empty"))}))
	watch("Tall", app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{Name: "tall", Title: "Tall", SizeToContent: true, Content: window.Content(tall, logged("Tall"))}))
	hidden := watch("Hidden", app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{Name: "hidden", Title: "Hidden", Hidden: true, SizeToContent: true, Content: window.Content(form, logged("Hidden"))}))
	time.AfterFunc(1500*time.Millisecond, func() { hidden.Show() })
	page, err := view.LoadView(fstest.MapFS{"home.view.json": viewFile("Home", "home")}, "home.view.json", view.NewBindings())
	if err != nil {
		log.Fatal(err)
	}
	watch("View", app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{Name: "view", Title: "View", SizeToContent: true, Content: view.Content(page)}))
	app.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(*application.ApplicationEvent) {
		time.AfterFunc(2500*time.Millisecond, func() {
			for _, win := range app.Window.GetAll() {
				width, height := win.Size()
				fmt.Printf("size %s %dx%d\n", win.Name(), width, height)
			}
			second := watch("Second", app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{Name: "second", Title: "Second", SizeToContent: true, Content: window.Content(form, logged("Second"))}))
			_ = second
		})
	})
}

func run(app *application.App) {
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "app.Run:", err)
		os.Exit(2)
	}
	log.Print("app.Run returned")
}

// probe calls everything a Wails window offers that a GPU window could get wrong, and
// says what was not as it should be.
func probe(app *application.App, main, web *application.WebviewWindow, tray *application.SystemTray) string {
	var wrong []string
	check := func(what string, right bool) {
		if !right {
			wrong = append(wrong, what)
		}
	}
	// What goes through the window server takes effect a moment later.
	eventually := func(what string, right func() bool) {
		for start := time.Now(); !right() && time.Since(start) < 3*time.Second; {
			time.Sleep(10 * time.Millisecond)
		}
		check(what, right())
	}
	found, ok := app.Window.GetByName("main")
	check("GetByName", ok && found == application.Window(main))
	found, ok = app.Window.GetByID(main.ID())
	check("GetByID", ok && found == application.Window(main))
	// Whichever window has the keyboard is current, and the system says when it moves.
	main.Focus()
	eventually("Current", func() bool { return app.Window.Current() == application.Window(main) })
	kinds := map[string]bool{}
	for _, window := range app.Window.GetAll() {
		kinds[window.Name()] = true
	}
	check("GetAll", kinds["main"] && kinds["web"] && kinds["tray"])

	var window application.Window = main
	window.ExecJS("1")
	window.SetURL("https://wails.io")
	window.SetHTML("<p>")
	window.Reload()
	window.ForceReload()
	window.OpenDevTools()
	window.SetZoom(2)
	window.ZoomIn()
	window.ZoomOut()
	window.ZoomReset()
	check("GetZoom", window.GetZoom() == 1)
	check("Print", window.Print() != nil)

	window.SetTitle("Main, renamed")
	check("Name", window.Name() == "main")
	window.SetSize(440, 430)
	width, height := window.Size()
	check("Size", width >= 440 && height >= 430)
	window.SetMinSize(300, 300)
	window.SetAlwaysOnTop(true)
	window.SetAlwaysOnTop(false)
	window.SetBackgroundColour(application.NewRGBA(10, 20, 30, 255))
	window.SetContentProtection(false)
	window.Center()
	window.SetIgnoreMouseEvents(false)
	window.SetResizable(true)
	check("Resizable", window.Resizable())
	check("Screen", func() bool { screen, err := window.GetScreen(); return err == nil && screen != nil }())
	check("NativeWindow", window.NativeWindow() != nil)
	window.EmitEvent("from:window", "data")
	window.Minimise()
	window.UnMinimise()
	window.Maximise()
	window.UnMaximise()
	window.Hide()
	eventually("Hidden", func() bool { return !window.IsVisible() })
	window.Show()
	window.Focus()
	eventually("Shown", window.IsVisible)
	window.Flash(false)
	window.SetEnabled(true)
	window.Restore()

	attached, _ := app.Window.GetByName("tray")
	tray.ShowWindow()
	eventually("tray shows its window", attached.IsVisible)
	tray.HideWindow()
	main.Focus()

	web.SetTitle("Web, renamed")
	check("web zoom", web.GetZoom() > 0)
	if len(wrong) > 0 {
		return "wrong: " + strings.Join(wrong, ", ")
	}
	return "probe ok"
}
