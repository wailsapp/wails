//go:build !ios && !android

package application

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"
)

type ipcService struct {
	started chan struct{}
	stopped chan error
}

type ipcPoint struct {
	X, Y int
}

func (*ipcService) Nothing()                           {}
func (*ipcService) Echo(s string) string               { return s }
func (*ipcService) Pair(i int, s string) (int, string) { return i, s }
func (*ipcService) Triple() (int, int, int)            { return 1, 2, 3 }
func (*ipcService) Point(p ipcPoint) *ipcPoint         { return &p }
func (*ipcService) NilPointer() *ipcPoint              { return nil }
func (*ipcService) Sum(values ...int) (total int) {
	for _, v := range values {
		total += v
	}
	return
}
func (*ipcService) Nine(a, b, c, d, e, f, g, h, i int) int { return a + i }
func (*ipcService) Fail() (string, error)                  { return "ignored", errors.New("it failed") }
func (*ipcService) FailTwice() (error, error)              { return errors.New("one"), errors.New("two") }
func (*ipcService) Succeed() (string, error)               { return "ok", nil }
func (*ipcService) Unmarshalable() any                     { return make(chan int) }
func (*ipcService) Panics()                                { panic("boom") }
func (*ipcService) Window(ctx context.Context) string {
	w, ok := ctx.Value(WindowKey).(Window)
	if !ok {
		return "<none>"
	}
	return w.Name()
}
func (s *ipcService) Block(ctx context.Context) error {
	s.started <- struct{}{}
	<-ctx.Done()
	s.stopped <- ctx.Err()
	return ctx.Err()
}

const ipcFQN = "github.com/wailsapp/wails/v3/pkg/application.ipcService."

func ipcAddService(t *testing.T, h *harness, options ServiceOptions) *ipcService {
	t.Helper()
	s := &ipcService{started: make(chan struct{}, 8), stopped: make(chan error, 8)}
	if err := h.app.bindings.Add(NewServiceWithOptions(s, options)); err != nil {
		t.Fatal(err)
	}
	return s
}

func ipcCallArgs(id, method string, args ...string) string {
	return fmt.Sprintf(`{"call-id":%q,"methodName":%q,"args":[%s]}`, id, ipcFQN+method, strings.Join(args, ","))
}

func TestHeadlessIPCBoundCalls(t *testing.T) {
	var panics []string
	c, _ := newIPC(t, func(o *Options) {
		o.PanicHandler = func(d *PanicDetails) { panics = append(panics, d.Error.Error()) }
	})
	ipcAddService(t, c.h, ServiceOptions{})

	echo := c.h.app.bindings.Get(&CallOptions{MethodName: ipcFQN + "Echo"})
	if echo.String() != ipcFQN+"Echo" {
		t.Errorf("String() = %s", echo)
	}

	cases := []ipcCase{}
	add := func(name, method string, args ...string) {
		cases = append(cases, ipcCase{Name: name, Method: CallBinding, Args: ipcCallArgs("c1", method, args...)})
	}
	add("no result", "Nothing")
	add("string result is plain text", "Echo", `"hi <&>"`)
	add("empty string", "Echo", `""`)
	add("two results", "Pair", `1`, `"a"`)
	add("three results", "Triple")
	add("struct", "Point", `{"X":1,"Y":2}`)
	add("typed nil", "NilPointer")
	add("variadic", "Sum", `[1,2,3]`)
	add("variadic spread is rejected", "Sum", `1`, `2`)
	add("nine arguments", "Nine", `1`, `2`, `3`, `4`, `5`, `6`, `7`, `8`, `9`)
	add("error", "Fail")
	add("two errors", "FailTwice")
	add("nil error", "Succeed")
	add("unmarshalable result", "Unmarshalable")
	add("panic", "Panics")
	add("window from context", "Window")
	add("too few arguments", "Echo")
	add("too many arguments", "Nothing", `1`)
	add("wrong type", "Echo", `5`)
	add("unknown name", "Missing")
	cases = append(cases,
		ipcCase{Name: "by id", Method: CallBinding, Args: fmt.Sprintf(`{"call-id":"c1","methodID":%d,"args":["id"]}`, echo.ID)},
		ipcCase{Name: "unknown id", Method: CallBinding, Args: `{"call-id":"c1","methodID":1}`},
		ipcCase{Name: "neither name nor id", Method: CallBinding, Args: `{"call-id":"c1"}`},
		ipcCase{Name: "bad options", Method: CallBinding, Args: `{"call-id":"c1","args":5}`},
		ipcCase{Name: "missing call id", Method: CallBinding, Args: `{}`},
		ipcCase{Name: "empty call id", Method: CallBinding, Args: `{"call-id":""}`},
		ipcCase{Name: "unknown method", Method: 9, Args: `{"call-id":"c1"}`},
	)
	replies := c.table(callRequest, cases)

	ids := map[string]uint32{}
	for name, method := range c.h.app.bindings.boundMethods {
		ids[strings.TrimPrefix(name, ipcFQN)] = method.ID
	}
	c.h.snapshot("ipc/calls", map[string]any{"ids": ids, "replies": replies, "panics": panics})

	if n := len(c.h.app.messageProcessor.runningCalls) + len(c.h.app.messageProcessor.windowCalls); n != 0 {
		t.Errorf("%d calls still tracked", n)
	}
}

