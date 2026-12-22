//go:build !production

package window

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/wailsapp/wails/v3/internal/fluidui/automation"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewtrace"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// mcpDriver is what an agent has: a connection, and the tools on it.
type mcpDriver struct {
	t      *testing.T
	client *mcp.ClientSession
}

func connectDriver(t *testing.T, ctx context.Context, address string) *mcpDriver {
	t.Helper()
	client, err := mcp.NewClient(&mcp.Implementation{Name: "window-automation-test", Version: "1"}, nil).Connect(ctx,
		&mcp.StreamableClientTransport{Endpoint: "http://" + address + "/mcp"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = client.Close() })
	return &mcpDriver{t, client}
}

func (d *mcpDriver) call(ctx context.Context, name string, arguments map[string]any) *mcp.CallToolResult {
	d.t.Helper()
	if arguments == nil {
		arguments = map[string]any{}
	}
	result, err := d.client.CallTool(ctx, &mcp.CallToolParams{Name: name, Arguments: arguments})
	if err != nil {
		d.t.Fatalf("%s: %v", name, err)
	}
	if result.IsError {
		d.t.Fatalf("%s: %s", name, result.Content[0].(*mcp.TextContent).Text)
	}
	return result
}

func (d *mcpDriver) decoded(ctx context.Context, name string, arguments map[string]any, into any) {
	d.t.Helper()
	text := d.call(ctx, name, arguments).Content[0].(*mcp.TextContent).Text
	if err := json.Unmarshal([]byte(text), into); err != nil {
		d.t.Fatal(err)
	}
}

func (d *mcpDriver) widgets(ctx context.Context) map[string]fluidui.WidgetInfo {
	d.t.Helper()
	var seen struct {
		Widgets []fluidui.WidgetInfo `json:"widgets"`
	}
	d.decoded(ctx, "inspect", nil, &seen)
	found := map[string]fluidui.WidgetInfo{}
	for _, widget := range seen.Widgets {
		found[widget.ID] = widget
	}
	return found
}

func (d *mcpDriver) click(ctx context.Context, widget fluidui.WidgetInfo) {
	d.t.Helper()
	x, y := widget.Bounds.X+widget.Bounds.W/2, widget.Bounds.Y+widget.Bounds.H/2
	d.call(ctx, "input", map[string]any{"events": []map[string]any{{"type": "move", "x": x, "y": y}, {"type": "click", "x": x, "y": y}}})
}

func (d *mcpDriver) typed(ctx context.Context, text string) {
	d.t.Helper()
	d.call(ctx, "input", map[string]any{"events": []map[string]any{{"type": "text", "text": text}}})
}

// screenshot returns the picture, from the reply and from the capture resource.
func (d *mcpDriver) screenshot(ctx context.Context) []byte {
	d.t.Helper()
	var pixels []byte
	for _, content := range d.call(ctx, "screenshot", nil).Content {
		switch content := content.(type) {
		case *mcp.ImageContent:
			pixels = content.Data
		case *mcp.ResourceLink:
			read, err := d.client.ReadResource(ctx, &mcp.ReadResourceParams{URI: content.URI})
			if err != nil {
				d.t.Fatal(err)
			}
			if !bytes.Equal(read.Contents[0].Blob, pixels) {
				d.t.Fatal("the capture resource is not the picture")
			}
		}
	}
	if _, err := png.Decode(bytes.NewReader(pixels)); err != nil {
		d.t.Fatalf("no picture: %v", err)
	}
	return pixels
}

func (d *mcpDriver) trace(ctx context.Context) []viewtrace.Record {
	d.t.Helper()
	var page viewtrace.Page
	d.decoded(ctx, "view_trace", nil, &page)
	return page.Records
}

