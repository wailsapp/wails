package pipeline

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/wailsapp/wails/v3/internal/report"
	"github.com/wailsapp/wails/v3/internal/wake/cache"
	"github.com/wailsapp/wails/v3/internal/wake/events"
	"golang.org/x/sync/semaphore"
)

type Executor struct {
	Handler    Handler
	operations *executorOperations
}

type executorCache interface {
	BeginObservationSession()
	InvalidateObservations()
	Snapshot(cache.SnapshotOptions) (string, error)
	SnapshotFiles(string, ...string) (string, error)
	SnapshotGoAPI(cache.SnapshotOptions) (string, error)
	HasReceipt(string, string) bool
	RecordReceipt(string) error
	Lookup(string, string) (cache.LookupStatus, string, error)
	Peek(string, string) (cache.LookupStatus, string, error)
	RecordAction(string, string) (string, error)
	Save() error
}

type executorOperations struct {
	openReadOnly func(string) (executorCache, error)
	open         func(string) (executorCache, error)
	actionKey    func(string, any, []string, []string) (string, error)
}

func (e Executor) cacheOperations() executorOperations {
	if e.operations != nil {
		return *e.operations
	}
	return executorOperations{
		openReadOnly: func(root string) (executorCache, error) { return cache.OpenCacheReadOnly(root) },
		open:         func(root string) (executorCache, error) { return cache.OpenCache(root) },
		actionKey:    cache.ActionKey,
	}
}

type nodeOutcome struct {
	key    NodeKey
	result Result
	err    error
}

func (e Executor) Inspect(ctx context.Context, plan Plan, root string) (Inspection, error) {
	if e.Handler == nil {
		return Inspection{}, fmt.Errorf("wake: inspector requires a handler")
	}
	if err := plan.Validate(root); err != nil {
		return Inspection{}, err
	}
	operations := e.cacheOperations()
	store, err := operations.openReadOnly(root)
	if err != nil {
		return Inspection{}, err
	}
	store.BeginObservationSession()
	indegree := make(map[NodeKey]int, len(plan.Nodes))
	dependents := make(map[NodeKey][]NodeKey, len(plan.Nodes))
	for key, node := range plan.Nodes {
		indegree[key] = len(node.Dependencies)
		for _, dependency := range node.Dependencies {
			dependents[dependency] = append(dependents[dependency], key)
		}
	}
	ready := make([]NodeKey, 0, len(plan.Nodes))
	for key, degree := range indegree {
		if degree == 0 {
			ready = append(ready, key)
		}
	}
	sort.Slice(ready, func(i, j int) bool { return ready[i] < ready[j] })
	inspection := Inspection{Operations: make(map[NodeKey]OperationInspection, len(plan.Nodes))}
	results := make(map[NodeKey]Result, len(plan.Nodes))
	for len(ready) != 0 {
		key := ready[0]
		ready = ready[1:]
		node := plan.Nodes[key]
		operation, result, inspectErr := e.inspectNode(ctx, store, node, inspection.Operations, results, operations.actionKey)
		if inspectErr != nil {
			return Inspection{}, fmt.Errorf("%s: %w", key, inspectErr)
		}
		present, err := requiredFilesPresent(root, node)
		if err != nil {
			return Inspection{}, fmt.Errorf("%s: %w", key, err)
		}
		if !present {
			operation.Decision, operation.Status = "run", cache.LookupMiss
			result = Result{Key: node.Key, Status: cache.LookupMiss, Output: node.Output}
		}
		inspection.Operations[key], results[key] = operation, result
		for _, dependent := range dependents[key] {
			indegree[dependent]--
			if indegree[dependent] == 0 {
				ready = append(ready, dependent)
				sort.Slice(ready, func(i, j int) bool { return ready[i] < ready[j] })
			}
		}
	}
	if len(inspection.Operations) != len(plan.Nodes) {
		return Inspection{}, fmt.Errorf("wake: inspection could not traverse the complete plan")
	}
	return inspection, nil
}

