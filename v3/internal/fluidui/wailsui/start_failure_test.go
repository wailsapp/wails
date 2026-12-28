//go:build (windows && !server) || (darwin && !ios) || (linux && (cgo || purego || fluidui) && !gtk3 && !android && !server)

package wailsui

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/internal/gpudevice"
	"github.com/wailsapp/wails/v3/pkg/application"
)

const (
	childApp = "WAILSUI_TEST_CHILD" // which application a test process is to be
	refusal  = "hardware GPU required, but OpenGL initialised software device \"llvmpipe\""
	// failureStop is how long a stopped process may take. A dialog must not hold it.
	failureStop = 10 * time.Second
)

func init() {
	if os.Getenv(childApp) != "" {
		runtime.LockOSThread() // the application's main thread
	}
}

func TestMain(m *testing.M) {
	switch os.Getenv(childApp) {
	case "":
		os.Exit(m.Run())
	case "refused":
		checkDevice = func(*gpudevice.Policy) (gpudevice.Info, error) { return gpudevice.Info{}, errors.New(refusal) }
		failureChildApp(sessionWithImage)
	case "no session":
		failureChildApp(func(Metrics) (Session, error) { return Session{}, errors.New(refusal) })
	case "reopen":
		reopenChildApp()
	case "new size":
		newSizeChildApp()
	}
	fmt.Println("the application returned from Run")
	os.Exit(0)
}

type stillGame struct{}

func (stillGame) Update() error                       { return nil }
func (stillGame) Draw(*gpu.Image)                     {}
func (stillGame) Layout(width, height int) (int, int) { return width, height }

// sessionWithImage needs the renderer, as every real session does.
func sessionWithImage(Metrics) (Session, error) {
	gpu.NewImage(8, 8)
	return Session{Game: stillGame{}}, nil
}

// failureChildApp opens a second window as the first fails, which is the order
// that panicked on Linux, where a session is built in a window's first frame.
func failureChildApp(session func(Metrics) (Session, error)) {
	app := application.New(application.Options{Name: "Start failure", Mac: application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true}})
	options := func() Options {
		return Options{NewSession: session, OnError: func(err error) { fmt.Fprintln(os.Stderr, "OnError:", err) }}
	}
	first, err := NewWindow(app, options())
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(3)
	}
	go func() {
		<-first.Done()
		_, _ = NewWindow(app, options())
	}()
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
}

// TestFailureEndsTheProcessWithTheReason runs a real application with real windows.
// No machine here hands out a software driver, so the policy's verdict is injected.
func TestFailureEndsTheProcessWithTheReason(t *testing.T) {
	if testing.Short() {
		t.Skip("opens windows")
	}
	if runtime.GOOS == "linux" && os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
		t.Skip("no display")
	}
	for _, failure := range []string{"refused", "no session"} {
		t.Run(failure, func(t *testing.T) {
			executable, err := os.Executable()
			if err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command(executable)
			cmd.Env = append(os.Environ(), childApp+"="+failure)
			var stdout, stderr bytes.Buffer
			cmd.Stdout, cmd.Stderr = &stdout, &stderr
			err = cmd.Run()
			var exit *exec.ExitError
			if !errors.As(err, &exit) || exit.ExitCode() != 1 {
				t.Fatalf("exit %v, want status 1\nstdout: %s\nstderr: %s", err, stdout.String(), stderr.String())
			}
			output := stdout.String() + stderr.String()
			if strings.Contains(output, "panic:") || strings.Contains(output, "goroutine ") {
				t.Fatalf("panicked:\n%s", output)
			}
			lines := strings.Split(strings.TrimSpace(stderr.String()), "\n")
			if last := lines[len(lines)-1]; last != refusal {
				t.Fatalf("the last line on stderr is %q\n%s", last, output)
			}
			if strings.Contains(output, "OnError:") {
				t.Fatalf("the reason was also reported:\n%s", output)
			}
		})
	}
}

// startFailure runs a refused application with stderr going to a file, and returns
// the running command.
func startFailure(t *testing.T, stderr *os.File) *exec.Cmd {
	t.Helper()
	if testing.Short() {
		t.Skip("opens windows")
	}
	if runtime.GOOS == "linux" && os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
		t.Skip("no display")
	}
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(executable)
	cmd.Env = append(slices.DeleteFunc(os.Environ(), func(entry string) bool {
		return strings.HasPrefix(entry, "CI=") || strings.HasPrefix(entry, "SSH_CONNECTION=")
	}), childApp+"=refused")
	cmd.Stderr = stderr
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cmd.Process.Kill() })
	return cmd
}

