package main

import (
	"context"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/constructor"
)

const dapProgram = `package main

import "fmt"

type counter struct{ count int }

func (c *counter) add() {
	c.count++
	fmt.Println("count", c.count)
}

func main() {
	c := &counter{}
	for i := 0; i < 3; i++ {
		c.add()
	}
}
`

// TestTheDebuggerDrivesARealDelve runs a program under Delve as a debug run does,
// and has Constructor's client stop it, read it, and let it finish.
func TestTheDebuggerDrivesARealDelve(t *testing.T) {
	delve, err := findDelve()
	if err != nil {
		t.Skip("Delve is not installed")
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte(dapProgram), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module counter\n\ngo 1.24\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	binary := filepath.Join(dir, "counter")
	build := exec.Command("go", "build", "-gcflags=all=-N -l", "-o", binary, ".")
	build.Dir = dir
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v: %s", err, output)
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := listener.Addr().String()
	listener.Close()
	cmd := exec.Command(delve, "exec", "--headless", "--listen="+address, "--api-version=2", "--accept-multiclient", binary)
	cmd.Env = append(os.Environ(), "DEBUGINFOD_URLS=")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	t.Cleanup(func() {
		_ = cmd.Process.Kill()
	})

	events := make(chan constructor.DebugEvent, 64)
	var debugger constructor.Debugger
	deadline := time.Now().Add(20 * time.Second)
	for debugger == nil {
		if time.Now().After(deadline) {
			t.Fatal("Delve never listened")
		}
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		debugger, err = connectDebugger(ctx, address, events)
		cancel()
		if err != nil {
			time.Sleep(100 * time.Millisecond)
		}
	}
	source := filepath.Join(dir, "main.go")
	results, err := debugger.SetBreakpoints(source, []constructor.Breakpoint{{Line: 8, Condition: "c.count == 1"}, {Line: 9, LogMessage: "logged {c.count}"}})
	if err != nil || len(results) != 2 || !results[0].Verified || results[0].Line != 8 {
		t.Fatalf("breakpoints %+v, %v", results, err)
	}
	if err := debugger.SetPanicBreak(true); err != nil {
		t.Fatal(err)
	}
	if err := debugger.Start(); err != nil {
		t.Fatal(err)
	}
	wait := func(kind constructor.DebugEventKind) constructor.DebugEvent {
		t.Helper()
		timeout := time.After(30 * time.Second)
		for {
			select {
			case event := <-events:
				if event.Kind == kind {
					return event
				}
			case <-timeout:
				t.Fatalf("no event %d", kind)
			}
		}
	}
	stop := wait(constructor.DebugStopped)
	frames, err := debugger.Stack(stop.Thread)
	if err != nil || len(frames) == 0 || frames[0].Line != 8 || !strings.HasSuffix(frames[0].Name, "add") {
		t.Fatalf("stack %+v, %v", frames, err)
	}
	scopes, err := debugger.Scopes(frames[0].ID)
	if err != nil || len(scopes) == 0 {
		t.Fatalf("scopes %+v, %v", scopes, err)
	}
	variables, err := debugger.Variables(scopes[0].Reference)
	if err != nil || len(variables) == 0 || variables[0].Name != "c" || variables[0].Reference == 0 {
		t.Fatalf("variables %+v, %v", variables, err)
	}
	// The condition: count is 1 on the second pass, so the first was passed by.
	value, err := debugger.Evaluate("c.count * 10", frames[0].ID)
	if err != nil || value.Value != "10" {
		t.Fatalf("evaluate = %+v, %v", value, err)
	}
	if _, err := debugger.Evaluate("nothing.here", frames[0].ID); err == nil {
		t.Fatal("a wrong expression was not refused")
	}
	if err := debugger.Next(stop.Thread); err != nil {
		t.Fatal(err)
	}
	wait(constructor.DebugStopped)
	if err := debugger.Continue(stop.Thread); err != nil {
		t.Fatal(err)
	}
	logged := false
	timeout := time.After(30 * time.Second)
	for !logged {
		select {
		case event := <-events:
			// The step stood on the logpoint's line, so the next pass is the one it logs.
			logged = event.Kind == constructor.DebugOutput && event.Text == "logged 3\n"
			if event.Kind == constructor.DebugOutput {
				t.Logf("output %q (%s)", event.Text, event.Category)
			}
		case <-timeout:
			t.Fatal("the logpoint wrote nothing")
		}
	}
	wait(constructor.DebugTerminated)
	debugger.Close()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("Delve outlived the session that ended it")
	}
}

