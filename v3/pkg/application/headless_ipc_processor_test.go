//go:build !ios && !android

package application

import (
	"context"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// The object and method numbers are duplicated in the JavaScript runtime, so
// renumbering any of them breaks the wire contract. The constants are read from
// the source so that the Android and iOS files, which cannot be compiled here,
// are pinned too.
func TestHeadlessIPCMethodIDs(t *testing.T) {
	files, err := filepath.Glob("messageprocessor*.go")
	if err != nil {
		t.Fatal(err)
	}
	ids := map[string]map[string]int{}
	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") {
			continue
		}
		parsed, err := parser.ParseFile(token.NewFileSet(), file, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(parsed, func(n ast.Node) bool {
			spec, ok := n.(*ast.ValueSpec)
			if !ok {
				return true
			}
			for i, name := range spec.Names {
				if i >= len(spec.Values) {
					continue
				}
				if lit, ok := spec.Values[i].(*ast.BasicLit); ok && lit.Kind == token.INT {
					value, err := strconv.Atoi(lit.Value)
					if err != nil {
						t.Fatal(err)
					}
					if ids[file] == nil {
						ids[file] = map[string]int{}
					}
					ids[file][name.Name] = value
				}
			}
			return true
		})
	}
	assertSnapshot(t, "ipc/method_ids", map[string]any{
		"constants": ids,
		"names": map[string]map[int]string{
			"object":      objectNames,
			"application": applicationMethodNames,
			"browser":     browserMethodNames,
			"clipboard":   clipboardMethods,
			"contextMenu": contextmenuMethodNames,
			"dialog":      dialogMethodNames,
			"events":      eventsMethodNames,
			"screens":     screensMethodNames,
			"system":      systemMethodNames,
			"window":      windowMethodNames,
		},
	})
}

func TestHeadlessIPCApplication(t *testing.T) {
	c, _ := newIPC(t)
	c.h.snapshot("ipc/application", c.table(applicationRequest, []ipcCase{
		{Name: "hide", Method: ApplicationHide},
		{Name: "show", Method: ApplicationShow},
		{Name: "quit", Method: ApplicationQuit},
		{Name: "unknown", Method: 99},
	}))
}

func TestHeadlessIPCClipboard(t *testing.T) {
	c, _ := newIPC(t)
	c.h.snapshot("ipc/clipboard", c.table(clipboardRequest, []ipcCase{
		{Name: "set", Method: ClipboardSetText, Args: `{"text":"hello"}`},
		{Name: "get", Method: ClipboardText},
		{Name: "set number is stringified", Method: ClipboardSetText, Args: `{"text":12.5}`},
		{Name: "set empty", Method: ClipboardSetText, Args: `{"text":""}`},
		{Name: "set null", Method: ClipboardSetText, Args: `{"text":null}`},
		{Name: "set missing", Method: ClipboardSetText, Args: `{}`},
		{Name: "set non-object args", Method: ClipboardSetText, Args: `[1]`},
		{Name: "unknown", Method: 99},
	}))

	// A failing platform clipboard is not reported to the frontend.
	c.h.app.Clipboard.clipboard = &Clipboard{impl: &mockClipboard{rec: c.h.rec, value: "stale", Fail: true}}
	c.h.snapshot("ipc/clipboard_failing", c.table(clipboardRequest, []ipcCase{
		{Name: "set", Method: ClipboardSetText, Args: `{"text":"x"}`},
		{Name: "get", Method: ClipboardText},
	}))
}

type ipcFlagsPlatform struct{ *mockPlatformApp }

func (ipcFlagsPlatform) GetFlags(Options) map[string]any {
	return map[string]any{"enableResize": true, "port": 1234}
}