func waitForFailure(t *testing.T, cmd *exec.Cmd) {
	t.Helper()
	exited := make(chan error, 1)
	go func() { exited <- cmd.Wait() }()
	select {
	case err := <-exited:
		var exit *exec.ExitError
		if !errors.As(err, &exit) || exit.ExitCode() != 1 {
			t.Fatalf("exit %v, want status 1", err)
		}
	case <-time.After(failureStop):
		t.Fatal("the process was still running: nothing should hold a refusal open")
	}
}

// TestALogFileGetsTheReasonAndNoDialog is an agent's ./app > log 2>&1.
func TestALogFileGetsTheReasonAndNoDialog(t *testing.T) {
	log, err := os.Create(filepath.Join(t.TempDir(), "app.log"))
	if err != nil {
		t.Fatal(err)
	}
	defer log.Close()
	waitForFailure(t, startFailure(t, log))
	written, err := os.ReadFile(log.Name())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(written), refusal) {
		t.Fatalf("the reason is not in the log:\n%s", written)
	}
}

// TestASignalEndsTheDialog is what timeout(1) does: stderr goes nowhere, so the
// application waits for an answer that is not coming.
func TestASignalEndsTheDialog(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows has no SIGTERM to send")
	}
	null, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer null.Close()
	cmd := startFailure(t, null)
	time.Sleep(2 * time.Second)
	if err := cmd.Process.Signal(syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	waitForFailure(t, cmd)
}

func TestStartFailureRules(t *testing.T) {
	reset := func() { starting = startState{} }
	reset()
	t.Cleanup(reset)
	told := 0
	tellFailure = func(error) { told++ }
	t.Cleanup(func() { tellFailure = showFailure })
	failure := errors.New("no GPU")
	quit := make(chan error, 2)
	window := func() *Window { return &Window{done: make(chan struct{}), quit: func(err error) { quit <- err }} }

	reported := 0
	window().complete(failure, func(error) { reported++ })
	if got := <-quit; got != failure || reported != 0 {
		t.Fatalf("quit with %v, reported %d times", got, reported)
	}
	if starting.err() != failure {
		t.Fatal("the failure was not kept")
	}
	if told != 1 {
		t.Fatalf("told %d times", told)
	}
	starting.tell()
	if told != 1 {
		t.Fatal("a second window told it again")
	}
	built := false
	if _, err := guarded(func(Metrics) (Session, error) { built = true; return Session{}, nil })(Metrics{}); err != failure || built {
		t.Fatalf("a session was built after the failure: %v", err)
	}

	// A window that the application can do without says so, and the others still open.
	reset()
	Options{Optional: true}.window(&application.App{}).complete(failure, func(error) { reported++ })
	if reported != 1 || len(quit) != 0 || starting.err() != nil || told != 1 {
		t.Fatalf("an optional window ended the process: reported %d, quits %d, told %d", reported, len(quit), told)
	}
	if (Options{}).window(&application.App{}).quit == nil {
		t.Fatal("an ordinary window has to end a process with nothing to show")
	}
	reported = 0

	reset()
	starting.started()
	window().complete(failure, func(error) { reported++ })
	if reported != 1 || len(quit) != 0 || starting.err() != nil {
		t.Fatalf("a running application ended over one window: reported %d, quits %d", reported, len(quit))
	}
	window().complete(nil, func(error) { reported++ })
	if reported != 1 || len(quit) != 0 {
		t.Fatal("an ordinary close counted as a failure")
	}
	if told != 1 {
		t.Fatal("a failure after the start was told as one before it")
	}

	// A phone's second window, made before the first has started, is not shown; the
	// application goes on with the first.
	reset()
	second := fmt.Errorf("window %q: %w", "stats", errOneWindow)
	window().complete(second, func(error) { reported++ })
	if reported != 2 || len(quit) != 0 || starting.err() != nil {
		t.Fatalf("a window a phone does not show ended the application: reported %d, quits %d", reported, len(quit))
	}
}

func TestNobodyReadsTheNullDevice(t *testing.T) {
	null, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer null.Close()
	if stderrIsRead(null) {
		t.Fatal("what Constructor gives an application it opens counts as being read, so no dialog shows")
	}
}