// TestABreakpointPlacesThroughALinkedFolder is /home being a link to /var/home: the
// build names files by the link, the editor by where they really are, and Delve only
// matches a breakpoint's file by the build's name.
func TestABreakpointPlacesThroughALinkedFolder(t *testing.T) {
	delve, err := findDelve()
	if err != nil {
		t.Skip("Delve is not installed")
	}
	base := t.TempDir()
	real := filepath.Join(base, "var", "home", "app")
	if err := os.MkdirAll(real, 0o755); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(base, "home")
	if err := os.Symlink(filepath.Join(base, "var", "home"), link); err != nil {
		t.Fatal(err)
	}
	built := filepath.Join(link, "app")
	if err := os.WriteFile(filepath.Join(real, "main.go"), []byte(dapProgram), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(real, "go.mod"), []byte("module counter\n\ngo 1.24\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	binary := filepath.Join(real, "counter")
	build := exec.Command("go", "build", "-gcflags=all=-N -l", "-o", binary, ".")
	build.Dir, build.Env = built, append(os.Environ(), "PWD="+built)
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v: %s", err, output)
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := listener.Addr().String()
	listener.Close()
	cmd := exec.Command(delve, "exec", "--headless", "--listen="+address, "--api-version=2", "--accept-multiclient", binary)
	cmd.Env = append(os.Environ(), "DEBUGINFOD_URLS=")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cmd.Process.Kill(); _ = cmd.Wait() })
	events := make(chan constructor.DebugEvent, 64)
	var debugger constructor.Debugger
	for deadline := time.Now().Add(20 * time.Second); debugger == nil; {
		if time.Now().After(deadline) {
			t.Fatal("Delve never listened")
		}
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		debugger, err = connectDebugger(ctx, address, events)
		cancel()
		if err != nil {
			time.Sleep(100 * time.Millisecond)
		}
	}
	defer debugger.Close()
	results, err := debugger.SetBreakpoints(filepath.Join(real, "main.go"), []constructor.Breakpoint{{Line: 8}})
	if err != nil || len(results) != 1 || !results[0].Verified {
		t.Fatalf("a breakpoint by the file's real path was not placed: %+v, %v", results, err)
	}
	if err := debugger.Start(); err != nil {
		t.Fatal(err)
	}
	timeout := time.After(30 * time.Second)
	for {
		select {
		case event := <-events:
			if event.Kind == constructor.DebugStopped {
				return
			}
		case <-timeout:
			t.Fatal("the app never stopped at the breakpoint")
		}
	}
}

func TestPathDifference(t *testing.T) {
	p := filepath.FromSlash // the paths are this system's, separators and all
	for _, c := range []struct{ built, real, wantBuilt, wantReal string }{
		{p("/home/ada/p/main.go"), p("/var/home/ada/p/main.go"), "", p("/var")},
		{p("/p/main.go"), p("/p/main.go"), p("/p/main.go"), p("/p/main.go")},
	} {
		if b, r := pathDifference(c.built, c.real); c.built != c.real && (b != c.wantBuilt || r != c.wantReal) {
			t.Errorf("pathDifference(%q, %q) = %q, %q", c.built, c.real, b, r)
		}
	}
	s := &dapSession{built: p("/home"), real: p("/var/home")}
	if got := s.builtPath(p("/var/home/ada/p/views/a.go")); got != p("/home/ada/p/views/a.go") {
		t.Errorf("builtPath = %q", got)
	}
	if got := s.builtPath(p("/var/homestead/a.go")); got != p("/var/homestead/a.go") {
		t.Errorf("a folder that only starts the same was changed: %q", got)
	}
}

const longProgram = `package main

import "fmt"

func main() {
	items := make([]int, 200)
	for i := range items {
		items[i] = i * i
	}
	fmt.Println(len(items))
}
`

// realDelve builds program and runs it under Delve, attached and stopped at line.
func realDelve(t *testing.T, program string, line int) (constructor.Debugger, chan constructor.DebugEvent, constructor.DebugEvent) {
	t.Helper()
	delve, err := findDelve()
	if err != nil {
		t.Skip("Delve is not installed")
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte(program), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module program\n\ngo 1.24\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	binary := filepath.Join(dir, "program")
	build := exec.Command("go", "build", "-gcflags=all=-N -l", "-o", binary, ".")
	build.Dir = dir
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v: %s", err, output)
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := listener.Addr().String()
	listener.Close()
	cmd := exec.Command(delve, "exec", "--headless", "--listen="+address, "--api-version=2", "--accept-multiclient", binary)
	cmd.Env = append(os.Environ(), "DEBUGINFOD_URLS=")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cmd.Process.Kill(); _ = cmd.Wait() })
	events := make(chan constructor.DebugEvent, 64)
	var debugger constructor.Debugger
	for deadline := time.Now().Add(20 * time.Second); debugger == nil; {
		if time.Now().After(deadline) {
			t.Fatal("Delve never listened")
		}
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		debugger, err = connectDebugger(ctx, address, events)
		cancel()
		if err != nil {
			time.Sleep(100 * time.Millisecond)
		}
	}
	t.Cleanup(debugger.Close)
	if _, err := debugger.SetBreakpoints(filepath.Join(dir, "main.go"), []constructor.Breakpoint{{Line: line}}); err != nil {
		t.Fatal(err)
	}
	if err := debugger.Start(); err != nil {
		t.Fatal(err)
	}
	timeout := time.After(30 * time.Second)
	for {
		select {
		case event := <-events:
			if event.Kind == constructor.DebugStopped {
				return debugger, events, event
			}
		case <-timeout:
			t.Fatal("the program never stopped")
		}
	}
}

func TestALongSliceComesAPageAtATime(t *testing.T) {
	debugger, _, stop := realDelve(t, longProgram, 10)
	frames, err := debugger.Stack(stop.Thread)
	if err != nil || len(frames) == 0 {
		t.Fatal(frames, err)
	}
	scopes, err := debugger.Scopes(frames[0].ID)
	if err != nil || len(scopes) == 0 {
		t.Fatal(scopes, err)
	}
	locals, err := debugger.Variables(scopes[0].Reference)
	if err != nil {
		t.Fatal(err)
	}
	var items constructor.DebugVariable
	for _, v := range locals {
		if v.Name == "items" {
			items = v
		}
	}
	if items.Indexed != 200 {
		t.Fatalf("items says %d items: %+v", items.Indexed, items)
	}
	first, err := debugger.Variables(items.Reference)
	if err != nil || len(first) >= 200 {
		t.Fatalf("the first page has %d items, %v", len(first), err)
	}
	page, err := debugger.MoreVariables(items.Reference, 150, 10)
	if err != nil || len(page) != 10 || page[0].Name != "[150]" || page[0].Value != "22500" {
		t.Fatalf("page %+v, %v", page, err)
	}
}