func waitForWidgets(t *testing.T, ctx context.Context, driver *mcpDriver, what string, ready func(map[string]fluidui.WidgetInfo) bool) map[string]fluidui.WidgetInfo {
	t.Helper()
	for {
		widgets := driver.widgets(ctx)
		if ready(widgets) {
			return widgets
		}
		if ctx.Err() != nil {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func recordOf(records []viewtrace.Record, match func(viewtrace.Record) bool) bool {
	for _, record := range records {
		if match(record) {
			return true
		}
	}
	return false
}

// renderLoop is what the native host does with a window's automation.
func renderLoop(t *testing.T, view *View) {
	t.Helper()
	viewport := fluidui.Rect{W: 600, H: 400}
	view.UI.Viewport = viewport
	host := view.host.Automation
	stop, done := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(done)
		for {
			select {
			case <-stop:
				return
			case <-time.After(time.Millisecond):
			}
			if err := view.UI.Layout(viewport); err != nil {
				t.Error(err)
				return
			}
			host.Update(view.UI)
			view.UI.Flush()
			if now := time.Now(); host.NeedsFrame(now) {
				pixels := image.NewRGBA(image.Rect(0, 0, 4, 4))
				pixels.Set(1, 1, color.NRGBA{R: 200, A: 255})
				host.Capture(pixels, now)
			}
		}
	}()
	t.Cleanup(func() { close(stop); <-done })
}

// TestAGoBuiltWindowIsDrivenOverMCP does everything an agent does with a window from
// window.Content, through the same startAutomation a native window uses. No GPU is
// involved: TestLiveGoBuiltWindow does this to a real window.
func TestAGoBuiltWindowIsDrivenOverMCP(t *testing.T) {
	recording := viewtrace.NewSession(viewtrace.SessionCapacity)
	t.Cleanup(viewtrace.Use(recording))
	t.Setenv(viewtrace.AutomationEnv, "127.0.0.1:0")
	saved := fluidui.NewProperty("")
	title := fluidui.NewProperty("").Named("title")
	view, err := newContentView(func() fluidui.Element {
		secret := fluidui.Input().ID("secret").BindValue(fluidui.NewProperty("hidden"))
		secret.Widget.Password = true
		return fluidui.FlexColumn(
			fluidui.Input().ID("title-input").BindValue(title),
			fluidui.Button("Save").ID("save").DoWith(fluidui.With[string](title, func(value string) error {
				saved.Set(value)
				return nil
			})),
			secret,
		).ID("root").Padding(16).Gap(8)
	}, collect(nil))
	if err != nil {
		t.Fatal(err)
	}
	stop := view.startAutomation("Notes", nil)
	t.Cleanup(stop)
	if view.host.Automation == nil {
		t.Fatal("no automation with the address set")
	}
	renderLoop(t, view)
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	driver := connectDriver(t, ctx, automated.Address().String())

	tools, err := driver.client.ListTools(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	offered := map[string]bool{}
	for _, tool := range tools.Tools {
		offered[tool.Name] = true
	}
	for _, name := range []string{"inspect", "screenshot", "input", "add_components", "replace_components", "start_video", "stop_video", "close_window", "view_trace", "windows", "select_window"} {
		if !offered[name] {
			t.Errorf("no %s tool", name)
		}
	}

	var open struct {
		Windows []struct {
			Title string `json:"title"`
		} `json:"windows"`
	}
	driver.decoded(ctx, "windows", nil, &open)
	if len(open.Windows) != 1 || open.Windows[0].Title != "Notes" {
		t.Fatalf("%+v", open)
	}

	widgets := waitForWidgets(t, ctx, driver, "a laid-out tree", func(widgets map[string]fluidui.WidgetInfo) bool {
		return widgets["save"].Bounds.W > 0
	})
	for _, id := range []string{"root", "title-input", "save", "secret"} {
		if _, ok := widgets[id]; !ok {
			t.Fatalf("inspect does not show the element's own ID %q", id)
		}
	}
	if widgets["secret"].Text == "hidden" {
		t.Fatal("inspect showed a password")
	}

	driver.click(ctx, widgets["title-input"])
	driver.typed(ctx, "First")
	waitForWidgets(t, ctx, driver, "the typed text", func(widgets map[string]fluidui.WidgetInfo) bool {
		return widgets["title-input"].Text == "First"
	})
	if title.Get() != "First" {
		t.Fatalf("the binding holds %q", title.Get())
	}
	driver.click(ctx, widgets["save"])
	for saved.Get() != "First" {
		if ctx.Err() != nil {
			t.Fatalf("the button's action did not run: saved %q", saved.Get())
		}
		time.Sleep(time.Millisecond)
	}
	driver.screenshot(ctx)

	records := driver.trace(ctx)
	if !recordOf(records, func(r viewtrace.Record) bool {
		return r.Kind == viewtrace.KindEvent && r.Node == "save" && r.Event == "click"
	}) {
		t.Fatalf("no click recorded: %+v", records)
	}
	if !recordOf(records, func(r viewtrace.Record) bool {
		return r.Kind == viewtrace.KindProperty && r.Name == "title" && r.After != nil && r.After.Data == "First"
	}) {
		t.Fatalf("no change of the bound property recorded: %+v", records)
	}
}

func TestAutomationStaysOffUnlessAskedAndLoopback(t *testing.T) {
	plain := func() *View {
		view, err := newContentView(content, collect(nil))
		if err != nil {
			t.Fatal(err)
		}
		return view
	}
	t.Setenv(viewtrace.AutomationEnv, "")
	off := plain()
	off.startAutomation("", nil)()
	if off.host.Automation != nil {
		t.Fatal("automation with no address")
	}
	t.Setenv(viewtrace.AutomationEnv, "0.0.0.0:0")
	wide := plain()
	wide.startAutomation("", nil)()
	if wide.host.Automation != nil || automated.Address() != nil {
		t.Fatal("automation on an address other computers can reach")
	}
	t.Setenv(viewtrace.AutomationEnv, "127.0.0.1:0")
	for _, env := range (uihost.Shot{Path: filepath.Join(t.TempDir(), "shot.png")}).Environment() {
		name, value, _ := strings.Cut(env, "=")
		t.Setenv(name, value)
	}
	shot := plain()
	shot.startAutomation("", nil)()
	if shot.host.Automation != nil {
		t.Fatal("wails3 shot should not serve anything")
	}
}

func TestAViewsOwnAutomationIsLeftAlone(t *testing.T) {
	t.Setenv(viewtrace.AutomationEnv, "127.0.0.1:0")
	session, err := automation.NewSession(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = session.Close() })
	view, err := newContentView(content, collect(nil))
	if err != nil {
		t.Fatal(err)
	}
	view.host.Automation = session
	view.startAutomation("", nil)()
	if view.host.Automation != session || automated.Address() != nil {
		t.Fatal("a tool that set up its own automation was replaced")
	}
}

func freeAddress(t *testing.T) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	return listener.Addr().String()
}

// TestLiveGoBuiltWindow drives the Notes example in a real window, on the GPU, from
// an MCP client in another process. It opens a window, so it runs only when asked:
//
//	WAILS_WINDOW_MCP_LIVE=1 go test ./pkg/fluidui/window -run TestLiveGoBuiltWindow -v
//
// WAILS_WINDOW_MCP_ARTIFACTS names a folder for its screenshots.
func TestLiveGoBuiltWindow(t *testing.T) {
	if os.Getenv("WAILS_WINDOW_MCP_LIVE") == "" {
		t.Skip("set WAILS_WINDOW_MCP_LIVE=1 on a computer with a desktop")
	}
	home := t.TempDir()
	binary := filepath.Join(t.TempDir(), "notes")
	build := exec.Command("go", "build", "-o", binary, "../../../internal/fluidui/examples/notes")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, output)
	}
	address := freeAddress(t)
	ctx, cancel := context.WithTimeout(t.Context(), 60*time.Second)
	defer cancel()
	var log bytes.Buffer
	app := exec.Command(binary)
	app.Env = append(os.Environ(), "HOME="+home, "XDG_CONFIG_HOME="+home, viewtrace.AutomationEnv+"="+address)
	app.Stdout, app.Stderr = &log, &log
	if err := app.Start(); err != nil {
		t.Fatal(err)
	}
	exited := make(chan error, 1)
	go func() { exited <- app.Wait() }()
	stopped := false
	defer func() {
		if !stopped {
			_ = app.Process.Kill()
			<-exited
		}
		t.Logf("application output:\n%s", log.String())
	}()
	for {
		response, err := http.Get("http://" + address + "/mcp")
		if err == nil {
			response.Body.Close()
			break
		}
		if ctx.Err() != nil {
			t.Fatalf("the application never served %s: %v", address, err)
		}
		time.Sleep(50 * time.Millisecond)
	}
	for !strings.Contains(log.String(), "View automation: http://"+address+"/mcp") {
		if ctx.Err() != nil {
			t.Fatalf("the application did not say where it serves:\n%s", log.String())
		}
		time.Sleep(50 * time.Millisecond)
	}
	driver := connectDriver(t, ctx, address)
	picture := func(name string) {
		t.Helper()
		pixels := driver.screenshot(ctx)
		decoded, err := png.Decode(bytes.NewReader(pixels))
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("%s: %v", name, decoded.Bounds())
		if folder := os.Getenv("WAILS_WINDOW_MCP_ARTIFACTS"); folder != "" {
			if err := os.WriteFile(filepath.Join(folder, name+".png"), pixels, 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}

	widgets := waitForWidgets(t, ctx, driver, "the first window", func(widgets map[string]fluidui.WidgetInfo) bool {
		return widgets["new"].Bounds.W > 0
	})
	// Only what the example names: everything else is named by its place.
	for _, id := range []string{"new", "notes", "count", "note", "title-input", "body-input", "save", "delete"} {
		if _, ok := widgets[id]; !ok {
			t.Errorf("inspect does not show %q", id)
		}
	}
	if !widgets["title-input"].Hidden {
		t.Error("the form should be hidden until there is a note")
	}
	picture("1-started")

	driver.click(ctx, widgets["new"])
	widgets = waitForWidgets(t, ctx, driver, "the form", func(widgets map[string]fluidui.WidgetInfo) bool {
		return !widgets["title-input"].Hidden && widgets["title-input"].Bounds.W > 0
	})
	driver.click(ctx, widgets["title-input"])
	driver.typed(ctx, "Written over MCP")
	widgets = waitForWidgets(t, ctx, driver, "the typed title", func(widgets map[string]fluidui.WidgetInfo) bool {
		return widgets["title-input"].Text == "Written over MCP" && widgets["title-input"].Focused
	})
	picture("2-typed")

	driver.click(ctx, widgets["save"])
	waitForWidgets(t, ctx, driver, "the note in the list", func(widgets map[string]fluidui.WidgetInfo) bool {
		for id, widget := range widgets {
			// A row is found by what it shows; its parts are named by their place in it.
			if strings.HasPrefix(id, "notes:row:") && !widget.Hidden && widget.Text == "Written over MCP" {
				return widgets["count"].Text == "1 note"
			}
		}
		return false
	})
	picture("3-saved")

	records := driver.trace(ctx)
	for _, want := range []struct {
		what  string
		match func(viewtrace.Record) bool
	}{
		{"the click on New note", func(r viewtrace.Record) bool {
			return r.Kind == viewtrace.KindEvent && r.Node == "new" && r.Event == "click"
		}},
		{"the typing", func(r viewtrace.Record) bool {
			return r.Kind == viewtrace.KindEvent && r.Node == "title-input" && r.Event == "change"
		}},
		{"the form's save", func(r viewtrace.Record) bool {
			return r.Kind == viewtrace.KindAction && r.Name == "note" && r.Phase == viewtrace.PhaseEnd && r.Error == ""
		}},
	} {
		if !recordOf(records, want.match) {
			t.Errorf("the recording has no %s: %+v", want.what, records)
		}
	}
	t.Logf("view_trace returned %d records", len(records))

	driver.call(ctx, "close_window", nil)
	select {
	case err := <-exited:
		stopped = true
		if err != nil {
			t.Errorf("the application ended with %v", err)
		}
	case <-ctx.Done():
		t.Error("close_window did not end the application")
	}
}