// Without a panic handler a panicking bound method is logged, not fatal.
func TestHeadlessIPCBoundCallPanicIsLogged(t *testing.T) {
	var logged []string
	c, _ := newIPC(t, func(o *Options) { o.ErrorHandler = func(err error) { logged = append(logged, err.Error()) } })
	ipcAddService(t, c.h, ServiceOptions{})
	if reply := c.call(callRequest, CallBinding, ipcCallArgs("p", "Panics")); reply.Status != 422 {
		t.Errorf("%+v", reply)
	}
	if len(logged) == 0 || !strings.HasPrefix(logged[0], "panic in bound method "+ipcFQN+"Panics: boom\n") {
		t.Errorf("logged %q", logged)
	}
}

func TestHeadlessIPCErrorMarshalers(t *testing.T) {
	c, _ := newIPC(t, func(o *Options) {
		o.MarshalError = func(err error) []byte { return []byte(`"application"`) }
	})
	// The application-wide marshaler given in Options is consulted only through
	// Bindings, not through a service's own method set.
	ipcAddService(t, c.h, ServiceOptions{MarshalError: func(err error) []byte {
		if err.Error() == "two" {
			return nil
		}
		return []byte(`{"custom":` + strconv.Quote(err.Error()) + `}`)
	}})
	c.h.snapshot("ipc/error_marshalers", c.table(callRequest, []ipcCase{
		{Name: "custom", Method: CallBinding, Args: ipcCallArgs("c", "Fail")},
		{Name: "custom with fallback", Method: CallBinding, Args: ipcCallArgs("c", "FailTwice")},
	}))

	if got := defaultMarshalError(ipcBadError{}); got != nil {
		t.Errorf("unmarshalable error = %s", got)
	}
}

type ipcBadError struct{}

func (ipcBadError) Error() string                { return "bad" }
func (ipcBadError) MarshalJSON() ([]byte, error) { return nil, errors.New("no") }

func ipcWait[T any](t *testing.T, ch <-chan T) T {
	t.Helper()
	select {
	case v := <-ch:
		return v
	case <-time.After(10 * time.Second):
		t.Fatal("timed out")
		panic("unreachable")
	}
}