func (e Executor) inspectNode(ctx context.Context, store executorCache, node Node, operations map[NodeKey]OperationInspection, results map[NodeKey]Result, actionKey func(string, any, []string, []string) (string, error)) (OperationInspection, Result, error) {
	node = resolveCompileInputs(node)
	inputs, err := snapshotNodeInputs(store, node)
	if err != nil {
		return OperationInspection{}, Result{}, err
	}
	operation := OperationInspection{Decision: "run", Status: cache.LookupMiss, Inputs: make([]InputSnapshot, len(inputs))}
	for index, digest := range inputs {
		operation.Inputs[index] = InputSnapshot{Label: node.Inputs[index].Label, Digest: digest}
	}
	if checker, ok := e.Handler.(SkipChecker); ok {
		if reason := checker.WouldSkip(node); reason != "" {
			operation.Decision, operation.Reason = "skip", reason
			return operation, Result{Key: node.Key, Status: cache.LookupMiss}, nil
		}
	}
	if node.Cache == CacheNever {
		return operation, Result{Key: node.Key, Status: cache.LookupMiss, Output: node.Output}, nil
	}
	if inspectionNeedsDependencies(node, operations) {
		return operation, Result{Key: node.Key, Status: cache.LookupMiss, Output: node.Output}, nil
	}
	identity, err := e.Handler.Identity(ctx, node)
	if err != nil {
		return OperationInspection{}, Result{}, err
	}
	dependencyArtifacts := nodeDependencyArtifacts(node, results)
	action, err := actionKey(string(node.Kind), nodeActionSpec(node, identity), inputs, dependencyArtifacts)
	if err != nil {
		return OperationInspection{}, Result{}, err
	}
	if node.Cache == CacheReceipt {
		if store.HasReceipt(action, node.Marker) {
			operation.Decision, operation.Status = "cached", cache.LookupHit
		}
		return operation, Result{Key: node.Key, Status: operation.Status}, nil
	}
	if node.Cache == CacheArtifact && node.Output != "" {
		status, artifact, err := store.Peek(action, node.Output)
		if err != nil {
			return OperationInspection{}, Result{}, err
		}
		operation.Status = status
		switch status {
		case cache.LookupHit:
			operation.Decision = "cached"
		case cache.LookupRestored:
			operation.Decision = "restore"
		}
		return operation, Result{Key: node.Key, Status: status, Artifact: artifact, Output: node.Output}, nil
	}
	return operation, Result{Key: node.Key, Status: cache.LookupMiss, Output: node.Output}, nil
}

// Inspection cannot calculate identities that read dependency files until those
// files exist. Execution can still reuse the node after restoring its inputs.
func inspectionNeedsDependencies(node Node, operations map[NodeKey]OperationInspection) bool {
	spec, isPackage := node.Spec.(PackageSpec)
	readsExecutable := isPackage && spec.Format == "appimage"
	for _, dependency := range node.Dependencies {
		switch operations[dependency].Decision {
		case "run":
			return true
		case "restore":
			if readsExecutable || slices.Contains(node.OrderOnlyDependencies, dependency) {
				return true
			}
		}
	}
	return false
}

// Execute runs a plan. With options.Hook set, everything that happens reaches it in
// order: see the events package. The hook runs on its own goroutine and cannot hold
// the build up.
func (e Executor) Execute(ctx context.Context, plan Plan, options ExecuteOptions) (map[NodeKey]Result, error) {
	stream := events.NewStream(options.Hook)
	defer stream.Close()
	started := time.Now()
	results, err := e.execute(ctx, plan, options, stream)
	finished := events.Event{Kind: events.BuildFinished, Duration: time.Since(started)}
	if err != nil {
		finished.Error = err.Error()
		finished.Canceled = errors.Is(err, context.Canceled)
	}
	stream.Emit(finished)
	return results, err
}

