package pipeline

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/wailsapp/wails/v3/internal/wake/events"
	"github.com/wailsapp/wails/v3/internal/wake/manifest"
)

// eventProject plans a real package of a real manifest, so these tests hold the
// events to the graph Wake makes and not to one made up for them.
func eventProject(t *testing.T, formats string) (string, Plan) {
	t.Helper()
	root := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/app\n\ngo 1.26\n"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(root, "main.go"), []byte("package main\n\nfunc main() {}\n"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(root, manifest.Filename), []byte(`version: 3
project:
  name: app
  product_name: App
  identifier: com.example.app
  version: 1.0.0
frontend:
  disabled: true
`), 0o644))
	loaded, err := manifest.Load(root, "")
	require.NoError(t, err)
	plan, err := PlanBuild(loaded.Config, Request{Verb: "package", TargetOS: "linux", TargetArch: "amd64", Formats: strings.Split(formats, ",")})
	require.NoError(t, err)
	return root, plan
}

// scriptedHandler leaves a file where each step says it will, as the executor checks,
// and a step can be told what to print and how to end.
type scriptedHandler struct {
	root string
	ends map[NodeKind]func(Node) error
	line map[NodeKind]string
}

func (h *scriptedHandler) Identity(context.Context, Node) (string, error) { return "identity", nil }

func (h *scriptedHandler) Run(ctx context.Context, node Node) (RunResult, error) {
	if line := h.line[node.Kind]; line != "" {
		if sink := events.OutputFrom(ctx); sink != nil {
			sink(line)
		}
	}
	if end := h.ends[node.Kind]; end != nil {
		if err := end(node); err != nil {
			return RunResult{}, err
		}
	}
	if node.Output == "" {
		return RunResult{}, nil
	}
	path := filepath.Join(h.root, filepath.FromSlash(node.Output))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return RunResult{}, err
	}
	return RunResult{}, os.WriteFile(path, []byte(node.Key), 0o644)
}

// record collects a build's events.
type record struct {
	mu     sync.Mutex
	events []events.Event
}

func (r *record) hook(event events.Event) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.events = append(r.events, event)
}

// of is the kinds of event a step got, in order.
func (r *record) of(step string) []events.Kind {
	r.mu.Lock()
	defer r.mu.Unlock()
	var kinds []events.Kind
	for _, event := range r.events {
		if event.Step == step {
			kinds = append(kinds, event.Kind)
		}
	}
	return kinds
}

func (r *record) one(step string, kind events.Kind) events.Event {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, event := range r.events {
		if event.Step == step && event.Kind == kind {
			return event
		}
	}
	return events.Event{}
}

// at is where an event came in the build.
func (r *record) at(step string, kind events.Kind) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.IndexFunc(r.events, func(event events.Event) bool { return event.Step == step && event.Kind == kind })
}

func keyOf(t *testing.T, plan Plan, kind NodeKind) string {
	t.Helper()
	for key, node := range plan.Nodes {
		if node.Kind == kind {
			return string(key)
		}
	}
	t.Fatalf("the plan has no %s: %v", kind, planKeys(plan))
	return ""
}

func planKeys(plan Plan) []string {
	keys := make([]string, 0, len(plan.Nodes))
	for key := range plan.Nodes {
		keys = append(keys, string(key))
	}
	slices.Sort(keys)
	return keys
}

func TestEventsFollowARealPlanFromStartToFinish(t *testing.T) {
	root, plan := eventProject(t, "deb")
	var heard record
	handler := &scriptedHandler{root: root, line: map[NodeKind]string{CompileApplication: "# example.com/app"}}
	_, err := (Executor{Handler: handler}).Execute(t.Context(), plan, ExecuteOptions{Root: root, Hook: heard.hook})
	require.NoError(t, err)

	first, last := heard.events[0], heard.events[len(heard.events)-1]
	assert.Equal(t, events.PlanReady, first.Kind)
	assert.Equal(t, events.BuildFinished, last.Kind)
	assert.Empty(t, last.Error)
	require.Len(t, first.Steps, len(plan.Nodes))
	assert.Equal(t, "package", first.Verb)
	for i, event := range heard.events {
		assert.Equal(t, uint64(i+1), event.Seq, "events are numbered in the order they happened")
	}

	compile := keyOf(t, plan, CompileApplication)
	pack := keyOf(t, plan, PackageArtifact)
	publish := keyOf(t, plan, PublishArtifact)
	collect := keyOf(t, plan, CollectArtifacts)

	assert.Equal(t, []events.Kind{events.StepStarted, events.StepOutput, events.StepFinished}, heard.of(compile))
	assert.Equal(t, "# example.com/app", heard.one(compile, events.StepOutput).Message, "a line is tagged with the step that printed it")
	assert.Less(t, heard.at(compile, events.StepFinished), heard.at(pack, events.StepStarted), "a dependency finishes first")
	assert.Less(t, heard.at(pack, events.StepFinished), heard.at(publish, events.StepStarted))
	assert.Less(t, heard.at(publish, events.StepFinished), heard.at(collect, events.StepStarted))

	for _, step := range first.Steps {
		if step.ID == pack {
			assert.Equal(t, "deb", step.Format)
			assert.Equal(t, "linux/amd64", step.Target)
			assert.Contains(t, step.DependsOn, compile)
		}
	}
	assert.Equal(t, plan.Nodes[NodeKey(pack)].Output, heard.one(pack, events.StepFinished).Output, "a finished step says where its result is")
	assert.Greater(t, heard.one(compile, events.StepFinished).Duration, time.Duration(0))
}

func TestEventsNameTheFailedStepAndWhatItBlocked(t *testing.T) {
	root, plan := eventProject(t, "deb")
	var heard record
	handler := &scriptedHandler{
		root: root,
		line: map[NodeKind]string{CompileApplication: "./main.go:3:1: undefined: x"},
		ends: map[NodeKind]func(Node) error{CompileApplication: func(Node) error { return errors.New("exit status 1") }},
	}
	_, err := (Executor{Handler: handler}).Execute(t.Context(), plan, ExecuteOptions{Root: root, Hook: heard.hook})
	require.Error(t, err)

	compile := keyOf(t, plan, CompileApplication)
	pack := keyOf(t, plan, PackageArtifact)
	assert.Equal(t, []events.Kind{events.StepStarted, events.StepOutput, events.StepFailed}, heard.of(compile))
	failure := heard.one(compile, events.StepFailed)
	assert.Equal(t, "exit status 1", failure.Error)
	assert.Empty(t, failure.Output, "what it printed has already gone by")

	assert.Equal(t, []events.Kind{events.StepSkipped}, heard.of(pack), "what the failure blocked never starts")
	assert.Equal(t, events.Blocked, heard.one(pack, events.StepSkipped).Message)
	assert.Less(t, heard.at(compile, events.StepFailed), heard.at(pack, events.StepSkipped))
	assert.Equal(t, []events.Kind{events.StepSkipped}, heard.of(keyOf(t, plan, CollectArtifacts)))

	last := heard.events[len(heard.events)-1]
	assert.Equal(t, events.BuildFinished, last.Kind)
	assert.Contains(t, last.Error, "exit status 1")
	assert.False(t, last.Canceled)
}

// A step that stands down is not a failure. Its siblings, and the collection of what
// was made, carry on.
func TestASkippedStepTakesOnlyWhatNeedsItWithIt(t *testing.T) {
	root, plan := eventProject(t, "deb,rpm")
	var heard record
	handler := &scriptedHandler{root: root, ends: map[NodeKind]func(Node) error{PackageArtifact: func(node Node) error {
		if node.Artifact.Format == "rpm" {
			return Skip("Needs rpmbuild")
		}
		return nil
	}}}
	collected := &collectingHandler{scriptedHandler: handler}
	_, err := (Executor{Handler: collected}).Execute(t.Context(), plan, ExecuteOptions{Root: root, Hook: heard.hook})
	require.NoError(t, err, "the build as a whole succeeds")

	rpm := "package:linux/amd64:rpm"
	assert.Equal(t, []events.Kind{events.StepStarted, events.StepSkipped}, heard.of(rpm))
	assert.Equal(t, "Needs rpmbuild", heard.one(rpm, events.StepSkipped).Message)

	var publishes []string
	for key, node := range plan.Nodes {
		if node.Kind == PublishArtifact {
			publishes = append(publishes, string(key))
		}
	}
	require.Len(t, publishes, 2)
	for _, publish := range publishes {
		if strings.HasSuffix(plan.Nodes[NodeKey(publish)].Spec.(PublishSpec).Destination, ".rpm") {
			assert.Equal(t, []events.Kind{events.StepSkipped}, heard.of(publish), "what needs it stands down with it")
			assert.Equal(t, "Needs rpmbuild", heard.one(publish, events.StepSkipped).Message)
		} else {
			assert.Contains(t, heard.of(publish), events.StepFinished)
		}
	}
	collect := keyOf(t, plan, CollectArtifacts)
	assert.Contains(t, heard.of(collect), events.StepFinished, "the collection carries on with what there is")
	require.Len(t, collected.artifacts, 1)
	assert.Contains(t, collected.artifacts[0], ".deb")

	last := heard.events[len(heard.events)-1]
	assert.Equal(t, events.BuildFinished, last.Kind)
	assert.Empty(t, last.Error)
}

type collectingHandler struct {
	*scriptedHandler
	artifacts []string
}

func (h *collectingHandler) Run(ctx context.Context, node Node) (RunResult, error) {
	if spec, ok := node.Spec.(CollectSpec); ok {
		for _, artifact := range spec.Artifacts {
			h.artifacts = append(h.artifacts, artifact.Path)
		}
	}
	return h.scriptedHandler.Run(ctx, node)
}

func TestEventsSayWhatWasUpToDate(t *testing.T) {
	root, plan := eventProject(t, "deb")
	handler := &scriptedHandler{root: root}
	_, err := (Executor{Handler: handler}).Execute(t.Context(), plan, ExecuteOptions{Root: root})
	require.NoError(t, err)

	var heard record
	_, err = (Executor{Handler: handler}).Execute(t.Context(), plan, ExecuteOptions{Root: root, Hook: heard.hook})
	require.NoError(t, err)
	compile := keyOf(t, plan, CompileApplication)
	assert.Equal(t, []events.Kind{events.StepStarted, events.StepCached}, heard.of(compile))
	assert.Equal(t, plan.Nodes[NodeKey(compile)].Output, heard.one(compile, events.StepCached).Output, "an up to date step still says where its result is")
}

// remarkingHandler has a remark about every package.
type remarkingHandler struct{ *scriptedHandler }

func (h remarkingHandler) Remark(_ context.Context, node Node) string {
	if node.Kind != PackageArtifact {
		return ""
	}
	return "The package lacks something."
}

// A hook hears a remark about a package whether it was made now or before, and whatever
// making it printed.
func TestEventsRemarkOnAStepAgain(t *testing.T) {
	root, plan := eventProject(t, "deb")
	handler := remarkingHandler{&scriptedHandler{root: root, line: map[NodeKind]string{PackageArtifact: "packing"}}}
	compile, pack := keyOf(t, plan, CompileApplication), keyOf(t, plan, PackageArtifact)
	for _, test := range []struct{ compiled, packed []events.Kind }{
		{[]events.Kind{events.StepStarted, events.StepFinished}, []events.Kind{events.StepStarted, events.StepOutput, events.StepProgress, events.StepFinished}},
		{[]events.Kind{events.StepStarted, events.StepCached}, []events.Kind{events.StepStarted, events.StepProgress, events.StepCached}},
	} {
		var heard record
		_, err := (Executor{Handler: handler}).Execute(t.Context(), plan, ExecuteOptions{Root: root, Hook: heard.hook})
		require.NoError(t, err)
		assert.Equal(t, test.compiled, heard.of(compile), "there is nothing to say about the program")
		assert.Equal(t, test.packed, heard.of(pack))
		assert.Equal(t, "The package lacks something.", heard.one(pack, events.StepProgress).Message)
	}
}

func TestCancellationEndsTheStepAndTheBuild(t *testing.T) {
	root, plan := eventProject(t, "deb")
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	var heard record
	handler := &scriptedHandler{root: root, ends: map[NodeKind]func(Node) error{CompileApplication: func(Node) error {
		cancel()
		return context.Canceled
	}}}
	_, err := (Executor{Handler: handler}).Execute(ctx, plan, ExecuteOptions{Root: root, Hook: heard.hook})
	require.ErrorIs(t, err, context.Canceled)

	assert.Equal(t, []events.Kind{events.StepStarted, events.StepCanceled}, heard.of(keyOf(t, plan, CompileApplication)))
	last := heard.events[len(heard.events)-1]
	assert.Equal(t, events.BuildFinished, last.Kind)
	assert.True(t, last.Canceled)
}

// The build runs to the end while the hook is still on its first event.
func TestASlowHookDoesNotSlowTheBuild(t *testing.T) {
	root, plan := eventProject(t, "deb")
	release := make(chan struct{})
	var seen sync.Once
	first := make(chan struct{})
	hook := func(events.Event) {
		seen.Do(func() { close(first) })
		<-release
	}
	defer close(release)
	done := make(chan error, 1)
	go func() {
		_, err := (Executor{Handler: &scriptedHandler{root: root}}).Execute(context.Background(), plan, ExecuteOptions{Root: root, Hook: hook})
		done <- err
	}()
	<-first
	select {
	case err := <-done:
		require.NoError(t, err)
	case <-time.After(30 * time.Second):
		t.Fatal("the build waited for the hook")
	}
}

func TestABuildWithNoHookHearsNothingAndRuns(t *testing.T) {
	root, plan := eventProject(t, "deb")
	_, err := (Executor{Handler: &scriptedHandler{root: root}}).Execute(t.Context(), plan, ExecuteOptions{Root: root})
	require.NoError(t, err)
}
