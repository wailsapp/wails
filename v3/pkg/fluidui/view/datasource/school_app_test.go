package datasource_test

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewtrace"
	"github.com/wailsapp/wails/v3/internal/hangguard"
	"github.com/wailsapp/wails/v3/internal/viewgen"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// schoolMain is the school app's main.go: a window of the school view, as wails3
// init writes one, with nothing of the data in Go.
const schoolMain = `package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view"

	"school/views"
)

func main() {
	bindings := view.NewBindings()
	views.Register(bindings)
	page, err := view.LoadView(views.Files, "school.view.json", bindings)
	if err != nil {
		log.Fatal(err)
	}
	app := application.New(application.Options{
		Name: "School",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Content: view.Content(page, view.OnError(func(err error) { log.Print(err) })),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
`

// TestTheSchoolAppBuildsAndRuns builds a small many-to-many app as its own module,
// from data files and a view with no Go of its own, runs it, and drives it as a
// person would through its automation endpoint: a student saved with two courses
// ticked has an enrolment for each in the app's database, unticking one deletes its
// enrolment and a stat of the courses taken counts one fewer, and a student who ticks
// a full course is not saved at all. It opens a real window, so it belongs in a
// headless compositor such as cage.
func TestTheSchoolAppBuildsAndRuns(t *testing.T) {
	if os.Getenv("FLUIDUI_BUILD_APPS") != "1" {
		t.Skip("set FLUIDUI_BUILD_APPS=1 to build and run the school app")
	}
	checkout, err := filepath.Abs("../../../..")
	must(t, err)
	project := t.TempDir()
	module, err := os.ReadFile(filepath.Join(orders, "go.mod"))
	must(t, err)
	module = bytes.Replace(module, []byte("module orders"), []byte("module school"), 1)
	module = bytes.Replace(module, []byte("=> ../../../../../.."), []byte("=> "+strconv.Quote(checkout)), 1)
	sum, err := os.ReadFile(filepath.Join(checkout, "go.sum"))
	must(t, err)
	// A stat of how many courses the students take, which counts their enrolments: a
	// save that unticks a course changes the count, though not the student.
	counted := strings.Replace(schoolStudent, `]}`, `], "computed": [{"id": "courses", "name": "Courses", "expr": "count(enrolments)"}]}`, 1)
	enrolled := strings.Replace(schoolView, `{"id": "enrol"`, `{"id": "enrolled", "type": "stat", "props": {"label": "Courses taken", "aggregate": "sum", "column": "courses"},
	    "bindings": {"rows": {"source": "students.rows", "mode": "oneWay"}}},
	    {"id": "enrol"`, 1)
	for name, text := range map[string]string{
		"go.mod": string(module), "go.sum": string(sum), "main.go": schoolMain,
		"views/school.view.json": enrolled, "views/school.go": "package views\n\ntype School struct{}\n",
		"views/data/student.data.json": counted, "views/data/course.data.json": schoolCourse, "views/data/enrolment.data.json": schoolEnrolment,
	} {
		path := filepath.Join(project, filepath.FromSlash(name))
		must(t, os.MkdirAll(filepath.Dir(path), 0o755))
		must(t, os.WriteFile(path, []byte(text), 0o644))
	}
	if _, err := viewgen.Sync(filepath.Join(project, "views")); err != nil {
		t.Fatal(err)
	}
	program := filepath.Join(project, "school")
	if runtime.GOOS == "windows" {
		program += ".exe"
	}
	build := exec.Command("go", "build", "-mod=mod", "-o", program, ".")
	build.Dir = project
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("the school app does not build: %v\n%s", err, output)
	}

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	must(t, err)
	address := listener.Addr().String()
	must(t, listener.Close())
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Minute)
	defer cancel()
	home := filepath.Join(project, "home")
	// Not CommandContext, which kills the app as ctx ends: a hung app is asked for its
	// goroutines first, as the test fails.
	run := exec.Command(program)
	run.Dir = project
	run.Env = append(os.Environ(), "XDG_CONFIG_HOME="+filepath.Join(home, ".config"), "HOME="+home, "AppData="+filepath.Join(home, "AppData"),
		viewtrace.AutomationEnv+"="+address)
	if runtime.GOOS == "linux" && os.Getenv("WAILS_FLUIDUI_SOFTWARE") == "" {
		// A headless compositor, such as a pixman cage, has no EGL to draw with.
		run.Env = append(run.Env, "WAILS_FLUIDUI_SOFTWARE=1")
	}
	var output bytes.Buffer
	run.Stdout, run.Stderr = &output, &output
	must(t, run.Start())
	exited := make(chan error, 1)
	go func() { exited <- run.Wait() }()
	defer func() {
		if t.Failed() {
			// Where it was stuck, if it was, is in its output.
			hangguard.Quit(run, exited)
		} else {
			_ = run.Process.Kill()
			select { // connectApp may have read it already
			case <-exited:
			case <-time.After(5 * time.Second):
			}
		}
		if t.Failed() {
			t.Logf("the school app said:\n%s", output.String())
		}
	}()
	app := connectApp(t, ctx, "http://"+address+"/mcp", exited)
	defer app.session.Close()

	option := func(title string) string {
		t.Helper()
		for _, w := range app.until(t, "the courses to pick from", func(widgets []fluidui.WidgetInfo) bool { return len(courseOptions(widgets)) == 3 }) {
			if slices.Contains(courseOptions([]fluidui.WidgetInfo{w}), w.ID) && w.Text == title {
				return w.ID
			}
		}
		t.Fatalf("no course %s", title)
		return ""
	}
	app.press(t, viewdoc.WidgetID("name")+"::control")
	app.input(t, map[string]any{"type": "text", "text": "Lin"})
	app.press(t, option("Art"))
	app.press(t, option("Maths"))
	app.press(t, viewdoc.WidgetID("save"))

	config := map[string]string{"darwin": filepath.Join(home, "Library", "Application Support"), "windows": filepath.Join(home, "AppData")}[runtime.GOOS]
	if config == "" {
		config = filepath.Join(home, ".config")
	}
	path := filepath.Join(config, "school", "data.db")
	waitFor := func(what string, done func() bool) {
		t.Helper()
		for deadline := time.Now().Add(20 * time.Second); time.Now().Before(deadline); time.Sleep(100 * time.Millisecond) {
			if done() {
				return
			}
		}
		t.Fatalf("timed out waiting for %s: enrolments %v", what, enrolments(t, path))
	}
	waitFor("Lin's enrolments", func() bool {
		_, err := os.Stat(path)
		return err == nil && slices.Equal(enrolments(t, path), []string{"Lin Art Pass", "Lin Maths Pass"})
	})
	taken := func(want string) {
		t.Helper()
		app.until(t, "the stat of courses taken to say "+want, func(widgets []fluidui.WidgetInfo) bool {
			return slices.ContainsFunc(widgets, func(w fluidui.WidgetInfo) bool {
				return w.ID == viewdoc.WidgetID("enrolled")+"::value" && w.Text == want
			})
		})
	}
	taken("2")

	// Unticking a course deletes its enrolment, through the generated struct's key,
	// and the stat counts one course fewer, though Lin's own record is as it was.
	app.press(t, option("Art"))
	app.press(t, viewdoc.WidgetID("save"))
	waitFor("Lin without Art", func() bool { return slices.Equal(enrolments(t, path), []string{"Lin Maths Pass"}) })
	taken("1")

	app.press(t, viewdoc.WidgetID("another"))
	app.until(t, "an empty form", func(widgets []fluidui.WidgetInfo) bool {
		for _, w := range widgets {
			if slices.Contains(courseOptions(widgets), w.ID) && w.Checked {
				return false
			}
		}
		return true
	})
	app.press(t, viewdoc.WidgetID("name")+"::control")
	app.input(t, map[string]any{"type": "text", "text": "Sam"})
	app.press(t, option("Music"))
	app.press(t, viewdoc.WidgetID("save"))
	app.until(t, "the refusal", func(widgets []fluidui.WidgetInfo) bool {
		return slices.ContainsFunc(widgets, func(w fluidui.WidgetInfo) bool { return strings.Contains(w.Text, "Music could not be linked") })
	})
	if got := enrolments(t, path); !slices.Equal(got, []string{"Lin Maths Pass"}) {
		t.Fatalf("after a refused save the enrolments are %v", got)
	}
	if students := countRows(t, path, "students"); students != 1 {
		t.Fatalf("a student who picked a full course was kept: %d students", students)
	}
}

