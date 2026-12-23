//go:build !production

package window

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/png"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewtrace"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func buildMixedCheck(t *testing.T) string {
	t.Helper()
	if os.Getenv("WAILS_WINDOW_MCP_LIVE") == "" {
		t.Skip("set WAILS_WINDOW_MCP_LIVE=1 on a computer with a desktop")
	}
	binary := filepath.Join(t.TempDir(), "mixedcheck")
	build := exec.Command("go", "build", "-o", binary, "../../../internal/fluidui/wailsui/cmd/mixedcheck")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, output)
	}
	return binary
}

// syncBuffer is the application's output, read while it runs.
type syncBuffer struct {
	mu  sync.Mutex
	out bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.out.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.out.String()
}

// TestLiveWebAndGPUWindows runs one application with a web window, a GPU window, a
// hidden GPU window on a tray icon and a service, and drives it over MCP as an agent
// would. Words cross both ways between the web page and the GPU window, and a Keep save
// in progress when the application quits finishes before its OnShutdown runs.
//
//	WAILS_WINDOW_MCP_LIVE=1 go test ./pkg/fluidui/window -run TestLiveWebAndGPUWindows -v
func TestLiveWebAndGPUWindows(t *testing.T) {
	binary := buildMixedCheck(t)
	address := freeAddress(t)
	ctx, cancel := context.WithTimeout(t.Context(), 90*time.Second)
	defer cancel()
	var output syncBuffer
	app := exec.Command(binary)
	app.Env = append(os.Environ(), viewtrace.AutomationEnv+"="+address)
	app.Stdout, app.Stderr = &output, &output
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
		t.Logf("application output:\n%s", output.String())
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
	driver := connectDriver(t, ctx, address)
	var open struct {
		Windows []struct {
			ID    string `json:"id"`
			Title string `json:"title"`
		} `json:"windows"`
	}
	titled := func(title string) string {
		t.Helper()
		driver.decoded(ctx, "windows", nil, &open)
		for _, window := range open.Windows {
			if window.Title == title {
				return window.ID
			}
		}
		return ""
	}
	waitForTitle := func(title string, wanted bool) string {
		t.Helper()
		for {
			id := titled(title)
			if (id != "") == wanted {
				return id
			}
			if ctx.Err() != nil {
				t.Fatalf("waiting for window %q (%v): %+v", title, wanted, open)
			}
			time.Sleep(20 * time.Millisecond)
		}
	}
	driver.call(ctx, "select_window", map[string]any{"id": waitForTitle("Main", true)})
	waitForTitle("Tray", true) // automation sees every GPU window, shown or not

	widgets := waitForWidgets(t, ctx, driver, "the web page's word in the GPU window", func(widgets map[string]fluidui.WidgetInfo) bool {
		return widgets["message"].Text == "web is up" && widgets["ping"].Bounds.W > 0
	})
	driver.click(ctx, widgets["ping"])
	widgets = waitForWidgets(t, ctx, driver, "the answer from the web page", func(widgets map[string]fluidui.WidgetInfo) bool {
		return widgets["message"].Text == "pong from web"
	})

	driver.click(ctx, widgets["probe"])
	widgets = waitForWidgets(t, ctx, driver, "the probe", func(widgets map[string]fluidui.WidgetInfo) bool {
		return widgets["state"].Text != "idle"
	})
	if widgets["state"].Text != "probe ok" {
		t.Fatal(widgets["state"].Text)
	}
	if !strings.Contains(output.String(), "service started") {
		t.Fatal("the service did not start")
	}
	driver.call(ctx, "input", map[string]any{"events": []map[string]any{{"type": "key", "key": "f2"}}})
	waitForWidgets(t, ctx, driver, "the window's key binding", func(widgets map[string]fluidui.WidgetInfo) bool {
		return widgets["state"].Text == "key binding"
	})

	// A window that fails while others run leaves them running, and says so.
	driver.click(ctx, widgets["failing"])
	for !strings.Contains(output.String(), "the window's content returned no element") {
		if ctx.Err() != nil {
			t.Fatal("a failing window was not reported")
		}
		time.Sleep(20 * time.Millisecond)
	}

	driver.click(ctx, widgets["second"])
	driver.call(ctx, "select_window", map[string]any{"id": waitForTitle("Second", true)})
	waitForWidgets(t, ctx, driver, "the second window", func(widgets map[string]fluidui.WidgetInfo) bool {
		_, ok := widgets["hello"]
		return ok
	})
	driver.call(ctx, "close_window", nil)
	waitForTitle("Second", false)
	driver.call(ctx, "select_window", map[string]any{"id": waitForTitle("Main", true)})

	driver.click(ctx, waitForWidgets(t, ctx, driver, "the first window", func(widgets map[string]fluidui.WidgetInfo) bool {
		return widgets["quit"].Bounds.W > 0
	})["quit"])
	select {
	case err := <-exited:
		stopped = true
		if err != nil {
			t.Fatalf("the application ended with %v", err)
		}
	case <-ctx.Done():
		t.Fatal("Quit did not end the application")
	}
	said := output.String()
	kept, shutdown, later := strings.Index(said, "kept the last thing typed"), strings.Index(said, "application OnShutdown"), strings.Index(said, "later OnShutdown")
	if kept < 0 || shutdown < 0 || later < 0 || !(kept < shutdown && shutdown < later) {
		t.Fatalf("a save must finish before OnShutdown, which keeps its order: %d %d %d", kept, shutdown, later)
	}
	if !strings.Contains(said, "event: main focused") || !strings.Contains(said, "event: second closing") {
		t.Error("window events did not reach the GPU windows")
	}
}