func (e Executor) execute(ctx context.Context, plan Plan, options ExecuteOptions, stream *events.Stream) (map[NodeKey]Result, error) {
	if e.Handler == nil {
		return nil, fmt.Errorf("wake: executor requires a handler")
	}
	if err := plan.Validate(options.Root); err != nil {
		return nil, err
	}
	workers := options.Workers
	if workers <= 0 {
		workers = max(1, runtime.GOMAXPROCS(0))
	}
	reporter := options.Reporter
	if reporter == nil {
		reporter = report.Nop{}
	}
	operations := e.cacheOperations()
	cacheStore, err := operations.open(options.Root)
	if err != nil {
		return nil, err
	}
	cacheStore.BeginObservationSession()
	stream.Emit(events.Event{Kind: events.PlanReady, Verb: plan.Intent.Command, Steps: planSteps(plan)})

	indegree := map[NodeKey]int{}
	dependents := map[NodeKey][]NodeKey{}
	for key, node := range plan.Nodes {
		indegree[key] = len(node.Dependencies)
		for _, dep := range node.Dependencies {
			dependents[dep] = append(dependents[dep], key)
		}
	}
	critical := criticalPaths(plan, dependents)
	ready := make([]NodeKey, 0)
	for key, n := range indegree {
		if n == 0 {
			ready = append(ready, key)
		}
	}
	sortReady(ready, critical)
	results := map[NodeKey]Result{}
	var resultsMu sync.RWMutex
	var cacheMu sync.Mutex
	cpu := semaphore.NewWeighted(int64(workers))
	memoryLimit := options.MemoryLimitMB
	if memoryLimit <= 0 {
		// One logical GiB per worker is a portable default capacity. Explicit
		// callers and constrained runners can provide a tighter real budget.
		memoryLimit = int64(workers) * 1024
	}
	memory := semaphore.NewWeighted(memoryLimit)
	var exclusiveMu sync.Mutex
	exclusive := map[string]*sync.Mutex{}
	failed := map[NodeKey]error{}
	blocked := map[NodeKey]bool{}
	// Steps that stood down. Only the collection of results carries on without them.
	skipped := map[NodeKey]string{}
	jobs := make(chan NodeKey)
	outcomes := make(chan nodeOutcome, workers)
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for key := range jobs {
				node := plan.Nodes[key]
				claim := node.Claims.CPU
				if claim < 1 {
					claim = 1
				}
				if claim > workers {
					claim = workers
				}
				if err := cpu.Acquire(ctx, int64(claim)); err != nil {
					outcomes <- nodeOutcome{key: key, err: err}
					continue
				}
				memoryClaim := node.Claims.MemoryMB
				if memoryClaim < 1 {
					memoryClaim = 1
				}
				if memoryClaim > memoryLimit {
					memoryClaim = memoryLimit
				}
				if err := memory.Acquire(ctx, memoryClaim); err != nil {
					cpu.Release(int64(claim))
					outcomes <- nodeOutcome{key: key, err: err}
					continue
				}
				var exclusiveLock *sync.Mutex
				if node.Claims.Exclusive != "" {
					exclusiveMu.Lock()
					exclusiveLock = exclusive[node.Claims.Exclusive]
					if exclusiveLock == nil {
						exclusiveLock = &sync.Mutex{}
						exclusive[node.Claims.Exclusive] = exclusiveLock
					}
					exclusiveMu.Unlock()
					exclusiveLock.Lock()
				}
				dependencyResults := make(map[NodeKey]Result, len(node.Dependencies))
				resultsMu.RLock()
				for _, dependency := range node.Dependencies {
					dependencyResults[dependency] = results[dependency]
				}
				node = withoutSkipped(node, skipped)
				resultsMu.RUnlock()
				result, err := e.runNode(ctx, options.Root, cacheStore, &cacheMu, node, dependencyResults, options.Force, reporter, stream, operations.actionKey)
				if exclusiveLock != nil {
					exclusiveLock.Unlock()
				}
				memory.Release(memoryClaim)
				cpu.Release(int64(claim))
				outcomes <- nodeOutcome{key: key, result: result, err: err}
			}
		}()
	}
	running, finished := 0, 0
	// release lets the steps waiting on one go. Those that cannot run after all are
	// settled here, and release the steps waiting on them in turn.
	var release func(key NodeKey, hardFailure bool)
	release = func(key NodeKey, hardFailure bool) {
		for _, child := range dependents[key] {
			indegree[child]--
			if hardFailure || blocked[key] {
				blocked[child] = true
			}
			if indegree[child] != 0 {
				continue
			}
			if blocked[child] {
				failed[child] = fmt.Errorf("blocked by failed dependency")
				finished++
				stream.Emit(events.Event{Kind: events.StepSkipped, Step: string(child), Message: events.Blocked})
				release(child, false)
				continue
			}
			if reason, inherited := inheritedSkip(plan.Nodes[child], skipped); inherited {
				resultsMu.Lock()
				skipped[child] = reason
				resultsMu.Unlock()
				finished++
				stream.Emit(events.Event{Kind: events.StepSkipped, Step: string(child), Message: reason})
				release(child, false)
				continue
			}
			ready = append(ready, child)
			sortReady(ready, critical)
		}
	}
	for finished < len(plan.Nodes) {
		for running < workers && len(ready) > 0 {
			key := ready[0]
			ready = ready[1:]
			jobs <- key
			running++
		}
		if running == 0 {
			break
		}
		outcome := <-outcomes
		running--
		finished++
		var stoodDown *SkipError
		switch {
		case errors.As(outcome.err, &stoodDown):
			resultsMu.Lock()
			skipped[outcome.key] = stoodDown.Reason
			resultsMu.Unlock()
		case outcome.err != nil:
			failed[outcome.key] = outcome.err
		default:
			resultsMu.Lock()
			results[outcome.key] = outcome.result
			resultsMu.Unlock()
		}
		release(outcome.key, outcome.err != nil && stoodDown == nil)
	}
	close(jobs)
	wg.Wait()
	if err := cacheStore.Save(); err != nil && len(failed) == 0 {
		return results, err
	}
	if len(failed) > 0 {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return results, ctxErr
		}
		keys := make([]string, 0, len(failed))
		for key := range failed {
			keys = append(keys, string(key))
		}
		sort.Strings(keys)
		parts := make([]string, 0, len(keys))
		for _, key := range keys {
			parts = append(parts, key+": "+failed[NodeKey(key)].Error())
		}
		return results, errors.New(strings.Join(parts, "; "))
	}
	return results, nil
}