func TestHeadlessIPCSystem(t *testing.T) {
	c, _ := newIPC(t)
	c.h.app.impl = ipcFlagsPlatform{c.h.plat}
	c.h.app.capabilities.HasNativeDrag = true
	c.h.app.capabilities.GTKVersion = 4
	c.h.app.capabilities.WebKitVersion = "1.2.3"
	c.h.plat.DarkMode = true
	c.h.snapshot("ipc/system", c.table(systemRequest, []ipcCase{
		{Name: "dark mode", Method: SystemIsDarkMode},
		{Name: "capabilities", Method: Capabilities},
		{Name: "flags", Method: Flags},
		{Name: "unknown", Method: 99},
	}))

	// Environment differs between machines; pin its shape only.
	reply := c.call(systemRequest, Environment, "")
	body, ok := reply.Body.(map[string]any)
	if reply.Status != 200 || !ok {
		t.Fatalf("environment: %+v", reply)
	}
	for _, key := range []string{"OS", "Arch", "Debug", "OSInfo", "PlatformInfo"} {
		if _, ok := body[key]; !ok {
			t.Errorf("environment is missing %q: %v", key, body)
		}
	}
	if body["OS"] != runtime.GOOS || body["Arch"] != runtime.GOARCH {
		t.Errorf("unexpected OS/Arch: %v %v", body["OS"], body["Arch"])
	}
}

func ipcScreens() []*Screen {
	second := mockScreen()
	second.ID, second.Name, second.IsPrimary = "second", "Second", false
	second.Bounds.X, second.PhysicalBounds.X = 1920, 1920
	second.WorkArea.X, second.PhysicalWorkArea.X = 1920, 1920
	second.X = 1920
	return []*Screen{mockScreen(), second}
}

func TestHeadlessIPCScreens(t *testing.T) {
	c, w := newIPC(t)

	c.h.snapshot("ipc/screens_empty", c.table(screensRequest, []ipcCase{
		{Name: "all", Method: ScreensGetAll},
		{Name: "primary", Method: ScreensGetPrimary},
		{Name: "by id", Method: ScreensGetByID, Args: `{"id":"mock-screen"}`},
	}))

	if err := c.h.app.Screen.LayoutScreens(ipcScreens()); err != nil {
		t.Fatal(err)
	}
	c.h.plat.CurrentWindow = w.ID()
	c.h.snapshot("ipc/screens", c.table(screensRequest, []ipcCase{
		{Name: "all", Method: ScreensGetAll},
		{Name: "primary", Method: ScreensGetPrimary},
		{Name: "current", Method: ScreensGetCurrent},
		{Name: "by id", Method: ScreensGetByID, Args: `{"id":"second"}`},
		{Name: "by id unknown", Method: ScreensGetByID, Args: `{"id":"nope"}`},
		{Name: "by id missing", Method: ScreensGetByID},
		{Name: "by index", Method: ScreensGetByIndex, Args: `{"index":1}`},
		{Name: "by index truncates", Method: ScreensGetByIndex, Args: `{"index":1.9}`},
		{Name: "by index out of range", Method: ScreensGetByIndex, Args: `{"index":7}`},
		{Name: "by index negative", Method: ScreensGetByIndex, Args: `{"index":-1}`},
		{Name: "by index string", Method: ScreensGetByIndex, Args: `{"index":"1"}`},
		{Name: "by index missing", Method: ScreensGetByIndex},
		{Name: "unknown", Method: 99},
	}))

	c.h.mock(w).ScreenErr = errors.New("no screen")
	c.h.snapshot("ipc/screens_error", c.call(screensRequest, ScreensGetCurrent, ""))

	// GetCurrent asks the application's current window, not the calling one.
	other := c.h.window(WebviewWindowOptions{Name: "other"})
	c.h.mock(other).Screen = ipcScreens()[1]
	c.h.plat.CurrentWindow = other.ID()
	c.h.snapshot("ipc/screens_current_ignores_caller", c.call(screensRequest, ScreensGetCurrent, ""))
}

func TestHeadlessIPCContextMenu(t *testing.T) {
	c, _ := newIPC(t)
	menu := NewContextMenu("ctx")
	menu.Add("Item")
	c.h.rec.Take()

	c.h.snapshot("ipc/contextmenu", c.table(contextMenuRequest, []ipcCase{
		{Name: "open", Method: ContextMenuOpen, Args: `{"id":"ctx","x":10,"y":20,"data":"payload"}`},
		{Name: "unknown menu still succeeds", Method: ContextMenuOpen, Args: `{"id":"nope"}`},
		{Name: "bad type", Method: ContextMenuOpen, Args: `{"x":"ten"}`},
		{Name: "no args", Method: ContextMenuOpen},
		{Name: "unknown", Method: 99},
	}))

	data := ContextMenuData{Id: "a", X: 1, Y: 2, Data: "d"}
	if clone := data.clone(); *clone != data || clone == &data {
		t.Errorf("clone = %+v", clone)
	}
}