// courseOptions are the IDs of the school form's courses to pick.
func courseOptions(widgets []fluidui.WidgetInfo) []string {
	var ids []string
	for _, w := range widgets {
		if index, ok := strings.CutPrefix(w.ID, viewdoc.WidgetID("courses")+"::option"); ok && index != "" && strings.Trim(index, "0123456789") == "" {
			ids = append(ids, w.ID)
		}
	}
	return ids
}

func countRows(t *testing.T, path, table string) int {
	t.Helper()
	pool, err := sql.Open("sqlite", "file:"+path)
	must(t, err)
	defer pool.Close()
	var count int
	must(t, pool.QueryRow("SELECT count(*) FROM "+table).Scan(&count))
	return count
}

// automatedApp is a built app driven through its MCP automation endpoint.
type automatedApp struct {
	ctx     context.Context
	session *mcp.ClientSession
}

func connectApp(t *testing.T, ctx context.Context, endpoint string, exited <-chan error) *automatedApp {
	t.Helper()
	// GTK can wait about 25 s for a desktop portal that cannot start.
	deadline := time.Now().Add(time.Minute)
	for {
		session, err := mcp.NewClient(&mcp.Implementation{Name: "school-app-test", Version: "1"}, nil).Connect(ctx, &mcp.StreamableClientTransport{Endpoint: endpoint}, nil)
		if err == nil {
			return &automatedApp{ctx: ctx, session: session}
		}
		select {
		case err := <-exited:
			t.Fatalf("the school app exited before its automation answered: %v", err)
		default:
		}
		if time.Now().After(deadline) {
			t.Fatalf("the school app's automation did not start: %v", err)
		}
		time.Sleep(100 * time.Millisecond)
	}
}

