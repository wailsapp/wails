package dev

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/rjeczalik/notify"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/wailsapp/wails/v3/internal/report"
	"github.com/wailsapp/wails/v3/internal/wake/manifest"
)

// script drives Run with fake operations and records every call and event in
// order. A step only advances once the previous one produced its final event.
type script struct {
	t        *testing.T
	mu       sync.Mutex
	trace    []string
	counts   map[string]int
	fail     map[string]error // keyed "Operation#n"
	configs  []manifest.Config
	changed  bool
	stopApp  bool
	fatal    bool // the steps end the session, so no quit command is sent
	events   chan Event
	controls chan string
	watch    chan notify.EventInfo
	kinds    map[string]EventKind
	procs    map[string]*scriptProcess
}

type scriptProcess struct {
	script *script
	name   string
	done   chan struct{}
	once   sync.Once
	err    error
}

func (p *scriptProcess) Done() <-chan struct{} { return p.done }
func (p *scriptProcess) Err() error            { return p.err }
func (p *scriptProcess) Stop(time.Duration) {
	p.script.record("stop " + p.name)
	p.once.Do(func() { close(p.done) })
}
func (p *scriptProcess) NeedsStopBeforeReplacement() bool { return p.script.stopApp }
func (p *scriptProcess) Discard()                         { p.script.record("discard " + p.name) }
func (p *scriptProcess) exit(err error)                   { p.err = err; p.once.Do(func() { close(p.done) }) }

type scriptWatch struct {
	script *script
	name   string
}

func (w *scriptWatch) Events() <-chan notify.EventInfo { return w.script.watch }
func (w *scriptWatch) Stop()                           { w.script.record("stop " + w.name) }
func (w *scriptWatch) Classify(_ manifest.Config, e notify.EventInfo) EventKind {
	return w.script.kinds[e.Path()]
}
func (w *scriptWatch) ContainsInput(_ manifest.Config, path string) bool {
	return !strings.Contains(path, "empty")
}

func newScript(t *testing.T) *script {
	config := manifest.Config{Root: "/project"}
	config.Dev.DebounceMS = 1
	config.Frontend.Directory = "frontend"
	return &script{
		t: t, counts: map[string]int{}, fail: map[string]error{}, configs: []manifest.Config{config}, changed: true,
		events: make(chan Event, 256), controls: make(chan string), watch: make(chan notify.EventInfo),
		kinds: map[string]EventKind{"source": Source, "ignored": Ignore, "dir": Directory, "emptydir": Directory, "gitignore": GitIgnore},
		procs: map[string]*scriptProcess{},
	}
}

func (s *script) record(line string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.trace = append(s.trace, line)
}

func (s *script) snapshot() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return strings.Join(s.trace, "\n") + "\n"
}

// call records an operation and returns its ordinal name and scripted error.
func (s *script) call(operation string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.counts[operation]++
	name := fmt.Sprintf("%s#%d", operation, s.counts[operation])
	s.trace = append(s.trace, name)
	return name, s.fail[name]
}

func (s *script) process(kind, operation string) (Process, error) {
	name, err := s.call(operation)
	if err != nil {
		return nil, err
	}
	p := &scriptProcess{script: s, name: kind + " of " + name, done: make(chan struct{})}
	s.mu.Lock()
	s.procs[kind] = p
	s.mu.Unlock()
	return p, nil
}

func (s *script) proc(kind string) *scriptProcess {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.procs[kind]
}

func (s *script) watches(operation string) (WatchSet, error) {
	name, err := s.call(operation)
	if err != nil {
		return nil, err
	}
	return &scriptWatch{s, "watches of " + name}, nil
}