var ipcRegisterEvents = sync.OnceFunc(func() {
	RegisterEvent[int]("ipc:int")
	RegisterEvent[Void]("ipc:void")
})

func TestHeadlessIPCEvents(t *testing.T) {
	ipcRegisterEvents()
	c, _ := newIPC(t)

	type seen struct {
		Name   string `json:"name"`
		Data   any    `json:"data"`
		Sender string `json:"sender"`
	}
	received := []seen{}
	for _, name := range []string{"ipc:plain", "ipc:int", "ipc:void", "ipc:cancel", ""} {
		c.h.app.customEventProcessor.RegisterHook(name, func(e *CustomEvent) {
			received = append(received, seen{e.Name, e.Data, e.Sender})
			if e.Name == "ipc:cancel" {
				e.Cancel()
			}
		})
	}

	replies := c.table(eventsRequest, []ipcCase{
		{Name: "emit", Method: EventsEmit, Args: `{"name":"ipc:plain","data":{"a":[1,"b",null]}}`},
		{Name: "typed", Method: EventsEmit, Args: `{"name":"ipc:int","data":4}`},
		{Name: "typed mismatch", Method: EventsEmit, Args: `{"name":"ipc:int","data":"four"}`},
		{Name: "void", Method: EventsEmit, Args: `{"name":"ipc:void","data":null}`},
		{Name: "void with data", Method: EventsEmit, Args: `{"name":"ipc:void","data":1}`},
		{Name: "cancelled by hook", Method: EventsEmit, Args: `{"name":"ipc:cancel","data":true}`},
		{Name: "empty name", Method: EventsEmit, Args: `{"name":"","data":1}`},
		{Name: "missing data", Method: EventsEmit, Args: `{"name":"ipc:plain"}`},
		{Name: "missing name", Method: EventsEmit, Args: `{"data":1}`},
		{Name: "bad name type", Method: EventsEmit, Args: `{"name":5}`},
		{Name: "no args", Method: EventsEmit},
		{Name: "unknown", Method: 99},
	})
	c.h.snapshot("ipc/events", map[string]any{"replies": replies, "received": received})
}

type ipcDialogRecord struct {
	Kind     string `json:"kind"`
	Attached string `json:"attachedTo"`
	Options  any    `json:"options,omitempty"`
}

// ipcSpyDialogs records which window each dialog was attached to, which the
// shared mocks do not.
func ipcSpyDialogs(records *[]ipcDialogRecord) {
	attached := func(w Window) string {
		if w == nil {
			return ""
		}
		return w.Name()
	}
	message := platformOverrides.messageDialog
	platformOverrides.messageDialog = func(d *MessageDialog) messageDialogImpl {
		*records = append(*records, ipcDialogRecord{Kind: "message", Attached: attached(d.window)})
		return message(d)
	}
	open := platformOverrides.openFileDialog
	platformOverrides.openFileDialog = func(d *OpenFileDialogStruct) openFileDialogImpl {
		*records = append(*records, ipcDialogRecord{Kind: "open", Attached: attached(d.window), Options: map[string]any{
			"directories": d.canChooseDirectories, "files": d.canChooseFiles,
			"multiple": d.allowsMultipleSelection, "directory": d.directory,
			"title": d.title, "message": d.message, "button": d.buttonText,
		}})
		return open(d)
	}
	save := platformOverrides.saveFileDialog
	platformOverrides.saveFileDialog = func(d *SaveFileDialogStruct) saveFileDialogImpl {
		*records = append(*records, ipcDialogRecord{Kind: "save", Attached: attached(d.window), Options: map[string]any{
			"directory": d.directory, "filename": d.filename, "title": d.title, "message": d.message,
		}})
		return save(d)
	}
}