func (e Executor) runNode(ctx context.Context, root string, store executorCache, cacheMu *sync.Mutex, node Node, deps map[NodeKey]Result, force bool, reporter report.Reporter, stream *events.Stream, actionKey func(string, any, []string, []string) (string, error)) (Result, error) {
	id := reporter.StepStart(string(node.Key), node.Label)
	step := string(node.Key)
	started := time.Now()
	stream.Emit(events.Event{Kind: events.StepStarted, Step: step})
	// A command's Detail is everything it printed, which a hook has already had.
	var printed atomic.Bool
	if stream != nil {
		ctx = events.WithOutput(ctx, func(line string) {
			printed.Store(true)
			stream.Emit(events.Event{Kind: events.StepOutput, Step: step, Message: line})
		})
	}
	progress := func(message string) {
		reporter.StepInfo(id, message)
		stream.Emit(events.Event{Kind: events.StepProgress, Step: step, Message: message})
	}
	remark := func() {
		if remarker, ok := e.Handler.(Remarker); ok && stream != nil {
			if message := remarker.Remark(ctx, node); message != "" {
				stream.Emit(events.Event{Kind: events.StepProgress, Step: step, Message: message})
			}
		}
	}
	fail := func(err error, output string) (Result, error) {
		if ctxErr := ctx.Err(); ctxErr != nil {
			stream.Emit(events.Event{Kind: events.StepCanceled, Step: step, Duration: time.Since(started)})
			return Result{}, ctxErr
		}
		// A step can stand down at any point, and a handler often knows while it is
		// still working out the step's identity.
		var stoodDown *SkipError
		if errors.As(err, &stoodDown) {
			reporter.StepInfo(id, stoodDown.Reason)
			reporter.StepEnd(id, report.StatusSkipped, time.Since(started))
			stream.Emit(events.Event{Kind: events.StepSkipped, Step: step, Message: stoodDown.Reason, Duration: time.Since(started)})
			return Result{}, err
		}
		reporter.StepFailed(id, report.Failure{Task: step, Err: err, ExitCode: exitCode(err), Output: output})
		failure := events.Event{Kind: events.StepFailed, Step: step, Error: err.Error(), ExitCode: exitCode(err), Duration: time.Since(started)}
		if !printed.Load() {
			failure.Output = output
		}
		stream.Emit(failure)
		return Result{}, err
	}
	present, err := requiredFilesPresent(root, node)
	if err != nil {
		return fail(err, "")
	}
	force = force || !present
	var identity, action string
	var inputs, depArtifacts []string
	if node.Cache != CacheNever {
		var err error
		identity, err = e.Handler.Identity(ctx, node)
		if err != nil {
			return fail(err, "")
		}
		cacheMu.Lock()
		node = resolveCompileInputs(node)
		inputs, err = snapshotNodeInputs(store, node)
		cacheMu.Unlock()
		if err != nil {
			return fail(err, "")
		}
		depArtifacts = nodeDependencyArtifacts(node, deps)
		action, err = actionKey(string(node.Kind), nodeActionSpec(node, identity), inputs, depArtifacts)
		if err != nil {
			return fail(err, "")
		}
	}
	if !force && node.Cache == CacheReceipt {
		cacheMu.Lock()
		hit := store.HasReceipt(action, node.Marker)
		cacheMu.Unlock()
		if !hit {
			goto execute
		}
		reporter.StepEnd(id, report.StatusCached, time.Since(started))
		remark()
		stream.Emit(events.Event{Kind: events.StepCached, Step: step, Output: node.Output, Duration: time.Since(started)})
		return Result{Key: node.Key, Status: cache.LookupHit}, nil
	}
	if !force && node.Cache == CacheArtifact && node.Output != "" {
		cacheMu.Lock()
		status, artifact, lookupErr := store.Lookup(action, node.Output)
		cacheMu.Unlock()
		if lookupErr != nil {
			return fail(lookupErr, "")
		}
		if status == cache.LookupHit || status == cache.LookupRestored {
			reporter.StepInfo(id, string(status))
			reporter.StepEnd(id, report.StatusCached, time.Since(started))
			remark()
			stream.Emit(events.Event{Kind: events.StepCached, Step: step, Output: node.Output, Duration: time.Since(started)})
			return Result{Key: node.Key, Status: status, Artifact: artifact, Output: node.Output}, nil
		}
		if status == cache.LookupDirty {
			progress("generated output modified; rebuilding")
		}
	}

execute:
	cacheMu.Lock()
	store.InvalidateObservations()
	cacheMu.Unlock()
	run, err := e.Handler.Run(ctx, node)
	if err != nil {
		return fail(err, run.Detail)
	}
	if run.Detail != "" {
		reporter.StepInfo(id, run.Detail)
		if !printed.Load() {
			stream.Emit(events.Event{Kind: events.StepProgress, Step: step, Message: run.Detail})
		}
	}
	result := Result{Key: node.Key, Status: cache.LookupMiss, Output: node.Output}
	switch node.Cache {
	case CacheReceipt:
		cacheMu.Lock()
		// Installers may create or rewrite a lockfile. Store the Receipt under
		// the post-run identity so the immediately following build is a hit.
		postInputs, snapshotErr := snapshotNodeInputs(store, node)
		if snapshotErr == nil {
			action, snapshotErr = actionKey(string(node.Kind), nodeActionSpec(node, identity), postInputs, depArtifacts)
		}
		if snapshotErr != nil {
			cacheMu.Unlock()
			return fail(snapshotErr, "")
		}
		if err := store.RecordReceipt(action); err != nil {
			cacheMu.Unlock()
			return fail(err, "")
		}
		cacheMu.Unlock()
	case CacheArtifact:
		cacheMu.Lock()
		if len(node.RequiredFiles) > 0 {
			// The required files can be inputs too. If this run changed them, the
			// output does not belong to the old files: a later build that has them
			// again must run the step. No lookup uses a key with both states.
			store.InvalidateObservations()
			postInputs, err := snapshotNodeInputs(store, node)
			if err == nil && !slices.Equal(inputs, postInputs) {
				action, err = actionKey(string(node.Kind), nodeActionSpec(node, identity), append(postInputs, inputs...), depArtifacts)
			}
			if err != nil {
				cacheMu.Unlock()
				return fail(err, "")
			}
		}
		artifact, err := store.RecordAction(action, node.Output)
		cacheMu.Unlock()
		if err != nil {
			return fail(err, "")
		}
		result.Artifact = artifact
	}
	reporter.StepEnd(id, report.StatusOK, time.Since(started))
	remark()
	stream.Emit(events.Event{Kind: events.StepFinished, Step: step, Output: node.Output, Duration: time.Since(started)})
	return result, nil
}