func TestHeadlessIPCCancellation(t *testing.T) {
	c, w := newIPC(t)
	s := ipcAddService(t, c.h, ServiceOptions{})

	start := func(ctx context.Context, id string) <-chan ipcReply {
		done := make(chan ipcReply, 1)
		req := ipcRequest(ipcBody(callRequest, CallBinding, ipcCallArgs(id, "Block")), webViewRequestHeaderWindowName, "main").WithContext(ctx)
		go func() {
			rw := httptest.NewRecorder()
			c.handler.ServeHTTP(rw, req)
			done <- ipcDecode(rw)
		}()
		ipcWait(t, s.started)
		return done
	}
	replies := map[string]ipcReply{}

	// Cancelling the HTTP request does not cancel the call.
	ctx, cancel := context.WithCancel(context.Background())
	done := start(ctx, "a")
	cancel()
	select {
	case <-s.stopped:
		t.Fatal("request cancellation reached the bound method")
	case <-time.After(50 * time.Millisecond):
	}

	replies["duplicate call id"] = c.call(callRequest, CallBinding, ipcCallArgs("a", "Nothing"))
	replies["cancel unknown"] = c.call(cancelCallRequest, 0, `{"call-id":"zzz"}`)
	replies["cancel missing id"] = c.call(cancelCallRequest, 0, `{}`)
	replies["cancel empty id"] = c.call(cancelCallRequest, 0, `{"call-id":""}`)
	// The method number of a cancel request is ignored.
	replies["cancel"] = c.call(cancelCallRequest, 42, `{"call-id":"a"}`)
	replies["cancelled call"] = ipcWait(t, done)
	ipcWait(t, s.stopped)

	done = start(context.Background(), "b")
	c.h.app.messageProcessor.CancelWindowCalls(w.ID() + 100)
	c.h.app.messageProcessor.CancelWindowCalls(w.ID())
	replies["window cancelled"] = ipcWait(t, done)
	ipcWait(t, s.stopped)

	c.h.snapshot("ipc/cancellation", replies)
}

// A call can start without a window, so it can be cancelled without one too.
func TestHeadlessIPCCancellationWithoutWindows(t *testing.T) {
	h := newHarness(t)
	h.app.wailsEventListeners = nil
	c := ipcClientFor(t, h)
	s := ipcAddService(t, h, ServiceOptions{})

	done := make(chan ipcReply, 1)
	go func() { done <- c.do(ipcRequest(ipcBody(callRequest, CallBinding, ipcCallArgs("a", "Block")))) }()
	ipcWait(t, s.started)

	if reply := c.do(ipcRequest(ipcBody(cancelCallRequest, 0, `{"call-id":"a"}`))); reply.Status != http.StatusOK {
		t.Fatalf("cancel: %+v", reply)
	}
	if err := ipcWait(t, s.stopped); !errors.Is(err, context.Canceled) {
		t.Errorf("the bound method stopped with %v", err)
	}
	ipcWait(t, done)
}

func TestHeadlessIPCBindingRegistration(t *testing.T) {
	h := newHarness(t)
	s := &ipcService{}
	RegisterBindingMethodID((*ipcService).Echo, 7)
	t.Cleanup(func() { UnregisterBindingMethodID((*ipcService).Echo) })

	b := NewBindings(nil, map[uint32]uint32{100: 7})
	if err := b.Add(NewService(s)); err != nil {
		t.Fatal(err)
	}
	for _, id := range []uint32{7, 100} {
		if m := b.GetByID(id); m == nil || m.Name != "Echo" {
			t.Errorf("GetByID(%d) = %v", id, m)
		}
	}
	if b.GetByID(101) != nil {
		t.Error("unknown id resolved")
	}

	names := []string{}
	for _, m := range b.boundMethods {
		signature := m.Name + "("
		for _, p := range m.Inputs {
			signature += p.TypeName + ","
		}
		signature += ")"
		for _, p := range m.Outputs {
			signature += " " + p.TypeName
			if p.IsError() != p.IsType("error") {
				t.Errorf("%s: IsError", m.Name)
			}
		}
		names = append(names, signature)
	}
	sort.Strings(names)

	errorsSeen := map[string]string{}
	record := func(name string, err error) {
		if err == nil {
			errorsSeen[name] = ""
			return
		}
		errorsSeen[name] = err.Error()
	}
	record("twice", b.Add(NewService(s)))
	record("function", b.Add(Service{instance: ipcFunction}))
	record("pointer to unnamed", b.Add(Service{instance: &struct{ A int }{}}))
	record("value", b.Add(Service{instance: ipcPoint{}}))
	record("generic", b.Add(NewService(&ipcGeneric[int]{})))

	// A second service whose method is given an ID already in use.
	RegisterBindingMethodID((*ipcCollider).Hit, 7)
	t.Cleanup(func() { UnregisterBindingMethodID((*ipcCollider).Hit) })
	record("collision", b.Add(NewService(&ipcCollider{})))

	// Lifecycle and HTTP methods are never exposed.
	internal := NewBindings(nil, nil)
	record("internal methods", internal.Add(NewService(&ipcLifecycle{})))
	if len(internal.boundMethods) != 0 {
		t.Errorf("internal methods bound: %v", internal.boundMethods)
	}

	func() {
		defer func() { errorsSeen["register non-function"] = fmt.Sprint(recover()) }()
		RegisterBindingMethodID(3, 3)
	}()
	UnregisterBindingMethodID(3)

	h.snapshot("ipc/binding_registration", map[string]any{"signatures": names, "errors": errorsSeen})
}