func TestStderrIsReadThroughAPipeOrATerminal(t *testing.T) {
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	if !stderrIsRead(writer) {
		t.Error("a pipe is how wails3 dev and the Console read an application")
	}
	writer.Close()
	if stderrIsRead(writer) {
		t.Error("a closed stderr, as a Windows application has, has no reader")
	}
	null, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer null.Close()
	if stderrIsRead(null) {
		t.Error("nobody reads the null device, which is what Finder gives")
	}
	asked, err := os.Create(filepath.Join(t.TempDir(), "app.log"))
	if err != nil {
		t.Fatal(err)
	}
	defer asked.Close()
	if !stderrIsRead(asked) {
		t.Error("a redirect to a file means someone will read it, as an agent does with its log")
	}
	for _, name := range []string{"/home/user/.xsession-errors", "/home/user/.local/share/sddm/wayland-session.log"} {
		if !isSessionLog(name) {
			t.Errorf("nobody is watching %s", name)
		}
	}
	if isSessionLog("/tmp/notes.log") || isSessionLog("") {
		t.Error("that is not a session log")
	}
}

func TestADialogIsOnlyForSomeoneWhoCanSeeIt(t *testing.T) {
	null, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer null.Close()
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	defer writer.Close()
	desktop := map[string]string{"DISPLAY": ":0"}
	env := func(values map[string]string) func(string) string {
		return func(name string) string { return values[name] }
	}
	if !dialogNeeded(null, env(desktop)) {
		t.Error("started from a desktop, nothing else will say why")
	}
	if dialogNeeded(writer, env(desktop)) {
		t.Error("a reader of stderr needs no dialog")
	}
	for _, name := range []string{"CI", "SSH_CONNECTION"} {
		if dialogNeeded(null, env(map[string]string{"DISPLAY": ":0", name: "1"})) {
			t.Errorf("%s means nobody is at this screen", name)
		}
	}
	if runtime.GOOS == "linux" && dialogNeeded(null, env(nil)) {
		t.Error("with no display there is nowhere to show one")
	}
}

// TestAWindowHoldsTheApplicationUntilTheReasonIsRead is the order that matters: the
// window's close must not finish until the dialog has been dismissed.
func TestAWindowHoldsTheApplicationUntilTheReasonIsRead(t *testing.T) {
	reset := func() { starting = startState{} }
	reset()
	t.Cleanup(reset)
	dismissed := make(chan struct{})
	tellFailure = func(error) { <-dismissed }
	t.Cleanup(func() { tellFailure = showFailure })
	starting.fail(errors.New("no GPU"))

	closed := make(chan struct{})
	native := heldOpen(&application.NativeContentOptions{Close: func(done func()) { done() }})
	native.Close(func() { close(closed) })
	select {
	case <-closed:
		t.Fatal("the window closed under the dialog")
	case <-time.After(50 * time.Millisecond):
	}
	close(dismissed)
	select {
	case <-closed:
	case <-time.After(5 * time.Second):
		t.Fatal("the window never closed")
	}
}

func TestAnOrdinaryCloseIsNotHeld(t *testing.T) {
	reset := func() { starting = startState{} }
	reset()
	t.Cleanup(reset)
	closed := make(chan struct{})
	native := heldOpen(&application.NativeContentOptions{Close: func(done func()) { done() }})
	native.Close(func() { close(closed) })
	select {
	case <-closed:
	case <-time.After(5 * time.Second):
		t.Fatal("the window never closed")
	}
}

func TestOnlyTheLastWindowToCloseWaitsToSettle(t *testing.T) {
	settled := 0
	settle := func() { settled++ }
	window := func() *application.NativeContentOptions {
		return settledLast(&application.NativeContentOptions{Close: func(done func()) { done() }}, settle)
	}
	first, second := window(), window()
	closes := func(native *application.NativeContentOptions) {
		t.Helper()
		closed := make(chan struct{})
		native.Close(func() { close(closed) })
		select {
		case <-closed:
		case <-time.After(5 * time.Second):
			t.Fatal("the window never closed")
		}
	}
	closes(first)
	closes(first) // an application quitting closes a window again
	if settled != 0 {
		t.Fatal("a window closed while another is open waited for it")
	}
	closes(second)
	if settled != 1 {
		t.Fatalf("settled %d times", settled)
	}
}

func TestSettleComesBeforeTheWindowGoes(t *testing.T) {
	release := make(chan struct{})
	native := settledLast(&application.NativeContentOptions{Close: func(done func()) { done() }}, func() { <-release })
	closed := make(chan struct{})
	native.Close(func() { close(closed) })
	select {
	case <-closed:
		t.Fatal("the window went before its work settled")
	case <-time.After(50 * time.Millisecond):
	}
	close(release)
	select {
	case <-closed:
	case <-time.After(5 * time.Second):
		t.Fatal("the window never closed")
	}
}