func nodeDependencyArtifacts(node Node, results map[NodeKey]Result) []string {
	artifacts := make([]string, 0, len(node.Dependencies))
	for _, key := range node.Dependencies {
		if artifact := results[key].Artifact; artifact != "" && !slices.Contains(node.OrderOnlyDependencies, key) {
			artifacts = append(artifacts, artifact)
		}
	}
	return artifacts
}

func nodeActionSpec(node Node, identity string) map[string]any {
	spec := map[string]any{"spec": node.Spec, "tool": identity}
	if len(node.OrderOnlyDependencies) != 0 {
		spec["order_only_dependencies"] = node.OrderOnlyDependencies
	}
	return spec
}

func snapshotNodeInputs(store executorCache, node Node) ([]string, error) {
	node = resolveCompileInputs(node)
	inputs := make([]string, 0, len(node.Inputs))
	for _, input := range node.Inputs {
		var (
			digest string
			err    error
		)
		if input.SemanticGo {
			digest, err = store.SnapshotGoAPI(cache.SnapshotOptions{Label: input.Label, Root: input.Root, ExcludeDirs: input.ExcludeDirs, UseGitIgnore: input.UseGitIgnore})
		} else if len(input.Files) > 0 {
			digest, err = store.SnapshotFiles(input.Label, input.Files...)
		} else {
			digest, err = store.Snapshot(cache.SnapshotOptions{Label: input.Label, Root: input.Root, IncludeGoEmbed: input.IncludeGoEmbed, IncludeAll: input.IncludeAll, IncludeNames: input.IncludeNames, IncludeExtensions: input.IncludeExtensions, ExcludeDirs: input.ExcludeDirs, ExcludeSuffixes: input.ExcludeSuffixes, UseGitIgnore: input.UseGitIgnore})
		}
		if err != nil {
			return nil, err
		}
		inputs = append(inputs, digest)
	}
	return inputs, nil
}