func ipcFunction() {}

type ipcGeneric[T any] struct{ v T }

type ipcCollider struct{}

func (*ipcCollider) Hit() {}

type ipcLifecycle struct{}

func (*ipcLifecycle) ServiceName() string                                  { return "lifecycle" }
func (*ipcLifecycle) ServiceStartup(context.Context, ServiceOptions) error { return nil }
func (*ipcLifecycle) ServiceShutdown() error                               { return nil }
func (*ipcLifecycle) ServeHTTP(http.ResponseWriter, *http.Request)         {}

type ipcHooked struct {
	name  string
	log   *[]string
	start error
	stop  error
}

func (s *ipcHooked) ServiceStartup(ctx context.Context, o ServiceOptions) error {
	*s.log = append(*s.log, "start "+s.name+" route="+o.Route)
	return s.start
}

func (s *ipcHooked) ServiceShutdown() error {
	*s.log = append(*s.log, "stop "+s.name)
	return s.stop
}

type ipcRouted struct{}

func (*ipcRouted) ServeHTTP(rw http.ResponseWriter, req *http.Request) {
	_, _ = rw.Write([]byte("served " + req.URL.Path))
}

type ipcPlainService struct{}

func TestHeadlessIPCServiceLifecycle(t *testing.T) {
	log := []string{}
	h := newHarness(t, func(o *Options) {
		o.ErrorHandler = func(err error) { log = append(log, "error: "+err.Error()) }
	})

	hooked := NewServiceWithOptions(&ipcHooked{name: "hooked", log: &log, stop: errors.New("stop failed")}, ServiceOptions{Route: "/hooked"})
	if err := h.app.startupService(hooked); err != nil {
		t.Fatal(err)
	}
	if err := h.app.startupService(NewServiceWithOptions(&ipcRouted{}, ServiceOptions{Route: "/routed"})); err != nil {
		t.Fatal(err)
	}
	startErr := h.app.startupService(NewService(&ipcPlainService{}))
	log = append(log, fmt.Sprint("plain: ", startErr))
	// A service with no bindable methods can be started again.
	log = append(log, fmt.Sprint("again: ", h.app.startupService(hooked)))
	log = append(log, fmt.Sprint("unbindable: ", h.app.startupService(Service{instance: ipcPoint{}})))

	get := func(path string) string {
		rw := httptest.NewRecorder()
		h.app.assets.ServeHTTP(rw, httptest.NewRequest(http.MethodGet, path, nil))
		return fmt.Sprintf("GET %s -> %d %q", path, rw.Code, rw.Body.String())
	}
	log = append(log, get("/routed/a/b"), get("/hooked/x"))

	h.app.options.Services = []Service{hooked, NewService(&ipcPlainService{})}
	h.app.shutdownServices()
	h.app.shutdownServices()

	names := []string{
		getServiceName(hooked),
		getServiceName(NewService(&ipcLifecycle{})),
		getServiceName(NewServiceWithOptions(&ipcLifecycle{}, ServiceOptions{Name: "explicit"})),
	}
	h.snapshot("ipc/service_lifecycle", map[string]any{"log": log, "names": names})

	if raw, err := json.Marshal(&CallError{Message: "m", Kind: TypeError}); err != nil || string(raw) != `{"message":"m","kind":"TypeError"}` {
		t.Errorf("CallError wire form = %s %v", raw, err)
	}
}