// TestLiveAWindowThatCannotOpenInARunningApplication looks for the reason on stderr, with
// the application still running. Started from a desktop it also gets a dialog, which
// stderr being a pipe here leaves out.
func TestLiveAWindowThatCannotOpenInARunningApplication(t *testing.T) {
	binary := buildMixedCheck(t)
	address := freeAddress(t)
	ctx, cancel := context.WithTimeout(t.Context(), 60*time.Second)
	defer cancel()
	var output syncBuffer
	app := exec.CommandContext(ctx, binary)
	app.Env = append(os.Environ(), viewtrace.AutomationEnv+"="+address)
	app.Stdout, app.Stderr = &output, &output
	if err := app.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = app.Process.Kill()
		_ = app.Wait()
		t.Logf("application output:\n%s", output.String())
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
	driver := connectDriver(t, ctx, address)
	// The hidden window on the tray can start first, and a window that is not on
	// screen draws no frames for inspect to read.
	for selected := false; !selected; {
		var open struct {
			Windows []struct {
				ID    string `json:"id"`
				Title string `json:"title"`
			} `json:"windows"`
		}
		driver.decoded(ctx, "windows", nil, &open)
		for _, window := range open.Windows {
			if window.Title == "Main" {
				driver.call(ctx, "select_window", map[string]any{"id": window.ID})
				selected = true
			}
		}
		if ctx.Err() != nil {
			t.Fatal("the main window never started")
		}
		time.Sleep(20 * time.Millisecond)
	}
	widgets := waitForWidgets(t, ctx, driver, "the window", func(widgets map[string]fluidui.WidgetInfo) bool {
		return widgets["missing"].Bounds.W > 0
	})
	driver.click(ctx, widgets["missing"])
	for !strings.Contains(output.String(), `window "Late": unknown skin "chintz"`) {
		if ctx.Err() != nil {
			t.Fatal("a window that cannot open was not reported")
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// TestLiveViewsOpenWindows shows a view with Content, with its title and size from the
// view file, and has a button open another.
func TestLiveViewsOpenWindows(t *testing.T) {
	binary := buildMixedCheck(t)
	address := freeAddress(t)
	ctx, cancel := context.WithTimeout(t.Context(), 60*time.Second)
	defer cancel()
	var output syncBuffer
	app := exec.CommandContext(ctx, binary)
	app.Env = append(os.Environ(), viewtrace.AutomationEnv+"="+address, "MIXEDCHECK=views")
	app.Stdout, app.Stderr = &output, &output
	if err := app.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = app.Process.Kill()
		_ = app.Wait()
		t.Logf("application output:\n%s", output.String())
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
	driver := connectDriver(t, ctx, address)
	titles := func() map[string]string {
		var open struct {
			Windows []struct {
				ID    string `json:"id"`
				Title string `json:"title"`
			} `json:"windows"`
		}
		driver.decoded(ctx, "windows", nil, &open)
		found := map[string]string{}
		for _, window := range open.Windows {
			found[window.Title] = window.ID
		}
		return found
	}
	press := func() {
		t.Helper()
		widgets := waitForWidgets(t, ctx, driver, "the button", func(widgets map[string]fluidui.WidgetInfo) bool {
			for id, widget := range widgets {
				if strings.HasSuffix(id, "open") && widget.Bounds.W > 0 {
					return true
				}
			}
			return false
		})
		for id, widget := range widgets {
			if strings.HasSuffix(id, "open") {
				driver.click(ctx, widget)
				return
			}
		}
	}
	for titles()["Home"] == "" {
		if ctx.Err() != nil {
			t.Fatal("the view's title did not reach its window")
		}
		time.Sleep(20 * time.Millisecond)
	}
	press()
	for titles()["Settings"] == "" {
		if ctx.Err() != nil {
			t.Fatal("open:settings opened nothing")
		}
		time.Sleep(20 * time.Millisecond)
	}
	press()
	time.Sleep(500 * time.Millisecond)
	if open := titles(); len(open) != 2 {
		t.Fatalf("a view already showing should come forward: %v", open)
	}
}

// TestLiveWindowsOpenAtTheirContentsSize opens each kind of window that sizes to its
// content, and holds them to what a person would see: every frame ever drawn is the
// final size, nothing resized a window that was on screen, and the content ends exactly
// at the edge.
func TestLiveWindowsOpenAtTheirContentsSize(t *testing.T) {
	binary := buildMixedCheck(t)
	address := freeAddress(t)
	ctx, cancel := context.WithTimeout(t.Context(), 60*time.Second)
	defer cancel()
	var output syncBuffer
	app := exec.CommandContext(ctx, binary)
	app.Env = append(os.Environ(), viewtrace.AutomationEnv+"="+address, "MIXEDCHECK=fit")
	app.Stdout, app.Stderr = &output, &output
	if err := app.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = app.Process.Kill()
		_ = app.Wait()
		t.Logf("application output:\n%s", output.String())
	}()
	for !strings.Contains(output.String(), "frame Second 3 ") {
		if ctx.Err() != nil {
			t.Fatal("the windows never drew")
		}
		time.Sleep(20 * time.Millisecond)
	}
	said := output.String()
	frames := map[string]string{}
	for _, line := range strings.Split(said, "\n") {
		fields := strings.Fields(line)
		if len(fields) == 4 && fields[0] == "frame" {
			if first, seen := frames[fields[1]]; seen && first != fields[3] {
				t.Errorf("%s changed size between frames: %s then %s", fields[1], first, fields[3])
			}
			frames[fields[1]] = fields[3]
		}
		if strings.HasPrefix(line, "resized ") && strings.HasSuffix(line, "visible=true") {
			t.Errorf("a window resized on screen: %s", line)
		}
	}
	size := func(name string) (width, height int) {
		t.Helper()
		if _, err := fmt.Sscanf(frames[name], "%dx%d", &width, &height); err != nil {
			t.Fatalf("%s drew no frame: %v", name, err)
		}
		return width, height
	}
	if width, height := size("Form"); width == 800 || height == 600 || width > 600 || height > 400 {
		t.Errorf("Form opened at %dx%d", width, height)
	}
	if width, height := size("Wrapped"); width != 420 || height >= 400 {
		t.Errorf("Wrapped opened at %dx%d", width, height)
	}
	if width, height := size("Clamped"); width != 500 || height != 150 {
		t.Errorf("Clamped opened at %dx%d", width, height)
	}
	if width, height := size("Empty"); width != 800 || height != 600 {
		t.Errorf("Empty opened at %dx%d", width, height)
	}
	if _, height := size("Tall"); height < 300 || height > 2000 {
		t.Errorf("Tall opened at height %d", height)
	}
	if size("Hidden"); frames["Hidden"] != frames["Form"] || frames["Second"] != frames["Form"] {
		t.Errorf("the same content should be the same size: %v", frames)
	}

	if strings.Contains(said, "size view 320x") {
		t.Error("a view that sizes to its content should not open at its file's size")
	}
	driver := connectDriver(t, ctx, address)
	var open struct {
		Windows []struct {
			ID    string `json:"id"`
			Title string `json:"title"`
		} `json:"windows"`
	}
	driver.decoded(ctx, "windows", nil, &open)
	for _, window := range open.Windows {
		if window.Title != "Form" && window.Title != "Wrapped" {
			continue
		}
		driver.call(ctx, "select_window", map[string]any{"id": window.ID})
		widgets := driver.widgets(ctx)
		save := widgets["save"]
		_, height := size(window.Title)
		if bottom := save.Bounds.Y + save.Bounds.H + 24; bottom < float64(height)-1 || bottom > float64(height)+1 {
			t.Errorf("%s: the content ends at %v in a window %d high", window.Title, bottom, height)
		}
	}
}

// TestLiveTheFirstFrameIsTheFinishedOne compares the first frame a window drew, saved
// from its real framebuffer, with the same window thirty frames on.
func TestLiveTheFirstFrameIsTheFinishedOne(t *testing.T) {
	binary := buildMixedCheck(t)
	folder := t.TempDir()
	capture := func(frames string) image.Image {
		t.Helper()
		ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
		defer cancel()
		path := filepath.Join(folder, frames+".png")
		app := exec.CommandContext(ctx, binary)
		app.Env = append(os.Environ(), "MIXEDCHECK=fit", "MIXEDCHECK_CAPTURE="+path, "MIXEDCHECK_FRAMES="+frames)
		if output, err := app.CombinedOutput(); err != nil {
			t.Fatalf("%v\n%s", err, output)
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
		return picture
	}
	first, settled := capture("1"), capture("30")
	if first.Bounds() != settled.Bounds() {
		t.Fatalf("the first frame is %v and the thirtieth %v", first.Bounds(), settled.Bounds())
	}
	if size := first.Bounds().Size(); size.X >= 800 || size.Y >= 600 {
		t.Fatalf("the first frame is the default size: %v", size)
	}
	different := 0
	for y := first.Bounds().Min.Y; y < first.Bounds().Max.Y; y++ {
		for x := first.Bounds().Min.X; x < first.Bounds().Max.X; x++ {
			if first.At(x, y) != settled.At(x, y) {
				different++
			}
		}
	}
	if different > 0 {
		t.Logf("%d pixels of %d changed after the first frame", different, first.Bounds().Dx()*first.Bounds().Dy())
	}
	if float64(different) > 0.01*float64(first.Bounds().Dx()*first.Bounds().Dy()) {
		t.Fatalf("the window changed after it appeared: %d pixels", different)
	}
}

// TestLiveFailuresAreSeen runs an application that cannot show a window, each way that
// can happen, and looks for the reason where a person would.
func TestLiveFailuresAreSeen(t *testing.T) {
	binary := buildMixedCheck(t)
	for _, test := range []struct {
		mode, says string
		status     int
	}{
		{"bad skin", `unknown skin "chintz"`, 2},
		{"no content", "needs Content", 2},
		{"no element", "the window's content returned no element", 1},
		{"dies", "the window died", 1}, // after it started, with no other window to fall back on
	} {
		t.Run(test.mode, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
			defer cancel()
			app := exec.CommandContext(ctx, binary)
			app.Env = append(os.Environ(), "MIXEDCHECK="+test.mode)
			output, err := app.CombinedOutput()
			if !strings.Contains(string(output), test.says) || app.ProcessState.ExitCode() != test.status {
				t.Fatalf("status %d (%v), output:\n%s", app.ProcessState.ExitCode(), err, output)
			}
		})
	}
	t.Run("switched off", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
		defer cancel()
		app := exec.CommandContext(ctx, binary)
		app.Env = append(os.Environ(), "MIXEDCHECK=no element", "WAILS_EXP_FLUIDUI=0")
		output, err := app.CombinedOutput()
		if !strings.Contains(string(output), ErrDisabled.Error()) || app.ProcessState.ExitCode() != 2 {
			t.Fatalf("status %d (%v), output:\n%s", app.ProcessState.ExitCode(), err, output)
		}
	})
}