func (s *script) operations() Operations {
	return Operations{
		GenerateBindings: func(context.Context, *manifest.Loaded) error { _, err := s.call("GenerateBindings"); return err },
		Getwd:            func() (string, error) { _, err := s.call("Getwd"); return "/project", err },
		Load: func(string, string) (*manifest.Loaded, error) {
			_, err := s.call("Load")
			if err != nil {
				return nil, err
			}
			s.mu.Lock()
			config := s.configs[min(s.counts["Load"], len(s.configs))-1]
			s.mu.Unlock()
			return &manifest.Loaded{Config: config}, nil
		},
		Target: func(string) (string, string, error) { _, err := s.call("Target"); return "", "", err },
		Plan: func(_ *manifest.Loaded, _, _ string, args []string) error {
			_, err := s.call("Plan")
			s.record(fmt.Sprint("args ", args))
			return err
		},
		CheckPort: func(host string, port int) error {
			_, err := s.call("CheckPort")
			s.record(fmt.Sprintf("port %s:%d", host, port))
			return err
		},
		Build: func(ctx context.Context, _ *manifest.Loaded, _, _, url string, _ int) (BuildResult, error) {
			_, err := s.call("Build")
			s.record(fmt.Sprintf("url %s forced=%t generation=%d", url, IsForcedRebuild(ctx), Generation(ctx)))
			return BuildResult{}, err
		},
		StartFrontend: func(string, manifest.Config, string, int, string) (Process, error) {
			return s.process("frontend", "StartFrontend")
		},
		WaitFrontendReady: func(context.Context, Process, string, time.Duration) error {
			_, err := s.call("WaitFrontendReady")
			return err
		},
		BinaryPath: func(string, BuildResult, string, string) (string, error) {
			_, err := s.call("BinaryPath")
			return "bin", err
		},
		StartApp: func(_, _, _ string, _ int, args []string) (Process, error) {
			p, err := s.process("app", "StartApp")
			s.record(fmt.Sprint("args ", args))
			return p, err
		},
		WaitReady:      func(context.Context, Process, time.Duration) error { _, err := s.call("WaitReady"); return err },
		StartWatches:   func(string, manifest.Config) (WatchSet, error) { return s.watches("StartWatches") },
		RestartWatches: func(string, manifest.Config, WatchSet) (WatchSet, error) { return s.watches("RestartWatches") },
		RestoreFrontend: func(context.Context, string, manifest.Config, int, string, string) (Process, error) {
			return s.process("frontend", "RestoreFrontend")
		},
		RestoreApp: func(context.Context, string, Process, string, int) (Process, error) {
			return s.process("app", "RestoreApp")
		},
		BackendChanged: func(BuildResult, string, string) bool { s.call("BackendChanged"); return s.changed },
	}
}

func (s *script) await(match func(Event) bool) {
	s.t.Helper()
	for {
		select {
		case e := <-s.events:
			if match(e) {
				return
			}
		case <-time.After(10 * time.Second):
			s.t.Fatalf("timed out; trace:\n%s", s.snapshot())
		}
	}
}

func finished(e Event) bool { return e.Phase == "updated" || e.Diagnostic != nil }

func (s *script) sync() {
	s.controls <- "h"
	s.await(func(e Event) bool { return e.Phase == "controls" })
}
func (s *script) rebuild(command string) {
	s.controls <- command
	s.await(finished)
}
func (s *script) change(path string) { s.watch <- watchPath(path) }

type watchPath string

func (p watchPath) Path() string      { return string(p) }
func (watchPath) Event() notify.Event { return notify.Write }
func (watchPath) Sys() any            { return nil }

// run starts the session, performs the steps once it is running, then quits
// unless the steps already made Run return.
func (s *script) run(options Options, steps func()) string {
	s.t.Helper()
	var output strings.Builder
	o := NewOutput(&output, report.Normal)
	o.Observe(func(e Event) {
		line := fmt.Sprintf("  event g%d %s/%s %q", e.Generation, e.Component, e.Phase, e.Message)
		if e.Diagnostic != nil {
			line += fmt.Sprintf(" error=%q", e.Diagnostic.Error())
		}
		s.record(line)
		s.events <- e
	})
	options.Output, options.Controls = o, s.controls
	result := make(chan error, 1)
	returned := make(chan struct{})
	go func() {
		result <- Run(context.Background(), options, s.operations())
		close(returned)
	}()
	if steps != nil {
		s.await(func(e Event) bool { return e.Phase == "controls" })
		steps()
		if !s.fatal {
			select {
			case s.controls <- "q":
			case <-returned:
			}
		}
	}
	select {
	case err := <-result:
		if err != nil {
			var diagnostic *Diagnostic
			require.ErrorAs(s.t, err, &diagnostic)
			s.record(fmt.Sprintf("return g%d %s", diagnostic.Generation, err))
		} else {
			s.record("return <nil>")
		}
	case <-time.After(10 * time.Second):
		s.t.Fatalf("Run did not return; trace:\n%s", s.snapshot())
	}
	return strings.ReplaceAll(s.snapshot(), runtime.GOOS+"/"+runtime.GOARCH, "$HOST")
}

func TestSessionControlTrace(t *testing.T) {
	s := newScript(t)
	assertGolden(t, "session-controls.txt", s.run(Options{}, func() {
		s.rebuild("r")
		s.rebuild("b")
		s.changed = false
		s.rebuild(" RESTART ")
		s.rebuild("bindings")
		s.controls <- "f"
		s.sync()
		s.controls <- "c"
		s.controls <- "nonsense"
		s.sync()
	}))
}

func TestSessionWatchTrace(t *testing.T) {
	s := newScript(t)
	s.changed = false
	s.fail["RestartWatches#3"] = errors.New("watch limit")
	s.fail["RestartWatches#5"] = errors.New("bad ignore file")
	assertGolden(t, "session-watch.txt", s.run(Options{}, func() {
		s.change("ignored")
		s.change("source")
		s.await(finished)
		s.change("emptydir")
		s.change("dir")
		s.await(finished) // RestartWatches#2 succeeds and rebuilds
		s.change("dir")
		s.await(finished) // RestartWatches#3 fails
		s.change("gitignore")
		s.await(finished)
		s.change("gitignore")
		s.await(finished)
	}))
}