func TestHeadlessIPCDialogs(t *testing.T) {
	c, _ := newIPC(t)
	records := []ipcDialogRecord{}
	ipcSpyDialogs(&records)
	c.h.plat.DialogButton = "Yes"
	c.h.plat.DialogSelections = []string{"/a", "/b"}

	buttons := `"Buttons":[{"Label":"Yes","IsDefault":true},{"Label":"No","IsCancel":true}]`
	replies := c.table(dialogRequest, []ipcCase{
		{Name: "info", Method: DialogInfo, Args: `{"Title":"T","Message":"M",` + buttons + `}`},
		{Name: "warning", Method: DialogWarning, Args: `{"Title":"T",` + buttons + `}`},
		{Name: "error", Method: DialogError, Args: `{` + buttons + `}`},
		{Name: "question detached", Method: DialogQuestion, Args: `{"Detached":true,` + buttons + `}`},
		{Name: "message bad args", Method: DialogInfo, Args: `{"Title":1}`},
		{Name: "open single", Method: DialogOpenFile, Args: `{"CanChooseFiles":true,"Title":"Open","Directory":"/d","ButtonText":"Go","Filters":[{"DisplayName":"Go","Pattern":"*.go"}]}`},
		{Name: "open multiple detached", Method: DialogOpenFile, Args: `{"AllowsMultipleSelection":true,"CanChooseDirectories":true,"Detached":true}`},
		{Name: "open bad args", Method: DialogOpenFile, Args: `{"Title":1}`},
		{Name: "save", Method: DialogSaveFile, Args: `{"Filename":"f.txt","Title":"Save","Directory":"/d","Filters":[{"DisplayName":"Text","Pattern":"*.txt"}]}`},
		{Name: "save detached", Method: DialogSaveFile, Args: `{"Detached":true}`},
		{Name: "save bad args", Method: DialogSaveFile, Args: `{"Title":1}`},
		{Name: "unknown", Method: 99},
	})
	c.h.snapshot("ipc/dialogs", map[string]any{"replies": replies, "dialogs": records})

	c.h.plat.DialogSelections = nil
	c.h.snapshot("ipc/dialogs_cancelled", c.table(dialogRequest, []ipcCase{
		{Name: "open single", Method: DialogOpenFile, Args: `{}`},
		{Name: "open multiple", Method: DialogOpenFile, Args: `{"AllowsMultipleSelection":true}`},
		{Name: "save", Method: DialogSaveFile, Args: `{}`},
	}))

	c.h.plat.DialogErr = errors.New("dialog broke")
	c.h.snapshot("ipc/dialogs_error", c.table(dialogRequest, []ipcCase{
		{Name: "open single", Method: DialogOpenFile, Args: `{}`},
		{Name: "open multiple", Method: DialogOpenFile, Args: `{"AllowsMultipleSelection":true}`},
		{Name: "save", Method: DialogSaveFile, Args: `{}`},
	}))
}

type ipcShownDialog struct {
	inner messageDialogImpl
	shown chan struct{}
}

func (d ipcShownDialog) show() {
	d.inner.show()
	d.shown <- struct{}{}
}

// A message dialog that is dismissed without any of the supplied buttons being
// pressed never answers the frontend call. The goroutine is deliberately left
// blocked.
func TestHeadlessIPCDialogWithoutAnswerBlocks(t *testing.T) {
	c, _ := newIPC(t)
	shown := make(chan struct{}, 1)
	message := platformOverrides.messageDialog
	platformOverrides.messageDialog = func(d *MessageDialog) messageDialogImpl {
		return ipcShownDialog{message(d), shown}
	}
	for _, args := range []string{`{}`, `{"Buttons":[{"Label":"Unpressed"}]}`} {
		processor := c.h.app.messageProcessor
		done := make(chan struct{})
		go func() {
			defer close(done)
			_, _ = processor.HandleRuntimeCallWithIDs(context.Background(), &RuntimeRequest{
				Object: dialogRequest, Method: DialogInfo, Args: &Args{[]byte(args)}, WebviewWindowName: "main",
			})
		}()
		// Once shown, the call no longer touches any application state.
		ipcWait(t, shown)
		select {
		case <-done:
			t.Errorf("dialog call with args %s returned", args)
		case <-time.After(100 * time.Millisecond):
		}
	}
}