func (a *automatedApp) call(t *testing.T, name string, args map[string]any) *mcp.CallToolResult {
	t.Helper()
	result, err := a.session.CallTool(a.ctx, &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	if result.IsError {
		raw, _ := json.Marshal(result.Content)
		t.Fatalf("%s: %s", name, raw)
	}
	return result
}

func (a *automatedApp) inspect(t *testing.T) []fluidui.WidgetInfo {
	t.Helper()
	raw, err := json.Marshal(a.call(t, "inspect", map[string]any{}).StructuredContent)
	must(t, err)
	var state struct {
		Widgets []fluidui.WidgetInfo `json:"widgets"`
	}
	must(t, json.Unmarshal(raw, &state))
	return state.Widgets
}

func (a *automatedApp) until(t *testing.T, what string, done func([]fluidui.WidgetInfo) bool) []fluidui.WidgetInfo {
	t.Helper()
	for deadline := time.Now().Add(20 * time.Second); time.Now().Before(deadline); time.Sleep(100 * time.Millisecond) {
		if widgets := a.inspect(t); done(widgets) {
			return widgets
		}
	}
	var shown []string
	for _, w := range a.inspect(t) {
		if strings.Contains(w.ID, "courses") || strings.Contains(w.ID, "name") || strings.Contains(w.ID, "save") {
			shown = append(shown, w.ID+"="+w.Text)
		}
	}
	t.Fatalf("timed out waiting for %s; the form shows %v", what, shown)
	return nil
}

func (a *automatedApp) input(t *testing.T, events ...map[string]any) {
	t.Helper()
	a.call(t, "input", map[string]any{"events": events})
}

func (a *automatedApp) press(t *testing.T, id string) {
	t.Helper()
	a.until(t, id, func(widgets []fluidui.WidgetInfo) bool {
		return slices.ContainsFunc(widgets, func(w fluidui.WidgetInfo) bool { return w.ID == id && !w.Hidden })
	})
	a.input(t, map[string]any{"type": "click", "target": id})
	time.Sleep(200 * time.Millisecond)
}