func TestSessionFailureTraces(t *testing.T) {
	changedFrontend := func(s *script) {
		next := s.configs[0]
		next.Frontend.Dev = []string{"other"}
		next.Dev.Watch = []string{"src"}
		s.configs = append(s.configs, next)
	}
	boom := errors.New("boom")
	for _, tc := range []struct {
		name      string
		setup     func(*script)
		stopFirst bool
		commands  []string
	}{
		{"build", func(s *script) { s.fail["Build#2"] = boom }, false, []string{"r"}},
		{"load", func(s *script) { s.fail["Load#2"] = boom }, false, []string{"r"}},
		{"bindings", func(s *script) { s.fail["GenerateBindings#1"] = boom }, false, []string{"b"}},
		{"binary-path", func(s *script) { s.fail["BinaryPath#2"] = boom }, false, []string{"r"}},
		{"start-app", func(s *script) { s.fail["StartApp#2"] = boom }, false, []string{"r"}},
		{"ready", func(s *script) { s.fail["WaitReady#2"] = boom }, false, []string{"r"}},
		{"ready-stop-first", func(s *script) { s.fail["WaitReady#2"] = boom }, true, []string{"r"}},
		{"stop-first", func(*script) {}, true, []string{"r"}},
		{"restore-app", func(s *script) { s.fail["StartApp#2"], s.fail["RestoreApp#1"] = boom, errors.New("gone") }, true, []string{"r"}},
		{"frontend-changed", changedFrontend, false, []string{"b"}},
		{"frontend-changed-start", func(s *script) { changedFrontend(s); s.fail["StartFrontend#2"] = boom }, false, []string{"b"}},
		{"frontend-changed-ready", func(s *script) { changedFrontend(s); s.fail["WaitFrontendReady#2"] = boom }, false, []string{"b"}},
		{"frontend-changed-restore", func(s *script) {
			changedFrontend(s)
			s.fail["StartFrontend#2"], s.fail["RestoreFrontend#1"] = boom, errors.New("gone")
		}, false, []string{"b"}},
		{"frontend-changed-app", func(s *script) { changedFrontend(s); s.fail["StartApp#2"] = boom }, false, []string{"b"}},
		{"frontend-changed-app-restore", func(s *script) {
			changedFrontend(s)
			s.fail["StartApp#2"], s.fail["RestoreFrontend#1"] = boom, errors.New("gone")
		}, false, []string{"b"}},
		{"watch-reconfigure", func(s *script) { changedFrontend(s); s.fail["StartWatches#2"] = boom }, false, []string{"b"}},
		{"restart-frontend-start", func(s *script) { s.fail["StartFrontend#2"] = boom }, false, []string{"f"}},
		{"restart-frontend-ready", func(s *script) { s.fail["WaitFrontendReady#2"] = boom }, false, []string{"f"}},
		{"restart-frontend-restore", func(s *script) { s.fail["StartFrontend#2"], s.fail["RestoreFrontend#1"] = boom, errors.New("gone") }, false, []string{"f"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := newScript(t)
			s.stopApp = tc.stopFirst
			s.fatal = tc.name == "restore-app" || strings.HasSuffix(tc.name, "-restore")
			tc.setup(s)
			assertGolden(t, "session-"+tc.name+".txt", s.run(Options{}, func() {
				for _, command := range tc.commands {
					s.controls <- command
					// Fatal transitions end the session without a final event.
					if !s.fatal {
						s.await(finished)
					}
				}
			}))
		})
	}
}

func TestSessionStartupTraces(t *testing.T) {
	var out strings.Builder
	for _, operation := range []string{"Getwd", "Load", "Target", "CheckPort", "Build", "StartFrontend", "WaitFrontendReady", "BinaryPath", "StartApp", "WaitReady", "StartWatches"} {
		s := newScript(t)
		s.fail[operation+"#1"] = errors.New("boom")
		fmt.Fprintf(&out, "== %s fails\n%s", operation, s.run(Options{}, nil))
	}
	fmt.Fprintf(&out, "== plan\n%s", newScript(t).run(Options{Plan: true, Args: []string{"-x"}}, nil))
	fmt.Fprintf(&out, "== profile\n%s", newScript(t).run(Options{Profile: "release"}, nil))
	assertGolden(t, "session-startup.txt", out.String())
	trace := newScript(t).run(Options{Secure: true, Host: "::1", VitePort: 5000}, func() {})
	assert.Contains(t, trace, "url https://[::1]:5000 forced=false generation=0")
}