func TestHeadlessIPCBrowserRejections(t *testing.T) {
	c, _ := newIPC(t)
	c.h.snapshot("ipc/browser_rejections", c.table(browserRequest, []ipcCase{
		{Name: "missing url", Method: BrowserOpenURL},
		{Name: "javascript", Method: BrowserOpenURL, Args: `{"url":"javascript:alert(1)"}`},
		{Name: "file", Method: BrowserOpenURL, Args: `{"url":"file:///etc/passwd"}`},
		{Name: "number", Method: BrowserOpenURL, Args: `{"url":1}`},
		{Name: "unknown", Method: 99},
	}))
}

// Opening a URL starts an external program. This only runs where that program
// is found through PATH and can therefore be replaced.
func TestHeadlessIPCBrowserOpen(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("cannot intercept the system browser on " + runtime.GOOS)
	}
	c, _ := newIPC(t)
	dir := t.TempDir()
	t.Setenv("PATH", dir)

	reply := c.call(browserRequest, BrowserOpenURL, `{"url":"https://wails.io"}`)
	if body, _ := reply.Body.(string); reply.Status != 422 || !strings.Contains(body, "OpenURL failed") {
		t.Errorf("without an opener: %+v", reply)
	}

	out := filepath.Join(dir, "opened")
	script := "#!/bin/sh\nprintf %s \"$1\" > '" + out + ".tmp' && /bin/mv '" + out + ".tmp' '" + out + "'\n"
	if err := os.WriteFile(filepath.Join(dir, "xdg-open"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	reply = c.call(browserRequest, BrowserOpenURL, `{"url":"HTTPS://wails.io/a?b=1;c#d"}`)
	if reply.Status != 200 {
		t.Fatalf("open: %+v", reply)
	}
	deadline := time.Now().Add(5 * time.Second)
	for {
		data, err := os.ReadFile(out)
		if err == nil {
			if string(data) != "https://wails.io/a?b=1;c#d" {
				t.Errorf("opened %q", data)
			}
			return
		}
		if time.Now().After(deadline) {
			t.Fatal(err)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestHeadlessIPCWindowTargeting(t *testing.T) {
	c, _ := newIPC(t)
	second := c.h.window(WebviewWindowOptions{Name: "second"})

	// WindowName reports which window a request was routed to.
	probe := func(headers ...string) ipcReply {
		return c.do(ipcRequest(ipcBody(windowRequest, WindowName, ""), headers...))
	}
	c.h.snapshot("ipc/window_targeting", map[string]ipcReply{
		"by name":                      probe(webViewRequestHeaderWindowName, "second"),
		"by id":                        probe(webViewRequestHeaderWindowId, strconv.Itoa(int(second.ID()))),
		"name wins over id":            probe(webViewRequestHeaderWindowName, "main", webViewRequestHeaderWindowId, strconv.Itoa(int(second.ID()))),
		"unknown name with valid id":   probe(webViewRequestHeaderWindowName, "nope", webViewRequestHeaderWindowId, strconv.Itoa(int(second.ID()))),
		"unknown id":                   probe(webViewRequestHeaderWindowId, "999"),
		"unknown client id is ignored": probe("x-wails-client-id", "nobody", webViewRequestHeaderWindowName, "second"),
		"window method, unknown":       c.do(ipcRequest(ipcBody(windowRequest, 999, ""), webViewRequestHeaderWindowName, "main")),
		"unknown object":               c.do(ipcRequest(ipcBody(99, 0, ""), webViewRequestHeaderWindowName, "main")),
		"negative object":              c.do(ipcRequest(ipcBody(-1, 0, ""), webViewRequestHeaderWindowName, "main")),
	})

	// A page can name another window for a window command, but not pass as that
	// window to a bound method or an event listener, or open its dialog there.
	for object, want := range map[int]string{windowRequest: "main", callRequest: "second", eventsRequest: "second", dialogRequest: "second"} {
		window, _ := c.transport.messageProcessor.getTargetWindow(&RuntimeRequest{
			Object: object, WebviewWindowName: "main", WebviewWindowID: uint32(second.ID())})
		if window == nil || window.Name() != want {
			t.Errorf("%s from second that names main: window %v, want %s", objectNames[object], window, want)
		}
	}
	// Files are dropped on the page that reports them.
	dropped, _ := c.transport.messageProcessor.getTargetWindow(&RuntimeRequest{
		Object: windowRequest, Method: WindowFilesDropped, WebviewWindowName: "main", WebviewWindowID: uint32(second.ID())})
	if dropped == nil || dropped.Name() != "second" {
		t.Errorf("files dropped on second, reported for %v", dropped)
	}

	// With no window headers one of the windows is picked from a map, so which
	// one is not deterministic.
	reply := probe()
	if reply.Body != "main" && reply.Body != "second" {
		t.Errorf("no headers: %+v", reply)
	}
}

// Which objects may be called while the application has no window at all.
func TestHeadlessIPCWithoutWindows(t *testing.T) {
	h := newHarness(t)
	h.app.wailsEventListeners = nil
	c := ipcClientFor(t, h)

	replies := map[string]ipcReply{}
	for object := range objectNames {
		args := `{}`
		method := 99
		if object == eventsRequest {
			method, args = EventsEmit, `{"name":"ipc:windowless","data":null}`
		}
		replies[objectNames[object]] = c.do(ipcRequest(ipcBody(object, method, args)))
	}
	replies["Window by name"] = c.do(ipcRequest(ipcBody(windowRequest, WindowName, ""), webViewRequestHeaderWindowName, "ghost"))
	h.snapshot("ipc/without_windows", replies)
}

// A panic inside the processor rejects the call and is reported once.
func TestHeadlessIPCProcessorPanicRecovered(t *testing.T) {
	handled := 0
	c, _ := newIPC(t, func(o *Options) { o.PanicHandler = func(*PanicDetails) { handled++ } })

	// A custom transport may leave Args nil.
	response, err := c.h.app.messageProcessor.HandleRuntimeCallWithIDs(context.Background(), &RuntimeRequest{
		Object: clipboardRequest, Method: ClipboardText, WebviewWindowName: "main",
	})
	if response != nil {
		t.Errorf("response = %v, want nil", response)
	}
	if err == nil {
		t.Error("expected an error")
	}
	if handled != 1 {
		t.Errorf("PanicHandler called %d times, want 1", handled)
	}
}

func TestHeadlessIPCArgs(t *testing.T) {
	var args Args
	if err := args.UnmarshalJSON([]byte(`{"s":"x","i":3.7,"u":300,"f":1.5,"b":true,"n":null,"neg":-1}`)); err != nil {
		t.Fatal(err)
	}
	m := args.AsMap()
	var nilMap *MapArgs
	typed := &MapArgs{data: map[string]any{"i": 5, "s": "5"}}
	assertSnapshot(t, "ipc/args", map[string]any{
		"raw": args.String(),
		"values": []any{
			m.String("s"), m.String("i"), m.String("b"), m.String("n"), m.String("missing"),
			m.Int("i"), m.Int("s"), m.Int("n"), m.Int("neg"),
			m.UInt8("u"), m.UInt8("i"), m.UInt8("n"),
			m.UInt("u"), m.UInt("missing"),
			m.Float64("f"), m.Float64("s"), m.Float64("missing"),
			m.Bool("b"), m.Bool("s"), m.Bool("missing"),
			typed.Int("i"), typed.Int("s"),
		},
		"nil receiver": []any{
			nilMap.String("s"), nilMap.Int("s"), nilMap.UInt8("s"), nilMap.UInt("s"), nilMap.Float64("s"), nilMap.Bool("s"),
		},
		"no data":      (&Args{}).AsMap().data,
		"invalid data": (&Args{[]byte(`[`)}).AsMap().data,
		"nil number":   convertNumber[int](nil),
	})
}

// The mobile objects are rejected on every platform these tests compile for.
func TestHeadlessIPCMobileStubs(t *testing.T) {
	c, _ := newIPC(t)
	c.h.snapshot("ipc/mobile_stubs", map[string]ipcReply{
		"ios":     c.call(iosRequest, 0, ""),
		"android": c.call(androidRequest, 0, ""),
	})
}

// With no current window (no application window has focus) GetCurrent panics,
// which the processor turns into a failed call.
func TestHeadlessIPCScreensCurrentWithoutCurrentWindow(t *testing.T) {
	c, _ := newIPC(t)
	c.h.plat.CurrentWindow = 0
	c.h.snapshot("ipc/screens_current_without_window", c.call(screensRequest, ScreensGetCurrent, ""))
}