func criticalPaths(plan Plan, dependents map[NodeKey][]NodeKey) map[NodeKey]int64 {
	memo := map[NodeKey]int64{}
	var visit func(NodeKey) int64
	visit = func(key NodeKey) int64 {
		if v, ok := memo[key]; ok {
			return v
		}
		best := int64(0)
		for _, child := range dependents[key] {
			if v := visit(child); v > best {
				best = v
			}
		}
		memo[key] = plan.Nodes[key].EstimateMS + best
		return memo[key]
	}
	for key := range plan.Nodes {
		visit(key)
	}
	return memo
}
func sortReady(ready []NodeKey, critical map[NodeKey]int64) {
	sort.SliceStable(ready, func(i, j int) bool {
		if critical[ready[i]] == critical[ready[j]] {
			return ready[i] < ready[j]
		}
		return critical[ready[i]] > critical[ready[j]]
	})
}

// inheritedSkip says a step cannot run because one it needs stood down. Only the
// collection of the results carries on, with what there is.
func inheritedSkip(node Node, skipped map[NodeKey]string) (string, bool) {
	if node.Kind == CollectArtifacts {
		return "", false
	}
	for _, dependency := range node.Dependencies {
		if reason, ok := skipped[dependency]; ok {
			return reason, true
		}
	}
	return "", false
}

// withoutSkipped takes what stood down out of what is collected. The plan stays as
// it was: this is a copy of the one node.
func withoutSkipped(node Node, skipped map[NodeKey]string) Node {
	spec, ok := node.Spec.(CollectSpec)
	if !ok || len(skipped) == 0 {
		return node
	}
	spec.Artifacts = slices.DeleteFunc(slices.Clone(spec.Artifacts), func(artifact ArtifactReference) bool {
		_, gone := skipped[artifact.Key]
		return gone
	})
	node.Spec = spec
	return node
}

type exitCoder interface{ ExitCode() int }

func exitCode(err error) int {
	var value exitCoder
	if errors.As(err, &value) {
		return value.ExitCode()
	}
	return -1
}

// requiredFilesPresent reports whether every file a node writes outside its
// cached Output still exists, so a cache hit cannot leave one missing. A link
// to a missing file counts as missing. An error other than a missing file is
// returned.
func requiredFilesPresent(root string, node Node) (bool, error) {
	for _, file := range node.RequiredFiles {
		_, err := os.Stat(filepath.Join(root, filepath.FromSlash(file)))
		if errors.Is(err, fs.ErrNotExist) {
			return false, nil
		}
		if err != nil {
			return false, fmt.Errorf("check generated file: %w", err)
		}
	}
	return true, nil
}