func TestSessionProcessExit(t *testing.T) {
	for _, name := range []string{"frontend", "app"} {
		s := newScript(t)
		s.fatal = true
		trace := s.run(Options{}, func() { s.proc(name).exit(errors.New("crashed")) })
		component := map[string]string{"frontend": "frontend", "app": "backend"}[name]
		assert.Contains(t, trace, "return g0 "+component+" exit: "+component+" process exited unexpectedly: crashed")
	}
	s := newScript(t)
	s.fatal = true
	trace := s.run(Options{}, func() { close(s.watch) })
	assert.Contains(t, trace, "return g0 session running: project watcher stopped unexpectedly")
}

func TestOutputFormatting(t *testing.T) {
	var written strings.Builder
	o := NewOutput(&written, report.Verbose)
	reporter := o.BuildReporter(3)
	reporter.BuildStart("build", "host", 2)
	step := reporter.StepStart("compile", "Compile")
	reporter.StepInfo(step, "info")
	reporter.StepCommand(step, "go build")
	reporter.StepOutput(step, "line")
	for _, status := range []report.Status{report.StatusCached, report.StatusSkipped, report.StatusFailed} {
		reporter.StepEnd(step, status, time.Millisecond)
	}
	reporter.StepFailed(step, report.Failure{Command: "go build", Output: "broken", ExitCode: 2, Err: errors.New("exit 2")})
	reporter.BuildEnd(time.Second, true)
	reporter.BuildEnd(time.Second, false)
	reporter.BuildCanceled(time.Second)
	reporter.Artifact(report.Artifact{Path: "bin/app"})
	lines := o.Writer("app", "stdout")
	_, _ = lines.Write([]byte("one\ntwo\npart"))
	require.NoError(t, lines.Close())
	long := o.Writer("app", "stderr")
	n, err := long.Write([]byte(strings.Repeat("a", 65536+3)))
	require.NoError(t, err)
	assert.Equal(t, 65539, n)
	require.NoError(t, long.Close())
	o.Failure(1, "c", "p", errors.New("bad"), "kept")
	o.Clear()
	assertGolden(t, "output-verbose.txt", strings.ReplaceAll(written.String(), strings.Repeat("a", 65536), "<64KiB>"))

	written.Reset()
	quiet := NewOutput(&written, report.Silent)
	quiet.Status(0, "a", "b", "hidden")
	_, _ = quiet.Writer("app", "stdout").Write([]byte("hidden\n"))
	quiet.Failure(4, "outer", "phase", &Diagnostic{Component: "inner", Phase: "build", Generation: 1, Output: "compiler said no", Err: errors.New("bad")}, "")
	assert.Equal(t, "[outer] inner build: bad\ncompiler said no\n", written.String())

	tail := &Tail{}
	_, _ = tail.Write([]byte(strings.Repeat("a", 65000)))
	_, _ = tail.Write([]byte(strings.Repeat("b", 1000)))
	assert.Equal(t, strings.Repeat("a", 64536)+strings.Repeat("b", 1000), tail.String())
	_, _ = tail.Write([]byte(strings.Repeat("c", 70000)))
	assert.Equal(t, strings.Repeat("c", 65536), tail.String())

	assert.Nil(t, OutputFrom(context.Background()))
	assert.Same(t, o, OutputFrom(WithOutput(context.Background(), o)))
	assert.Zero(t, Generation(context.Background()))
}

func TestWatchAndFrontendChangeDetection(t *testing.T) {
	base := manifest.Config{}
	for name, tc := range map[string]struct {
		alter           func(*manifest.Config)
		watch, frontend bool
	}{
		"none":      {func(*manifest.Config) {}, false, false},
		"gitignore": {func(c *manifest.Config) { c.Dev.UseGitIgnore = true }, true, false},
		"directory": {func(c *manifest.Config) { c.Frontend.Directory = "x" }, true, true},
		"watch":     {func(c *manifest.Config) { c.Dev.Watch = []string{"x"} }, true, false},
		"exclude":   {func(c *manifest.Config) { c.Dev.Exclude = []string{"x"} }, true, false},
		"manager":   {func(c *manifest.Config) { c.Frontend.PackageManager = "pnpm" }, false, true},
		"command":   {func(c *manifest.Config) { c.Frontend.DevCommand = "x" }, false, true},
		"dev":       {func(c *manifest.Config) { c.Frontend.Dev = []string{"x"} }, false, true},
		"env":       {func(c *manifest.Config) { c.Frontend.Environment = map[string]string{"a": "b"} }, false, true},
	} {
		next := base
		tc.alter(&next)
		assert.Equal(t, tc.watch, WatchSessionChanged(base, next), name)
		assert.Equal(t, tc.frontend, FrontendSessionChanged(base, next), name)
	}
}
